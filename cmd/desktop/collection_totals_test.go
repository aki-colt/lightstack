package main

import (
	"testing"

	"github.com/aki-colt/lightstack/internal/wire"
	"github.com/egoist/mygo/ui"
)

func TestCollectionCardAndBreadcrumbTotals(t *testing.T) {
	b := &collectionViewTest{snapshot: wire.Reply{Collections: &wire.Collections{Folders: []wire.CollectionFolder{
		{ID: "p", Name: "Parent", Parents: []string{""}, Count: 3},
		{ID: "c", Name: "Child", Parents: []string{"p"}, Count: 3},
	}}}}
	x := &screen{api: b, instance: t.TempDir()}
	win := ui.NewTester(x.view, 960, 760)
	defer win.Close()
	wait, click := viewActions(t, x, win)
	click("收藏夹")
	wait("共 3 部作品  ·  1 个子夹")
	click("Parent")
	wait("共 3 部作品（含子夹）")
	wait("3 部作品")
	if win.HasText("在资源库的作品菜单中选择「收藏」即可添加。") {
		t.Fatal("non-empty parent presented as empty")
	}
}
