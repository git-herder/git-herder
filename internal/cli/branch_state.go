// Пользовательские критерии состояния веток локального отбора.
package cli

import (
	"fmt"
	"strings"

	"github.com/spf13/cobra"
	"github.com/spf13/pflag"

	"github.com/git-herder/git-herder/internal/scm"
	"github.com/git-herder/git-herder/internal/workspace"
)

// RefDiff — пара рефов после разбора --has-diff.
type RefDiff struct {
	Source string
	Target string
	Mode   workspace.DiffMode
}

// AddBranchFlags вешает --has-branch, --has-diff и --is-on.
func AddBranchFlags(fs *pflag.FlagSet) {
	fs.StringArray("has-branch", nil, "Working-copy branch criterion (repeatable)")
	fs.StringArray("has-diff", nil, "Working-copy ref difference criterion (single value, source..target or source...target)")
	fs.StringArray("is-on", nil, "Working-copy current branch criterion (single value)")
}

// ApplyBranchCriteria навешивает критерии --has-branch, --has-diff и --is-on.
// Собственный критерий команды вызывается после.
func ApplyBranchCriteria(r *workspace.Resolver, branches []string, diff *RefDiff, on string) *workspace.Resolver {
	for _, name := range branches {
		r = r.HasBranch(name)
	}
	if diff != nil {
		r = r.HasDiff(diff.Source, diff.Target, diff.Mode)
	}
	if on != "" {
		r = r.OnBranch(on)
	}
	return r
}

func resolveBranchState(flags interface {
	Changed(string) bool
	GetStringArray(string) ([]string, error)
}, cmd *cobra.Command, doc map[string]any, leaf string) (branches []string, diff *RefDiff, on string, err error) {
	branches, err = resolveBranchNames(flags, cmd, doc, leaf)
	if err != nil {
		return nil, nil, "", err
	}
	raw, err := resolveRefDiff(flags, cmd, doc, leaf)
	if err != nil {
		return nil, nil, "", err
	}
	if raw != nil {
		diff = &RefDiff{Source: raw.Source, Target: raw.Target, Mode: localDiffMode(raw.Mode)}
	}
	on, err = resolveIsOn(flags, cmd, doc, leaf)
	if err != nil {
		return nil, nil, "", err
	}
	return branches, diff, on, nil
}

// resolveIsOn читает --is-on: одно значение, argv целиком заменяет профиль.
// Повтор флага и массив в профиле — ошибка разбора.
func resolveIsOn(flags interface {
	Changed(string) bool
	GetStringArray(string) ([]string, error)
}, cmd *cobra.Command, doc map[string]any, leaf string) (string, error) {
	if flags.Changed("is-on") {
		vals, err := flags.GetStringArray("is-on")
		if err != nil {
			return "", err
		}
		if len(vals) != 1 {
			return "", fmt.Errorf("invalid --is-on")
		}
		name := strings.TrimSpace(vals[0])
		if name == "" {
			return "", fmt.Errorf("invalid --is-on %q", vals[0])
		}
		return name, nil
	}
	raw, ok := lookupProfileValue(doc, cmd, leaf, "is-on")
	if !ok {
		return "", nil
	}
	text, ok := raw.(string)
	if !ok {
		return "", fmt.Errorf("invalid --is-on")
	}
	name := strings.TrimSpace(text)
	if name == "" {
		return "", fmt.Errorf("invalid --is-on %q", text)
	}
	return name, nil
}

func localDiffMode(mode scm.DiffMode) workspace.DiffMode {
	if mode == scm.DiffDirect {
		return workspace.DiffDirect
	}
	return workspace.DiffCommit
}
