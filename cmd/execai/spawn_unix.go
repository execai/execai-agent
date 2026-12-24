//go:build !windows

package main

import (
	"os/exec"
	"syscall"

	"github.com/velesbsdllc/agent-vbai/internal/uiwindow"
)

// spawnDetached starts exe in a session of its own: Ctrl+C in this terminal
// and the end of this process do not reach it. It has no output: a pipe to
// here would break with this process, and it with the pipe.
func spawnDetached(exe string, args []string, dir string) (uiwindow.Proc, error) {
	cmd := exec.Command(exe, args...)
	cmd.Dir = dir
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	return uiwindow.StartCmd(cmd)
}
