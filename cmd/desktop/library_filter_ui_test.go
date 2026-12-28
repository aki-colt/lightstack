package main

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/aki-colt/lightstack/cmd/desktop/internal/mediafilter"
	"github.com/aki-colt/lightstack/internal/wire"

	"github.com/egoist/mygo/ui"
)

type libraryFilterAPI struct{ calls int }

func (a *libraryFilterAPI) Run(_ context.Context, c wire.Command) (wire.Reply, error) {
	a.calls++
	if c.Op != "library" {
		return wire.Reply{}, fmt.Errorf("unexpected request %q", c.Op)
	}
	r := wire.Reply{Memberships: []wire.Membership{{Folder: "保留", Item: "0"}}}
	for i := 0; i <= mediafilter.PageSize; i++ {
		r.Items = append(r.Items, wire.Item{ID: fmt.Sprint(i), Title: fmt.Sprintf("Title-%02d", i), Kind: "book", Deferred: i == 0})
	}
	r.Items = append(r.Items, wire.Item{ID: "last", Title: "Landscape", Alias: "Painting", Author: "Yun", Kind: "image", Tags: "Blue Sky,Water", Year: 1987})
	return r, nil
}

func TestLibraryFiltersThroughSharedView(t *testing.T) {
	a := &libraryFilterAPI{}
	x := &screen{api: a, instance: t.TempDir()}
	win := ui.NewTester(x.view, 375, 810)
	defer win.Close()
	deadline := time.Now().Add(2 * time.Second)
	for !win.HasText("筛选和排序") && time.Now().Before(deadline) {
		win.Frame()
		time.Sleep(time.Millisecond)
	}
	click := func(s string) {
		t.Helper()
		if err := win.Click(s); err != nil {
			t.Fatalf("%v in %v", err, win.Texts())
		}
		win.Frame()
	}
	typeIn := func(label, text string) {
		t.Helper()
		if err := win.Focus(label); err != nil {
			t.Fatal(err)
		}
		win.Type(text)
		win.Frame()
	}
	if win.HasText("全部类型") || win.HasText("Landscape") {
		t.Fatal(win.Texts())
	}
	click("下一页")
	if !win.HasText("Landscape") || win.HasText("Title-00") {
		t.Fatal(win.Texts())
	}
	typeIn("搜索作品", "painting yun")
	if !win.HasText("Landscape") || !win.HasText("部分作品") || win.HasText("上一页") {
		t.Fatal(win.Texts())
	}
	click("筛选和排序")
	click("全部类型")
	click("单图")
	if win.HasText("部分作品") {
		t.Fatal("unrelated deferred book")
	}
	click("默认顺序")
	click("年份降序")
	typeIn("精确标签", "sky")
	if !win.HasText("没有匹配") {
		t.Fatal(win.Texts())
	}
	click("Blue Sky")
	if !win.HasText("Landscape") || win.HasText("没有匹配") {
		t.Fatal("tag suggestion did not select a whole label", win.Texts())
	}
	click("收起筛选")
	if !win.HasText("标签「Blue Sky」") || !win.HasText("年份降序") {
		t.Fatal("hidden filters have no summary", win.Texts())
	}
	click("收藏夹")
	if !win.HasText("Title-00") {
		t.Fatal("favorites inherited library filters")
	}
	click("资源库")
	click("清除筛选")
	if !win.HasText("Title-00") || win.HasText("Landscape") || a.calls != 1 {
		t.Fatal(a.calls, win.Texts())
	}
	win.Resize(960, 740)
	win.SetDark(true)
	click("筛选和排序")
	click("默认顺序")
	click("标题升序")
	if !win.HasText("Landscape") {
		t.Fatal("sorted first page", win.Texts())
	}
}

func TestLibraryLargeSnapshotBoundsRows(t *testing.T) {
	x := &screen{data: wire.Reply{Items: make([]wire.Item, 50000)}}
	for i := range x.data.Items {
		x.data.Items[i] = wire.Item{Title: "Repeated title", Kind: "book"}
	}
	x.data.Items[len(x.data.Items)-1].Author = "Only match"
	win := ui.NewTester(func() {
		ui.Column().Style(full).Children(func() { x.libraryResults(newLibraryControls()) })
	}, 960, 740)
	defer win.Close()
	win.Frame()
	count := func() int {
		n := 0
		for _, text := range win.Texts() {
			if text == "Repeated title" {
				n++
			}
		}
		return n
	}
	if n := count(); n != mediafilter.PageSize {
		t.Fatalf("constructed %d titles", n)
	}
	if err := win.Focus("搜索作品"); err != nil {
		t.Fatal(err)
	}
	win.Type("only")
	win.Frame()
	if n := count(); n != 1 {
		t.Fatalf("found %d rows", n)
	}
}
