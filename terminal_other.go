//go:build !linux && !android
// +build !linux,!android

package main

import "os"

// isTerminal is a conservative fallback for platforms without the Linux ioctl.
func isTerminal(file *os.File) bool {
	if file == nil {
		return false
	}
	info, err := file.Stat()
	return err == nil && info.Mode()&os.ModeCharDevice != 0
}
