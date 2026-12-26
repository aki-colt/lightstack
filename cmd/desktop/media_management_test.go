package main

import (
	"github.com/aki-colt/lightstack/internal/wire"
	"github.com/egoist/mygo/ui"
	"testing"
)

func TestMediaManagementControls(t *testing.T) {
	b := &collectionViewTest{snapshot: wire.Reply{CanEditMedia: true, Items: []wire.Item{{ID: "book", Title: "Book", Kind: "book", Directory: "Library/Album", MetadataRevision: "first"}}}}
	x := &screen{api: b, instance: t.TempDir()}
	win := ui.NewTester(x.view, 960, 800)
	defer win.Close()
	wait, click := viewActions(t, x, win)
	click("原始目录")
	click("Library")
	click("Album")
	wait("Book")
	if err := win.RightClick("Book"); err != nil {
		t.Fatal(err)
	}
	win.Frame()
	click("资料")
	click("编辑资料")
	wait("保存资料")
	click("取消")
	wait("Book")
}
