//go:build linux || android
// +build linux android

package main

import (
	"os"
	"testing"
)

func TestIsTerminalRejectsDevNull(t *testing.T) {
	file, err := os.Open(os.DevNull)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	if isTerminal(file) {
		t.Fatal("/dev/null must not be detected as a terminal")
	}
}
