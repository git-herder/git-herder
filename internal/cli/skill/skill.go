// Пакет skill реализует команду githerd skill.
package skill

import (
	"errors"
	"fmt"
	"os"

	"github.com/spf13/cobra"

	"github.com/git-herder/git-herder/internal/agentskill"
	"github.com/git-herder/git-herder/internal/appexit"
	"github.com/git-herder/git-herder/internal/cli"
	"github.com/git-herder/git-herder/internal/diag/console"
	"github.com/git-herder/git-herder/internal/diag/logging"
	"github.com/git-herder/git-herder/internal/version"
)

func init() {
	cli.AddCommand(Register)
}

// asker задаёт один вопрос и возвращает ровно один ответ.
type asker interface {
	Choose(prompt string, options []string) (string, error)
}

// Register добавляет команду skill к корню.
func Register(root *cobra.Command) {
	ui := console.New()
	register(root, ui, ui)
}

func register(root *cobra.Command, ui *console.UI, ask asker) {
	cmd := &cobra.Command{
		Use:          "skill",
		Short:        "Write an agent skill for this githerd",
		Long:         "Write the githerd skill for one agent and one horizon. The text describes this installation.",
		Args:         cobra.NoArgs,
		SilenceUsage: true,
		RunE: func(c *cobra.Command, _ []string) error {
			return run(c, ui, ask)
		},
	}
	fs := cmd.Flags()
	fs.String("agent", "", "Agent: cursor, claude, codex, copilot, windsurf, or cline")
	fs.String("scope", "", "Horizon: workspace or user")
	fs.Bool("force", false, "Replace existing skill files for this agent and horizon")
	root.AddCommand(cmd)
}

func run(cmd *cobra.Command, ui *console.UI, ask asker) (err error) {
	var settings cli.SkillSettings
	leave := logging.Enter("cmd", cmd.Name())
	defer func() {
		leave("agent", settings.Agent, "scope", settings.Scope, "force", settings.Force, "err", err)
	}()

	rt := cli.ActiveRuntime
	if rt == nil {
		return fail(ui, 1, fmt.Errorf("CLI runtime is not initialized"))
	}
	settings, err = cli.ResolveSkill(cmd, rt.ProfileDoc)
	if err != nil {
		return fail(ui, 1, err)
	}
	if settings.Agent != "" && !agentskill.Known(settings.Agent) {
		return fail(ui, 1, fmt.Errorf("unknown agent %q", settings.Agent))
	}
	if settings.Scope != "" && settings.Scope != "workspace" && settings.Scope != "user" {
		return fail(ui, 1, fmt.Errorf("unknown scope %q", settings.Scope))
	}
	if settings.Agent == "" {
		agent, err := ask.Choose("Agent?", agentskill.AgentIDs())
		if err != nil {
			return promptErr(ui, err)
		}
		if !agentskill.Known(agent) {
			return fail(ui, 1, fmt.Errorf("unknown agent %q", agent))
		}
		settings.Agent = agent
	}
	if settings.Scope == "" {
		scope, err := ask.Choose("Scope?", agentskill.Scopes(settings.Agent))
		if err != nil {
			return promptErr(ui, err)
		}
		settings.Scope = scope
	}
	if err := validatePair(settings.Agent, settings.Scope); err != nil {
		return fail(ui, 1, err)
	}

	var home string
	if settings.Scope == "user" {
		home, err = os.UserHomeDir()
		if err != nil {
			return fail(ui, 1, err)
		}
	} else {
		info, statErr := os.Stat(rt.Globals.Workspace)
		if statErr != nil || !info.IsDir() {
			return fail(ui, 1, fmt.Errorf("workspace %q is not an existing directory", rt.Globals.Workspace))
		}
	}

	paths, err := agentskill.Paths(settings.Agent, settings.Scope, rt.Globals.Workspace, home)
	if err != nil {
		return fail(ui, 1, err)
	}
	line := "githerd version " + version.Semver
	if err := agentskill.Write(paths, line, settings.Force); err != nil {
		return fail(ui, 1, err)
	}
	for _, path := range paths {
		ui.Success("Wrote " + path)
	}
	return nil
}

func validatePair(agent, scope string) error {
	if scope != "workspace" && scope != "user" {
		return fmt.Errorf("unknown scope %q", scope)
	}
	if scope == "user" && !agentskill.AllowsUser(agent) {
		return fmt.Errorf("scope user is not available for %s", agent)
	}
	return nil
}

func promptErr(ui *console.UI, err error) error {
	if errors.Is(err, console.ErrSelectCancelled) {
		return fail(ui, 3, err)
	}
	return fail(ui, 1, err)
}

func fail(ui *console.UI, code int, err error) error {
	if ui != nil && err != nil {
		ui.Error(err.Error())
	}
	return appexit.WithCode(code, err)
}
