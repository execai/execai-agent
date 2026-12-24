//go:build !windows

package selfupdate

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/velesbsdllc/agent-vbai/internal/i18n"
	_ "github.com/velesbsdllc/agent-vbai/internal/i18n/messages"
)

// program — an execai that only knows its version.
func program(version string) string {
	return "#!/bin/sh\necho \"execai " + version + "\"\n"
}

func packed(t *testing.T, name, body string) []byte {
	t.Helper()
	var b bytes.Buffer
	gz := gzip.NewWriter(&b)
	w := tar.NewWriter(gz)
	if err := w.WriteHeader(&tar.Header{Name: name, Mode: 0o755, Size: int64(len(body)), Typeflag: tar.TypeReg}); err != nil {
		t.Fatal(err)
	}
	_, _ = w.Write([]byte(body))
	_ = w.Close()
	_ = gz.Close()
	return b.Bytes()
}

// release — a server with one release, and what is wrong with it.
type release struct {
	version string
	archive []byte
	sum     string // "" — the right one
	cut     bool   // the archive breaks off half way
	silent  bool   // …or stops without an end
	fetched atomic.Int32
}

func (r *release) serve(t *testing.T) *httptest.Server {
	stop := make(chan struct{})
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, q *http.Request) {
		switch q.URL.Path {
		case "/VERSION.txt":
			_, _ = w.Write([]byte(r.version + "\n"))
		case "/SHA256SUMS":
			sum := r.sum
			if sum == "" {
				s := sha256.Sum256(r.archive)
				sum = hex.EncodeToString(s[:])
			}
			_, _ = w.Write([]byte(strings.Repeat("0", 64) + "  execai-linux-arm64.tar.gz\n" + sum + "  execai-linux-amd64.tar.gz\n"))
		case "/execai-linux-amd64.tar.gz":
			r.fetched.Add(1)
			if r.cut || r.silent {
				w.Header().Set("Content-Length", "1000000")
				_, _ = w.Write(r.archive[:len(r.archive)/2])
				w.(http.Flusher).Flush()
				if r.silent {
					select {
					case <-stop:
					case <-q.Context().Done():
					}
				}
				panic(http.ErrAbortHandler)
			}
			_, _ = w.Write(r.archive)
		default:
			http.NotFound(w, q)
		}
	}))
	t.Cleanup(func() { close(stop); ts.Close() })
	return ts
}

func newRelease(t *testing.T, version string) *release {
	return &release{version: version, archive: packed(t, "execai-linux-amd64", program(version))}
}

// computer — a home folder with execai R7.1 in ~/.local/bin.
func computer(t *testing.T, r *release) *Updater {
	t.Helper()
	i18n.SetLocale("en")
	home, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	exe := filepath.Join(home, ".local", "bin", "execai")
	put(t, exe, program("R7.1"))
	ts := r.serve(t)
	return &Updater{Current: "R7.1", Exe: exe, GOOS: "linux", GOARCH: "amd64", Home: home,
		PathEnv: filepath.Dir(exe), Client: newClient(), Stall: 5 * time.Second, Probe: probe,
		Sources: []Source{{Name: "one", VersionURL: ts.URL + "/VERSION.txt", Base: ts.URL + "/"}}}
}

func put(t *testing.T, path, body string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(body), 0o755); err != nil {
		t.Fatal(err)
	}
}

func holds(t *testing.T, path, version string) {
	t.Helper()
	if v, err := probe(context.Background(), path); err != nil || v != version {
		t.Errorf("%s is %q (%v), want %s", path, v, err, version)
	}
}

// only — nothing is in the folder but these files.
func only(t *testing.T, dir string, names ...string) {
	t.Helper()
	entries, _ := os.ReadDir(dir)
	var got []string
	for _, e := range entries {
		got = append(got, e.Name())
	}
	if strings.Join(got, " ") != strings.Join(names, " ") {
		t.Errorf("%s holds %q, want %q", dir, got, names)
	}
}

func TestApply_ReplacesTheRunningCopy(t *testing.T) {
	u := computer(t, newRelease(t, "R7.10"))
	var steps []Step
	res, err := u.Apply(context.Background(), false, func(s Step, done, total int64) {
		if len(steps) == 0 || steps[len(steps)-1] != s {
			steps = append(steps, s)
		}
	})
	if err != nil {
		t.Fatal(err)
	}
	if !res.Changed || res.From != "R7.1" || res.To != "R7.10" || res.Target != u.Exe || res.Shadow != "" || res.NotOnPath {
		t.Errorf("result %+v", res)
	}
	if len(steps) != 4 || steps[1] != StepDownload || steps[3] != StepReplace {
		t.Errorf("steps %v", steps)
	}
	holds(t, u.Exe, "R7.10")
	only(t, filepath.Dir(u.Exe), "execai")

	// This process is still R7.1; the file is not, and is left alone.
	res, err = u.Apply(context.Background(), false, nil)
	if err != nil || res.Changed || res.To != "R7.10" {
		t.Errorf("a second update: %+v, %v", res, err)
	}
	st, err := u.Check(context.Background())
	if err != nil || st.Available || st.OnDisk != "R7.10" || st.Current != "R7.1" {
		t.Errorf("status after the update %+v, %v", st, err)
	}
}

func TestApply_AlreadyLatest(t *testing.T) {
	for _, latest := range []string{"R7.1", "R6.99"} { // the same; a channel rolled back
		r := newRelease(t, latest)
		u := computer(t, r)
		res, err := u.Apply(context.Background(), false, nil)
		if err != nil || res.Changed || res.To != "R7.1" {
			t.Errorf("%s: %+v, %v", latest, res, err)
		}
		if r.fetched.Load() != 0 {
			t.Errorf("%s: the archive was downloaded", latest)
		}
		holds(t, u.Exe, "R7.1")
	}
}

// Whatever goes wrong, the old program stays and nothing is left beside it.
func TestApply_Failures(t *testing.T) {
	broken := func(version, body string) func(*testing.T, *release, *Updater) {
		return func(t *testing.T, r *release, _ *Updater) {
			r.archive = packed(t, "execai-linux-amd64", body)
		}
	}
	for name, c := range map[string]struct {
		spoil func(*testing.T, *release, *Updater)
		want  any
	}{
		"wrong sum":        {func(_ *testing.T, r *release, _ *Updater) { r.sum = strings.Repeat("a", 64) }, new(*ChecksumError)},
		"broken off":       {func(_ *testing.T, r *release, _ *Updater) { r.cut = true }, new(*FetchError)},
		"goes silent":      {func(_ *testing.T, r *release, u *Updater) { r.silent, u.Stall = true, 100*time.Millisecond }, new(*FetchError)},
		"does not start":   {broken("R7.10", "#!/bin/sh\nexit 3\n"), new(*BadBinaryError)},
		"another version":  {broken("R7.10", program("R7.2")), new(*BadBinaryError)},
		"another program":  {func(t *testing.T, r *release, _ *Updater) { r.archive = packed(t, "readme", "x") }, new(*BadBinaryError)},
		"not a version":    {func(_ *testing.T, r *release, _ *Updater) { r.version = "<html>" }, new(*FetchError)},
		"no such platform": {func(_ *testing.T, _ *release, u *Updater) { u.GOARCH = "riscv64" }, new(*FetchError)},
	} {
		t.Run(name, func(t *testing.T) {
			r := newRelease(t, "R7.10")
			u := computer(t, r)
			c.spoil(t, r, u)
			_, err := u.Apply(context.Background(), false, nil)
			if err == nil || !errors.As(err, c.want) {
				t.Fatalf("error %v, want %T", err, c.want)
			}
			if m := Message(err); m == "" || strings.HasPrefix(m, "update.") {
				t.Errorf("message %q", m)
			}
			holds(t, u.Exe, "R7.1")
			only(t, filepath.Dir(u.Exe), "execai")
		})
	}
}

// A program that starts beside the old one and not in its place: the old one
// comes back.
func TestApply_RollsBack(t *testing.T) {
	u := computer(t, newRelease(t, "R7.10"))
	u.Probe = func(ctx context.Context, path string) (string, error) {
		v, err := probe(ctx, path)
		if path == u.Exe && v == "R7.10" {
			return "", errors.New("blocked")
		}
		return v, err
	}
	_, err := u.Apply(context.Background(), false, nil)
	var bad *BadBinaryError
	if !errors.As(err, &bad) || !bad.RolledBack {
		t.Fatalf("error %v", err)
	}
	holds(t, u.Exe, "R7.1")
	only(t, filepath.Dir(u.Exe), "execai")
}

func TestApply_Cancelled(t *testing.T) {
	r := newRelease(t, "R7.10")
	r.silent = true
	u := computer(t, r)
	ctx, cancel := context.WithCancel(context.Background())
	_, err := u.Apply(ctx, false, func(s Step, _, _ int64) {
		if s == StepDownload {
			cancel()
		}
	})
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("error %v", err)
	}
	holds(t, u.Exe, "R7.1")
	only(t, filepath.Dir(u.Exe), "execai")
}

// The link stays a link; the file behind it is updated.
func TestApply_ThroughASymlink(t *testing.T) {
	u := computer(t, newRelease(t, "R7.10"))
	real := filepath.Join(u.Home, "opt", "execai-7", "execai")
	put(t, real, program("R7.1"))
	if err := os.Remove(u.Exe); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(real, u.Exe); err != nil {
		t.Fatal(err)
	}
	res, err := u.Apply(context.Background(), false, nil)
	if err != nil || res.Target != real || res.Shadow != "" {
		t.Fatalf("%+v, %v", res, err)
	}
	if to, err := os.Readlink(u.Exe); err != nil || to != real {
		t.Errorf("the link leads to %q (%v)", to, err)
	}
	holds(t, u.Exe, "R7.10")
	only(t, filepath.Dir(real), "execai")
}

// locked — a folder nobody but root may write to, with execai R7.1 in it.
func locked(t *testing.T, u *Updater) string {
	t.Helper()
	if os.Geteuid() == 0 {
		t.Skip("root may write anywhere")
	}
	exe := filepath.Join(u.Home, "system", "execai")
	put(t, exe, program("R7.1"))
	if err := os.Chmod(filepath.Dir(exe), 0o555); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(filepath.Dir(exe), 0o755) })
	return exe
}

func TestApply_NoAccess(t *testing.T) {
	r := newRelease(t, "R7.10")
	u := computer(t, r)
	own := u.Exe
	u.Exe = locked(t, u)
	if err := os.RemoveAll(filepath.Join(u.Home, ".local")); err != nil {
		t.Fatal(err)
	}
	st, err := u.Check(context.Background())
	if err != nil || !st.Available || st.Place != PlaceNoAccess || st.UserTarget != own {
		t.Fatalf("status %+v, %v", st, err)
	}
	_, err = u.Apply(context.Background(), false, nil)
	var denied *NoAccessError
	if !errors.As(err, &denied) || denied.Dir != filepath.Dir(u.Exe) {
		t.Fatalf("error %v", err)
	}
	if r.fetched.Load() != 0 {
		t.Error("the archive was downloaded for nothing")
	}

	// With nothing to update the rights do not matter.
	r.version = "R7.1"
	if res, err := u.Apply(context.Background(), false, nil); err != nil || res.Changed {
		t.Errorf("a system copy of the latest version: %+v, %v", res, err)
	}
	r.version = "R7.10"

	// Into the person's own folder, which is made; the system copy stays,
	// and the person is told that PATH still leads to it.
	u.PathEnv = filepath.Dir(u.Exe) + ":" + filepath.Dir(own)
	res, err := u.Apply(context.Background(), true, nil)
	if err != nil || !res.Changed || res.Target != own || res.Shadow != u.Exe {
		t.Fatalf("%+v, %v", res, err)
	}
	holds(t, own, "R7.10")
	holds(t, u.Exe, "R7.1")
	if n := PathNote(res); !strings.Contains(n, u.Exe) || !strings.Contains(n, filepath.Dir(own)) {
		t.Errorf("note %q", n)
	}
	u.PathEnv = "/nonexistent"
	if res, err = u.Apply(context.Background(), true, nil); err != nil || res.Changed || !res.NotOnPath {
		t.Errorf("again: %+v, %v", res, err)
	}
}

// ~/.local/bin/execai is a link to the system copy: the release takes the
// place of the link.
func TestApply_UserFolderLinksToTheSystemCopy(t *testing.T) {
	u := computer(t, newRelease(t, "R7.10"))
	own := u.Exe
	u.Exe = locked(t, u)
	_ = os.Remove(own)
	if err := os.Symlink(u.Exe, own); err != nil {
		t.Fatal(err)
	}
	res, err := u.Apply(context.Background(), true, nil)
	if err != nil || !res.Changed || res.Target != own {
		t.Fatalf("%+v, %v", res, err)
	}
	holds(t, own, "R7.10")
	holds(t, u.Exe, "R7.1")
	only(t, filepath.Dir(own), "execai")
}

func TestApply_LeavesOthersCopiesToThem(t *testing.T) {
	r := newRelease(t, "R7.10")
	u := computer(t, r)
	studio := filepath.Join(u.Home, "ExecAI-Studio", "resources", "execai", "execai")
	put(t, studio, program("R7.1"))
	put(t, filepath.Join(u.Home, "ExecAI-Studio", "resources", "app", "product.json"), "{}")
	ext := filepath.Join(u.Home, ".config", "Code", "User", "globalStorage", "execai.execai", "bin", "execai")
	put(t, ext, program("R7.1"))
	link := filepath.Join(u.Home, "bin", "execai")
	put(t, link, "")
	_ = os.Remove(link)
	if err := os.Symlink(studio, link); err != nil {
		t.Fatal(err)
	}
	for exe, want := range map[string]Place{studio: PlaceStudio, link: PlaceStudio, ext: PlaceExtension} {
		u.Exe = exe
		_, err := u.Apply(context.Background(), false, nil)
		var m *ManagedError
		if !errors.As(err, &m) || m.Place != want {
			t.Errorf("%s: %v, want %s", exe, err, want)
		}
		holds(t, exe, "R7.1")
	}
	u.Exe, u.Current = filepath.Join(u.Home, "src", "execai"), "dev"
	put(t, u.Exe, program("dev"))
	if _, err := u.Apply(context.Background(), false, nil); !errors.Is(err, ErrDev) {
		t.Errorf("a dev build: %v", err)
	}
	if r.fetched.Load() != 0 {
		t.Error("the archive was downloaded for nothing")
	}
	// An ordinary folder that happens to be called resources is no Studio.
	plain := filepath.Join(u.Home, "x", "resources", "execai", "execai")
	put(t, plain, program("R7.1"))
	if p := managed(plain); p != "" {
		t.Errorf("%s is taken for %s", plain, p)
	}
}

// The second source delivers when the first does not; the version is read
// off a redirect there, as GitHub gives it.
func TestApply_SecondSource(t *testing.T) {
	r := newRelease(t, "R7.10")
	u := computer(t, r)
	good := u.Sources[0].Base
	hub := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, q *http.Request) {
		if q.URL.Path == "/latest" {
			http.Redirect(w, q, "/tag/v7.10", http.StatusFound)
			return
		}
		http.Redirect(w, q, good+strings.TrimPrefix(q.URL.Path, "/download/v7.10/"), http.StatusFound)
	}))
	defer hub.Close()
	u.Sources = []Source{
		{Name: "down", VersionURL: "http://127.0.0.1:1/VERSION.txt", Base: "http://127.0.0.1:1/"},
		{Name: "hub", VersionURL: hub.URL + "/latest", Redirect: true, Base: hub.URL + "/download/v{v}/"},
	}
	res, err := u.Apply(context.Background(), false, nil)
	if err != nil || res.To != "R7.10" {
		t.Fatalf("%+v, %v", res, err)
	}
	holds(t, u.Exe, "R7.10")
}

// What an update that was killed left behind goes with the next one; files
// that only look alike stay.
func TestApply_SweepsLeftovers(t *testing.T) {
	u := computer(t, newRelease(t, "R7.10"))
	dir := filepath.Dir(u.Exe)
	for _, n := range []string{tmpPrefix + "1", "execai.old-123", "execai.old-notes", "execai-studio"} {
		put(t, filepath.Join(dir, n), "x")
		old := time.Now().Add(-2 * time.Hour)
		_ = os.Chtimes(filepath.Join(dir, n), old, old)
	}
	put(t, filepath.Join(dir, tmpPrefix+"2"), "going on now")
	if _, err := u.Apply(context.Background(), false, nil); err != nil {
		t.Fatal(err)
	}
	only(t, dir, tmpPrefix+"2", "execai", "execai-studio", "execai.old-notes")
}

// The order of steps on Windows: the old program steps aside under a name
// of its own and is removed by a later run.
func TestReplace_WindowsOrder(t *testing.T) {
	u := computer(t, newRelease(t, "R7.10"))
	u.GOOS = "windows"
	dir := filepath.Dir(u.Exe)
	u.Exe = filepath.Join(dir, "execai.exe")
	put(t, u.Exe, program("R7.1"))
	fresh := filepath.Join(dir, tmpPrefix+"1.exe")
	put(t, fresh, program("R7.10"))
	if err := u.replace(fresh, u.Exe, "R7.10"); err != nil {
		t.Fatal(err)
	}
	holds(t, u.Exe, "R7.10")
	put(t, fresh, "#!/bin/sh\nexit 1\n")
	var bad *BadBinaryError
	if err := u.replace(fresh, u.Exe, "R7.11"); !errors.As(err, &bad) || !bad.RolledBack {
		t.Fatalf("error %v", err)
	}
	holds(t, u.Exe, "R7.10")
	left := filepath.Join(dir, "execai.old-5.exe")
	put(t, left, "x")
	_ = os.Chtimes(left, time.Unix(1, 0), time.Unix(1, 0))
	u.CleanOld()
	only(t, dir, "execai", "execai.exe")
}

func TestChannel(t *testing.T) {
	for v, want := range map[string]string{"": "stable", "R7": "R7/latest", "../evil": "stable", "a/b": "stable", "https://x": "stable"} {
		t.Setenv("EXECAI_UPDATE_CHANNEL", v)
		if got := Channel(); got != want {
			t.Errorf("%q: %q, want %q", v, got, want)
		}
	}
	t.Setenv("EXECAI_UPDATE_CHANNEL", "")
	for _, s := range defaultSources() {
		if !strings.HasPrefix(s.VersionURL, "https://") || !strings.HasPrefix(s.Base, "https://") {
			t.Errorf("source %+v", s)
		}
	}
}

func waitPhase(t *testing.T, m *Manager, want Phase) Snapshot {
	t.Helper()
	for end := time.Now().Add(10 * time.Second); time.Now().Before(end); time.Sleep(5 * time.Millisecond) {
		if s := m.Snapshot(); s.Phase == want {
			return s
		}
	}
	t.Fatalf("phase %s, want %s", m.Snapshot().Phase, want)
	return Snapshot{}
}

func TestManager(t *testing.T) {
	r := newRelease(t, "R7.10")
	r.sum = strings.Repeat("a", 64)
	u := computer(t, r)
	m := NewManager(context.Background(), u)
	m.Refresh(false)
	m.Wait()
	if s := m.Snapshot(); s.Phase != PhaseIdle || !s.Checked || !s.Status.Available {
		t.Fatalf("after the check %+v", s)
	}
	if !m.Start(false) {
		t.Fatal("not started")
	}
	if s := waitPhase(t, m, PhaseFailed); s.Err == nil || !s.Status.Available {
		t.Fatalf("after a wrong sum %+v", s)
	}
	r.sum = ""
	if !m.Start(false) {
		t.Fatal("no second try")
	}
	if s := waitPhase(t, m, PhaseDone); s.Result.To != "R7.10" {
		t.Fatalf("after the update %+v", s)
	}
	if m.Start(false) {
		t.Error("started again before the restart")
	}
	m.Wait()

	// Another window of the same old version: only the restart is left.
	m = NewManager(context.Background(), u)
	m.Refresh(false)
	if s := waitPhase(t, m, PhaseDone); s.Result.To != "R7.10" {
		t.Errorf("a window of the old version %+v", s)
	}
}
