//go:build e2e

package view_test

import (
	"os"
	"testing"

	"github.com/br4zz4/ward/test/e2e/testutil"
)

var bin string

func TestMain(m *testing.M) {
	b, err := testutil.BuildBin()
	if err != nil {
		panic(err)
	}
	bin = b
	code := m.Run()
	os.Remove(b)
	os.Exit(code)
}

func fix(name string) string { return testutil.FixtureDir("view", name) }

// ── deprecation ──────────────────────────────────────────────────────────────

func TestView_still_works_but_warns_deprecated(t *testing.T) {
	// view is deprecated in favour of tree: it still renders, then warns.
	out, stderr, code := testutil.Run(t, bin, fix("basic"), "view")
	if code != 0 {
		t.Fatalf("view should still work, exit %d", code)
	}
	if !testutil.Contains(out, "app") {
		t.Errorf("expected view to still render the tree, got: %q", out)
	}
	clean := testutil.StripANSI(stderr)
	if !testutil.Contains(clean, "deprecated") || !testutil.Contains(clean, "ward tree") {
		t.Errorf("expected deprecation notice pointing at 'ward tree', got: %q", stderr)
	}
}

// ── basic ────────────────────────────────────────────────────────────────────

func TestView_shows_tree(t *testing.T) {
	out, _, code := testutil.Run(t, bin, fix("basic"), "view")
	if code != 0 {
		t.Fatalf("exit %d", code)
	}
	if !testutil.Contains(out, "app") {
		t.Errorf("expected app key, got: %q", out)
	}
}

func TestView_shows_origin_arrow(t *testing.T) {
	out, _, code := testutil.Run(t, bin, fix("basic"), "view")
	if code != 0 {
		t.Fatalf("exit %d", code)
	}
	if !testutil.Contains(out, "←") {
		t.Errorf("expected origin arrow ←, got: %q", out)
	}
}

func TestView_shows_legend(t *testing.T) {
	out, _, code := testutil.Run(t, bin, fix("basic"), "view")
	if code != 0 {
		t.Fatalf("exit %d", code)
	}
	if !testutil.Contains(testutil.StripANSI(out), "active") {
		t.Errorf("expected legend with 'active', got: %q", out)
	}
}

func TestView_subtree(t *testing.T) {
	out, _, code := testutil.Run(t, bin, fix("basic"), "view", "app.main.db")
	if code != 0 {
		t.Fatalf("exit %d", code)
	}
	if !testutil.Contains(out, "host") {
		t.Errorf("expected host in subtree, got: %q", out)
	}
}

// ── multi-vault (formerly conflict-file) ────────────────────────────────────

func TestView_multi_vault_succeeds(t *testing.T) {
	out, _, code := testutil.Run(t, bin, fix("conflict-file"), "view")
	if code != 0 {
		t.Fatalf("view should exit 0 for multi-vault fixture, got %d", code)
	}
	if !testutil.Contains(out, "←") {
		t.Errorf("expected origin arrows, got: %q", out)
	}
}

func TestView_multi_vault_shows_both_values(t *testing.T) {
	t.Setenv("COLUMNS", "200") // wide enough that short values are not truncated
	out, _, code := testutil.Run(t, bin, fix("conflict-file"), "view")
	if code != 0 {
		t.Fatalf("exit %d", code)
	}
	clean := testutil.StripANSI(out)
	if !testutil.Contains(clean, "k…a (10 chars)") || !testutil.Contains(clean, "k…b (10 chars)") {
		t.Errorf("expected both vault values visible masked, got: %q", out)
	}
	if testutil.Contains(clean, "key-from-a") || testutil.Contains(clean, "key-from-b") {
		t.Errorf("view must not print full values, got: %q", out)
	}
}

// ── conflict-envvar ──────────────────────────────────────────────────────────

func TestView_conflict_envvar_shows_tree(t *testing.T) {
	out, _, code := testutil.Run(t, bin, fix("conflict-envvar"), "view")
	if code != 0 {
		t.Fatalf("view should exit 0 even with env collisions, got %d", code)
	}
	if !testutil.Contains(out, "token") {
		t.Errorf("expected token keys visible, got: %q", out)
	}
}

func TestView_conflict_envvar_warns(t *testing.T) {
	out, stderr, code := testutil.Run(t, bin, fix("conflict-envvar"), "view")
	if code != 0 {
		t.Fatalf("exit %d", code)
	}
	combined := testutil.StripANSI(out + stderr)
	if !testutil.Contains(combined, "collision") {
		t.Errorf("expected env var collision warning, got stdout: %q stderr: %q", out, stderr)
	}
}

// ── override (shadow rule) ───────────────────────────────────────────────────

func TestView_override_shows_overridden_label(t *testing.T) {
	out, _, code := testutil.Run(t, bin, fix("override"), "view")
	if code != 0 {
		t.Fatalf("exit %d", code)
	}
	if !testutil.Contains(testutil.StripANSI(out), "overridden") {
		t.Errorf("expected overridden label, got: %q", out)
	}
}

func TestView_override_shows_both_values(t *testing.T) {
	t.Setenv("COLUMNS", "200")
	out, _, code := testutil.Run(t, bin, fix("override"), "view")
	if code != 0 {
		t.Fatalf("exit %d", code)
	}
	clean := testutil.StripANSI(out)
	if !testutil.Contains(clean, "… (4 chars)") || !testutil.Contains(clean, "… (5 chars)") {
		t.Errorf("expected both log_level values visible masked, got: %q", out)
	}
	if testutil.Contains(clean, "info") || testutil.Contains(clean, "debug") {
		t.Errorf("view must not print full values, got: %q", out)
	}
}

func TestView_override_legend_shows_overrides(t *testing.T) {
	out, _, code := testutil.Run(t, bin, fix("override"), "view")
	if code != 0 {
		t.Fatalf("exit %d", code)
	}
	if !testutil.Contains(testutil.StripANSI(out), "overrides") {
		t.Errorf("expected overrides in legend, got: %q", out)
	}
}
