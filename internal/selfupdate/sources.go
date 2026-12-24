package selfupdate

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	agentver "github.com/velesbsdllc/agent-vbai/internal/version"
)

// Source — one place the releases are published at. The installers use the
// same two (scripts/install.sh, install.ps1).
type Source struct {
	Name string
	// VersionURL answers with the current version: the text of VERSION.txt,
	// or (Redirect) a redirect to …/tag/v<version>.
	VersionURL string
	Redirect   bool
	// Base — the folder with the archives and SHA256SUMS; {v} stands for the
	// number of the version ("7.26").
	Base string
}

const (
	bucket = "https://storage.yandexcloud.net/execai-agent-prod/execai/"
	github = "https://github.com/execai/execai-agent/releases/"
)

// testBase — a folder of releases in place of the real ones, for trying the
// update out: set only when the program is built (-ldflags "-X …"), a
// release has none.
var testBase string

var channelName = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]*$`)

// Channel — the channel updates come from. "stable" is an alias that always
// points at the current release, whatever branch made it. For testing,
// EXECAI_UPDATE_CHANNEL=R7 follows the last build of a branch.
func Channel() string {
	if v := strings.TrimSpace(os.Getenv("EXECAI_UPDATE_CHANNEL")); channelName.MatchString(v) {
		return v + "/latest"
	}
	return "stable"
}

func defaultSources() []Source {
	if testBase != "" {
		b := strings.TrimSuffix(testBase, "/") + "/"
		return []Source{{Name: "test", VersionURL: b + "VERSION.txt", Base: b}}
	}
	ch := Channel()
	out := []Source{{Name: "Yandex", VersionURL: bucket + ch + "/VERSION.txt", Base: bucket + ch + "/"}}
	if ch == "stable" {
		// GitHub has the releases only, not the builds of a branch.
		out = append(out, Source{Name: "GitHub", VersionURL: github + "latest", Redirect: true, Base: github + "download/v{v}/"})
	}
	return out
}

// newClient — no limit on the whole request (a slow line takes its time;
// fetchFrom gives up on a silent one), and no way from https down to http.
func newClient() *http.Client {
	t := http.DefaultTransport.(*http.Transport).Clone()
	t.ResponseHeaderTimeout = 20 * time.Second
	return &http.Client{Transport: t, CheckRedirect: func(r *http.Request, via []*http.Request) error {
		if len(via) >= 10 {
			return errors.New("too many redirects")
		}
		if via[0].URL.Scheme == "https" && r.URL.Scheme != "https" {
			return errors.New("redirected away from https")
		}
		return nil
	}}
}

const (
	maxSmall   = 64 << 10  // VERSION.txt, SHA256SUMS
	maxArchive = 256 << 20 // the archive; the program unpacked
)

var tagVersion = regexp.MustCompile(`/tag/v(\d+(?:\.\d+)+)$`)

// Latest — the version of the current release.
func (u *Updater) Latest(ctx context.Context) (string, error) {
	v, _, err := u.latest(ctx)
	return v, err
}

// latest — the version of the current release and the index of the source
// that named it: the first one that answers.
func (u *Updater) latest(ctx context.Context) (string, int, error) {
	var errs []error
	for i, s := range u.Sources {
		v, err := u.versionAt(ctx, s)
		if err == nil {
			return v, i, nil
		}
		errs = append(errs, fmt.Errorf("%s: %w", s.Name, err))
	}
	return "", 0, &FetchError{errors.Join(errs...)}
}

func (u *Updater) versionAt(ctx context.Context, s Source) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	var v string
	if s.Redirect {
		c := *u.Client
		c.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
		resp, err := u.get(ctx, &c, s.VersionURL)
		if err != nil {
			return "", err
		}
		_ = resp.Body.Close()
		m := tagVersion.FindStringSubmatch(resp.Header.Get("Location"))
		if m == nil {
			return "", fmt.Errorf("HTTP %d without a release", resp.StatusCode)
		}
		v = "R" + m[1]
	} else {
		b, err := u.small(ctx, s.VersionURL)
		if err != nil {
			return "", err
		}
		v = strings.TrimSpace(string(b))
	}
	if _, ok := ParseVersion(v); !ok || len(v) > 40 {
		return "", errors.New("the answer is not a version")
	}
	return v, nil
}

func (u *Updater) get(ctx context.Context, c *http.Client, url string) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", agentver.UserAgent())
	return c.Do(req)
}

func (u *Updater) small(ctx context.Context, url string) ([]byte, error) {
	resp, err := u.get(ctx, u.Client, url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	return io.ReadAll(io.LimitReader(resp.Body, maxSmall))
}

// asset — the archive for this system and the program's name inside it.
func (u *Updater) asset() (file, bin string) {
	base := "execai-" + u.GOOS + "-" + u.GOARCH
	if u.GOOS == "windows" {
		return base + ".zip", base + ".exe"
	}
	return base + ".tar.gz", base
}

// fetch downloads the archive of version and checks its sum. first — the
// source to start with; the others are for when it does not deliver. A wrong
// sum is not "does not deliver": it is reported.
func (u *Updater) fetch(ctx context.Context, version string, first int, progress Progress) ([]byte, error) {
	file, _ := u.asset()
	var errs []error
	for i := range u.Sources {
		s := u.Sources[(first+i)%len(u.Sources)]
		base := strings.ReplaceAll(s.Base, "{v}", url.PathEscape(strings.TrimPrefix(version, "R")))
		data, err := u.fetchFrom(ctx, base, file, progress)
		var bad *ChecksumError
		if err == nil || errors.As(err, &bad) {
			return data, err
		}
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		errs = append(errs, fmt.Errorf("%s: %w", s.Name, err))
	}
	return nil, &FetchError{errors.Join(errs...)}
}

func (u *Updater) fetchFrom(parent context.Context, base, file string, progress Progress) ([]byte, error) {
	ctx, cancel := context.WithCancelCause(parent)
	defer cancel(nil)
	stall := time.AfterFunc(u.Stall, func() { cancel(errors.New("the server stopped sending")) })
	defer stall.Stop()
	why := func(err error) error {
		if c := context.Cause(ctx); c != nil {
			return c
		}
		return err
	}

	sums, err := u.small(ctx, base+"SHA256SUMS")
	if err != nil {
		return nil, fmt.Errorf("SHA256SUMS: %w", why(err))
	}
	want := sumOf(sums, file)
	if want == "" {
		return nil, fmt.Errorf("SHA256SUMS does not name %s", file)
	}
	resp, err := u.get(ctx, u.Client, base+file)
	if err != nil {
		return nil, why(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%s: HTTP %d", file, resp.StatusCode)
	}
	total := max(resp.ContentLength, 0)
	if total > maxArchive {
		return nil, fmt.Errorf("%s is too large", file)
	}
	var data bytes.Buffer
	data.Grow(int(total))
	buf := make([]byte, 64<<10)
	for {
		n, err := resp.Body.Read(buf)
		if n > 0 {
			stall.Reset(u.Stall)
			data.Write(buf[:n])
			if data.Len() > maxArchive {
				return nil, fmt.Errorf("%s is too large", file)
			}
			progress(StepDownload, int64(data.Len()), total)
		}
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("the download broke off: %w", why(err))
		}
	}
	sum := sha256.Sum256(data.Bytes())
	if got := hex.EncodeToString(sum[:]); got != want {
		return nil, &ChecksumError{File: file, Want: want, Got: got}
	}
	return data.Bytes(), nil
}

// sumOf — the SHA256 of file in the text of SHA256SUMS, "" for none.
func sumOf(sums []byte, file string) string {
	for _, line := range strings.Split(string(sums), "\n") {
		f := strings.Fields(line)
		if len(f) == 2 && strings.TrimPrefix(f[1], "*") == file && len(f[0]) == 64 {
			return strings.ToLower(f[0])
		}
	}
	return ""
}

// unpack writes the program from the archive to a new file in dir — the
// folder it will stay in, so that taking the old one's place is a rename —
// and returns its path.
func (u *Updater) unpack(archive []byte, dir string) (path string, err error) {
	_, bin := u.asset()
	src, err := openEntry(archive, bin, u.GOOS == "windows")
	if err != nil {
		return "", &BadBinaryError{Err: err}
	}
	defer src.Close()
	suffix := ""
	if u.GOOS == "windows" {
		suffix = ".exe" // or it cannot be started
	}
	f, err := os.CreateTemp(dir, tmpPrefix+"*"+suffix)
	if err != nil {
		return "", &NoAccessError{dir, err}
	}
	defer func() {
		_ = f.Close()
		if err != nil {
			_ = os.Remove(f.Name())
		}
	}()
	n, err := io.Copy(f, io.LimitReader(src, maxArchive+1))
	if err != nil {
		return "", err
	}
	if n > maxArchive {
		return "", &BadBinaryError{Err: errors.New("it is too large")}
	}
	if err = f.Chmod(0o755); err != nil && u.GOOS != "windows" {
		return "", err
	}
	// On the disk before it is given the name: a power cut must not leave
	// an empty execai.
	if err = f.Sync(); err != nil {
		return "", err
	}
	return f.Name(), f.Close()
}

func openEntry(archive []byte, name string, zipped bool) (io.ReadCloser, error) {
	if zipped {
		z, err := zip.NewReader(bytes.NewReader(archive), int64(len(archive)))
		if err != nil {
			return nil, err
		}
		for _, f := range z.File {
			if f.Name == name && f.Mode().IsRegular() {
				return f.Open()
			}
		}
		return nil, fmt.Errorf("no %s in the archive", name)
	}
	gz, err := gzip.NewReader(bytes.NewReader(archive))
	if err != nil {
		return nil, err
	}
	t := tar.NewReader(gz)
	for {
		h, err := t.Next()
		if err == io.EOF {
			return nil, fmt.Errorf("no %s in the archive", name)
		}
		if err != nil {
			return nil, err
		}
		if filepath.Base(h.Name) == name && h.Typeflag == tar.TypeReg {
			return io.NopCloser(t), nil
		}
	}
}
