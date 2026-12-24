package selfupdate

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"
)

const (
	tmpPrefix = ".execai-update-"
	// oldMark — in the name of a replaced program while it waits to be
	// needed again or removed: execai.old-123, execai.old-123.exe.
	oldMark = ".old-"
)

// replace puts fresh in target's place and starts it once more from there;
// the old program returns if that fails.
//
// On Unix the name execai never goes missing: the old file gets a second
// name, and the rename over the first one is atomic; whoever runs the old
// file goes on running it. Windows does not let a running program be
// overwritten or removed, but lets it be renamed: it steps aside, and its
// file is removed by a later run (CleanOld).
func (u *Updater) replace(fresh, target, want string) error {
	dir := filepath.Dir(target)
	old, err := freeName(target)
	if err != nil {
		return &NoAccessError{dir, err}
	}
	st, err := os.Lstat(target)
	had := err == nil
	if had {
		if perm := st.Mode().Perm(); st.Mode().IsRegular() && perm&0o100 != 0 && u.GOOS != "windows" {
			_ = os.Chmod(fresh, perm)
		}
		if u.GOOS == "windows" {
			err = os.Rename(target, old)
		} else {
			err = secondName(target, old, st)
		}
		if err != nil {
			return refused(dir, err)
		}
	}
	back := func() error {
		if !had {
			return os.Remove(target)
		}
		if u.GOOS == "windows" {
			_ = os.Remove(target)
		}
		return os.Rename(old, target)
	}
	if err := os.Rename(fresh, target); err != nil {
		if had && u.GOOS == "windows" {
			_ = back()
		} else {
			_ = os.Remove(old)
		}
		return refused(dir, err)
	}
	// Not under the caller's context: an update cancelled here would be
	// taken for a program that does not start.
	got, err := u.Probe(context.Background(), target)
	if err == nil && got != want {
		err = fmt.Errorf("it says it is %q, not %s", got, want)
	}
	if err != nil {
		return &BadBinaryError{RolledBack: back() == nil, Err: err}
	}
	_ = os.Remove(old) // on Windows it still runs: CleanOld
	return nil
}

func refused(dir string, err error) error {
	if denied(err) {
		return &NoAccessError{dir, err}
	}
	return err
}

// secondName keeps the file at path under another name as well; where the
// file system has no hard links, a copy.
func secondName(path, other string, st os.FileInfo) error {
	if st.Mode()&os.ModeSymlink != 0 {
		to, err := os.Readlink(path)
		if err != nil {
			return err
		}
		return os.Symlink(to, other)
	}
	if os.Link(path, other) == nil {
		return nil
	}
	in, err := os.Open(path)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.OpenFile(other, os.O_WRONLY|os.O_CREATE|os.O_EXCL, st.Mode().Perm())
	if err != nil {
		return err
	}
	if _, err = io.Copy(out, in); err == nil {
		err = out.Sync()
	}
	if cerr := out.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		_ = os.Remove(other)
	}
	return err
}

// freeName — a name next to target nobody uses.
func freeName(target string) (string, error) {
	ext := ""
	if strings.EqualFold(filepath.Ext(target), ".exe") {
		ext = filepath.Ext(target)
	}
	f, err := os.CreateTemp(filepath.Dir(target), strings.TrimSuffix(filepath.Base(target), ext)+oldMark+"*"+ext)
	if err != nil {
		return "", err
	}
	_ = f.Close()
	return f.Name(), os.Remove(f.Name())
}

// cleanDir removes what an update that was cut off left next to target:
// files older than age, so that one going on now is not disturbed.
func cleanDir(dir, target string, age time.Duration) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return
	}
	base := filepath.Base(target)
	if strings.EqualFold(filepath.Ext(base), ".exe") {
		base = base[:len(base)-4]
	}
	for _, e := range entries {
		if !strings.HasPrefix(e.Name(), tmpPrefix) && !isOld(e.Name(), base) {
			continue
		}
		if st, err := e.Info(); err == nil && !st.IsDir() && time.Since(st.ModTime()) >= age {
			_ = os.Remove(filepath.Join(dir, e.Name()))
		}
	}
}

// isOld — name is one freeName gives: <base>.old-<digits>[.exe].
func isOld(name, base string) bool {
	rest, ok := strings.CutPrefix(name, base+oldMark)
	if !ok {
		return false
	}
	rest = strings.TrimSuffix(strings.ToLower(rest), ".exe")
	return rest != "" && strings.Trim(rest, "0123456789") == ""
}

// CleanOld removes the replaced programs an update left behind on Windows,
// where the one that ran could not be removed. One that still runs stays.
func (u *Updater) CleanOld() {
	if u.GOOS != "windows" {
		return
	}
	t := u.target()
	cleanDir(filepath.Dir(t), t, time.Hour)
}
