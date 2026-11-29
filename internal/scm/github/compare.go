package github

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"strings"

	"github.com/git-herder/git-herder/internal/diag/logging"
	"github.com/git-herder/git-herder/internal/scm"
	"github.com/git-herder/git-herder/internal/scm/card"
	scmhttp "github.com/git-herder/git-herder/internal/scm/http"
)

// CompareEnricher проверяет пару --has-diff через GET …/compare/{base}...{head}.
type CompareEnricher struct {
	transport *scmhttp.Transport
	baseURL   string
	diff      scm.RefDiff
}

// NewCompareEnricher создаёт задание обогащения hasDiff.
func NewCompareEnricher(transport *scmhttp.Transport, baseURL string, diff scm.RefDiff) *CompareEnricher {
	return &CompareEnricher{transport: transport, baseURL: baseURL, diff: diff}
}

func (e *CompareEnricher) ID() string { return "hasDiff" }

func (e *CompareEnricher) Apply(ctx context.Context, c *card.Card) (err error) {
	fullName := ""
	if c != nil {
		fullName = c.FullName()
	}
	leave := logging.Enter("ctx", ctx, "id", e.ID(), "fullName", fullName, "source", e.diff.Source, "target", e.diff.Target)
	defer func() { leave("err", err) }()
	owner, repo, ok := strings.Cut(c.UID.String(), "/")
	if !ok || owner == "" || repo == "" {
		return errBrokenUID(c.UID.String())
	}
	basehead := url.PathEscape(e.diff.Source) + "..." + url.PathEscape(e.diff.Target)
	path := "/repos/" + url.PathEscape(owner) + "/" + url.PathEscape(repo) + "/compare/" + basehead
	resp, err := e.transport.Get(ctx, e.baseURL, path, nil)
	if err != nil {
		return err
	}
	switch resp.Status {
	case 200:
		has, err := compareHasDiff(resp.Body)
		if err != nil {
			return err
		}
		c.SetHasDiff(has)
		return nil
	case 404:
		c.SetHasDiff(false)
		return nil
	default:
		return &scm.HTTPError{Status: resp.Status, What: "github compare"}
	}
}

func compareHasDiff(body []byte) (bool, error) {
	trim := bytes.TrimSpace(body)
	if len(trim) == 0 || trim[0] != '{' {
		return false, fmt.Errorf("compare response is not an object")
	}
	var obj struct {
		Status string `json:"status"`
	}
	if err := json.Unmarshal(trim, &obj); err != nil {
		return false, err
	}
	switch obj.Status {
	case "identical":
		return false, nil
	case "ahead", "behind", "diverged":
		return true, nil
	default:
		return false, fmt.Errorf("compare response status %q", obj.Status)
	}
}
