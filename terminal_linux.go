//go:build linux || android
// +build linux android

package main

import (
	"os"
	"syscall"
	"unsafe"
)

type terminalWindowSize struct {
	row, col, xpixel, ypixel uint16
}

// isTerminal uses TIOCGWINSZ; ModeCharDevice alone also matches /dev/null.
func isTerminal(file *os.File) bool {
	if file == nil {
		return false
	}
	var size terminalWindowSize
	_, _, errno := syscall.Syscall(syscall.SYS_IOCTL, file.Fd(), uintptr(0x5413), uintptr(unsafe.Pointer(&size)))
	return errno == 0
}
