package cmd

import (
	"bytes"
	"errors"
	"io"
	"strings"
	"testing"
)

func TestReadMaskedValue(t *testing.T) {
	stars32 := strings.Repeat("*", 32)
	forty := strings.Repeat("a", 40)

	cases := []struct {
		name        string
		input       string
		want        string
		wantAborted bool
		wantErr     string
		wantOut     []string
		notOut      []string
	}{
		{name: "ascii confirmed by carriage return", input: "abc\r", want: "abc", wantOut: []string{"> *** (3 chars)"}},
		{name: "ascii confirmed by newline", input: "abc\n", want: "abc"},
		{name: "carriage return then newline", input: "abc\r\n", want: "abc"},
		{name: "multibyte runes count once", input: "aé日\r", want: "aé日", wantOut: []string{"> *** (3 chars)"}},
		{name: "backspace 0x7f removes whole rune", input: "aé\x7f\r", want: "a", wantOut: []string{"(2 chars)", "(1 chars)"}},
		{name: "backspace 0x08 removes whole rune", input: "a日\x08\r", want: "a", wantOut: []string{"(2 chars)", "(1 chars)"}},
		{name: "backspace on empty line is harmless", input: "\x7fx\r", want: "x"},
		{name: "ctrl+u clears the line", input: "xyz\x15ok\r", want: "ok"},
		{name: "forty chars show the cap and the exact count", input: forty + "\r", want: forty, wantOut: []string{stars32 + "… (40 chars)"}},
		{name: "arrow left sequence ignored", input: "ab\x1b[Dc\r", want: "abc", notOut: []string{"[D"}},
		{name: "sequence with params ignored", input: "a\x1b[1;5Cb\r", want: "ab"},
		{name: "bracketed paste markers ignored", input: "\x1b[200~ab\x1b[201~\r", want: "ab"},
		{name: "ss3 sequence ignored", input: "a\x1bOAb\r", want: "ab"},
		{name: "alt+key swallows the key", input: "a\x1bxb\r", want: "ab"},
		{name: "escape then enter confirms", input: "ab\x1b\r", want: "ab"},
		{name: "tab ignored", input: "a\tb\r", want: "ab"},
		{name: "other control ignored", input: "a\x01b\r", want: "ab"},
		{name: "pasted newline confirms and drops the rest", input: "abc\ndef", want: "abc"},
		{name: "spaces preserved", input: "  pad  \r", want: "  pad  "},
		{name: "eof before enter aborts", input: "abc", wantAborted: true},
		{name: "eof on empty input aborts", input: "", wantAborted: true},
		{name: "ctrl+d on empty line aborts", input: "\x04", wantAborted: true},
		{name: "ctrl+d with text is ignored", input: "ab\x04c\r", want: "abc"},
		{name: "ctrl+c aborts", input: "ab\x03", wantAborted: true},
		{name: "empty value is an error", input: "\r", wantErr: "value is empty"},
		{name: "invalid utf-8 is an error", input: "\xff\xfe\r", wantErr: "UTF-8"},
		{name: "initial render shows zero chars", input: "\r", wantErr: "value is empty", wantOut: []string{"(0 chars)"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			// arrange
			var out bytes.Buffer

			// act
			got, err := readMaskedValue(strings.NewReader(tc.input), &out, "app:main.k")

			// assert
			switch {
			case tc.wantAborted:
				if !errors.Is(err, errPromptAborted) {
					t.Fatalf("expected errPromptAborted, got value %q err %v", got, err)
				}
			case tc.wantErr != "":
				if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
					t.Fatalf("expected error containing %q, got value %q err %v", tc.wantErr, got, err)
				}
			default:
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
				if got != tc.want {
					t.Errorf("value = %q, want %q", got, tc.want)
				}
			}
			for _, s := range tc.wantOut {
				if !strings.Contains(out.String(), s) {
					t.Errorf("output missing %q: %q", s, out.String())
				}
			}
			for _, s := range tc.notOut {
				if strings.Contains(out.String(), s) {
					t.Errorf("output must not contain %q: %q", s, out.String())
				}
			}
		})
	}
}

func TestReadMaskedValue_writes_label_first_and_newline_on_confirm(t *testing.T) {
	// arrange
	var out bytes.Buffer

	// act
	_, err := readMaskedValue(strings.NewReader("ab\r"), &out, "app:main.k")

	// assert
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.HasPrefix(out.String(), "  value for app:main.k\n") {
		t.Errorf("output must start with the label line, got %q", out.String())
	}
	if !strings.HasSuffix(out.String(), "\r\n") {
		t.Errorf("output must end with CRLF after confirm, got %q", out.String())
	}
	if !strings.Contains(out.String(), renderPromptLine(2)) {
		t.Errorf("output missing the redraw for 2 chars: %q", out.String())
	}
}

func TestReadMaskedValue_never_echoes_the_typed_text(t *testing.T) {
	// arrange
	var out bytes.Buffer

	// act
	got, err := readMaskedValue(strings.NewReader("s3cr3t\r"), &out, "app:main.k")

	// assert
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "s3cr3t" {
		t.Errorf("value = %q, want s3cr3t", got)
	}
	if strings.Contains(out.String(), "s3cr3t") {
		t.Errorf("typed value leaked to output: %q", out.String())
	}
}

func TestReadMaskedValue_accepts_exactly_one_mebibyte(t *testing.T) {
	// arrange
	in := strings.Repeat("a", maxSetValueBytes) + "\r"

	// act
	got, err := readMaskedValue(strings.NewReader(in), io.Discard, "app:main.k")

	// assert
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(got) != maxSetValueBytes {
		t.Errorf("len = %d, want %d", len(got), maxSetValueBytes)
	}
}

func TestReadMaskedValue_rejects_more_than_one_mebibyte(t *testing.T) {
	// arrange
	in := strings.Repeat("a", maxSetValueBytes+1) + "\r"

	// act
	got, err := readMaskedValue(strings.NewReader(in), io.Discard, "app:main.k")

	// assert
	if err == nil || !strings.Contains(err.Error(), "limit") {
		t.Fatalf("expected a limit error, got value len %d err %v", len(got), err)
	}
}

func TestRenderPromptLine(t *testing.T) {
	cases := []struct {
		n    int
		want string
	}{
		{0, "\r\x1b[K  >  (0 chars)"},
		{3, "\r\x1b[K  > *** (3 chars)"},
		{32, "\r\x1b[K  > " + strings.Repeat("*", 32) + " (32 chars)"},
		{33, "\r\x1b[K  > " + strings.Repeat("*", 32) + "… (33 chars)"},
		{40, "\r\x1b[K  > " + strings.Repeat("*", 32) + "… (40 chars)"},
	}
	for _, tc := range cases {
		// act
		got := renderPromptLine(tc.n)

		// assert
		if got != tc.want {
			t.Errorf("renderPromptLine(%d) = %q, want %q", tc.n, got, tc.want)
		}
	}
}
