//go:build windows

package main

import (
	"os/exec"
	"syscall"

	"golang.org/x/sys/windows"

	"github.com/velesbsdllc/agent-vbai/internal/uiwindow"
)

// spawnDetached starts exe with a console of its own that is not shown:
// Ctrl+C here and the closing of this terminal do not reach it, and the
// commands the agent runs there open no windows.
func spawnDetached(exe string, args []string, dir string) (uiwindow.Proc, error) {
	cmd := exec.Command(exe, args...)
	cmd.Dir = dir
	cmd.SysProcAttr = &syscall.SysProcAttr{CreationFlags: windows.CREATE_NEW_PROCESS_GROUP | windows.CREATE_NO_WINDOW}
	return uiwindow.StartCmd(cmd)
}
