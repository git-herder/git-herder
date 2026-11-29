package gitlab

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/git-herder/git-herder/internal/scm"
	"github.com/git-herder/git-herder/internal/scm/card"
	scmhttp "github.com/git-herder/git-herder/internal/scm/http"
)

func TestCompareEnricher(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		if q.Get("from") == "" || q.Get("to") == "" || (q.Get("straight") != "true" && q.Get("straight") != "false") {
			t.Errorf("query %s", r.URL.RawQuery)
		}
		if q.Get("from_project_id") != "" || q.Get("unidiff") != "" {
			t.Errorf("extra query %s", r.URL.RawQuery)
		}
		switch q.Get("from") + ">" + q.Get("to") + ">" + q.Get("straight") {
		case "feature/foo>main>false":
			_, _ = w.Write([]byte(`{"compare_same_ref":false,"compare_timeout":true,"diffs":[]}`))
		case "main>main>false":
			_, _ = w.Write([]byte(`{"compare_same_ref":true,"diffs":[]}`))
		case "gone>main>false":
			http.NotFound(w, r)
		case "nofield>main>false":
			_, _ = w.Write([]byte(`{"diffs":[]}`))
		case "files>main>true":
			_, _ = w.Write([]byte(`{"diffs":[{"new_path":"a"}],"compare_timeout":true}`))
		case "empty>main>true":
			_, _ = w.Write([]byte(`{"diffs":[],"compare_timeout":false}`))
		case "slow>main>true":
			_, _ = w.Write([]byte(`{"diffs":[],"compare_timeout":true}`))
		case "bad>main>true":
			w.WriteHeader(http.StatusBadGateway)
		case "array>main>true":
			_, _ = w.Write([]byte(`[]`))
		default:
			t.Errorf("query %s", r.URL.RawQuery)
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()
	tr := scmhttp.NewTransport(srv.Client(), "tok")
	apply := func(diff scm.RefDiff, start bool) (card.Card, error) {
		c := card.Card{UID: card.NumberUID(7), HasDiff: start}
		err := NewCompareEnricher(tr, srv.URL, diff).Apply(context.Background(), &c)
		return c, err
	}
	if NewCompareEnricher(tr, srv.URL, scm.RefDiff{}).ID() != "hasDiff" {
		t.Fatal("id")
	}
	got, err := apply(scm.RefDiff{Source: "feature/foo", Target: "main", Mode: scm.DiffCommit}, false)
	if err != nil || !got.HasDiff {
		t.Fatalf("not same commit err=%v has=%v", err, got.HasDiff)
	}
	got, err = apply(scm.RefDiff{Source: "main", Target: "main", Mode: scm.DiffCommit}, true)
	if err != nil || got.HasDiff {
		t.Fatalf("same ref err=%v has=%v", err, got.HasDiff)
	}
	got, err = apply(scm.RefDiff{Source: "gone", Target: "main", Mode: scm.DiffCommit}, true)
	if err != nil || got.HasDiff {
		t.Fatalf("404 err=%v has=%v", err, got.HasDiff)
	}
	got, err = apply(scm.RefDiff{Source: "nofield", Target: "main", Mode: scm.DiffCommit}, true)
	if err == nil || !got.HasDiff {
		t.Fatalf("missing field err=%v has=%v", err, got.HasDiff)
	}
	got, err = apply(scm.RefDiff{Source: "files", Target: "main", Mode: scm.DiffDirect}, false)
	if err != nil || !got.HasDiff {
		t.Fatalf("diffs err=%v has=%v", err, got.HasDiff)
	}
	got, err = apply(scm.RefDiff{Source: "empty", Target: "main", Mode: scm.DiffDirect}, true)
	if err != nil || got.HasDiff {
		t.Fatalf("empty diffs err=%v has=%v", err, got.HasDiff)
	}
	got, err = apply(scm.RefDiff{Source: "slow", Target: "main", Mode: scm.DiffDirect}, true)
	if err == nil || !got.HasDiff {
		t.Fatalf("timeout err=%v has=%v", err, got.HasDiff)
	}
	got, err = apply(scm.RefDiff{Source: "bad", Target: "main", Mode: scm.DiffDirect}, true)
	if err == nil || !got.HasDiff {
		t.Fatalf("502 err=%v has=%v", err, got.HasDiff)
	}
	if _, err = apply(scm.RefDiff{Source: "array", Target: "main", Mode: scm.DiffDirect}, true); err == nil {
		t.Fatal("array body")
	}
	text := card.Card{UID: card.TextUID("acme/demo"), HasDiff: true}
	if err := NewCompareEnricher(tr, srv.URL, scm.RefDiff{Source: "a", Target: "b", Mode: scm.DiffCommit}).Apply(context.Background(), &text); err == nil || !text.HasDiff {
		t.Fatalf("uid err=%v has=%v", err, text.HasDiff)
	}
}
