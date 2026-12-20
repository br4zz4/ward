//go:build linux

package cmd

import "golang.org/x/sys/unix"

// flushTerminalInput discards input queued on the terminal fd but not yet read.
func flushTerminalInput(fd int) error {
	return unix.IoctlSetInt(fd, unix.TCFLSH, unix.TCIFLUSH)
}
