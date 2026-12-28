package main

import (
	"testing"

	"github.com/aki-colt/lightstack/cmd/desktop/internal/shelf"
	"github.com/aki-colt/lightstack/internal/wire"
)

func TestExplorerBoundaries(t *testing.T) {
	roots := []string{"Audio", "Files/Safe"}
	for dir, want := range map[string]string{"Audio": "", "Audio/Live": "Audio", "Files/Safe": "", "Files/Safe/A": "Files/Safe", "Files/Safe2/A": ""} {
		if got := diskParent(roots, dir); got != want {
			t.Errorf("%s: %q, want %q", dir, got, want)
		}
	}
	for n, want := range map[int64]string{0: "0 B", 100: "100 B", 1536: "1.5 KB", 1 << 30: "1.0 GB"} {
		if got := diskSize(n); got != want {
			t.Errorf("%d: %s", n, got)
		}
	}
	if diskType(wire.DiskEntry{Name: "A.MP4"}) != "MP4" || diskType(wire.DiskEntry{Name: "A.mp4", Directory: true}) != "文件夹" {
		t.Fatal("type")
	}
}

func TestPhysicalDrop(t *testing.T) {
	d := diskDrag{dir: "Files", entry: wire.DiskEntry{Name: "Set", Directory: true, Stamp: "v1"}}
	for dst, want := range map[string]string{"Files": "", "Files/Set": "", "Files/Set/Sub": "", "Files/Set2": "Files/Set2/Set", "Video": "Video/Set"} {
		if got := d.destination(dst); got != want {
			t.Errorf("%s: %q", dst, got)
		}
	}
}
func TestFavoriteDrop(t *testing.T) {
	edge := wire.Membership{ID: "one", Item: "book", Folder: "A"}
	if edit := favoriteDrop(edge, "B", []string{"B"}); edit.Action != "linkItem" || edit.Edge != "one" || edit.Destination != "B" {
		t.Fatal(edit)
	}
	if edit := favoriteDrop(edge, "A", []string{"B"}); edit.Action != "" {
		t.Fatal(edit)
	}
}

func TestFavoriteFilterAndRename(t *testing.T) {
	it := wire.Item{Title: "April", Author: "五月", Tags: "night, field"}
	for _, q := range []string{"apr", "  NIGHT ", "五月", "周末", ""} {
		if !shelf.Matches(q, "周末书单", it) {
			t.Errorf("missed %q", q)
		}
	}
	if shelf.Matches("zzz", "周末书单", it) {
		t.Fatal("unrelated match")
	}
	if renameEnd("春日.txt", false) != 2 || renameEnd("A.B", true) != 3 {
		t.Fatal("rename selection")
	}
}
