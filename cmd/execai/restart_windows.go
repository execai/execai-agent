//go:build windows

package main

import (
	"errors"
	"os"
	"os/exec"
)

// restartAs — Windows cannot put a program in place of a running one: exe is
// started, and this process waits for it, so that the terminal does not get
// its prompt back in the middle. Ctrl+C reaches both; here it is caught by
// main and changes nothing.
func restartAs(exe string, args []string) error {
	cmd := exec.Command(exe, args...)
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
	err := cmd.Run()
	var ended *exec.ExitError
	if errors.As(err, &ended) {
		os.Exit(ended.ExitCode()) // it has said why
	}
	return err
}
