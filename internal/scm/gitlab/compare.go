package gitlab

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"strconv"

	"github.com/git-herder/git-herder/internal/diag/logging"
	"github.com/git-herder/git-herder/internal/scm"
	"github.com/git-herder/git-herder/internal/scm/card"
	scmhttp "github.com/git-herder/git-herder/internal/scm/http"
)

// CompareEnricher проверяет пару --has-diff через GET …/repository/compare.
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
	leave := logging.Enter("ctx", ctx, "id", e.ID(), "fullName", fullName, "source", e.diff.Source, "target", e.diff.Target, "mode", e.diff.Mode)
	defer func() { leave("err", err) }()
	id, ok := c.UID.Number()
	if !ok {
		return &scm.HTTPError{Status: 0, What: "gitlab compare: uid is not numeric"}
	}
	q := url.Values{}
	q.Set("from", e.diff.Source)
	q.Set("to", e.diff.Target)
	if e.diff.Mode == scm.DiffDirect {
		q.Set("straight", "true")
	} else {
		q.Set("straight", "false")
	}
	path := apiV4 + "/projects/" + strconv.FormatInt(id, 10) + "/repository/compare"
	resp, err := e.transport.Get(ctx, e.baseURL, path, q)
	if err != nil {
		return err
	}
	switch resp.Status {
	case 200:
		has, err := compareHasDiff(resp.Body, e.diff.Mode)
		if err != nil {
			return err
		}
		c.SetHasDiff(has)
		return nil
	case 404:
		c.SetHasDiff(false)
		return nil
	default:
		return &scm.HTTPError{Status: resp.Status, What: "gitlab compare"}
	}
}

func compareHasDiff(body []byte, mode scm.DiffMode) (bool, error) {
	trim := bytes.TrimSpace(body)
	if len(trim) == 0 || trim[0] != '{' {
		return false, fmt.Errorf("compare response is not an object")
	}
	var obj struct {
		CompareSameRef *bool           `json:"compare_same_ref"`
		CompareTimeout *bool           `json:"compare_timeout"`
		Diffs          json.RawMessage `json:"diffs"`
	}
	if err := json.Unmarshal(trim, &obj); err != nil {
		return false, err
	}
	if mode == scm.DiffDirect {
		if len(obj.Diffs) == 0 || obj.Diffs[0] != '[' {
			return false, fmt.Errorf("compare response diffs is not an array")
		}
		var diffs []json.RawMessage
		if err := json.Unmarshal(obj.Diffs, &diffs); err != nil {
			return false, err
		}
		if len(diffs) > 0 {
			return true, nil
		}
		if obj.CompareTimeout != nil && *obj.CompareTimeout {
			return false, fmt.Errorf("compare response timed out with empty diffs")
		}
		return false, nil
	}
	if obj.CompareSameRef == nil {
		return false, fmt.Errorf("compare response missing compare_same_ref")
	}
	return !*obj.CompareSameRef, nil
}
