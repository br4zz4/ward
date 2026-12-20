package cmd

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
	"unicode/utf8"

	"golang.org/x/term"
)

const (
	promptMaxStars    = 32
	exitPromptAborted = 130
)

const (
	keyCtrlC     = 0x03
	keyCtrlD     = 0x04
	keyBackspace = 0x08
	keyLF        = '\n'
	keyCR        = '\r'
	keyCtrlU     = 0x15
	keyEsc       = 0x1b
	keyDelete    = 0x7f
)

var (
	errPromptAborted = errors.New("aborted")
	errNoValueNoTTY  = errors.New("no value given and stdin is not a terminal — pass a value, @file or -")
)

var stdinIsTerminal = func() bool { return term.IsTerminal(int(os.Stdin.Fd())) }

// renderPromptLine returns the redrawn input line for n typed characters.
func renderPromptLine(n int) string {
	stars := strings.Repeat("*", min(n, promptMaxStars))
	if n > promptMaxStars {
		stars += "…"
	}
	return fmt.Sprintf("\r\x1b[K  > %s (%d chars)", stars, n)
}

// readMaskedValue shows the prompt for scope on out and reads a masked value from in.
func readMaskedValue(in io.Reader, out io.Writer, scope string) (string, error) {
	fmt.Fprintf(out, "  value for %s\n", scope)
	fmt.Fprint(out, renderPromptLine(0))

	r := bufio.NewReader(in)
	var buf []byte
	decoded, runes := 0, 0
	dirty := false
	draw := func() {
		for decoded < len(buf) && utf8.FullRune(buf[decoded:]) {
			_, size := utf8.DecodeRune(buf[decoded:])
			decoded += size
			runes++
		}
		fmt.Fprint(out, renderPromptLine(runes+len(buf)-decoded))
		dirty = false
	}
	flushDraw := func() {
		if dirty {
			draw()
		}
	}
	finish := func() {
		flushDraw()
		fmt.Fprint(out, "\r\n")
	}
	for {
		if dirty && r.Buffered() == 0 && !incompleteRuneTail(buf) {
			draw()
		}
		b, err := r.ReadByte()
		for err == nil && b == keyEsc {
			b, err = skipEscape(r)
		}
		if err != nil {
			finish()
			if errors.Is(err, io.EOF) {
				return "", errPromptAborted
			}
			return "", err
		}
		switch {
		case b == keyCR || b == keyLF:
			finish()
			return validateSetValue(buf)
		case b == keyCtrlC:
			finish()
			return "", errPromptAborted
		case b == keyCtrlD:
			if len(buf) == 0 {
				finish()
				return "", errPromptAborted
			}
		case b == keyDelete || b == keyBackspace:
			if len(buf) > 0 {
				flushDraw()
				_, size := utf8.DecodeLastRune(buf)
				buf = buf[:len(buf)-size]
				if decoded > len(buf) {
					decoded, runes = 0, 0
				}
				dirty = true
			}
		case b == keyCtrlU:
			if len(buf) > 0 {
				flushDraw()
				buf = buf[:0]
				decoded, runes = 0, 0
				dirty = true
			}
		case b < 0x20:
		default:
			buf = append(buf, b)
			if len(buf) > maxSetValueBytes {
				finish()
				return validateSetValue(buf)
			}
			dirty = true
		}
	}
}

// skipEscape consumes the rest of an escape sequence after ESC. It returns 0
// when the sequence was swallowed, or a byte that must be handled as a key.
func skipEscape(r *bufio.Reader) (byte, error) {
	b, err := r.ReadByte()
	if err != nil {
		return 0, err
	}
	switch {
	case b == 'O':
		b, err = r.ReadByte()
		if err != nil {
			return 0, err
		}
		if b < 0x20 || b > 0x7e {
			return b, nil
		}
		return 0, nil
	case b != '[' && b >= 0x20 && b <= 0x7e:
		return 0, nil
	case b != '[':
		return b, nil
	}
	for {
		b, err = r.ReadByte()
		if err != nil {
			return 0, err
		}
		switch {
		case b >= 0x40 && b <= 0x7e:
			return 0, nil
		case b < 0x20 || b > 0x7e:
			return b, nil
		}
	}
}

// incompleteRuneTail reports whether buf ends in the middle of a multibyte rune.
func incompleteRuneTail(buf []byte) bool {
	for i := len(buf) - 1; i >= 0 && i >= len(buf)-utf8.UTFMax; i-- {
		if utf8.RuneStart(buf[i]) {
			return buf[i] >= utf8.RuneSelf && !utf8.FullRune(buf[i:])
		}
	}
	return false
}

// promptValue reads a masked value from the terminal, restoring it on return.
var promptValue = func(scope string) (string, error) {
	fd := int(os.Stdin.Fd())
	state, err := term.MakeRaw(fd)
	if err != nil {
		return "", fmt.Errorf("enabling raw terminal mode: %w", err)
	}
	defer func() {
		_ = flushTerminalInput(fd)
		_ = term.Restore(fd, state)
	}()
	return readMaskedValue(os.Stdin, os.Stderr, scope)
}
