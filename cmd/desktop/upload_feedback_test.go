package main

import (
	"slices"
	"testing"

	"github.com/aki-colt/lightstack/internal/wire"
	"github.com/egoist/mygo/ui"
)

func TestUploadTreeSelection(t *testing.T) {
	x := &screen{}
	x.data.Collections = &wire.Collections{Folders: []wire.CollectionFolder{
		{ID: "a", Name: "Films", Parents: []string{""}},
		{ID: "b", Name: "Series", Parents: []string{""}},
		{ID: "c", Name: "Music", Parents: []string{"a", "b"}},
		{ID: "d", Name: "Live", Parents: []string{"c"}},
	}}
	var ids *ui.Signal[[]string]
	win := ui.NewTester(func() {
		ids = ui.NewSignalFunc([]string(nil), slices.Equal[[]string])
		x.uploadCollections(ids)
	}, 390, 800)
	defer win.Close()
	_, click := viewActions(t, x, win)
	if win.HasText("Music") {
		t.Fatal("child visible before expansion")
	}
	click("›")
	click("Music")
	click("›")
	click("Live")
	click("⌄")
	click("Series")
	if !slices.Equal(ids.Peek(), []string{"c", "d", "b"}) {
		t.Fatal(ids.Peek())
	}
	click("›")
	if !win.Checked("Music") {
		t.Fatal("lost child selection")
	}
}
func TestUploadProgressIsByteWeighted(t *testing.T) {
	p := uploadProgress{total: 1000}
	p = p.advance(100, 100, 0, 100)
	if p.sent != 100 || p.percent() != 10 {
		t.Fatal(p)
	}
	p = p.advance(30, 60, 100, 900)
	if p.sent != 550 || p.percent() != 55 {
		t.Fatal(p)
	}
	for _, bad := range [][2]int64{{0, 60}, {5, 0}, {-5, 10}} {
		if p != p.advance(bad[0], bad[1], 100, 900) {
			t.Fatal("progress moved backwards")
		}
	}
	p = p.advance(102, 100, 100, 900)
	if p.sent != 1000 || p.percent() != 100 {
		t.Fatal(p)
	}
	if (uploadProgress{}).percent() != 0 {
		t.Fatal("empty selection")
	}
}
