package cmd

import (
	"errors"
	"io"
	"os"

	"golang.org/x/term"
)

const (
	promptMaxStars    = 32
	exitPromptAborted = 130
)

var (
	errPromptAborted = errors.New("aborted")
	errNoValueNoTTY  = errors.New("no value given and stdin is not a terminal — pass a value, @file or -")
)

var stdinIsTerminal = func() bool { return term.IsTerminal(int(os.Stdin.Fd())) }

// renderPromptLine returns the redrawn input line for n typed characters.
func renderPromptLine(n int) string {
	return ""
}

// readMaskedValue shows the prompt for scope on out and reads a masked value from in.
func readMaskedValue(in io.Reader, out io.Writer, scope string) (string, error) {
	return "", nil
}

// promptValue reads a masked value from the terminal, restoring it on return.
var promptValue = func(scope string) (string, error) {
	return "", nil
}
