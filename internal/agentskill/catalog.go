// Пакет agentskill записывает навык установленной поставки (AgentReadiness).
package agentskill

import (
	"fmt"
	"path/filepath"
)

// place — один агент и относительные пути его набора.
// user пустой, если горизонта user у агента нет.
type place struct {
	id        string
	workspace string
	user      string
}

// agents — перечень спеки cli/skill в порядке таблицы.
var agents = []place{
	{id: "cursor", workspace: ".cursor/skills/githerd/SKILL.md", user: ".cursor/skills/githerd/SKILL.md"},
	{id: "claude", workspace: ".claude/skills/githerd/SKILL.md", user: ".claude/skills/githerd/SKILL.md"},
	{id: "codex", workspace: ".codex/skills/githerd/SKILL.md", user: ".codex/skills/githerd/SKILL.md"},
	{id: "copilot", workspace: ".github/skills/githerd/SKILL.md"},
	{id: "windsurf", workspace: ".windsurf/rules/githerd.md"},
	{id: "cline", workspace: ".clinerules/githerd.md"},
}

// AgentIDs возвращает идентификаторы агентов в порядке перечня.
func AgentIDs() []string {
	out := make([]string, len(agents))
	for i, a := range agents {
		out[i] = a.id
	}
	return out
}

// Known сообщает, что идентификатор есть в перечне.
func Known(agent string) bool {
	_, ok := find(agent)
	return ok
}

// AllowsUser сообщает, что у агента есть горизонт user.
func AllowsUser(agent string) bool {
	a, ok := find(agent)
	return ok && a.user != ""
}

// Scopes возвращает горизонты, которые можно спросить у этого агента.
// У агента без user в списке только workspace.
func Scopes(agent string) []string {
	a, ok := find(agent)
	if !ok {
		return nil
	}
	if a.user == "" {
		return []string{"workspace"}
	}
	return []string{"workspace", "user"}
}

// Paths собирает абсолютные пути набора для пары агент и горизонт.
// workspace и home уже абсолютные: раскрытие ~ делает вызывающий.
func Paths(agent, scope, workspace, home string) ([]string, error) {
	a, ok := find(agent)
	if !ok {
		return nil, fmt.Errorf("unknown agent %q", agent)
	}
	var rel, base string
	switch scope {
	case "workspace":
		rel, base = a.workspace, workspace
	case "user":
		if a.user == "" {
			return nil, fmt.Errorf("scope user is not available for %s", agent)
		}
		rel, base = a.user, home
	default:
		return nil, fmt.Errorf("unknown scope %q", scope)
	}
	if base == "" {
		return nil, fmt.Errorf("empty %s directory", scope)
	}
	return []string{filepath.Join(base, filepath.FromSlash(rel))}, nil
}

func find(agent string) (place, bool) {
	for _, a := range agents {
		if a.id == agent {
			return a, true
		}
	}
	return place{}, false
}
