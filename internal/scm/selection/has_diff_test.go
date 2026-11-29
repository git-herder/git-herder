package selection

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/git-herder/git-herder/internal/resolved"
	"github.com/git-herder/git-herder/internal/scm"
	"github.com/git-herder/git-herder/internal/scm/conn"
	"github.com/git-herder/git-herder/internal/scm/factory"
)

func TestRunHasDiffEarlyAndLate(t *testing.T) {
	var hits []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.Contains(r.URL.Path, "/repository/compare") {
			hits = append(hits, r.URL.Path)
			if r.URL.Query().Get("straight") != "false" {
				t.Errorf("straight %s", r.URL.RawQuery)
			}
			if strings.Contains(r.URL.Path, "/projects/2/") {
				http.NotFound(w, r)
				return
			}
			_, _ = w.Write([]byte(`{"compare_same_ref":false}`))
			return
		}
		w.Header().Set("X-Total-Pages", "1")
		_, _ = w.Write([]byte(`[
			{"id":1,"name":"keep","path_with_namespace":"g/keep","web_url":"https://gitlab.example/g/keep"},
			{"id":2,"name":"drop","path_with_namespace":"g/drop","web_url":"https://gitlab.example/g/drop"},
			{"id":3,"name":"other","path_with_namespace":"g/other","web_url":"https://gitlab.example/g/other"}
		]`))
	}))
	defer srv.Close()
	f := factory.NewClientFactoryWithClient(srv.Client())
	cfg := conn.Config{Upstream: resolved.UpstreamGitLab, Host: srv.URL, Token: "t", SelectionScope: resolved.SelectionScopeAll, IncludeInactive: true}
	crit := scm.Criteria{
		Names: []string{"keep|drop"},
		Diff:  &scm.RefDiff{Source: "test", Target: "master", Mode: scm.DiffCommit},
	}
	cards, failed, err := Run(context.Background(), f, cfg, crit, Options{Retries: 0, OnError: resolved.OnErrorAbort, Meter: NopMeter{}})
	if err != nil || failed {
		t.Fatalf("cards=%d failed=%v err=%v", len(cards), failed, err)
	}
	if len(cards) != 1 || cards[0].Name != "keep" || !cards[0].HasDiff {
		t.Fatalf("%+v", cards)
	}
	if len(hits) != 2 {
		t.Fatalf("early filter should skip other, hits %#v", hits)
	}
}
