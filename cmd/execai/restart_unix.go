//go:build !windows

package main

import (
	"os"
	"syscall"
)

// restartAs — exe in place of this process: the same pid, the same terminal.
func restartAs(exe string, args []string) error {
	return syscall.Exec(exe, append([]string{exe}, args...), os.Environ())
}
