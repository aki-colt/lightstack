package main

import (
	"bytes"
	"image"
	"image/png"
	"testing"

	"github.com/aki-colt/lightstack/cmd/desktop/internal/skin"
	"github.com/aki-colt/lightstack/internal/addons"
	"github.com/egoist/mygo/ui"
)

func TestLiveControlKeepsEditor(t *testing.T) {
	var q *ui.Signal[string]
	x := &screen{}
	win := ui.NewTester(func() {
		x.themes = ui.NewSignal(&addons.State{})
		skin.Bind(x.styles())
		q = ui.NewSignal("")
		searchInput(q, "query", "query", nil)
	}, 440, 200)
	defer win.Close()
	if err := win.Focus("query"); err != nil {
		t.Fatal(err)
	}
	win.Type("ab")
	p := addons.Package{ID: "t", Controls: map[addons.Role]addons.Control{"search": {Face: "paper", Size: 16, Focus: "surface"}}}
	p.Palette.Dark.Surface = "#212832"
	var icon bytes.Buffer
	if err := png.Encode(&icon, image.NewRGBA(image.Rect(0, 0, 20, 20))); err != nil {
		t.Fatal(err)
	}
	p.Icons = map[addons.Slot][]byte{"action.search": icon.Bytes()}
	x.setThemes(&addons.State{Active: "t", Themes: []addons.Package{p}})
	win.Frame()
	win.Type("cd")
	if !win.Focused("query") {
		t.Fatal("theme moved focus")
	}
	x.setThemes(&addons.State{})
	win.Frame()
	win.Type("ef")
	if q.Peek() != "abcdef" {
		t.Fatal(q.Peek())
	}
}
