package agentskill

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestPaths(t *testing.T) {
	ws := filepath.Join("work", "tree")
	home := filepath.Join("home", "dev")
	cases := []struct {
		agent string
		scope string
		rel   string
		base  string
	}{
		{"cursor", "workspace", ".cursor/skills/githerd/SKILL.md", ws},
		{"cursor", "user", ".cursor/skills/githerd/SKILL.md", home},
		{"claude", "workspace", ".claude/skills/githerd/SKILL.md", ws},
		{"claude", "user", ".claude/skills/githerd/SKILL.md", home},
		{"codex", "workspace", ".codex/skills/githerd/SKILL.md", ws},
		{"codex", "user", ".codex/skills/githerd/SKILL.md", home},
		{"copilot", "workspace", ".github/skills/githerd/SKILL.md", ws},
		{"windsurf", "workspace", ".windsurf/rules/githerd.md", ws},
		{"cline", "workspace", ".clinerules/githerd.md", ws},
	}
	if len(cases) != 9 {
		t.Fatalf("paths %d", len(cases))
	}
	for _, tc := range cases {
		got, err := Paths(tc.agent, tc.scope, ws, home)
		if err != nil {
			t.Fatalf("%s %s: %v", tc.agent, tc.scope, err)
		}
		want := filepath.Join(tc.base, filepath.FromSlash(tc.rel))
		if len(got) != 1 || got[0] != want {
			t.Fatalf("%s %s: %v", tc.agent, tc.scope, got)
		}
	}
	if _, err := Paths("copilot", "user", ws, home); err == nil {
		t.Fatal("copilot user")
	}
	if _, err := Paths("windsurf", "user", ws, home); err == nil {
		t.Fatal("windsurf user")
	}
	if _, err := Paths("cline", "user", ws, home); err == nil {
		t.Fatal("cline user")
	}
	if _, err := Paths("nope", "workspace", ws, home); err == nil {
		t.Fatal("unknown agent")
	}
}

func TestScopesHideUser(t *testing.T) {
	if got := strings.Join(AgentIDs(), ","); got != "cursor,claude,codex,copilot,windsurf,cline" {
		t.Fatal(got)
	}
	if strings.Join(Scopes("cursor"), ",") != "workspace,user" {
		t.Fatal(Scopes("cursor"))
	}
	for _, agent := range []string{"copilot", "windsurf", "cline"} {
		if AllowsUser(agent) || strings.Join(Scopes(agent), ",") != "workspace" {
			t.Fatal(agent)
		}
	}
}

func TestContentSkillAndRule(t *testing.T) {
	const line = "githerd version 1.17.0"
	skill, err := Content("SKILL.md", line)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(skill, "---\nname: githerd\n") {
		t.Fatalf("header %q", skill[:40])
	}
	if strings.Contains(skill, "{{version_line}}") || strings.Count(skill, line) != 2 {
		t.Fatal("version substitution")
	}
	rule, err := Content("githerd.md", line)
	if err != nil {
		t.Fatal(err)
	}
	if strings.HasPrefix(rule, "---") || strings.Contains(rule, "name: githerd") {
		t.Fatalf("rule kept front matter: %q", rule[:80])
	}
	if !strings.Contains(rule, "# githerd\n") || !strings.Contains(rule, line) {
		t.Fatal("rule body")
	}
	if _, err := Content("other.md", line); err == nil {
		t.Fatal("unknown file")
	}
}

func TestEmbeddedTemplateMatchesSpec(t *testing.T) {
	spec := filepath.Join("..", "..", "..", "documentation", "specifications", "cli", "skill", "templates", "githerd.md")
	body, err := os.ReadFile(spec)
	if err != nil {
		if os.IsNotExist(err) {
			t.Skip("spec template is not beside the application module")
		}
		t.Fatal(err)
	}
	if skillTemplate != string(body) {
		t.Fatal("embedded template differs from the specification")
	}
}

func TestWriteStopsBeforeAnyFile(t *testing.T) {
	dir := t.TempDir()
	first := filepath.Join(dir, "a", "SKILL.md")
	second := filepath.Join(dir, "b", "SKILL.md")
	if err := os.MkdirAll(filepath.Dir(second), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(second, []byte("old"), 0o644); err != nil {
		t.Fatal(err)
	}
	err := Write([]string{first, second}, "githerd version 1.17.0", false)
	if !errors.Is(err, ErrExists) {
		t.Fatal(err)
	}
	if _, statErr := os.Stat(first); !os.IsNotExist(statErr) {
		t.Fatal("first file was written")
	}
	got, err := os.ReadFile(second)
	if err != nil || string(got) != "old" {
		t.Fatalf("%q %v", got, err)
	}
}

func TestWriteForceReplacesAndKeepsNeighbor(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, ".windsurf", "rules", "githerd.md")
	neighbor := filepath.Join(dir, ".windsurf", "rules", "other.md")
	if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(target, []byte("old"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(neighbor, []byte("keep"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := Write([]string{target}, "githerd version 9", false); !errors.Is(err, ErrExists) {
		t.Fatal(err)
	}
	if err := Write([]string{target}, "githerd version 9", true); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(target)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(got), "old") || strings.HasPrefix(string(got), "---") || !strings.Contains(string(got), "githerd version 9") {
		t.Fatalf("%s", got)
	}
	kept, err := os.ReadFile(neighbor)
	if err != nil || string(kept) != "keep" {
		t.Fatalf("%q %v", kept, err)
	}
}
