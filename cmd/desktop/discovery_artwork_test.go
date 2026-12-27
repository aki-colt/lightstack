package main

import (
	"bytes"
	"context"
	"errors"
	"image"
	"image/jpeg"
	"slices"
	"testing"
	"time"

	"github.com/aki-colt/lightstack/internal/wire"
	"github.com/egoist/mygo/ui"
)

func TestArtworkSelectionAndRetry(t *testing.T) {
	art := wire.Hit{ImageID: "image-id", Title: "Test"}
	d := discoveryResults(wire.Command{Sources: []string{"crossref", "artic"}, Query: "first query", Page: 2}, []wire.SourceResult{
		{ID: "crossref", Page: 2, Status: "ok", Hits: []wire.Hit{art}},
		{ID: "artic", Page: 2, Status: "ok", Hits: []wire.Hit{{Title: "missing"}, art}},
	})
	if _, ok := d.artwork(0); ok {
		t.Fatal("metadata source offered an image action")
	}
	d.active = 1
	for _, i := range []int{-1, 0, 2} {
		if _, ok := d.artwork(i); ok {
			t.Fatal("invalid image selection", i)
		}
	}
	c, ok := d.artwork(1)
	if !ok || c.Op != "artwork.preview" || c.ImageID != "image-id" || c.Page != 2 || c.HitIndex != 1 || c.Query != "first query" || !slices.Equal(c.Sources, []string{"artic"}) || c.Operation != "" || c.Destination != "" {
		t.Fatal(c)
	}
	downloads := artworkDownloads{}
	if _, err := downloads.prepare(c, "", ""); err == nil {
		t.Fatal("import without a destination")
	}
	c.FolderRevision = "one"
	first, err := downloads.prepare(c, "Gallery", "  参考 ")
	if err != nil || first.Operation == "" || first.Op != "downloads.add" || first.Destination != "Gallery" || first.Folder != "参考" || first.ImageID != c.ImageID || first.Page != 2 || first.HitIndex != 1 || first.JobTitle != art.Title {
		t.Fatal(first, err)
	}
	stale := c
	stale.FolderRevision = "two"
	if _, err := downloads.prepare(stale, "Gallery", "参考"); err == nil {
		t.Fatal("rebound pending import to another disk")
	}
	another := c
	another.Query = "different"
	another.Page = 1
	another.HitIndex = 0
	retry, err := downloads.prepare(another, "Gallery", "参考")
	if err != nil || first.Operation != retry.Operation || first.Page != retry.Page || first.Query != retry.Query || first.HitIndex != retry.HitIndex {
		t.Fatal(retry, err)
	}
	if _, err := downloads.prepare(c, "Other", "参考"); err == nil {
		t.Fatal("a pending receipt should not silently override a different destination")
	}
	downloads.accept(first, wire.Download{ID: "first", Status: "queued"})
	if _, err := downloads.prepare(c, "Gallery", "参考"); err == nil {
		t.Fatal("duplicate import")
	}
}

type artworkAPI struct {
	image   []byte
	calls   []wire.Command
	enabled bool
	target  string
}

func (a *artworkAPI) Run(_ context.Context, c wire.Command) (wire.Reply, error) {
	switch c.Op {
	case "library":
		r := wire.Reply{DiscoveryTitle: "发现", Providers: []wire.Provider{{ID: "artic", Label: "芝加哥艺术博物馆", Enabled: true}}}
		if a.target != "" {
			r.Destinations = []string{"Books", a.target}
		}
		r.DownloadsEnabled = a.enabled
		return r, nil
	case "sources.search":
		return wire.Reply{Results: []wire.SourceResult{{ID: "artic", Page: 1, Status: "ok", Hits: []wire.Hit{{Title: "画作", ImageID: "img"}}}}}, nil
	case "artwork.preview":
		a.calls = append(a.calls, c)
		return wire.Reply{Detail: wire.Detail{Picture: a.image}}, nil
	case "downloads.add":
		a.calls = append(a.calls, c)
		if len(a.calls) == 2 {
			return wire.Reply{}, errors.New("connection failed")
		}
		return wire.Reply{Job: &wire.Download{ID: "added", Status: "queued", Title: c.JobTitle}}, nil
	case "downloads.list":
		return wire.Reply{Downloads: []wire.Download{{ID: "added", Status: "queued", Title: "画作", Destination: a.target}}}, nil
	}
	return wire.Reply{}, errors.New("unsupported command")
}

func TestArtworkExplicitInteraction(t *testing.T) {
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, image.NewRGBA(image.Rect(0, 0, 10, 10)), nil); err != nil {
		t.Fatal(err)
	}
	api := &artworkAPI{image: buf.Bytes()}
	x := &screen{api: api, instance: t.TempDir()}
	win := ui.NewTester(x.view, 375, 810)
	defer win.Close()
	wait := func(label string) {
		t.Helper()
		deadline := time.Now().Add(2 * time.Second)
		for time.Now().Before(deadline) {
			win.Frame()
			if !x.busy && win.HasText(label) {
				return
			}
			time.Sleep(time.Millisecond)
		}
		t.Fatalf("missing %q in %v", label, win.Texts())
	}
	click := func(label string) {
		t.Helper()
		wait(label)
		if err := win.Click(label); err != nil {
			t.Fatalf("%v in %v", err, win.Texts())
		}
	}
	search := func() {
		click("发现")
		win.Frame()
		if e := win.Focus("搜索关键词"); e != nil {
			t.Fatal(e)
		}
		win.Type("clouds")
		click("搜索")
		click("详情")
		wait("预览图片")
	}
	search()
	if len(api.calls) != 0 || win.HasText("下载入库") {
		t.Fatal("unexpected action or import available without a destination")
	}
	click("预览图片")
	wait("收起预览")
	if len(api.calls) != 1 || api.calls[0].Op != "artwork.preview" {
		t.Fatal(api.calls)
	}
	api.target = "Gallery"
	win.Resize(960, 980)
	click("资源库")
	click("刷新")
	search()
	if win.HasText("下载入库") {
		t.Fatal("disabled queue offered an action")
	}
	api.enabled = true
	click("资源库")
	click("刷新")
	search()
	click("Gallery")
	win.Frame()
	if e := win.Focus("入库收藏夹"); e != nil {
		t.Fatal(e)
	}
	win.Type("Clouds")
	click("下载入库")
	wait("重试提交")
	click("收起")
	click("详情")
	click("重试提交")
	wait("查看下载任务")
	if len(api.calls) != 3 || api.calls[1].Operation == "" || api.calls[1].Operation != api.calls[2].Operation || api.calls[1].Destination != "Gallery" || api.calls[2].Destination != "Gallery" || api.calls[2].Folder != "Clouds" || api.calls[2].JobTitle != "画作" || win.HasText("下载入库") || win.HasText("已入库") {
		t.Fatal(api.calls)
	}
	click("收起")
	click("详情")
	wait("查看下载任务")
	if win.HasText("下载入库") {
		t.Fatal("lost queue receipt after collapsing")
	}
	click("查看下载任务")
	wait("排队中")
	if !win.HasText("画作") {
		t.Fatal("missing submitted title")
	}
}

func TestArtworkRetainsCollectionID(t *testing.T) {
	m := artworkDownloads{}
	c := wire.Command{ImageID: "same", CollectionID: "one"}
	if _, e := m.prepare(c, "target", ""); e != nil {
		t.Fatal(e)
	}
	c.CollectionID = "two"
	if _, e := m.prepare(c, "target", ""); e == nil {
		t.Fatal("changed the collection on retry")
	}
}
