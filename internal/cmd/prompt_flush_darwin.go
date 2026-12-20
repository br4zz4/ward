//go:build darwin

package cmd

import "golang.org/x/sys/unix"

const flushRead = 1

// flushTerminalInput discards input queued on the terminal fd but not yet read.
func flushTerminalInput(fd int) error {
	return unix.IoctlSetPointerInt(fd, unix.TIOCFLUSH, flushRead)
}
