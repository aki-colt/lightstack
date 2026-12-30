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
		searchInput("library.search", q, "query", "query", nil)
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
	p.Sheet = &addons.Sheet{Version: 1, IDs: map[string]addons.Rule{"library.search": {Template: "editor-icon", Art: &addons.Texture{Image: "action.search", Fit: "contain", Opacity: 15}}}}
	x.setThemes(&addons.State{Active: "t", Themes: []addons.Package{p}})
	win.Frame()
	visible := bytes.Clone(win.Image().Pix)
	win.Type("cd")
	win.Frame()
	if bytes.Equal(visible, win.Image().Pix) {
		t.Fatal("typed glyphs invisible under artwork")
	}
	if !win.Focused("query") {
		t.Fatal("theme moved focus")
	}
	x.setThemes(&addons.State{})
	win.Frame()
	visible = bytes.Clone(win.Image().Pix)
	win.Type("ef")
	win.Frame()
	if bytes.Equal(visible, win.Image().Pix) {
		t.Fatal("glyphs invisible after restoring defaults")
	}
	if q.Peek() != "abcdef" {
		t.Fatal(q.Peek())
	}
}

func TestTemplatePreservesActionAndKeyboard(t *testing.T) {
	count := 0
	p := addons.Package{Sheet: &addons.Sheet{Version: 1, IDs: map[string]addons.Rule{"nav.settings": {Template: "icon-above"}}}}
	r := skin.Resolve(&p)
	w := ui.NewTester(func() {
		skin.Bind(func() skin.Resolver { return r })
		command("nav.settings", "tool", "", "Settings", func() { count++ }, quietTool)
	}, 300, 100)
	defer w.Close()
	if err := w.Focus("Settings"); err != nil {
		t.Fatal(err)
	}
	w.KeyPress(0, ui.KeySpace)
	w.KeyRelease(0, ui.KeySpace)
	w.Frame()
	if count != 1 {
		t.Fatalf("space activated %d times", count)
	}
	if err := w.Click("Settings"); err != nil {
		t.Fatal(err)
	}
	if count != 2 {
		t.Fatalf("click activated %d times", count-1)
	}
}
