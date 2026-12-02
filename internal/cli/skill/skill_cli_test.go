package skill_test

import (
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/git-herder/git-herder/internal/bootstrap"
	"github.com/git-herder/git-herder/internal/version"
)

func TestSkillCommandWritesAndHidesBody(t *testing.T) {
	t.Setenv("GITHERD_PROFILE_DIR", t.TempDir())
	ws := t.TempDir()
	out := captureStdout(t, func() {
		if code := bootstrap.RunWithArgs([]string{"-w", ws, "skill", "--agent", "cursor", "--scope", "workspace"}); code != 0 {
			t.Fatalf("code %d", code)
		}
	})
	if strings.Contains(out, "name: githerd") || strings.Contains(out, "{{version_line}}") {
		t.Fatalf("skill text on stdout: %s", out)
	}
	body, err := os.ReadFile(filepath.Join(ws, ".cursor", "skills", "githerd", "SKILL.md"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(body), "githerd version "+version.Semver) || strings.Contains(string(body), "{{version_line}}") {
		t.Fatalf("%s", body)
	}
}

func TestSkillUnknownFlagExitCode(t *testing.T) {
	t.Setenv("GITHERD_PROFILE_DIR", t.TempDir())
	if code := bootstrap.RunWithArgs([]string{"skill", "--no-such"}); code != 2 {
		t.Fatalf("long %d", code)
	}
	if code := bootstrap.RunWithArgs([]string{"skill", "-Z"}); code != 2 {
		t.Fatalf("short %d", code)
	}
}

func TestSkillHelpSpecURL(t *testing.T) {
	t.Setenv("GITHERD_PROFILE_DIR", t.TempDir())
	out := captureStdout(t, func() {
		if code := bootstrap.RunWithArgs([]string{"skill", "--help"}); code != 0 {
			t.Fatalf("code %d", code)
		}
	})
	const url = "https://github.com/git-herder/documentation-specifications/blob/master/cli/skill/index.md"
	if !strings.Contains(out, url) {
		t.Fatalf("%s", out)
	}
}

func TestSkillProfileFromDisk(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("GITHERD_PROFILE_DIR", dir)
	ws := t.TempDir()
	yaml := "skill:\n  agent: windsurf\n  scope: workspace\n"
	if err := os.WriteFile(filepath.Join(dir, "team.yaml"), []byte(yaml), 0o644); err != nil {
		t.Fatal(err)
	}
	if code := bootstrap.RunWithArgs([]string{"--profile", "team", "-w", ws, "skill"}); code != 0 {
		t.Fatalf("code %d", code)
	}
	body, err := os.ReadFile(filepath.Join(ws, ".windsurf", "rules", "githerd.md"))
	if err != nil {
		t.Fatal(err)
	}
	if strings.HasPrefix(string(body), "---") || !strings.Contains(string(body), "githerd version "+version.Semver) {
		t.Fatalf("%s", body)
	}
}

func TestSkillUserScopeFromCommand(t *testing.T) {
	t.Setenv("GITHERD_PROFILE_DIR", t.TempDir())
	home := t.TempDir()
	t.Setenv("USERPROFILE", home)
	t.Setenv("HOME", home)
	ws := filepath.Join(t.TempDir(), "missing")
	if code := bootstrap.RunWithArgs([]string{"-w", ws, "skill", "--agent", "codex", "--scope", "user"}); code != 0 {
		t.Fatalf("code %d", code)
	}
	if _, err := os.Stat(filepath.Join(home, ".codex", "skills", "githerd", "SKILL.md")); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(ws); !os.IsNotExist(err) {
		t.Fatal(err)
	}
}

func captureStdout(t *testing.T, fn func()) string {
	t.Helper()
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	prev := os.Stdout
	os.Stdout = w
	fn()
	_ = w.Close()
	os.Stdout = prev
	body, err := io.ReadAll(r)
	if err != nil {
		t.Fatal(err)
	}
	return string(body)
}
