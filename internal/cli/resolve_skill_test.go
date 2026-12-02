package cli

import (
	"testing"

	"github.com/spf13/cobra"
)

func skillCmd() *cobra.Command {
	cmd := &cobra.Command{Use: "skill", Run: func(*cobra.Command, []string) {}}
	cmd.Flags().String("agent", "", "")
	cmd.Flags().String("scope", "", "")
	cmd.Flags().Bool("force", false, "")
	return cmd
}

func TestResolveSkillProfileAndTrim(t *testing.T) {
	cmd := skillCmd()
	doc := map[string]any{
		"root": map[string]any{"agent": "claude", "scope": "user", "force": false},
		"skill": map[string]any{
			"agent": "  cursor  ",
			"scope": " workspace ",
			"force": "true",
		},
	}
	got, err := ResolveSkill(cmd, doc)
	if err != nil {
		t.Fatal(err)
	}
	if got.Agent != "cursor" || got.Scope != "workspace" || !got.Force {
		t.Fatalf("%+v", got)
	}
}

func TestResolveSkillBlankIsUnset(t *testing.T) {
	cmd := skillCmd()
	doc := map[string]any{"skill": map[string]any{"agent": "   ", "scope": "\t"}}
	got, err := ResolveSkill(cmd, doc)
	if err != nil {
		t.Fatal(err)
	}
	if got.Agent != "" || got.Scope != "" || got.Force {
		t.Fatalf("%+v", got)
	}
}

func TestResolveSkillFlagBeatsProfile(t *testing.T) {
	cmd := skillCmd()
	if err := cmd.ParseFlags([]string{"--agent", "codex", "--scope", "  user  ", "--force"}); err != nil {
		t.Fatal(err)
	}
	doc := map[string]any{"skill": map[string]any{"agent": "cursor", "scope": "workspace", "force": false}}
	got, err := ResolveSkill(cmd, doc)
	if err != nil {
		t.Fatal(err)
	}
	if got.Agent != "codex" || got.Scope != "user" || !got.Force {
		t.Fatalf("%+v", got)
	}
}

func TestResolveSkillExplicitBlankFlag(t *testing.T) {
	cmd := skillCmd()
	if err := cmd.ParseFlags([]string{"--agent", "   ", "--scope", "workspace"}); err != nil {
		t.Fatal(err)
	}
	doc := map[string]any{"skill": map[string]any{"agent": "cursor"}}
	got, err := ResolveSkill(cmd, doc)
	if err != nil {
		t.Fatal(err)
	}
	if got.Agent != "" || got.Scope != "workspace" {
		t.Fatalf("%+v", got)
	}
}
