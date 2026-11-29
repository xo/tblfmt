//go:build !windows && (!unix || aix || solaris)

package tblfmt

// consoleWidth returns 0, because tblfmt cannot read the size of a terminal
// on this system, such as js for the browser build of usql, or solaris,
// which has no ioctl in syscall (D78).
func consoleWidth() int {
	return 0
}
