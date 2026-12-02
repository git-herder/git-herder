package skill

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/spf13/cobra"

	"github.com/git-herder/git-herder/internal/agentskill"
	"github.com/git-herder/git-herder/internal/cli"
	"github.com/git-herder/git-herder/internal/diag/console"
	"github.com/git-herder/git-herder/internal/resolved"
	"github.com/git-herder/git-herder/internal/version"
)

type recordedAsk struct {
	answers []string
	prompts []string
	options [][]string
	err     error
}

func (a *recordedAsk) Choose(prompt string, options []string) (string, error) {
	a.prompts = append(a.prompts, prompt)
	a.options = append(a.options, append([]string(nil), options...))
	if a.err != nil {
		return "", a.err
	}
	if len(a.answers) == 0 {
		return "", os.ErrInvalid
	}
	ans := a.answers[0]
	a.answers = a.answers[1:]
	return ans, nil
}

type failAsk struct {
	t *testing.T
}

func (f failAsk) Choose(string, []string) (string, error) {
	f.t.Fatal("unexpected question")
	return "", nil
}

func setup(t *testing.T, ws string, doc map[string]any, ask asker) *cobra.Command {
	t.Helper()
	prev := cli.ActiveRuntime
	cli.ActiveRuntime = &cli.Runtime{
		Globals:    resolved.Globals{Workspace: ws},
		ProfileDoc: doc,
	}
	t.Cleanup(func() { cli.ActiveRuntime = prev })
	root := &cobra.Command{Use: "githerd", SilenceUsage: true}
	register(root, console.New(), ask)
	return root
}

func runSkill(t *testing.T, root *cobra.Command, args ...string) error {
	t.Helper()
	root.SetArgs(append([]string{"skill"}, args...))
	return root.Execute()
}

func versionLine() string {
	return "githerd version " + version.Semver
}

func TestSkillWritesWithoutQuestion(t *testing.T) {
	ws := t.TempDir()
	neighbor := filepath.Join(ws, ".cursor", "skills", "other", "SKILL.md")
	if err := os.MkdirAll(filepath.Dir(neighbor), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(neighbor, []byte("keep"), 0o644); err != nil {
		t.Fatal(err)
	}
	root := setup(t, ws, nil, failAsk{t})
	if err := runSkill(t, root, "--agent", "cursor", "--scope", "workspace"); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(ws, ".cursor", "skills", "githerd", "SKILL.md")
	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	want, err := agentskill.Content(path, versionLine())
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != want || strings.Contains(string(got), "{{version_line}}") {
		t.Fatal("skill file")
	}
	kept, err := os.ReadFile(neighbor)
	if err != nil || string(kept) != "keep" {
		t.Fatalf("%q %v", kept, err)
	}
}

func TestSkillRefusesExistingUnlessForce(t *testing.T) {
	ws := t.TempDir()
	path := filepath.Join(ws, ".cursor", "skills", "githerd", "SKILL.md")
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("old"), 0o644); err != nil {
		t.Fatal(err)
	}
	root := setup(t, ws, nil, failAsk{t})
	err := runSkill(t, root, "--agent", "cursor", "--scope", "workspace")
	if cli.ExitCodeFromError(err) != 1 {
		t.Fatal(err)
	}
	got, err := os.ReadFile(path)
	if err != nil || string(got) != "old" {
		t.Fatalf("%q %v", got, err)
	}

	root = setup(t, ws, nil, failAsk{t})
	if err := runSkill(t, root, "--agent", "cursor", "--scope", "workspace", "--force"); err != nil {
		t.Fatal(err)
	}
	got, err = os.ReadFile(path)
	if err != nil || string(got) == "old" || !strings.Contains(string(got), versionLine()) {
		t.Fatalf("%s", got)
	}
}

func TestSkillRejectsBadValuesBeforePrompt(t *testing.T) {
	ws := t.TempDir()
	ask := &recordedAsk{answers: []string{"cursor", "workspace"}}
	root := setup(t, ws, nil, ask)
	err := runSkill(t, root, "--agent", "nope", "--scope", "workspace")
	if cli.ExitCodeFromError(err) != 1 || len(ask.prompts) != 0 {
		t.Fatalf("err=%v prompts=%v", err, ask.prompts)
	}
	if _, statErr := os.Stat(filepath.Join(ws, ".cursor")); !os.IsNotExist(statErr) {
		t.Fatal("wrote after bad agent")
	}

	ask = &recordedAsk{answers: []string{"workspace"}}
	root = setup(t, ws, nil, ask)
	err = runSkill(t, root, "--agent", "cursor", "--scope", "team")
	if cli.ExitCodeFromError(err) != 1 || len(ask.prompts) != 0 {
		t.Fatalf("err=%v prompts=%v", err, ask.prompts)
	}
}

func TestSkillRejectsUserForAgentsWithoutIt(t *testing.T) {
	for _, agent := range []string{"copilot", "windsurf", "cline"} {
		home := t.TempDir()
		t.Setenv("USERPROFILE", home)
		t.Setenv("HOME", home)
		ws := filepath.Join(t.TempDir(), "missing")
		root := setup(t, ws, nil, failAsk{t})
		err := runSkill(t, root, "--agent", agent, "--scope", "user")
		if cli.ExitCodeFromError(err) != 1 {
			t.Fatalf("%s: %v", agent, err)
		}
		entries, _ := os.ReadDir(home)
		if len(entries) != 0 {
			t.Fatalf("%s wrote %d", agent, len(entries))
		}
	}
}

func TestSkillUserScopeSkipsWorkspaceCheck(t *testing.T) {
	home := t.TempDir()
	t.Setenv("USERPROFILE", home)
	t.Setenv("HOME", home)
	ws := filepath.Join(t.TempDir(), "missing")
	root := setup(t, ws, nil, failAsk{t})
	if err := runSkill(t, root, "--agent", "claude", "--scope", "user"); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(home, ".claude", "skills", "githerd", "SKILL.md")
	if _, err := os.Stat(path); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(ws); !os.IsNotExist(err) {
		t.Fatal("workspace was created")
	}
}

func TestSkillMissingWorkspace(t *testing.T) {
	ws := filepath.Join(t.TempDir(), "missing")
	root := setup(t, ws, nil, failAsk{t})
	err := runSkill(t, root, "--agent", "cursor", "--scope", "workspace")
	if cli.ExitCodeFromError(err) != 1 {
		t.Fatal(err)
	}
}

func TestSkillWorkspaceMustBeDirectory(t *testing.T) {
	ws := filepath.Join(t.TempDir(), "file")
	if err := os.WriteFile(ws, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	root := setup(t, ws, nil, failAsk{t})
	err := runSkill(t, root, "--agent", "codex", "--scope", "workspace")
	if cli.ExitCodeFromError(err) != 1 {
		t.Fatal(err)
	}
}

func TestSkillCancelWritesNothing(t *testing.T) {
	ws := t.TempDir()
	ask := &recordedAsk{err: console.ErrSelectCancelled}
	root := setup(t, ws, nil, ask)
	err := runSkill(t, root)
	if cli.ExitCodeFromError(err) != 3 {
		t.Fatalf("code %d err %v", cli.ExitCodeFromError(err), err)
	}
	entries, _ := os.ReadDir(ws)
	if len(entries) != 0 || len(ask.prompts) != 1 || ask.prompts[0] != "Agent?" {
		t.Fatalf("entries %d prompts %v", len(entries), ask.prompts)
	}
}

func TestSkillPromptErrorWritesNothing(t *testing.T) {
	ws := t.TempDir()
	ask := &recordedAsk{err: os.ErrInvalid}
	root := setup(t, ws, nil, ask)
	err := runSkill(t, root, "--agent", "cursor")
	if cli.ExitCodeFromError(err) != 1 {
		t.Fatal(err)
	}
	entries, _ := os.ReadDir(ws)
	if len(entries) != 0 || len(ask.prompts) != 1 || ask.prompts[0] != "Scope?" {
		t.Fatalf("entries %d prompts %v", len(entries), ask.prompts)
	}
}

func TestSkillAsksOnlyMissing(t *testing.T) {
	ws := t.TempDir()
	ask := &recordedAsk{answers: []string{"windsurf"}}
	root := setup(t, ws, nil, ask)
	if err := runSkill(t, root, "--agent", "   ", "--scope", "workspace"); err != nil {
		t.Fatal(err)
	}
	if len(ask.prompts) != 1 || ask.prompts[0] != "Agent?" {
		t.Fatal(ask.prompts)
	}
	path := filepath.Join(ws, ".windsurf", "rules", "githerd.md")
	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if strings.HasPrefix(string(got), "---") || !strings.Contains(string(got), "# githerd") {
		t.Fatalf("%s", got)
	}

	ws = t.TempDir()
	ask = &recordedAsk{answers: []string{"workspace"}}
	root = setup(t, ws, nil, ask)
	if err := runSkill(t, root, "--agent", "copilot"); err != nil {
		t.Fatal(err)
	}
	if len(ask.options) != 1 || strings.Join(ask.options[0], ",") != "workspace" {
		t.Fatal(ask.options)
	}
	if _, err := os.Stat(filepath.Join(ws, ".github", "skills", "githerd", "SKILL.md")); err != nil {
		t.Fatal(err)
	}
}

func TestSkillProfileSuppliesValues(t *testing.T) {
	ws := t.TempDir()
	doc := map[string]any{"skill": map[string]any{"agent": "cline", "scope": "workspace"}}
	root := setup(t, ws, doc, failAsk{t})
	if err := runSkill(t, root); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(filepath.Join(ws, ".clinerules", "githerd.md"))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(got), "name: githerd") || !strings.Contains(string(got), versionLine()) {
		t.Fatalf("%s", got)
	}
}
