package cli

import (
	"strings"

	"github.com/spf13/cobra"

	"github.com/git-herder/git-herder/internal/diag/logging"
)

// SkillSettings — опции команды skill после резолва с профилем.
type SkillSettings struct {
	Agent string
	Scope string
	Force bool
}

// ResolveSkill собирает agent, scope и force.
// Пробелы по краям строк снимаются. Пустая строка считается незаданной.
func ResolveSkill(cmd *cobra.Command, doc map[string]any) (out SkillSettings, err error) {
	leave := logging.Enter("leaf", cmd.Name())
	defer func() {
		leave("agent", out.Agent, "scope", out.Scope, "force", out.Force, "err", err)
	}()
	flags := cmd.Flags()
	leaf := cmd.Name()
	agent, err := resolveStringFlag(flags, "agent", cmd, doc, leaf)
	if err != nil {
		return out, err
	}
	scope, err := resolveStringFlag(flags, "scope", cmd, doc, leaf)
	if err != nil {
		return out, err
	}
	force, err := resolveBoolFlag(flags, "force", cmd, doc, leaf)
	if err != nil {
		return out, err
	}
	out.Agent = strings.TrimSpace(agent)
	out.Scope = strings.TrimSpace(scope)
	out.Force = force
	return out, nil
}
