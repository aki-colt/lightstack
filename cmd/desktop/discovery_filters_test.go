package main

import (
	"context"
	"slices"
	"testing"

	"github.com/aki-colt/lightstack/cmd/desktop/internal/mediafilter"
	"github.com/aki-colt/lightstack/internal/wire"

	"github.com/egoist/mygo/ui"
)

var taggedHits = []wire.Hit{
	{Title: "Cloud", Tags: "Sky", ImageID: "cloud", Year: 1994},
	{Title: "Zinc", Tags: "Blue, Metal", ImageID: "zinc"},
	{Title: "Amber", Tags: "Metal, Gold", ImageID: "amber", Year: 2000},
}

func TestDiscoveryOriginalIndex(t *testing.T) {
	items := catalogItems(taggedHits)
	for _, tc := range []struct {
		filter mediafilter.Filter
		want   []int
	}{
		{mediafilter.Filter{}, []int{0, 1, 2}},
		{mediafilter.Filter{Tag: "metal", Order: "title"}, []int{2, 1}},
		{mediafilter.Filter{Order: "-year"}, []int{2, 0, 1}},
		{mediafilter.Filter{Tag: "Gold"}, []int{2}},
		{mediafilter.Filter{Tag: "old"}, nil},
	} {
		got := tc.filter.Select(items).Indexes
		if !slices.Equal(got, tc.want) {
			t.Fatal(got, tc.want)
		}
	}
}

type tagAPI struct {
	artworkAPI
	searches int
}

func (a *tagAPI) Run(ctx context.Context, c wire.Command) (wire.Reply, error) {
	if c.Op == "sources.search" {
		a.searches++
		return wire.Reply{Results: []wire.SourceResult{{ID: "artic", Status: "ok", Page: 1, Hits: taggedHits}}}, nil
	}
	return a.artworkAPI.Run(ctx, c)
}

func TestFilteredPreview(t *testing.T) {
	a := &tagAPI{}
	x := &screen{api: a, instance: t.TempDir()}
	win := ui.NewTester(x.view, 375, 860)
	defer win.Close()
	wait, click := viewActions(t, x, win)
	input := func(label, value string) {
		t.Helper()
		if err := win.Focus(label); err != nil {
			t.Fatal(err)
		}
		win.Type(value)
		win.Frame()
	}
	click("发现")
	input("搜索关键词", "mineral")
	click("搜索")
	click("本页筛选和排序")
	input("本页标签", "Go")
	if !win.HasText("Cloud") || !win.HasText("Zinc") {
		t.Fatal("typing partial label collapsed the page")
	}
	win.Type("ld")
	win.Frame()
	wait("Amber")
	if win.HasText("Cloud") || win.HasText("Zinc") {
		t.Fatal("unfiltered results")
	}
	click("收起筛选")
	click("详情")
	click("预览图片")
	wait("无法显示此图像")
	click("资源库")
	click("发现")
	wait("搜索结果  ·  mineral")
	if a.searches != 1 || len(a.calls) != 1 || a.calls[0].HitIndex != 2 || a.calls[0].ImageID != "amber" {
		t.Fatal(a.searches, a.calls)
	}
}
