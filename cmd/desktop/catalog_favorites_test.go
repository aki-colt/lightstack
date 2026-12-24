package main

import (
	"context"
	"testing"
	"time"

	"github.com/aki-colt/lightstack/internal/wire"
	"github.com/egoist/mygo/ui"
)

type onlineTest struct{ saved wire.Command }

func (a *onlineTest) Run(_ context.Context, c wire.Command) (wire.Reply, error) {
	const detail = "https://www.artic.edu/artworks/16568"
	switch c.Op {
	case "sources.search":
		return wire.Reply{Results: []wire.SourceResult{{Status: "ok", Page: 1, ID: "artic", Hits: []wire.Hit{{Title: "Different", Tags: "Ceramics"}, {Title: "Other"}, {Title: "Water Lilies", URL: detail, Tags: "Painting"}}}}}, nil
	case "sources.favorite":
		a.saved = c
		return wire.Reply{}, nil
	}
	r := wire.Reply{CatalogFavoritesEnabled: true, DiscoveryTitle: "发现", Providers: []wire.Provider{{ID: "artic", Label: "Museum", Enabled: true}}}
	if a.saved.Item == detail {
		r.Links = []wire.Item{{ID: "link:test", Title: "Water Lilies", Kind: "online", ExternalURL: detail}}
		r.Memberships = []wire.Membership{{ID: "edge", Item: "link:test", Folder: a.saved.Folder}}
	}
	return r, nil
}

func TestSaveOnlineWithoutDownload(t *testing.T) {
	a := &onlineTest{}
	x := &screen{api: a, instance: t.TempDir()}
	win := ui.NewTester(x.view, 415, 920)
	defer win.Close()
	wait := func(label string) {
		t.Helper()
		for end := time.Now().Add(2 * time.Second); time.Now().Before(end); {
			win.Frame()
			if !x.busy && win.HasText(label) {
				return
			}
			time.Sleep(time.Millisecond)
		}
		t.Fatalf("missing %s %v", label, win.Texts())
	}
	click := func(label string) {
		t.Helper()
		wait(label)
		if err := win.Click(label); err != nil {
			t.Fatal(err)
		}
		win.Frame()
	}
	click("发现")
	if err := win.Focus("搜索关键词"); err != nil {
		t.Fatal(err)
	}
	win.Type("Monet")
	click("搜索")
	click("本页筛选和排序")
	if err := win.Focus("本页标签"); err != nil {
		t.Fatal(err)
	}
	win.Type("Painting")
	win.Frame()
	click("收起筛选")
	click("详情")
	click("收藏原站条目")
	click("保存收藏")
	wait("已保存到「喜欢」")
	if a.saved.Query != "Monet" || a.saved.Page != 1 || a.saved.HitIndex != 2 || a.saved.Folder != "喜欢" {
		t.Fatal(a.saved)
	}
	click("收藏夹")
	wait("Water Lilies")
	if win.HasText("播放") || !win.HasText("打开原站详情") {
		t.Fatal(win.Texts())
	}
}
