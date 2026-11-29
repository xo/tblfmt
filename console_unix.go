//go:build unix && !aix && !solaris

package tblfmt

import (
	"syscall"
	"unsafe"
)

// consoleWidth returns the width of the terminal on standard output, or 0
// when standard output is not a terminal (D78).
//
// It comes from consolesize-go, under the MIT License:
//
//	Copyright (c) 2020 Nathan Fiscaletti
//	https://github.com/nathan-fiscaletti/consolesize-go
func consoleWidth() int {
	var sz struct {
		rows, cols, xpixels, ypixels uint16
	}
	if _, _, errno := syscall.Syscall(syscall.SYS_IOCTL, uintptr(syscall.Stdout), uintptr(syscall.TIOCGWINSZ), uintptr(unsafe.Pointer(&sz))); errno != 0 {
		return 0
	}
	return int(sz.cols)
}
