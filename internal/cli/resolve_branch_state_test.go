package cli

import (
	"strings"
	"testing"

	"github.com/spf13/cobra"

	"github.com/git-herder/git-herder/internal/workspace"
)

func TestResolveSyncBranchState(t *testing.T) {
	cmd := syncCmd()
	if err := cmd.ParseFlags([]string{
		"--has-branch", " feature/foo,bar ",
		"--has-branch", "release/v2",
		"--has-diff", " test..master ",
		"--is-on", " develop ",
	}); err != nil {
		t.Fatal(err)
	}
	doc := map[string]any{"sync": map[string]any{
		"has-branch": "from-profile",
		"has-diff":   "a...b",
		"is-on":      "main",
	}}
	got, err := ResolveSync(cmd, []string{"feature"}, doc)
	if err != nil {
		t.Fatal(err)
	}
	if len(got.HasBranch) != 2 || got.HasBranch[0] != "feature/foo,bar" || got.HasBranch[1] != "release/v2" {
		t.Fatalf("branches %v", got.HasBranch)
	}
	if got.HasDiff == nil || got.HasDiff.Source != "test" || got.HasDiff.Target != "master" || got.HasDiff.Mode != workspace.DiffDirect {
		t.Fatalf("diff %+v", got.HasDiff)
	}
	if got.IsOn != "develop" {
		t.Fatalf("on %q", got.IsOn)
	}

	cmd = syncCmd()
	got, err = ResolveSync(cmd, []string{"feature"}, doc)
	if err != nil {
		t.Fatal(err)
	}
	if len(got.HasBranch) != 1 || got.HasBranch[0] != "from-profile" || got.IsOn != "main" {
		t.Fatalf("%+v", got)
	}
	if got.HasDiff == nil || got.HasDiff.Source != "a" || got.HasDiff.Target != "b" || got.HasDiff.Mode != workspace.DiffCommit {
		t.Fatalf("diff %+v", got.HasDiff)
	}

	cmd = syncCmd()
	if err := cmd.ParseFlags([]string{"--is-on", "a", "--is-on", "b"}); err != nil {
		t.Fatal(err)
	}
	if _, err := ResolveSync(cmd, []string{"feature"}, doc); err == nil || !strings.Contains(err.Error(), "invalid --is-on") {
		t.Fatal(err)
	}

	cmd = syncCmd()
	if err := cmd.ParseFlags([]string{"--is-on", "  "}); err != nil {
		t.Fatal(err)
	}
	if _, err := ResolveSync(cmd, []string{"feature"}, nil); err == nil || !strings.Contains(err.Error(), "invalid --is-on") {
		t.Fatal(err)
	}

	cmd = syncCmd()
	if _, err := ResolveSync(cmd, []string{"feature"}, map[string]any{"sync": map[string]any{"is-on": []any{"develop"}}}); err == nil {
		t.Fatal("array is-on")
	}
	if _, err := ResolveSync(cmd, []string{"feature"}, map[string]any{"sync": map[string]any{"is-on": []any{}}}); err == nil {
		t.Fatal("empty array is-on")
	}
	if _, err := ResolveSync(cmd, []string{"feature"}, map[string]any{"sync": map[string]any{"is-on": "  "}}); err == nil {
		t.Fatal("empty profile is-on")
	}
}

func TestResolveMergeBranchState(t *testing.T) {
	cmd := mergeCmd()
	doc := map[string]any{"merge": map[string]any{
		"has-branch": []any{"release/v2"},
		"has-diff":   "test...master",
		"is-on":      "develop",
	}}
	got, err := ResolveMerge(cmd, []string{"feature"}, doc)
	if err != nil {
		t.Fatal(err)
	}
	assertBranchState(t, got.HasBranch, got.HasDiff, got.IsOn)

	cmd = mergeCmd()
	if err := cmd.ParseFlags([]string{"--has-diff", "a..b", "--has-diff", "c..d"}); err != nil {
		t.Fatal(err)
	}
	if _, err := ResolveMerge(cmd, []string{"feature"}, nil); err == nil || !strings.Contains(err.Error(), "invalid --has-diff") {
		t.Fatal(err)
	}
}

func TestResolveSwitchBranchState(t *testing.T) {
	cmd := switchCmd()
	doc := map[string]any{"switch": map[string]any{
		"has-branch": "release/v2",
		"has-diff":   "test...master",
		"is-on":      "develop",
	}}
	got, err := ResolveSwitch(cmd, []string{"feature"}, doc)
	if err != nil {
		t.Fatal(err)
	}
	assertBranchState(t, got.HasBranch, got.HasDiff, got.IsOn)

	cmd = switchCmd()
	if err := cmd.ParseFlags([]string{"--has-branch", "  "}); err != nil {
		t.Fatal(err)
	}
	if _, err := ResolveSwitch(cmd, []string{"feature"}, nil); err == nil || !strings.Contains(err.Error(), "invalid --has-branch") {
		t.Fatal(err)
	}
}

func TestResolvePublishBranchState(t *testing.T) {
	cmd := publishCmd()
	doc := map[string]any{"publish": map[string]any{
		"has-branch": []any{"release/v2", "release/v2"},
		"has-diff":   "test...master",
		"is-on":      "  develop ",
	}}
	got, err := ResolvePublish(cmd, []string{"acme"}, doc)
	if err != nil {
		t.Fatal(err)
	}
	assertBranchState(t, got.HasBranch, got.HasDiff, got.IsOn)

	cmd = publishCmd()
	if _, err := ResolvePublish(cmd, []string{"acme"}, map[string]any{"publish": map[string]any{"has-diff": []any{"a..b"}}}); err == nil {
		t.Fatal("array has-diff")
	}
}

func TestResolveProxyBranchState(t *testing.T) {
	cmd := proxyBranchCmd()
	if err := cmd.ParseFlags([]string{"--has-branch", "release/v2", "--has-diff", "test...master", "--is-on", "develop"}); err != nil {
		t.Fatal(err)
	}
	doc := map[string]any{"pull": map[string]any{"has-branch": "from-profile", "is-on": "main"}}
	got, err := ResolveProxy(cmd, doc)
	if err != nil {
		t.Fatal(err)
	}
	assertBranchState(t, got.HasBranch, got.HasDiff, got.IsOn)

	cmd = proxyBranchCmd()
	if _, err := ResolveProxy(cmd, map[string]any{"pull": map[string]any{"is-on": ""}}); err == nil || !strings.Contains(err.Error(), "invalid --is-on") {
		t.Fatal(err)
	}
}

func proxyBranchCmd() *cobra.Command {
	cmd := &cobra.Command{Use: "pull", Run: func(*cobra.Command, []string) {}}
	fs := cmd.Flags()
	fs.StringArray("qn", nil, "")
	fs.StringArray("qp", nil, "")
	AddBranchFlags(fs)
	fs.BoolP("interactive", "i", false, "")
	fs.BoolP("all", "A", false, "")
	return cmd
}

func assertBranchState(t *testing.T, branches []string, diff *RefDiff, on string) {
	t.Helper()
	if len(branches) != 1 || branches[0] != "release/v2" {
		t.Fatalf("branches %v", branches)
	}
	if diff == nil || diff.Source != "test" || diff.Target != "master" || diff.Mode != workspace.DiffCommit {
		t.Fatalf("diff %+v", diff)
	}
	if on != "develop" {
		t.Fatalf("on %q", on)
	}
}
