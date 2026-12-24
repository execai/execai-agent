//go:build windows

package uiserve

import (
	"io/fs"
	"syscall"

	"golang.org/x/sys/windows"
)

// hiddenEntry — hidden by something other than a leading dot: the hidden
// attribute.
func hiddenEntry(e fs.DirEntry) bool {
	fi, err := e.Info()
	if err != nil {
		return false
	}
	d, ok := fi.Sys().(*syscall.Win32FileAttributeData)
	return ok && d.FileAttributes&syscall.FILE_ATTRIBUTE_HIDDEN != 0
}

// roots — the drives. The system's list is asked for, not each letter: a
// look at an empty reader or a network drive that is away takes seconds.
func roots() []string {
	mask, err := windows.GetLogicalDrives()
	if err != nil {
		return nil
	}
	var out []string
	for i := 0; i < 26; i++ {
		if mask&(1<<i) != 0 {
			out = append(out, string(rune('A'+i))+`:\`)
		}
	}
	return out
}
