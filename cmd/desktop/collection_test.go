package main

import (
	"context"
	"slices"
	"testing"

	"github.com/aki-colt/lightstack/internal/wire"
	"github.com/egoist/mygo/ui"
)

func TestCollectionPathsAndChoices(t *testing.T) {
	folders := []wire.CollectionFolder{
		{Name: "B", Parents: []string{""}},
		{Name: "A", Parents: []string{""}},
		{Name: "C", Parents: []string{"A", "B"}},
		{Name: "D", Parents: []string{"C"}},
		{Name: "E", Parents: []string{""}},
	}
	index := indexCollections(folders)
	if !slices.Equal(index.children[""], []string{"A", "B", "E"}) {
		t.Fatal(index.children)
	}
	if !slices.Equal(index.trail([]string{"B", "C", "D"}), []string{"B", "C", "D"}) {
		t.Fatal("multi-parent navigation")
	}
	if !slices.Equal(index.trail([]string{"B", "C", "E"}), []string{"B", "C"}) {
		t.Fatal("invalid path after edit")
	}
	if !slices.Equal(index.linkOptions("D"), []string{"E"}) {
		t.Fatal(index.linkOptions("D"))
	}
	if !slices.Equal(index.moveOptions("C"), []string{"", "E"}) {
		t.Fatal(index.moveOptions("C"))
	}
	if !slices.Equal(index.moveOptions("A"), []string{"B", "E"}) {
		t.Fatal(index.moveOptions("A"))
	}
}

type collectionViewTest struct {
	add      wire.Command
	snapshot wire.Reply
	edits    []wire.CollectionEdit
}

func (b *collectionViewTest) Run(_ context.Context, c wire.Command) (wire.Reply, error) {
	if c.Op == "add" {
		b.add = c
	}
	if c.Op == "collections.edit" {
		b.edits = append(b.edits, c.Collection)
		switch c.Collection.Action {
		case "create":
			next := *b.snapshot.Collections
			next.Folders = append(slices.Clone(next.Folders), wire.CollectionFolder{Name: c.Collection.Name, Parents: []string{c.Collection.Parent}})
			next.Revision += "x"
			b.snapshot.Collections = &next
		case "unlinkItem":
			b.snapshot.Memberships = nil
		}
	}
	return b.snapshot, nil
}

func TestCollectionAddRevision(t *testing.T) {
	b := &collectionViewTest{snapshot: wire.Reply{
		Collections: &wire.Collections{Revision: "revision", Folders: []wire.CollectionFolder{{Name: "Shelf", Parents: []string{""}}}},
		Items:       []wire.Item{{ID: "book", Title: "Book", Kind: "book"}},
	}}
	x := &screen{api: b, instance: t.TempDir()}
	win := ui.NewTester(x.view, 960, 760)
	defer win.Close()
	wait, click := viewActions(t, x, win)
	click("更多")
	click("收藏")
	click("保存")
	wait("Book")
	if b.add.Revision != "revision" || b.add.Folder != "Shelf" || b.add.Item != "book" {
		t.Fatal("missing current selection revision", b.add)
	}
}

func TestCollectionView(t *testing.T) {
	b := &collectionViewTest{snapshot: wire.Reply{Collections: &wire.Collections{Revision: "current"}}}
	x := &screen{api: b, instance: t.TempDir()}
	win := ui.NewTester(x.view, 375, 860)
	defer win.Close()
	wait, click := viewActions(t, x, win)
	click("收藏夹")
	create := func(name string) {
		t.Helper()
		click("新建收藏夹")
		if err := win.Focus("收藏夹名称"); err != nil {
			t.Fatal(err)
		}
		win.Type(name)
		win.Frame()
		click("确认新建")
		wait(name)
	}
	create("Archive")
	click("Archive")
	create("History")
	if len(b.edits) != 2 || b.edits[1].Parent != "Archive" || b.edits[1].Revision != "currentx" {
		t.Fatal(b.edits)
	}
	if err := win.RightClick("History"); err != nil {
		t.Fatal(err)
	}
	win.Frame()
	click("删除空夹")
	click("取消")
	if len(b.edits) != 2 {
		t.Fatal("cancel sent mutation")
	}
	click("History")
	click("Archive")
	wait("History")
	click("全部收藏")
	if win.HasText("History") {
		t.Fatal("descendant at root")
	}
	win.Resize(1024, 760)
	click("Archive")
	wait("History")
}

func TestCollectionPathJumps(t *testing.T) {
	b := &collectionViewTest{snapshot: wire.Reply{Collections: &wire.Collections{Folders: []wire.CollectionFolder{
		{ID: "a", Name: "First", Parents: []string{""}},
		{ID: "b", Name: "Second", Parents: []string{""}},
		{ID: "s", Name: "Series", Parents: []string{"a", "b"}},
		{ID: "v", Name: "Volume", Parents: []string{"s"}},
		{ID: "c", Name: "Chapter", Parents: []string{"v"}},
	}}}}
	x := &screen{api: b, instance: t.TempDir()}
	win := ui.NewTester(x.view, 375, 860)
	defer win.Close()
	wait, click := viewActions(t, x, win)
	click("收藏夹")
	click("Second")
	click("Series")
	click("Volume")
	click("Chapter")
	if win.HasText("返回上一级") {
		t.Fatal("obsolete back control")
	}
	click("新建收藏夹")
	click("Series")
	wait("Volume")
	if !slices.Equal(x.collectionTrail, []string{"b", "s"}) || win.HasText("确认新建") {
		t.Fatal("wrong branch or stale form", x.collectionTrail)
	}
	win.Resize(1024, 760)
	click("Volume")
	click("Second")
	wait("Series")
	if !slices.Equal(x.collectionTrail, []string{"b"}) {
		t.Fatal(x.collectionTrail)
	}
	click("全部收藏")
	wait("First")
	if len(x.collectionTrail) != 0 || len(b.edits) != 0 {
		t.Fatal("navigation changed the collection", x.collectionTrail, b.edits)
	}
}

func TestCollectionItemRecovery(t *testing.T) {
	b := &collectionViewTest{snapshot: wire.Reply{
		Collections: &wire.Collections{Revision: "rev", Folders: []wire.CollectionFolder{{Name: "Shelf", Parents: []string{""}, Count: 1}}},
		Memberships: []wire.Membership{{ID: "one", Folder: "Shelf", Item: "missing"}},
	}}
	x := &screen{api: b, instance: t.TempDir()}
	win := ui.NewTester(x.view, 900, 740)
	defer win.Close()
	wait, click := viewActions(t, x, win)
	click("收藏夹")
	wait("当前版本不可用")
	if err := win.RightClick("当前版本不可用"); err != nil {
		t.Fatal(err)
	}
	win.Frame()
	click("从这个收藏夹移除")
	click("取消")
	if len(b.edits) > 0 {
		t.Fatal("cancel changed membership")
	}
	if err := win.RightClick("当前版本不可用"); err != nil {
		t.Fatal(err)
	}
	win.Frame()
	click("从这个收藏夹移除")
	click("确认移除")
	wait("新建收藏夹")
	if len(b.edits) != 1 || b.edits[0].Edge != "one" || b.edits[0].Action != "unlinkItem" || b.edits[0].Revision != "rev" {
		t.Fatal(b.edits)
	}
}

func TestFavoriteWorkGrouping(t *testing.T) {
	b := &collectionViewTest{snapshot: wire.Reply{
		Collections: &wire.Collections{Revision: "rev", Folders: []wire.CollectionFolder{{Name: "A", Parents: []string{""}}, {Name: "B", Parents: []string{""}}}},
		Items:       []wire.Item{{ID: "work", Title: "Morning", Kind: "book"}},
		Memberships: []wire.Membership{{ID: "one", Item: "work", Folder: "A"}, {ID: "two", Item: "work", Folder: "B"}},
	}}
	x := &screen{api: b, instance: t.TempDir()}
	win := ui.NewTester(x.view, 960, 780)
	defer win.Close()
	wait, click := viewActions(t, x, win)
	click("收藏夹")
	wait("Morning")
	count := 0
	for _, v := range win.Texts() {
		if v == "Morning" {
			count++
		}
	}
	if count != 1 {
		t.Fatal("work repeated", count)
	}
	if err := win.RightClick("Morning"); err != nil {
		t.Fatal(err)
	}
	win.Frame()
	click("收藏夹 · B")
	click("从这个收藏夹移除")
	click("确认移除")
	wait("新建收藏夹")
	if len(b.edits) != 1 || b.edits[0].Edge != "two" {
		t.Fatal(b.edits)
	}
}
