//go:build windows
// +build windows

package main

import "os"

// signalExitCode is a no-op on Windows, which has no Unix signal exit status.
func signalExitCode(state *os.ProcessState) (int, bool) {
	return 0, false
}
