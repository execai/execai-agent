//go:build darwin

package uiserve

import (
	"io/fs"
	"syscall"
)

// ufHidden — UF_HIDDEN of <sys/stat.h>: what the Finder does not show
// (~/Library).
const ufHidden = 0x8000

// hiddenEntry — hidden by something other than a leading dot.
func hiddenEntry(e fs.DirEntry) bool {
	fi, err := e.Info()
	if err != nil {
		return false
	}
	st, ok := fi.Sys().(*syscall.Stat_t)
	return ok && st.Flags&ufHidden != 0
}

// roots — the tops of the file tree, where there is more than one.
func roots() []string { return nil }
