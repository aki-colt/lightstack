package main

import (
	"github.com/aki-colt/lightstack/internal/wire"
	"github.com/egoist/mygo/ui"
	"testing"
)

func TestFamilyControls(t *testing.T) {
	b := &collectionViewTest{snapshot: wire.Reply{Account: "amy", Family: &wire.Family{Owner: "amy", Members: []string{"amy", "ben"}}, Collections: &wire.Collections{}}}
	x := &screen{api: b, instance: t.TempDir()}
	win := ui.NewTester(x.view, 390, 800)
	defer win.Close()
	wait, click := viewActions(t, x, win)
	click("收藏夹")
	wait("我的收藏夹")
	wait("ben")
}
