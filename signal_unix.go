//go:build !windows
// +build !windows

package main

import (
	"os"
	"syscall"
)

// signalExitCode reports the conventional shell exit status 128+signal when
// the go child was killed by a signal instead of exiting normally.
func signalExitCode(state *os.ProcessState) (int, bool) {
	if state == nil {
		return 0, false
	}
	status, ok := state.Sys().(syscall.WaitStatus)
	if !ok || !status.Signaled() {
		return 0, false
	}
	return 128 + int(status.Signal()), true
}
