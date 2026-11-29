//go:build windows

package tblfmt

import (
	"syscall"
	"unsafe"
)

// getConsoleScreenBufferInfo is the func of kernel32.dll that reads the size
// of the console window.
var getConsoleScreenBufferInfo = syscall.NewLazyDLL("kernel32.dll").NewProc("GetConsoleScreenBufferInfo")

// consoleWidth returns the width of the console window on standard output, or
// 0 when standard output is not a console (D78).
//
// It comes from consolesize-go, under the MIT License:
//
//	Copyright (c) 2020 Nathan Fiscaletti
//	https://github.com/nathan-fiscaletti/consolesize-go
func consoleWidth() int {
	h, err := syscall.GetStdHandle(syscall.STD_OUTPUT_HANDLE)
	if err != nil {
		return 0
	}
	// the CONSOLE_SCREEN_BUFFER_INFO struct of the windows api
	var info struct {
		size, cursorPosition     [2]int16
		attributes               uint16
		left, top, right, bottom int16
		maximumWindowSize        [2]int16
	}
	if r, _, _ := getConsoleScreenBufferInfo.Call(uintptr(h), uintptr(unsafe.Pointer(&info))); r == 0 {
		return 0
	}
	return int(info.right - info.left + 1)
}
