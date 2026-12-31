//go:build !windows
// +build !windows

package main

import (
	"os/exec"
	"syscall"
	"testing"
)

func TestCommandExitCodeForSignaledChild(t *testing.T) {
	cmd := exec.Command("sleep", "30")
	if err := cmd.Start(); err != nil {
		t.Skipf("cannot start sleep: %v", err)
	}
	if err := cmd.Process.Signal(syscall.SIGTERM); err != nil {
		t.Fatal(err)
	}
	err := cmd.Wait()
	if err == nil {
		t.Fatal("expected wait error for signaled child")
	}
	if got, want := commandExitCode(err), 128+int(syscall.SIGTERM); got != want {
		t.Fatalf("commandExitCode() = %d, want %d", got, want)
	}
}
