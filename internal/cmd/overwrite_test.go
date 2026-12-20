package cmd

import (
	"regexp"
	"testing"
)

var overwriteANSI = regexp.MustCompile(`\x1b\[[0-9;]*m`)

func stripOverwriteANSI(s string) string { return overwriteANSI.ReplaceAllString(s, "") }

const overwriteLongSecret = "tok_AbCdEfGhIjKlMnOpQrStUvWxYz0123456789abcdefXa9f2"

func stubOverwriteMode(t *testing.T, env string) {
	t.Helper()
	t.Setenv("WARD_AI_MODE", env)
	stubAIModeFlag(t, false)
	stubStdout(t, false)
	stubProcessTree(t, map[int]string{100: "/bin/zsh"}, map[int]int{100: 1}, 100)
	prev := maskValues
	t.Cleanup(func() { maskValues = prev })
	maskValues = true
}

func TestOverwriteBeforeNotice(t *testing.T) {
	cases := []struct {
		name  string
		env   string
		scope string
		old   string
		want  string
	}{
		{"long value masked", "0", "app:main.token", overwriteLongSecret, "  ! app:main.token already set: tok_…a9f2 (51 chars) — will be overwritten\n"},
		{"short value", "0", "app:main.short", "abc12", "  ! app:main.short already set: … (5 chars) — will be overwritten\n"},
		{"multiline value", "0", "app:main.pem", "-----BEGIN-----\nabc\n-----END-----", "  ! app:main.pem already set: <sensitive> — will be overwritten\n"},
		{"ai strict", "strict", "app:main.token", overwriteLongSecret, "  ! app:main.token already set: <sensitive> — will be overwritten\n"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			// arrange
			stubOverwriteMode(t, tc.env)

			// act
			got := stripOverwriteANSI(overwriteBeforeNotice(tc.scope, tc.old))

			// assert
			if got != tc.want {
				t.Errorf("overwriteBeforeNotice = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestOverwriteAfterNotice(t *testing.T) {
	cases := []struct {
		name  string
		env   string
		scope string
		old   string
		want  string
	}{
		{"long value masked", "0", "app:main.token", overwriteLongSecret, "  ! app:main.token overwritten (was: tok_…a9f2 (51 chars))\n"},
		{"short value", "0", "app:main.short", "abc12", "  ! app:main.short overwritten (was: … (5 chars))\n"},
		{"multiline value", "0", "app:main.pem", "-----BEGIN-----\nabc\n-----END-----", "  ! app:main.pem overwritten (was: <sensitive>)\n"},
		{"ai strict", "strict", "app:main.token", overwriteLongSecret, "  ! app:main.token overwritten (was: <sensitive>)\n"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			// arrange
			stubOverwriteMode(t, tc.env)

			// act
			got := stripOverwriteANSI(overwriteAfterNotice(tc.scope, tc.old))

			// assert
			if got != tc.want {
				t.Errorf("overwriteAfterNotice = %q, want %q", got, tc.want)
			}
		})
	}
}
