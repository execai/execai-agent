// Package selfupdate replaces the execai program that is running with the
// current release: the `execai update` command and the button in the execai
// ui window share it.
//
// The rules:
//
//   - the file that runs is the file that is updated (through a symbolic
//     link — the file the link leads to; the link stays);
//   - nothing asks for more rights than the person has: a folder that cannot
//     be written to is reported, and the release can go to the person's own
//     folder (UserTarget) instead;
//   - copies that belong to ExecAI Studio or to the editor extension are
//     left to them, other copies on the computer are never removed;
//   - the archive is checked against SHA256SUMS of the release, the program
//     in it is started once (`version`) before it takes the old one's place
//     and once more after, and the old one comes back if it does not answer.
//
// Where the releases are is built in (sources.go): neither the command nor
// the window takes an address.
package selfupdate

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"syscall"
	"time"
)

// Place — whose the running copy is, and so who updates it.
type Place string

const (
	PlaceOwn       Place = "own"       // it can be replaced here
	PlaceNoAccess  Place = "no_access" // its folder cannot be written to
	PlaceStudio    Place = "studio"    // inside ExecAI Studio
	PlaceExtension Place = "extension" // kept by the VS Code / Cursor extension
	PlaceDev       Place = "dev"       // a local build without a version
)

// Updater — the computer and the releases as the update sees them. New fills
// it for this process; tests build their own.
type Updater struct {
	Current string // the version of the running program
	Exe     string // the running program as it was started, before links are followed
	GOOS    string
	GOARCH  string
	Home    string
	// LocalAppData and PathEnv — %LOCALAPPDATA% and PATH.
	LocalAppData string
	PathEnv      string
	Sources      []Source
	Client       *http.Client
	// Stall — how long a download may bring nothing before it is given up.
	Stall time.Duration
	// Probe starts a program with `version` and returns what it says of
	// itself ("R7.26").
	Probe func(ctx context.Context, path string) (string, error)
}

// New — the updater of this process. Call it early: after the file has been
// replaced the system may name the running program differently.
func New(current string) (*Updater, error) {
	exe, err := os.Executable()
	if err != nil {
		return nil, err
	}
	home, _ := os.UserHomeDir()
	return &Updater{
		Current: strings.TrimSpace(current), Exe: exe, GOOS: runtime.GOOS, GOARCH: runtime.GOARCH,
		Home: home, LocalAppData: os.Getenv("LOCALAPPDATA"), PathEnv: os.Getenv("PATH"),
		Sources: defaultSources(), Client: newClient(), Stall: 30 * time.Second, Probe: probe,
	}, nil
}

// Status — what a check found.
type Status struct {
	Current string // the running version
	Latest  string // the version of the release
	// OnDisk — the version of the file the program was started from: newer
	// than Current when the file has been updated since.
	OnDisk string
	// Available — Latest is ahead of OnDisk.
	Available bool
	Place     Place
	Target    string // the file that runs, links followed
	// UserTarget — where the release goes when the person chooses their own
	// folder.
	UserTarget string
}

// TargetDir — the folder of Target.
func (s Status) TargetDir() string { return filepath.Dir(s.Target) }

// Result — what an update did.
type Result struct {
	From, To string
	Target   string // the file that holds To now
	// Changed is false when the file already held the latest release.
	Changed bool
	// Shadow — another execai that PATH finds before Target: that one is
	// what the word "execai" starts. Empty when PATH leads to Target.
	Shadow string
	// NotOnPath — PATH finds no execai at all.
	NotOnPath bool
}

// Step — where an update is.
type Step string

const (
	StepCheck    Step = "check"
	StepDownload Step = "download"
	StepVerify   Step = "verify"
	StepReplace  Step = "replace"
)

// Progress — called as an update goes; total is 0 when the size is unknown.
type Progress func(step Step, done, total int64)

// Errors an update ends with; Message says them in the person's language.
var (
	ErrDev = errors.New("a local build without a version is not updated")
	// ErrNoUserDir — the person's own folder is unknown.
	ErrNoUserDir = errors.New("no home folder")
)

// NoAccessError — Dir cannot be written to.
type NoAccessError struct {
	Dir string
	Err error
}

func (e *NoAccessError) Error() string { return fmt.Sprintf("cannot write to %s: %v", e.Dir, e.Err) }
func (e *NoAccessError) Unwrap() error { return e.Err }

// ManagedError — the copy belongs to another program.
type ManagedError struct{ Place Place }

func (e *ManagedError) Error() string { return "this copy is updated by " + string(e.Place) }

// ChecksumError — the archive is not the one the release names.
type ChecksumError struct{ File, Want, Got string }

func (e *ChecksumError) Error() string {
	return fmt.Sprintf("SHA256 of %s: want %s, got %s", e.File, e.Want, e.Got)
}

// FetchError — no source gave the release.
type FetchError struct{ Err error }

func (e *FetchError) Error() string { return "could not get the release: " + e.Err.Error() }
func (e *FetchError) Unwrap() error { return e.Err }

// BadBinaryError — the new program does not start here. RolledBack — it had
// already taken the old one's place and the old one is back.
type BadBinaryError struct {
	RolledBack bool
	Err        error
}

func (e *BadBinaryError) Error() string { return "the new version does not start: " + e.Err.Error() }
func (e *BadBinaryError) Unwrap() error { return e.Err }

// Check asks which release is current and looks at the running copy.
func (u *Updater) Check(ctx context.Context) (Status, error) {
	st := u.Local(ctx)
	latest, _, err := u.latest(ctx)
	if err != nil {
		return st, err
	}
	st.Latest = latest
	st.Available = Newer(st.OnDisk, latest)
	return st, nil
}

// Local — Check without the network.
func (u *Updater) Local(ctx context.Context) Status {
	st := Status{Current: u.Current, OnDisk: u.Current, Target: u.target()}
	st.UserTarget, _ = u.userTarget()
	st.Place = u.place(st.Target)
	if st.Place == PlaceOwn || st.Place == PlaceNoAccess {
		if v, err := u.Probe(ctx, st.Target); err == nil && Newer(u.Current, v) {
			st.OnDisk = v
		}
	}
	return st
}

// Apply updates the running copy or, with toUser, puts the release into the
// person's own folder. The running process keeps working as the old version
// until it is started again.
func (u *Updater) Apply(ctx context.Context, toUser bool, progress Progress) (Result, error) {
	if progress == nil {
		progress = func(Step, int64, int64) {}
	}
	progress(StepCheck, 0, 0)
	target, from := u.target(), u.Current
	if toUser {
		t, err := u.userTarget()
		if err != nil {
			return Result{}, err
		}
		if target != t {
			from = ""
		}
		target = t
	} else {
		switch p := u.place(target); p {
		case PlaceDev:
			return Result{}, ErrDev
		case PlaceStudio, PlaceExtension:
			return Result{}, &ManagedError{p}
		}
	}
	latest, source, err := u.latest(ctx)
	if err != nil {
		return Result{}, err
	}
	// The file may be ahead of this process: updated from another window.
	if v, err := u.Probe(ctx, target); err == nil {
		from = v
	}
	res := Result{From: from, To: latest, Target: target}
	_, numbered := ParseVersion(from)
	if !numbered && !toUser {
		return res, ErrDev // a local build has taken the file's place
	}
	if numbered && !Newer(from, latest) {
		res.To = from
		u.lookUp(&res)
		return res, nil
	}
	// Whether the file can be replaced is known before anything is fetched.
	dir := filepath.Dir(target)
	if toUser {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return Result{}, &NoAccessError{dir, err}
		}
	}
	if err := writable(dir); err != nil {
		return Result{}, &NoAccessError{dir, err}
	}
	cleanDir(dir, target, time.Hour)
	archive, err := u.fetch(ctx, latest, source, progress)
	if err != nil {
		return res, err
	}
	progress(StepVerify, 0, 0)
	fresh, err := u.unpack(archive, dir)
	if err != nil {
		return res, err
	}
	defer os.Remove(fresh)
	got, err := u.Probe(ctx, fresh)
	if ctx.Err() != nil {
		return res, ctx.Err()
	}
	// Ahead of latest: the channel moved on between the two requests.
	if err == nil && got != latest && !Newer(latest, got) {
		err = fmt.Errorf("it says it is %q, not %s", got, latest)
	}
	if err != nil {
		return res, &BadBinaryError{Err: err}
	}
	res.To = got
	progress(StepReplace, 0, 0)
	if err := u.replace(fresh, target, got); err != nil {
		return res, err
	}
	res.Changed = true
	u.lookUp(&res)
	return res, nil
}

// target — the file that runs, links followed.
func (u *Updater) target() string {
	if real, err := filepath.EvalSymlinks(u.Exe); err == nil {
		return real
	}
	return u.Exe
}

// userTarget — execai in the person's own folder: ~/.local/bin, on Windows
// the folder install.ps1 uses. A link there is followed when the file behind
// it is the person's to replace; otherwise the release takes the place of
// the link itself.
func (u *Updater) userTarget() (string, error) {
	var path string
	switch {
	case u.GOOS == "windows" && u.LocalAppData != "":
		path = filepath.Join(u.LocalAppData, "execai", "execai.exe")
	case u.GOOS != "windows" && u.Home != "":
		path = filepath.Join(u.Home, ".local", "bin", "execai")
	default:
		return "", ErrNoUserDir
	}
	// Folders on the way may be links too; the file has one name either way.
	if dir, err := filepath.EvalSymlinks(filepath.Dir(path)); err == nil {
		path = filepath.Join(dir, filepath.Base(path))
	}
	if real, err := filepath.EvalSymlinks(path); err == nil && real != path &&
		managed(real) == "" && writable(filepath.Dir(real)) == nil {
		return real, nil
	}
	return path, nil
}

func (u *Updater) place(target string) Place {
	if p := managed(target); p != "" {
		return p
	}
	if _, ok := ParseVersion(u.Current); !ok {
		return PlaceDev
	}
	if writable(filepath.Dir(target)) != nil {
		return PlaceNoAccess
	}
	return PlaceOwn
}

// managed — the program that keeps this copy, "" for none. ExecAI Studio
// carries the agent at <install>/resources/execai/execai next to the
// editor's own resources/app; the extension keeps its download in
// globalStorage/execai.execai/bin.
func managed(path string) Place {
	parts := strings.Split(strings.ToLower(filepath.ToSlash(path)), "/")
	n := len(parts)
	if n >= 3 && parts[n-2] == "execai" && parts[n-3] == "resources" {
		app := filepath.Join(filepath.Dir(filepath.Dir(path)), "app")
		if st, err := os.Stat(app); err == nil && st.IsDir() {
			return PlaceStudio
		}
	}
	for i := 0; i+1 < n; i++ {
		if (parts[i] == "globalstorage" || parts[i] == "extensions") && strings.HasPrefix(parts[i+1], "execai.execai") {
			return PlaceExtension
		}
	}
	return ""
}

// writable — a file can be made in dir. Asked by making one: permission bits
// do not tell of read-only file systems, ACLs and the like.
func writable(dir string) error {
	f, err := os.CreateTemp(dir, tmpPrefix+"*")
	if err != nil {
		return err
	}
	_ = f.Close()
	return os.Remove(f.Name())
}

// lookUp fills what PATH makes of the updated file.
func (u *Updater) lookUp(res *Result) {
	name := "execai"
	if u.GOOS == "windows" {
		name = "execai.exe"
	}
	want, err := os.Stat(res.Target)
	if err != nil {
		return
	}
	for _, dir := range filepath.SplitList(u.PathEnv) {
		if dir == "" {
			continue
		}
		p := filepath.Join(dir, name)
		st, err := os.Stat(p)
		if err != nil || st.IsDir() || (u.GOOS != "windows" && st.Mode()&0o111 == 0) {
			continue
		}
		if !os.SameFile(st, want) {
			res.Shadow = p
		}
		return
	}
	res.NotOnPath = true
}

var versionWord = regexp.MustCompile(`(?m)^execai (\S+)\s*$`)

// probe — `<path> version`.
func probe(ctx context.Context, path string) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	var out []byte
	var err error
	for try := 0; try < 5; try++ {
		cmd := exec.CommandContext(ctx, path, "version")
		cmd.Dir = filepath.Dir(path)
		out, err = cmd.Output()
		// A process started by another part of the program at this very
		// moment may still hold the file just written.
		if !errors.Is(err, syscall.ETXTBSY) {
			break
		}
		time.Sleep(100 * time.Millisecond)
	}
	if err != nil {
		return "", err
	}
	m := versionWord.FindSubmatch(out)
	if m == nil {
		return "", errors.New("no version in its answer")
	}
	return string(m[1]), nil
}

// ParseVersion pulls the numeric parts out of the version strings we
// actually produce: "R5.152", "5.152", "5.155-dev". False when there is
// nothing numeric to compare — then we stay quiet rather than guess.
func ParseVersion(v string) ([]int, bool) {
	v = strings.TrimSpace(v)
	v = strings.TrimPrefix(v, "R")
	v = strings.TrimPrefix(v, "v")
	// Drop any suffix: "-dev", "-rc1", "+build".
	if i := strings.IndexAny(v, "-+ "); i >= 0 {
		v = v[:i]
	}
	if v == "" {
		return nil, false
	}
	parts := strings.Split(v, ".")
	out := make([]int, 0, len(parts))
	for _, p := range parts {
		n, err := strconv.Atoi(p)
		if err != nil {
			return nil, false
		}
		out = append(out, n)
	}
	return out, true
}

// Newer reports whether remote is strictly ahead of local. By number, not by
// inequality: a channel rolled back, or a local build ahead of the release,
// is not an update.
func Newer(local, remote string) bool {
	l, okL := ParseVersion(local)
	r, okR := ParseVersion(remote)
	if !okL || !okR {
		return false // unparseable — do not nag
	}
	for i := 0; i < len(l) || i < len(r); i++ {
		var a, b int
		if i < len(l) {
			a = l[i]
		}
		if i < len(r) {
			b = r[i]
		}
		if a != b {
			return b > a
		}
	}
	return false
}

// denied — the system refused for want of rights.
func denied(err error) bool {
	return errors.Is(err, fs.ErrPermission)
}
