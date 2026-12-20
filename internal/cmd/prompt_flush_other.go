//go:build !linux && !darwin

package cmd

// flushTerminalInput is a no-op on platforms without a supported input flush.
func flushTerminalInput(fd int) error {
	return nil
}
