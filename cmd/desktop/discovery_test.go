package main

import (
	"slices"
	"strings"
	"testing"

	"github.com/aki-colt/lightstack/internal/wire"
)

func TestDiscoveryContributionAndConsent(t *testing.T) {
	r := wire.Reply{DiscoveryTitle: "发现", SourceRevision: "v1"}
	if discoveryLabel("下载任务") == "下载任务" || discoveryLabel(" 设置 ") == "设置" || discoveryLabel("目录") != "目录" {
		t.Fatal("manifest title collision")
	}
	if hasDiscovery(r) {
		t.Fatal("no approved providers")
	}
	r.Providers = []wire.Provider{{ID: "one"}, {ID: "two", Enabled: true}, {ID: "three", Enabled: true}}
	if !hasDiscovery(r) {
		t.Fatal("approved page missing")
	}
	r.DiscoveryTitle = ""
	if hasDiscovery(r) {
		t.Fatal("host page disabled")
	}
	if got := sourceSettings(r, "one", true); got.Op != "sources.set" || got.Revision != "v1" || !slices.Equal(got.Sources, []string{"one", "two", "three"}) {
		t.Fatal(got)
	}
	if got := sourceSettings(r, "two", false); !slices.Equal(got.Sources, []string{"three"}) {
		t.Fatal(got)
	}
	if got := sourceSettings(r, "", false); len(got.Sources) != 0 || got.Revision != "v1" {
		t.Fatal(got)
	}
	if got := sourceSettings(r, "", true); !slices.Equal(got.Sources, []string{"one", "two", "three"}) {
		t.Fatal(got)
	}
	if _, err := discoverySearch(r.Providers, " 中文 ", map[string]bool{"one": true}); err == nil {
		t.Fatal("an empty selection would silently search every source")
	}
	if _, err := discoverySearch(r.Providers, "  ", nil); err == nil {
		t.Fatal("empty search")
	}
	if _, err := discoverySearch(r.Providers, strings.Repeat("书", 120), nil); err != nil {
		t.Fatal("120-rune query refused")
	}
	if _, err := discoverySearch(r.Providers, strings.Repeat("书", 121), nil); err == nil {
		t.Fatal("overlong search")
	}
	if got, err := discoverySearch(r.Providers, " 中文 ", nil); err != nil || got.Query != "中文" || got.Page != 1 || got.Op != "sources.search" || !slices.Equal(got.Sources, []string{"two", "three"}) {
		t.Fatal(got, err)
	}
	if got, err := discoverySearch(r.Providers, "book", map[string]bool{"three": true, "one": true}); err != nil || !slices.Equal(got.Sources, []string{"three"}) {
		t.Fatal(got, err)
	}
}

func TestDiscoveryKeepsIndependentPagesAndFailures(t *testing.T) {
	request := wire.Command{Op: "sources.search", Query: "中文", Sources: []string{"one", "two"}, Page: 1}
	hit := wire.Hit{Title: "第一册"}
	state := discoveryResults(request, []wire.SourceResult{
		{ID: "two", Status: "ok", Page: 1, Hits: []wire.Hit{hit}, More: true},
		{ID: "unexpected", Status: "ok", Page: 1},
		{ID: "one", Status: "timeout", Page: 1},
	})
	if len(state.rows) != 2 || state.active != 1 || state.rows[0].failure != "timeout" {
		t.Fatal(state)
	}
	next := state.request(2)
	if !slices.Equal(next.Sources, []string{"two"}) || next.Page != 2 || next.Query != "中文" {
		t.Fatal(next)
	}
	state.merge(next, []wire.SourceResult{{ID: "one", Status: "ok", Page: 2}})
	if state.rows[1].failure != "unavailable" || state.rows[1].retry != 2 || state.rows[1].Hits[0] != hit || state.rows[0].failure != "timeout" {
		t.Fatal(state)
	}
	state.merge(next, []wire.SourceResult{{ID: "two", Status: "ok", Page: 2, Hits: []wire.Hit{{Title: "第二册"}}}})
	if state.rows[1].Page != 2 || state.rows[1].failure != "" || state.rows[1].More {
		t.Fatal(state)
	}
	state.active = 0
	state.merge(state.request(1), []wire.SourceResult{{ID: "one", Status: "ok", Page: 1}})
	if state.rows[0].failure != "" || len(state.rows[0].Hits) != 0 || state.rows[1].Page != 2 {
		t.Fatal(state)
	}
}
