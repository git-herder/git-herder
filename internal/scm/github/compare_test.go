package github

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/git-herder/git-herder/internal/scm"
	"github.com/git-herder/git-herder/internal/scm/card"
	scmhttp "github.com/git-herder/git-herder/internal/scm/http"
)

func TestCompareEnricher(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.RawQuery != "" {
			t.Errorf("query %s", r.URL.RawQuery)
		}
		path := r.URL.EscapedPath()
		switch {
		case strings.Contains(path, "feature%2Ffoo...main"):
			_, _ = w.Write([]byte(`{"status":"diverged","commits":[],"files":[]}`))
		case strings.HasSuffix(path, "/compare/same...same"):
			_, _ = w.Write([]byte(`{"status":"identical"}`))
		case strings.HasSuffix(path, "/compare/missing...main"):
			http.NotFound(w, r)
		case strings.HasSuffix(path, "/compare/bad...main"):
			w.WriteHeader(http.StatusInternalServerError)
		case strings.HasSuffix(path, "/compare/array...main"):
			_, _ = w.Write([]byte(`[]`))
		case strings.HasSuffix(path, "/compare/nostatus...main"):
			_, _ = w.Write([]byte(`{"commits":[]}`))
		default:
			t.Errorf("path %s", path)
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()
	tr := scmhttp.NewTransport(srv.Client(), "tok")
	diff := scm.RefDiff{Source: "feature/foo", Target: "main", Mode: scm.DiffDirect}
	job := NewCompareEnricher(tr, srv.URL, diff)
	if job.ID() != "hasDiff" {
		t.Fatal(job.ID())
	}
	c := card.Card{UID: card.TextUID("acme/demo"), HasDiff: false}
	if err := job.Apply(context.Background(), &c); err != nil || !c.HasDiff {
		t.Fatalf("diverged err=%v has=%v", err, c.HasDiff)
	}
	same := card.Card{UID: card.TextUID("acme/demo"), HasDiff: true}
	if err := NewCompareEnricher(tr, srv.URL, scm.RefDiff{Source: "same", Target: "same", Mode: scm.DiffCommit}).Apply(context.Background(), &same); err != nil || same.HasDiff {
		t.Fatalf("identical err=%v has=%v", err, same.HasDiff)
	}
	missing := card.Card{UID: card.TextUID("acme/demo"), HasDiff: true}
	if err := NewCompareEnricher(tr, srv.URL, scm.RefDiff{Source: "missing", Target: "main"}).Apply(context.Background(), &missing); err != nil || missing.HasDiff {
		t.Fatalf("404 err=%v has=%v", err, missing.HasDiff)
	}
	stale := card.Card{UID: card.TextUID("acme/demo"), HasDiff: true}
	if err := NewCompareEnricher(tr, srv.URL, scm.RefDiff{Source: "bad", Target: "main"}).Apply(context.Background(), &stale); err == nil || !stale.HasDiff {
		t.Fatalf("500 err=%v has=%v", err, stale.HasDiff)
	}
	if err := NewCompareEnricher(tr, srv.URL, scm.RefDiff{Source: "array", Target: "main"}).Apply(context.Background(), &stale); err == nil {
		t.Fatal("array body")
	}
	if err := NewCompareEnricher(tr, srv.URL, scm.RefDiff{Source: "nostatus", Target: "main"}).Apply(context.Background(), &stale); err == nil {
		t.Fatal("missing status")
	}
	broken := card.Card{UID: card.TextUID("noseparator")}
	if err := NewCompareEnricher(tr, srv.URL, diff).Apply(context.Background(), &broken); err == nil {
		t.Fatal("broken uid")
	}
}
