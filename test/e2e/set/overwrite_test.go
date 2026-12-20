//go:build e2e

package set_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/br4zz4/ward/test/e2e/testutil"
)

const overwriteLong = "tok_AbCdEfGhIjKlMnOpQrStUvWxYz0123456789abcdefXa9f2"

const overwriteAppContent = `app:
  main:
    token: ` + overwriteLong + `
    other: other-secret-value-1234
    same: same-value-123
    short: abc12
    pem: |
      -----BEGIN KEY-----
      abc
      -----END KEY-----
`

func overwriteProject(t *testing.T) string {
	t.Helper()
	clearKeyEnv(t)
	dir := t.TempDir()
	keys := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, ".ward"), 0o755); err != nil {
		t.Fatal(err)
	}
	tok := writeEncrypted(t, filepath.Join(dir, ".ward", "vaults", "app"), filepath.Join(keys, "app"), overwriteAppContent)
	cfg := "vaults:\n  - name: app\n    path: .ward/vaults/app\n"
	if err := os.WriteFile(filepath.Join(dir, ".ward", "config.yaml"), []byte(cfg), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("WARD_KEY_APP", tok)
	return dir
}

func assertOverwriteBeforeSet(t *testing.T, stderr, notice string) {
	t.Helper()
	plain := testutil.StripANSI(stderr)
	n := strings.Index(plain, notice)
	s := strings.Index(plain, "✓ set")
	if n < 0 {
		t.Fatalf("stderr missing %q:\n%s", notice, plain)
	}
	if s < 0 || n > s {
		t.Errorf("notice must come before \"✓ set\":\n%s", plain)
	}
}

func TestOverwrite_argument_warns_before_set_line(t *testing.T) {
	// arrange
	dir := overwriteProject(t)

	// act
	_, stderr, code := testutil.Run(t, bin, dir, "set", "app:main.token", "novo")

	// assert
	if code != 0 {
		t.Fatalf("exit = %d, stderr: %s", code, stderr)
	}
	assertOverwriteBeforeSet(t, stderr, "! app:main.token overwritten (was: tok_…a9f2 (51 chars))")
}

func TestOverwrite_file_warns(t *testing.T) {
	// arrange
	dir := overwriteProject(t)
	f := filepath.Join(t.TempDir(), "val.txt")
	if err := os.WriteFile(f, []byte("from-file-value"), 0o600); err != nil {
		t.Fatal(err)
	}

	// act
	_, stderr, code := testutil.Run(t, bin, dir, "set", "app:main.token", "@"+f)

	// assert
	if code != 0 {
		t.Fatalf("exit = %d, stderr: %s", code, stderr)
	}
	assertOverwriteBeforeSet(t, stderr, "overwritten (was: tok_…a9f2 (51 chars))")
}

func TestOverwrite_stdin_dash_warns(t *testing.T) {
	// arrange
	dir := overwriteProject(t)

	// act
	_, stderr, code := testutil.RunWithStdinFull(t, bin, dir, "x", "set", "app:main.token", "-")

	// assert
	if code != 0 {
		t.Fatalf("exit = %d, stderr: %s", code, stderr)
	}
	assertOverwriteBeforeSet(t, stderr, "overwritten (was: tok_…a9f2 (51 chars))")
}

func TestOverwrite_from_warns(t *testing.T) {
	// arrange
	dir := overwriteProject(t)

	// act
	_, stderr, code := testutil.Run(t, bin, dir, "set", "app:main.token", "--from", "app:main.other")

	// assert
	if code != 0 {
		t.Fatalf("exit = %d, stderr: %s", code, stderr)
	}
	assertOverwriteBeforeSet(t, stderr, "overwritten (was: tok_…a9f2 (51 chars))")
}

func TestOverwrite_same_value_still_warns(t *testing.T) {
	// arrange
	dir := overwriteProject(t)

	// act
	_, stderr, code := testutil.Run(t, bin, dir, "set", "app:main.same", "same-value-123")

	// assert
	if code != 0 {
		t.Fatalf("exit = %d, stderr: %s", code, stderr)
	}
	assertOverwriteBeforeSet(t, stderr, "overwritten (was: ")
}

func TestOverwrite_new_secret_does_not_warn(t *testing.T) {
	// arrange
	dir := overwriteProject(t)

	// act
	_, stderr, code := testutil.Run(t, bin, dir, "set", "app:main.brand-new", "v")

	// assert
	if code != 0 {
		t.Fatalf("exit = %d, stderr: %s", code, stderr)
	}
	plain := testutil.StripANSI(stderr)
	if strings.Contains(plain, "overwritten") || strings.Contains(plain, "already set") {
		t.Errorf("new secret must not warn:\n%s", plain)
	}
	if !strings.Contains(plain, "✓ set") {
		t.Errorf("expected set confirmation:\n%s", plain)
	}
}

func TestOverwrite_mask_by_size_and_multiline(t *testing.T) {
	cases := []struct {
		name   string
		secret string
		want   string
	}{
		{"short", "app:main.short", "(was: … (5 chars))"},
		{"multiline", "app:main.pem", "(was: <sensitive>)"},
		{"long", "app:main.token", "(was: tok_…a9f2 (51 chars))"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			// arrange
			dir := overwriteProject(t)

			// act
			_, stderr, code := testutil.Run(t, bin, dir, "set", tc.secret, "novo")

			// assert
			if code != 0 {
				t.Fatalf("exit = %d, stderr: %s", code, stderr)
			}
			assertOverwriteBeforeSet(t, stderr, tc.want)
		})
	}
}

func TestOverwrite_ai_strict_hides_previous_value(t *testing.T) {
	// arrange
	dir := overwriteProject(t)
	t.Setenv("WARD_AI_MODE", "strict")

	// act
	_, stderr, code := testutil.Run(t, bin, dir, "set", "app:main.token", "novo")

	// assert
	if code != 0 {
		t.Fatalf("exit = %d, stderr: %s", code, stderr)
	}
	assertOverwriteBeforeSet(t, stderr, "! app:main.token overwritten (was: <sensitive>)")
	if strings.Contains(stderr, "tok_") {
		t.Errorf("strict mode leaked previous value:\n%s", stderr)
	}
}
