package main

import (
	"errors"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/aki-colt/lightstack/internal/wire"
)

const discoveryTab = "host.discovery"

func hasDiscovery(r wire.Reply) bool {
	return len(r.Providers) > 0 && strings.TrimSpace(r.DiscoveryTitle) != ""
}

func discoveryLabel(title string) string {
	title = strings.TrimSpace(title)
	switch title {
	case "资源库", "原始目录", "收藏夹", "设置", "上传", "刷新", "退出", "下载任务":
		return title + "（发现）"
	}
	return title
}

func sourceSettings(r wire.Reply, id string, enabled bool) wire.Command {
	c := wire.Command{Op: "sources.set", Revision: r.SourceRevision}
	for _, p := range r.Providers {
		on := p.Enabled
		if id == "" || id == p.ID {
			on = enabled
		}
		if on {
			c.Sources = append(c.Sources, p.ID)
		}
	}
	return c
}

func discoverySearch(providers []wire.Provider, query string, selected map[string]bool) (wire.Command, error) {
	q := strings.TrimSpace(query)
	if q == "" || utf8.RuneCountInString(q) > 120 {
		return wire.Command{}, errors.New("请输入 1 至 120 字的关键词")
	}
	c := wire.Command{Op: "sources.search", Query: q, Page: 1}
	// Send the visible selection explicitly. A newly enabled provider in
	// another window must not receive the query without the user's consent.
	for _, p := range providers {
		if p.Enabled && (selected == nil || selected[p.ID]) {
			c.Sources = append(c.Sources, p.ID)
		}
	}
	if len(c.Sources) == 0 {
		return wire.Command{}, errors.New("请至少选择一个来源")
	}
	return c, nil
}

type sourcePage struct {
	wire.SourceResult
	failure string
	retry   int
}

type discoveryState struct {
	query  string
	rows   []sourcePage
	active int
}

func discoveryResults(c wire.Command, results []wire.SourceResult) *discoveryState {
	state := &discoveryState{query: c.Query}
	for _, id := range c.Sources {
		state.rows = append(state.rows, sourcePage{SourceResult: wire.SourceResult{ID: id}})
	}
	state.merge(c, results)
	for i, row := range state.rows {
		if len(row.Hits) > 0 {
			state.active = i
			break
		}
	}
	return state
}

func (d *discoveryState) request(page int) wire.Command {
	return wire.Command{Op: "sources.search", Query: d.query, Sources: []string{d.rows[d.active].ID}, Page: page}
}

// Keep the last good page visible when a later page fails. Retry only
// the failed source and use the submitted query, not edits in the input.
func (d *discoveryState) merge(c wire.Command, results []wire.SourceResult) {
	for i := range d.rows {
		row := &d.rows[i]
		if !slices.Contains(c.Sources, row.ID) {
			continue
		}
		row.failure, row.retry = "unavailable", c.Page
		for _, result := range results {
			if result.ID != row.ID {
				continue
			}
			if result.Status == "ok" && result.Page == c.Page {
				*row = sourcePage{SourceResult: result}
			} else if result.Status != "" && result.Status != "ok" {
				row.failure = result.Status
			}
			break
		}
	}
}
