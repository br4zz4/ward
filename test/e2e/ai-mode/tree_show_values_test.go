//go:build e2e

package ai_mode_test

import (
	"strings"
	"testing"

	"github.com/br4zz4/ward/test/e2e/testutil"
)

func TestTree_masks_values_by_default_outside_ai_mode(t *testing.T) {
	// arrange
	dir := project(t, "", defaultBody)
	t.Setenv("WARD_AI_MODE", "0")
	t.Setenv("COLUMNS", "300")

	// act
	out, _, code := testutil.Run(t, bin, dir, "tree")

	// assert
	if code != 0 {
		t.Fatalf("exit %d", code)
	}
	got := testutil.StripANSI(out)
	if !strings.Contains(got, maskedToken) || strings.Contains(got, token) {
		t.Errorf("expected masked token only, got: %q", got)
	}
	if !strings.Contains(got, "<sensitive>") || strings.Contains(got, "BEGIN PRIVATE KEY") {
		t.Errorf("expected multiline value as <sensitive>, got: %q", got)
	}
}

func TestTree_show_values_reveals_full_values_outside_ai_mode(t *testing.T) {
	// arrange
	dir := project(t, "", defaultBody)
	t.Setenv("WARD_AI_MODE", "0")
	t.Setenv("COLUMNS", "300")

	// act
	out, _, code := testutil.Run(t, bin, dir, "tree", "--show-values")

	// assert
	if code != 0 {
		t.Fatalf("exit %d", code)
	}
	got := testutil.StripANSI(out)
	if !strings.Contains(got, token) || strings.Contains(got, maskedToken) {
		t.Errorf("expected full token, got: %q", got)
	}
}

func TestTree_show_values_never_reveals_in_ai_mode(t *testing.T) {
	for _, mode := range []string{"strict", "masked"} {
		t.Run(mode, func(t *testing.T) {
			// arrange
			dir := project(t, "", defaultBody)
			t.Setenv("WARD_AI_MODE", mode)
			t.Setenv("COLUMNS", "300")

			// act
			out, stderr, code := testutil.Run(t, bin, dir, "tree", "--show-values", "--ai-mode")

			// assert
			if code != 0 {
				t.Fatalf("exit %d: %s", code, stderr)
			}
			got := testutil.StripANSI(out + stderr)
			if strings.Contains(got, token) || strings.Contains(got, seed) || strings.Contains(got, "BEGIN PRIVATE KEY") {
				t.Errorf("--show-values revealed a value in AI mode: %q", got)
			}
			if mode == "strict" && !strings.Contains(got, "<sensitive>") {
				t.Errorf("expected <sensitive> placeholders, got: %q", got)
			}
			if mode == "masked" && !strings.Contains(got, maskedToken) {
				t.Errorf("expected masked token, got: %q", got)
			}
		})
	}
}

func TestTree_conflict_snippet_masked_without_show_values(t *testing.T) {
	// arrange
	dir := conflictProject(t)
	t.Setenv("WARD_AI_MODE", "0")
	t.Setenv("COLUMNS", "300")

	// act
	out, stderr, _ := testutil.Run(t, bin, dir, "tree")

	// assert
	got := testutil.StripANSI(out + stderr)
	for _, v := range []string{conflictValue1, conflictValue2} {
		if strings.Contains(got, v) {
			t.Errorf("value %q leaked in tree conflict output: %q", v, got)
		}
	}
	if !strings.Contains(got, "(17 chars)") {
		t.Errorf("expected masked conflict snippet, got: %q", got)
	}
}

func TestTree_conflict_snippet_revealed_with_show_values(t *testing.T) {
	// arrange
	dir := conflictProject(t)
	t.Setenv("WARD_AI_MODE", "0")
	t.Setenv("COLUMNS", "300")

	// act
	out, stderr, _ := testutil.Run(t, bin, dir, "tree", "--show-values")

	// assert
	got := testutil.StripANSI(out + stderr)
	if !strings.Contains(got, conflictValue1) || !strings.Contains(got, conflictValue2) {
		t.Errorf("expected full conflict values with --show-values, got: %q", got)
	}
}

func TestView_masks_values_and_has_no_show_values_effect(t *testing.T) {
	// arrange
	dir := project(t, "", defaultBody)
	t.Setenv("WARD_AI_MODE", "0")
	t.Setenv("COLUMNS", "300")

	// act
	out, _, code := testutil.Run(t, bin, dir, "view")

	// assert
	if code != 0 {
		t.Fatalf("exit %d", code)
	}
	got := testutil.StripANSI(out)
	if !strings.Contains(got, maskedToken) || strings.Contains(got, token) {
		t.Errorf("expected masked token only, got: %q", got)
	}
}

func TestSecrets_masks_table_by_default_outside_ai_mode(t *testing.T) {
	// arrange
	dir := project(t, "", defaultBody)
	t.Setenv("WARD_AI_MODE", "0")
	t.Setenv("COLUMNS", "300")

	// act
	out, _, code := testutil.Run(t, bin, dir, "secrets")

	// assert
	if code != 0 {
		t.Fatalf("exit %d", code)
	}
	got := testutil.StripANSI(out)
	if !strings.Contains(got, maskedToken) || strings.Contains(got, token) {
		t.Errorf("expected masked token only, got: %q", got)
	}
}

func TestSecrets_show_values_reveals_outside_ai_mode(t *testing.T) {
	// arrange
	dir := project(t, "", defaultBody)
	t.Setenv("WARD_AI_MODE", "0")
	t.Setenv("COLUMNS", "300")

	// act
	out, _, code := testutil.Run(t, bin, dir, "secrets", "--show-values")

	// assert
	if code != 0 {
		t.Fatalf("exit %d", code)
	}
	got := testutil.StripANSI(out)
	if !strings.Contains(got, token) || strings.Contains(got, maskedToken) {
		t.Errorf("expected full token, got: %q", got)
	}
}

func TestSecrets_show_values_never_reveals_in_ai_mode(t *testing.T) {
	for _, mode := range []string{"strict", "masked"} {
		t.Run(mode, func(t *testing.T) {
			// arrange
			dir := project(t, "", defaultBody)
			t.Setenv("WARD_AI_MODE", mode)

			// act
			out, stderr, code := testutil.Run(t, bin, dir, "secrets", "--show-values", "--ai-mode")

			// assert
			if code != 0 {
				t.Fatalf("exit %d: %s", code, stderr)
			}
			got := testutil.StripANSI(out + stderr)
			if strings.Contains(got, token) || strings.Contains(got, seed) {
				t.Errorf("--show-values revealed a value in AI mode: %q", got)
			}
			if mode == "strict" && !strings.Contains(got, "<sensitive>") {
				t.Errorf("expected <sensitive>, got: %q", got)
			}
			if mode == "masked" && !strings.Contains(got, maskedToken) {
				t.Errorf("expected masked token, got: %q", got)
			}
		})
	}
}

func TestSecrets_json_keeps_full_values_outside_ai_mode(t *testing.T) {
	// arrange
	dir := project(t, "", defaultBody)
	t.Setenv("WARD_AI_MODE", "0")

	// act
	out, _, code := testutil.Run(t, bin, dir, "secrets", "--json")

	// assert
	if code != 0 {
		t.Fatalf("exit %d", code)
	}
	if !strings.Contains(out, token) || strings.Contains(out, "…") {
		t.Errorf("expected full values in json, got: %q", out)
	}
}

func TestInspect_conflict_snippet_masked(t *testing.T) {
	// arrange
	dir := conflictProject(t)
	t.Setenv("WARD_AI_MODE", "0")

	// act
	out, stderr, code := testutil.Run(t, bin, dir, "inspect")

	// assert
	if code == 0 {
		t.Fatalf("expected conflict failure, got %q", out)
	}
	got := testutil.StripANSI(out + stderr)
	for _, v := range []string{conflictValue1, conflictValue2} {
		if strings.Contains(got, v) {
			t.Errorf("value %q leaked in inspect output: %q", v, got)
		}
	}
	if strings.Count(got, "token: SU…E") != 2 {
		t.Errorf("expected both snippets masked, got: %q", got)
	}
}
