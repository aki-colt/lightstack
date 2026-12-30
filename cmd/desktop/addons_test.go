package main

import (
	"github.com/aki-colt/lightstack/internal/locale"
	"github.com/aki-colt/lightstack/internal/wire"
	"github.com/egoist/mygo/ui"
	"testing"
)

func TestThemeManagerEntry(t *testing.T) {
	defer locale.Select(locale.Current())
	locale.Select("en")
	b := &collectionViewTest{snapshot: wire.Reply{HasAddons: true, Account: "reader", Collections: &wire.Collections{}}}
	x := &screen{api: b, instance: t.TempDir()}
	win := ui.NewTester(x.view, 390, 844)
	defer win.Close()
	wait, click := viewActions(t, x, win)
	click("Settings")
	wait("Themes")
	click("Themes")
	wait("Browse themes")
	wait("Install from ZIP")
	click("Close")
	wait("Interface")
	wait("Collection settings")
}
