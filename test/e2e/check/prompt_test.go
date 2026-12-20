//go:build e2e

package check_test

import (
	"regexp"
	"strings"
	"testing"

	"github.com/br4zz4/ward/test/e2e/testutil"
)

var csi = regexp.MustCompile(`\x1b\[[0-9;?]*[A-Za-z~]`)

func clean(s string) string { return csi.ReplaceAllString(s, "") }

func promptCheck(t *testing.T, dir, input string, args ...string) (string, int, bool) {
	t.Helper()
	out, code, eq := testutil.RunWithPTY(t, bin, dir, []byte(input), append([]string{"check"}, args...)...)
	return clean(out), code, eq
}

func TestCheckPrompt_match_exits_zero(t *testing.T) {
	// arrange
	dir := project(t)

	// act
	out, code, stateEqual := promptCheck(t, dir, stored+"\r", "app:main.token")

	// assert
	if code != 0 {
		t.Fatalf("expected exit 0, got %d (output %q)", code, out)
	}
	if !strings.Contains(out, "value for app:main.token") {
		t.Errorf("prompt label missing: %q", out)
	}
	if !strings.Contains(out, "match") || strings.Contains(out, "differs") {
		t.Errorf("expected match: %q", out)
	}
	if strings.Contains(out, "already set") || strings.Contains(out, "overwritten") {
		t.Errorf("check must never show the overwrite notice: %q", out)
	}
	if strings.Contains(out, stored) {
		t.Errorf("stored value leaked: %q", out)
	}
	if !stateEqual {
		t.Errorf("terminal state differs after exit")
	}
}

func TestCheckPrompt_works_with_vault_and_secret_flags(t *testing.T) {
	// arrange
	dir := project(t)

	// act
	out, code, _ := promptCheck(t, dir, stored+"\r", "--vault", "app", "--secret", "main.token")

	// assert
	if code != 0 {
		t.Fatalf("expected exit 0, got %d (output %q)", code, out)
	}
	if !strings.Contains(out, "value for app:main.token") || !strings.Contains(out, "match") {
		t.Errorf("expected prompt and match: %q", out)
	}
}

func TestCheckPrompt_differs_exits_one(t *testing.T) {
	// arrange
	dir := project(t)

	// act
	out, code, stateEqual := promptCheck(t, dir, "outro\r", "app:main.token")

	// assert
	if code != 1 {
		t.Fatalf("expected exit 1, got %d (output %q)", code, out)
	}
	if !strings.Contains(out, "value for app:main.token") || !strings.Contains(out, "differs") {
		t.Errorf("expected prompt and differs: %q", out)
	}
	if strings.Contains(out, "outro") {
		t.Errorf("typed value leaked: %q", out)
	}
	if !stateEqual {
		t.Errorf("terminal state differs after exit")
	}
}

func TestCheckPrompt_missing_secret_fails_before_prompting(t *testing.T) {
	// arrange
	dir := project(t)

	// act
	out, code, stateEqual := promptCheck(t, dir, "x\r", "app:main.missing")

	// assert
	if code != 2 {
		t.Errorf("expected exit 2, got %d (output %q)", code, out)
	}
	if strings.Contains(out, "value for") {
		t.Errorf("must not prompt for a missing secret: %q", out)
	}
	if strings.Contains(out, "usage:") || !strings.Contains(strings.ToLower(out), "missing") {
		t.Errorf("expected a not-found error naming the key, got %q", out)
	}
	if !stateEqual {
		t.Errorf("terminal state differs after exit")
	}
}

func TestCheckPrompt_ctrl_c_aborts_with_130_and_prints_nothing_to_stdout(t *testing.T) {
	// arrange
	dir := project(t)

	// act
	out, code, stateEqual := promptCheck(t, dir, "xx\x03", "app:main.token")

	// assert
	if code != 130 {
		t.Errorf("expected exit 130, got %d (output %q)", code, out)
	}
	if !strings.Contains(out, "aborted") {
		t.Errorf("expected 'aborted': %q", out)
	}
	if strings.Contains(out, "match") || strings.Contains(out, "differs") {
		t.Errorf("an aborted check must print no verdict: %q", out)
	}
	if !stateEqual {
		t.Errorf("terminal state differs after exit")
	}
}

func TestCheckPrompt_empty_value_is_an_error(t *testing.T) {
	// arrange
	dir := project(t)

	// act
	out, code, stateEqual := promptCheck(t, dir, "\r", "app:main.token")

	// assert
	if code != 2 {
		t.Errorf("expected exit 2, got %d (output %q)", code, out)
	}
	if !strings.Contains(out, "value is empty") {
		t.Errorf("expected 'value is empty': %q", out)
	}
	if !stateEqual {
		t.Errorf("terminal state differs after exit")
	}
}

func TestCheckPrompt_without_a_terminal_exits_two(t *testing.T) {
	// arrange
	dir := project(t)

	// act
	out, stderr, code := testutil.RunWithStdinFull(t, bin, dir, "", "check", "app:main.token")

	// assert
	if code != 2 {
		t.Errorf("expected exit 2, got %d", code)
	}
	if out != "" {
		t.Errorf("stdout must be empty, got %q", out)
	}
	if !strings.Contains(testutil.StripANSI(stderr), "no value given and stdin is not a terminal") {
		t.Errorf("expected the no-TTY error, got %q", stderr)
	}
}
