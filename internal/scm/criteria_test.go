package scm

import (
	"strings"
	"testing"

	"github.com/git-herder/git-herder/internal/resolved"
)

func TestParseTagAndAttr(t *testing.T) {
	t.Parallel()
	tag, err := ParseTag("Foo=NuLl")
	if err != nil || !tag.Absent || tag.Name != "Foo" {
		t.Fatalf("%+v %v", tag, err)
	}
	if _, err = ParseTag("=null"); err == nil {
		t.Fatal("empty name")
	}
	if _, err = ParseTag("a=b"); err == nil {
		t.Fatal("bad eq")
	}
	if _, err = ParseTag("a<b"); err == nil {
		t.Fatal("lt")
	}
	if _, err = ParseTag(""); err == nil {
		t.Fatal("empty")
	}
	ok, err := ParseTag("docs")
	if err != nil || ok.Absent || ok.Name != "docs" {
		t.Fatal(ok, err)
	}
	attr, err := ParseAttr("tier>=gold")
	if err != nil || attr.Key != "tier" || attr.Op != ">=" || attr.Value != "gold" {
		t.Fatalf("%+v %v", attr, err)
	}
	if _, err = ParseAttr("novalue"); err == nil {
		t.Fatal("no op")
	}
	if _, err = ParseAttr("=x"); err == nil {
		t.Fatal("empty key")
	}
	pairs, err := ParseSearch("q=org:acme sort=updated q=org:other")
	if err != nil || len(pairs) != 2 || pairs[0].Value != "org:other" {
		t.Fatalf("%+v %v", pairs, err)
	}
	if _, err = ParseSearch("   "); err == nil {
		t.Fatal("blank")
	}
	if _, err = ParseSearch("novalue"); err == nil {
		t.Fatal("token")
	}
}

func TestValidateShape(t *testing.T) {
	t.Parallel()
	c := Criteria{Search: true, Paths: []string{"a"}, SearchPairs: []SearchPair{{Key: "q", Value: "x"}}}
	if err := c.ValidateShape(resolved.UpstreamGitHub); err == nil {
		t.Fatal("conflict")
	}
	gh := Criteria{IncludeInactiveSet: true}
	if err := gh.ValidateShape(resolved.UpstreamGitHub); err == nil {
		t.Fatal("inactive")
	}
	badLim := Criteria{OnLimitSet: true, OnLimit: "nope"}
	if err := badLim.ValidateShape(resolved.UpstreamGitHub); err == nil {
		t.Fatal("limit")
	}
	def := Criteria{Names: []string{"ok"}}
	if err := def.ValidateShape(resolved.UpstreamGitHub); err != nil || def.OnLimit != "await" {
		t.Fatal(err, def.OnLimit)
	}
	badQP := Criteria{Paths: []string{"a*b"}}
	if err := badQP.ValidateShape(resolved.UpstreamGitHub); err == nil {
		t.Fatal("qp")
	}
	glLim := Criteria{OnLimitSet: true, OnLimit: "await"}
	if err := glLim.ValidateShape(resolved.UpstreamGitLab); err == nil {
		t.Fatal("gitlab limit")
	}
	search := Criteria{Search: true, SearchPairs: []SearchPair{{Key: "sort", Value: "x"}}}
	if err := search.ValidateShape(resolved.UpstreamGitHub); err == nil {
		t.Fatal("missing q")
	}
	glSearch := Criteria{Search: true, SearchPairs: []SearchPair{{Key: "search", Value: "x"}}}
	if err := glSearch.ValidateShape(resolved.UpstreamGitLab); err != nil {
		t.Fatal(err)
	}
	if glSearch.SearchPairs[len(glSearch.SearchPairs)-1].Value != "projects" {
		t.Fatalf("%+v", glSearch.SearchPairs)
	}
	badScope := Criteria{Search: true, SearchPairs: []SearchPair{{Key: "scope", Value: "issues"}}}
	if err := badScope.ValidateShape(resolved.UpstreamGitLab); err == nil {
		t.Fatal("scope")
	}
	var bare Criteria
	if err := bare.ValidateShape(resolved.UpstreamUnset); err == nil {
		t.Fatal("upstream")
	}
	onlyQT := Criteria{Tags: []TagFilter{{Name: "t"}}}
	withEq := Criteria{Attrs: []AttrFilter{{Key: "k", Op: "=", Value: "v"}}}
	if onlyQT.GitHubHasQueryFragment() || !withEq.GitHubHasQueryFragment() {
		t.Fatal("q fragments")
	}
	if !withEq.HasCriterion() || !withEq.GitHubHasQueryFragment() {
		t.Fatal("criterion")
	}
	onlyBranch := Criteria{Branches: []string{"main"}}
	if !onlyBranch.HasCriterion() || onlyBranch.GitHubHasQueryFragment() {
		t.Fatal("has-branch is a criterion and not a search fragment")
	}
	conflict := Criteria{Search: true, Branches: []string{"main"}, SearchPairs: []SearchPair{{Key: "q", Value: "x"}}}
	if err := conflict.ValidateShape(resolved.UpstreamGitHub); err == nil {
		t.Fatal("has-branch conflicts with scm-search")
	}
	onlyDiff := Criteria{Diff: &RefDiff{Source: "a", Target: "b", Mode: DiffDirect}}
	if !onlyDiff.HasCriterion() || onlyDiff.GitHubHasQueryFragment() {
		t.Fatal("has-diff is a criterion and not a search fragment")
	}
	diffConflict := Criteria{Search: true, Diff: onlyDiff.Diff, SearchPairs: []SearchPair{{Key: "q", Value: "x"}}}
	if err := diffConflict.ValidateShape(resolved.UpstreamGitHub); err == nil {
		t.Fatal("has-diff conflicts with scm-search")
	}
	if len(Criteria{Tags: []TagFilter{{Name: "a"}, {Name: "b", Absent: true}}}.PresenceTags()) != 1 {
		t.Fatal("presence")
	}
	if len(withEq.EqualAttrs()) != 1 {
		t.Fatal("equals")
	}
}

func TestParseBranchNames(t *testing.T) {
	t.Parallel()
	names, err := ParseBranchNames([]string{"  feature/foo-bar  ", "feature/foo-bar", "release/1.2", "a=b", "foo,bar"})
	if err != nil {
		t.Fatal(err)
	}
	if len(names) != 4 || names[0] != "feature/foo-bar" || names[1] != "release/1.2" || names[2] != "a=b" || names[3] != "foo,bar" {
		t.Fatalf("%#v", names)
	}
	if _, err = ParseBranchNames([]string{"main", "  "}); err == nil {
		t.Fatal("empty name")
	}
	if _, err = ParseBranchNames([]string{""}); err == nil {
		t.Fatal("blank")
	}
	empty, err := ParseBranchNames(nil)
	if err != nil || empty != nil {
		t.Fatalf("%#v %v", empty, err)
	}
	kept, err := ParseBranchNames([]string{" foo bar "})
	if err != nil || len(kept) != 1 || kept[0] != "foo bar" {
		t.Fatalf("%#v %v", kept, err)
	}
}

func TestParseRefDiff(t *testing.T) {
	t.Parallel()
	direct, err := ParseRefDiff("  release/1.2..main  ")
	if err != nil || direct.Source != "release/1.2" || direct.Target != "main" || direct.Mode != DiffDirect {
		t.Fatalf("%+v %v", direct, err)
	}
	commit, err := ParseRefDiff(" a ... b ")
	if err != nil || commit.Source != "a" || commit.Target != "b" || commit.Mode != DiffCommit {
		t.Fatalf("%+v %v", commit, err)
	}
	for _, raw := range []string{"", "main", "a..", "..b", "a....b", "a..b..c", "a...b...c", "a..b...c"} {
		if _, err = ParseRefDiff(raw); err == nil {
			t.Fatalf("accepted %q", raw)
		}
	}
}

func TestPublicSaaSHost(t *testing.T) {
	t.Parallel()
	if !PublicSaaSHost("https://gitlab.com/api/v4") || !PublicSaaSHost("github.com") {
		t.Fatal("expected public")
	}
	if PublicSaaSHost("https://api.github.com") || PublicSaaSHost("https://gitlab.example") {
		t.Fatal("not public")
	}
	if strings.TrimSpace("") != "" {
		t.Fatal("keep")
	}
}
