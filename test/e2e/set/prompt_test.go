//go:build e2e

package set_test

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/br4zz4/ward/test/e2e/testutil"
)

const promptToken = "tok_AbCdEfGhIjKlMnOpQrStUvWxYz0123456789abcdefXa9f2"

var csi = regexp.MustCompile(`\x1b\[[0-9;?]*[A-Za-z~]`)

func clean(s string) string { return csi.ReplaceAllString(s, "") }

func plainProject(t *testing.T, body string) string {
	t.Helper()
	dir := t.TempDir()
	vault := filepath.Join(dir, ".ward", "vaults", "app")
	if err := os.MkdirAll(vault, 0o755); err != nil {
		t.Fatal(err)
	}
	cfg := "vaults:\n  - name: app\n    path: .ward/vaults/app\n"
	if err := os.WriteFile(filepath.Join(dir, ".ward", "config.yaml"), []byte(cfg), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(vault, "main.plain.ward"), []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	return dir
}

func tokenProject(t *testing.T) string {
	t.Helper()
	return plainProject(t, "app:\n  main:\n    token: "+promptToken+"\n    other: old\n")
}

func promptSet(t *testing.T, dir string, input string, args ...string) (string, int, bool) {
	t.Helper()
	out, code, eq := testutil.RunWithPTY(t, bin, dir, []byte(input), append([]string{"set"}, args...)...)
	return clean(out), code, eq
}

func stores(t *testing.T, dir, scope, want string) bool {
	t.Helper()
	out, _, code := testutil.Run(t, bin, dir, "check", "--literal", scope, want)
	return code == 0 && strings.TrimSpace(out) == "match"
}

func requireStored(t *testing.T, dir, scope, want string) {
	t.Helper()
	if !stores(t, dir, scope, want) {
		t.Errorf("%s should hold %q", scope, want)
	}
}

func TestSetPrompt_writes_the_typed_value(t *testing.T) {
	// arrange
	dir := newProject(t)

	// act
	out, code, _ := promptSet(t, dir, "abc\r", "app:main.new")

	// assert
	if code != 0 {
		t.Fatalf("exit %d, output %q", code, out)
	}
	for _, want := range []string{"value for app:main.new", "> *** (3 chars)", "✓ set app:main.new", "(from prompt)"} {
		if !strings.Contains(out, want) {
			t.Errorf("output missing %q: %q", want, out)
		}
	}
	if strings.Contains(out, "abc") {
		t.Errorf("typed value must never be echoed: %q", out)
	}
	requireStored(t, dir, "app:main.new", "abc")
}

func TestSetPrompt_works_with_vault_and_secret_flags(t *testing.T) {
	// arrange
	dir := newProject(t)

	// act
	out, code, _ := promptSet(t, dir, "v1\r", "--vault", "app", "--secret", "main.new")

	// assert
	if code != 0 {
		t.Fatalf("exit %d, output %q", code, out)
	}
	if !strings.Contains(out, "value for app:main.new") {
		t.Errorf("prompt label missing: %q", out)
	}
	requireStored(t, dir, "app:main.new", "v1")
}

func TestSetPrompt_literal_flag_stores_at_and_dash_as_typed(t *testing.T) {
	// arrange
	dir := newProject(t)

	// act
	_, codeAt, _ := promptSet(t, dir, "@/etc/hosts\r", "--literal", "app:main.x")
	_, codeDash, _ := promptSet(t, dir, "-\r", "app:main.y")

	// assert
	if codeAt != 0 || codeDash != 0 {
		t.Fatalf("exit codes %d, %d", codeAt, codeDash)
	}
	requireStored(t, dir, "app:main.x", "@/etc/hosts")
	requireStored(t, dir, "app:main.y", "-")
}

func TestSetPrompt_caps_stars_at_thirty_two(t *testing.T) {
	// arrange
	dir := newProject(t)
	value := strings.Repeat("a", 40)

	// act
	out, code, _ := promptSet(t, dir, value+"\r", "app:main.new")

	// assert
	if code != 0 {
		t.Fatalf("exit %d, output %q", code, out)
	}
	if !strings.Contains(out, strings.Repeat("*", 32)+"… (40 chars)") {
		t.Errorf("expected 32 stars, ellipsis and exact count: %q", out)
	}
	if strings.Contains(out, strings.Repeat("*", 33)) {
		t.Errorf("more than 32 stars rendered: %q", out)
	}
	requireStored(t, dir, "app:main.new", value)
}

func TestSetPrompt_backspace_removes_a_whole_rune(t *testing.T) {
	// arrange
	dir := newProject(t)

	// act
	out, code, _ := promptSet(t, dir, "aé\x7f\r", "app:main.new")

	// assert
	if code != 0 {
		t.Fatalf("exit %d, output %q", code, out)
	}
	if !strings.Contains(out, "(2 chars)") || !strings.Contains(out, "(1 chars)") {
		t.Errorf("counter should pass through 2 then 1: %q", out)
	}
	requireStored(t, dir, "app:main.new", "a")
}

func TestSetPrompt_ctrl_u_clears_the_line(t *testing.T) {
	// arrange
	dir := newProject(t)

	// act
	out, code, _ := promptSet(t, dir, "xyz\x15ok\r", "app:main.new")

	// assert
	if code != 0 {
		t.Fatalf("exit %d, output %q", code, out)
	}
	requireStored(t, dir, "app:main.new", "ok")
}

func TestSetPrompt_pasted_newline_confirms_and_drops_the_rest(t *testing.T) {
	// arrange
	dir := newProject(t)

	// act
	out, code, _ := promptSet(t, dir, "abc\ndef", "app:main.new")

	// assert
	if code != 0 {
		t.Fatalf("exit %d, output %q", code, out)
	}
	requireStored(t, dir, "app:main.new", "abc")
}

func TestSetPrompt_ignores_arrows_tab_and_bracketed_paste_markers(t *testing.T) {
	// arrange
	dir := newProject(t)

	// act
	out, code, _ := promptSet(t, dir, "ab\x1b[D\tc\x1b[200~\x1b[201~\r", "app:main.new")

	// assert
	if code != 0 {
		t.Fatalf("exit %d, output %q", code, out)
	}
	requireStored(t, dir, "app:main.new", "abc")
}

func TestSetPrompt_preserves_surrounding_spaces(t *testing.T) {
	// arrange
	dir := newProject(t)

	// act
	out, code, _ := promptSet(t, dir, "  pad  \r", "app:main.new")

	// assert
	if code != 0 {
		t.Fatalf("exit %d, output %q", code, out)
	}
	requireStored(t, dir, "app:main.new", "  pad  ")
}

func TestSetPrompt_ctrl_c_aborts_without_writing_and_restores_terminal(t *testing.T) {
	// arrange
	dir := tokenProject(t)
	before := snapshot(t, dir)

	// act
	out, code, stateEqual := promptSet(t, dir, "xx\x03", "app:main.token")

	// assert
	if code != 130 {
		t.Errorf("expected exit 130, got %d (output %q)", code, out)
	}
	if !strings.Contains(out, "aborted") {
		t.Errorf("expected 'aborted': %q", out)
	}
	assertUntouched(t, before, snapshot(t, dir))
	requireStored(t, dir, "app:main.token", promptToken)
	if !stateEqual {
		t.Errorf("terminal state differs after exit")
	}
}

func TestSetPrompt_ctrl_d_on_empty_line_aborts(t *testing.T) {
	// arrange
	dir := newProject(t)
	before := snapshot(t, dir)

	// act
	out, code, stateEqual := promptSet(t, dir, "\x04", "app:main.new")

	// assert
	if code != 130 {
		t.Errorf("expected exit 130, got %d (output %q)", code, out)
	}
	assertUntouched(t, before, snapshot(t, dir))
	if !stateEqual {
		t.Errorf("terminal state differs after exit")
	}
}

func TestSetPrompt_empty_value_fails_and_restores_terminal(t *testing.T) {
	// arrange
	dir := newProject(t)
	before := snapshot(t, dir)

	// act
	out, code, stateEqual := promptSet(t, dir, "\r", "app:main.new")

	// assert
	if code != 1 {
		t.Errorf("expected exit 1, got %d (output %q)", code, out)
	}
	if !strings.Contains(out, "value is empty") {
		t.Errorf("expected 'value is empty': %q", out)
	}
	assertUntouched(t, before, snapshot(t, dir))
	if !stateEqual {
		t.Errorf("terminal state differs after exit")
	}
}

func TestSetPrompt_confirmed_value_restores_terminal(t *testing.T) {
	// arrange
	dir := newProject(t)

	// act
	out, code, stateEqual := promptSet(t, dir, "abc\r", "app:main.new")

	// assert
	if code != 0 {
		t.Fatalf("exit %d, output %q", code, out)
	}
	if !strings.Contains(out, "value for app:main.new") {
		t.Fatalf("prompt not shown: %q", out)
	}
	if !stateEqual {
		t.Errorf("terminal state differs after exit")
	}
}

func TestSetPrompt_without_a_terminal_fails_and_writes_nothing(t *testing.T) {
	// arrange
	dir := newProject(t)
	before := snapshot(t, dir)

	// act
	_, stderr, code := testutil.RunWithStdinFull(t, bin, dir, "", "set", "app:main.new")

	// assert
	if code != 1 {
		t.Errorf("expected exit 1, got %d", code)
	}
	if !strings.Contains(testutil.StripANSI(stderr), "no value given and stdin is not a terminal") {
		t.Errorf("expected the no-TTY error, got %q", stderr)
	}
	assertUntouched(t, before, snapshot(t, dir))
}

func TestSetPrompt_validates_before_prompting(t *testing.T) {
	ambiguous := func(t *testing.T) string {
		t.Helper()
		dir := plainProject(t, "app:\n  main:\n    production:\n      dup: one\n")
		nested := filepath.Join(dir, ".ward", "vaults", "app", "main")
		if err := os.MkdirAll(nested, 0o755); err != nil {
			t.Fatal(err)
		}
		body := "app:\n  main:\n    production:\n      dup: two\n"
		if err := os.WriteFile(filepath.Join(nested, "production.plain.ward"), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
		return dir
	}
	grouped := func(t *testing.T) string {
		t.Helper()
		dir := t.TempDir()
		copyFixture(t, fix("group"), dir)
		return dir
	}
	cases := []struct {
		name  string
		setup func(t *testing.T) string
		scope string
		want  string
	}{
		{"unknown vault", newProject, "unknown:main.k", "unknown"},
		{"group path", grouped, "app:main.db", "group"},
		{"ambiguous between files", ambiguous, "app:main.production.dup", "defined in 2 files"},
		{"too shallow", newProject, "app:token", "too shallow"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			// arrange
			dir := tc.setup(t)
			before := snapshot(t, dir)

			// act
			out, code, stateEqual := promptSet(t, dir, "typed\r", tc.scope)

			// assert
			if code == 0 {
				t.Errorf("expected non-zero exit, output %q", out)
			}
			if strings.Contains(out, "value for") {
				t.Errorf("must not prompt before validating: %q", out)
			}
			if strings.Contains(out, "usage:") || !strings.Contains(strings.ToLower(out), tc.want) {
				t.Errorf("expected validation error mentioning %q, got %q", tc.want, out)
			}
			assertUntouched(t, before, snapshot(t, dir))
			if !stateEqual {
				t.Errorf("terminal state differs after exit")
			}
		})
	}
}

func TestSetPrompt_warns_before_prompt_when_the_secret_exists(t *testing.T) {
	// arrange
	dir := tokenProject(t)

	// act
	out, code, _ := promptSet(t, dir, "novo\r", "app:main.token")

	// assert
	if code != 0 {
		t.Fatalf("exit %d, output %q", code, out)
	}
	notice := "! app:main.token already set: tok_…a9f2 (51 chars) — will be overwritten"
	at := strings.Index(out, notice)
	label := strings.Index(out, "value for")
	if at < 0 {
		t.Fatalf("missing pre-prompt notice %q in %q", notice, out)
	}
	if label < 0 || at > label {
		t.Errorf("notice must come before 'value for': %q", out)
	}
	if strings.Contains(out, "overwritten (was:") {
		t.Errorf("after-notice must not repeat in prompt mode: %q", out)
	}
	if strings.Contains(out, promptToken) {
		t.Errorf("previous value leaked: %q", out)
	}
	requireStored(t, dir, "app:main.token", "novo")
}

func TestSetPrompt_new_secret_has_no_overwrite_notice(t *testing.T) {
	// arrange
	dir := newProject(t)

	// act
	out, code, _ := promptSet(t, dir, "abc\r", "app:main.new")

	// assert
	if code != 0 {
		t.Fatalf("exit %d, output %q", code, out)
	}
	if !strings.Contains(out, "value for app:main.new") {
		t.Fatalf("prompt not shown: %q", out)
	}
	if strings.Contains(out, "already set") || strings.Contains(out, "overwritten") {
		t.Errorf("new secret must not warn: %q", out)
	}
}

func TestSetPrompt_from_never_opens_the_prompt(t *testing.T) {
	// arrange
	dir := tokenProject(t)

	// act
	out, code, _ := promptSet(t, dir, "", "app:main.other", "--from", "app:main.token")

	// assert
	if code != 0 {
		t.Fatalf("exit %d, output %q", code, out)
	}
	if strings.Contains(out, "value for") {
		t.Errorf("--from must not prompt: %q", out)
	}
	requireStored(t, dir, "app:main.other", promptToken)
}

func TestSetPrompt_long_paste_before_newline_keeps_only_the_first_line(t *testing.T) {
	// arrange
	dir := newProject(t)
	head := strings.Repeat("a", 5000)

	// act
	out, code, _, leftover := testutil.RunWithPTYLeftover(t, bin, dir, []byte(head+"\ndef"), "set", "app:main.new")

	// assert
	if code != 0 {
		t.Fatalf("exit %d", code)
	}
	requireStored(t, dir, "app:main.new", head)
	if !strings.Contains(clean(out), "(5000 chars)") {
		t.Errorf("expected the exact count in the render")
	}
	if strings.Contains(string(leftover), "def") {
		t.Errorf("text after the pasted newline leaked into the terminal queue: %q", leftover)
	}
}
