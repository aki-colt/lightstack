package main

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/aki-colt/lightstack/internal/wire"
	"github.com/egoist/mygo/ui"
)

func TestUploadTreeShortcutsAndKeyboard(t *testing.T) {
	x := &screen{}
	child := strings.Repeat("音乐", 12)
	x.data.Collections = &wire.Collections{Folders: []wire.CollectionFolder{
		{ID: "a", Name: "Films", Parents: []string{""}},
		{ID: "b", Name: "Series", Parents: []string{""}},
		{ID: "m", Name: child, Parents: []string{"a", "b"}},
	}}
	var ids *ui.Signal[[]string]
	win := ui.NewTester(func() {
		ids = ui.NewSignalFunc([]string{"m"}, slices.Equal[[]string])
		x.uploadCollections(ids)
	}, 290, 570)
	defer win.Close()
	win.Frame()
	win.Key(0, ui.KeyTab)
	win.Key(0, ui.KeySpace)
	if !win.HasText(child) {
		t.Fatalf("keyboard did not expand first branch: %v", win.Texts())
	}
	if err := win.Click(tr("disk.expandOrCollapse") + "Series"); err != nil {
		t.Fatal(err)
	}
	win.Frame()
	var rows []ui.AccessInfo
	for _, row := range win.AccessAll() {
		if row.Role == ui.RoleCheckBox {
			rows = append(rows, row)
		}
	}
	if len(rows) != 4 || rows[0].Name != "Films" || rows[1].Name != child || rows[2].Name != "Series" || rows[3].Name != child {
		t.Fatal(win.Texts())
	}
	for i, row := range rows {
		b := row.UnclippedBounds
		if row.Offscreen || !row.Focusable || b.X+b.W > 290 || b.W < 40 || (i > 0 && b.Y < rows[i-1].Bounds.Y+rows[i-1].Bounds.H) {
			t.Fatalf("invalid narrow row %+v", row)
		}
	}
	if rows[1].Bounds.X <= rows[0].Bounds.X || !rows[1].Checked || !rows[3].Checked {
		t.Fatal("indent or shared checks missing")
	}
	win.ClickAt(rows[3].Bounds.Center())
	win.Frame()
	if len(ids.Peek()) != 0 || win.Checked(child) {
		t.Fatal("shortcut did not remove the selection", ids.Peek())
	}
	win.ClickAt(rows[1].Bounds.Center())
	win.Frame()
	if !slices.Equal(ids.Peek(), []string{"m"}) {
		t.Fatal(ids.Peek())
	}
}

func TestUploadTreeDuplicateNamesAndLegacyRoots(t *testing.T) {
	x := &screen{}
	x.data.Collections = &wire.Collections{Folders: []wire.CollectionFolder{
		{Name: "Archive"},
		{ID: "first", Name: "Concerts", Parents: []string{""}},
		{ID: "second", Name: "Concerts", Parents: []string{""}},
	}}
	var ids *ui.Signal[[]string]
	win := ui.NewTester(func() {
		ids = ui.NewSignalFunc([]string(nil), slices.Equal[[]string])
		x.uploadCollections(ids)
	}, 300, 410)
	defer win.Close()
	_, click := viewActions(t, x, win)
	g := x.shelfIndex()
	a, b := g.CardName("first"), g.CardName("second")
	if a == b {
		t.Fatal("ambiguous siblings")
	}
	click(a)
	click(b)
	click("Archive")
	click(a)
	if win.Checked(a) || !win.Checked(b) || !slices.Equal(ids.Peek(), []string{"second", "Archive"}) {
		t.Fatal(ids.Peek())
	}
}

func TestUploadTreeLargeListLeavesFormReachable(t *testing.T) {
	x := &screen{}
	x.data.Collections = &wire.Collections{}
	for i := range 85 {
		id := fmt.Sprintf("Collection %02d", i)
		x.data.Collections.Folders = append(x.data.Collections.Folders, wire.CollectionFolder{ID: id, Name: id, Parents: []string{""}})
	}
	win := ui.NewTester(func() {
		ui.Column().Style(full).Children(func() {
			x.uploadCollections(ui.NewSignalFunc([]string(nil), slices.Equal[[]string]))
			button("Confirm", func() {})
		})
	}, 320, 370)
	defer win.Close()
	win.Frame()
	if button, ok := win.AccessByRole(ui.RoleButton, "Confirm"); !ok || button.Offscreen || button.Bounds.Y < 190 {
		t.Fatal(button.Bounds)
	}
	for range 85 {
		win.Key(0, ui.KeyTab)
	}
	win.Key(0, ui.KeySpace)
	if last, ok := win.AccessByRole(ui.RoleCheckBox, "Collection 84"); !ok || !last.Focused || !last.Checked || last.Offscreen {
		t.Fatal(last)
	}
}
