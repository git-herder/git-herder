package agentskill

import (
	_ "embed"
	"fmt"
	"path/filepath"
	"strings"
)

//go:embed githerd.md
var skillTemplate string

// Content собирает текст одного файла набора.
// SKILL.md — шаблон целиком после подстановки.
// githerd.md — тело ниже второго маркера ---, без заголовка YAML.
func Content(path, versionLine string) (string, error) {
	full := strings.ReplaceAll(skillTemplate, "{{version_line}}", versionLine)
	switch filepath.Base(path) {
	case "SKILL.md":
		return full, nil
	case "githerd.md":
		body, err := ruleBody(full)
		if err != nil {
			return "", err
		}
		return body, nil
	default:
		return "", fmt.Errorf("unknown skill file %s", filepath.Base(path))
	}
}

// ruleBody возвращает текст ниже второго маркера ---, сохраняя перевод строки шаблона.
func ruleBody(full string) (string, error) {
	rest, ok := cutMarker(full)
	if !ok {
		return "", fmt.Errorf("skill template is missing front matter")
	}
	body, ok := cutMarker(rest)
	if !ok {
		return "", fmt.Errorf("skill template is missing front matter")
	}
	return body, nil
}

// cutMarker отрезает строку --- и её перевод строки.
// Маркер стоит в начале строки.
func cutMarker(s string) (string, bool) {
	i := strings.Index(s, "---")
	if i < 0 {
		return "", false
	}
	if i > 0 && s[i-1] != '\n' {
		return "", false
	}
	rest := s[i+len("---"):]
	switch {
	case strings.HasPrefix(rest, "\r\n"):
		return rest[len("\r\n"):], true
	case strings.HasPrefix(rest, "\n"):
		return rest[len("\n"):], true
	default:
		return "", false
	}
}
