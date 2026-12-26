package main

import (
	"slices"
	"testing"

	"github.com/aki-colt/lightstack/internal/wire"
)

func TestFolderChangesUseDisplayedRevisionAndLeaveViewIntact(t *testing.T) {
	roots := []wire.ScanRoot{{Path: "磁盘/电影", Offline: true}, {Path: "书架", Storage: true}}
	old := slices.Clone(roots)
	v := wire.FolderView{Roots: roots, Revision: "r1"}
	first := wire.ScanRoot{Path: "磁盘/电影"}
	moved := wire.ScanRoot{Path: "磁盘/小说", Storage: true}
	for _, test := range []struct {
		edit folderEdit
		want []wire.ScanRoot
	}{
		{folderEdit{"", moved.Path, true}, []wire.ScanRoot{first, roots[1], moved}},
		{folderEdit{first.Path, moved.Path, true}, []wire.ScanRoot{moved, roots[1]}},
		{folderEdit{"书架", "书架", false}, []wire.ScanRoot{first, {Path: "书架"}}},
		{folderEdit{first.Path, "", false}, []wire.ScanRoot{roots[1]}},
	} {
		cmd, err := test.edit.command(v)
		if err != nil || cmd.Op != "folders.set" || cmd.Revision != "r1" || !slices.Equal(cmd.Roots, test.want) {
			t.Errorf("%+v => %+v %v", test.edit, cmd, err)
		}
		if !slices.Equal(v.Roots, old) {
			t.Fatal("mutated the displayed settings")
		}
	}
	v.Roots = v.Roots[:1]
	cmd, err := (folderEdit{before: first.Path}).command(v)
	if err != nil || len(cmd.Roots) != 0 {
		t.Fatal("cannot remove the last additional root")
	}
}

func TestFolderChangesRejectStaleSelectionAndOverlap(t *testing.T) {
	v := wire.FolderView{Roots: []wire.ScanRoot{{Path: "盘/书"}, {Path: "音乐"}}, Revision: "r2"}
	for _, edit := range []folderEdit{
		{}, {before: "已移除"}, {before: "已移除", after: "其他"}, {after: "音乐"}, {after: "盘/书/二"}, {after: "盘"}, {before: "音乐", after: "盘/书"},
	} {
		if cmd, err := edit.command(v); err == nil || cmd.Op != "" {
			t.Errorf("accepted %+v", edit)
		}
	}
	if _, err := (folderEdit{after: "盘/书架"}).command(v); err != nil {
		t.Fatal("rejected sibling", err)
	}
	v.Revision = ""
	if _, err := (folderEdit{after: "书架"}).command(v); err == nil {
		t.Fatal("unguarded write")
	}
	cmd, err := (folderEdit{after: "书架"}).command(wire.FolderView{})
	if err != nil || cmd.Revision != "" || cmd.Op != "folders.set" {
		t.Fatal("the first scan root needs an empty revision")
	}
}

func TestStorageSelectionPreservesPrimary(t *testing.T) {
	v := wire.FolderView{Revision: "v1", Roots: []wire.ScanRoot{
		{Path: "Home", Storage: true, Primary: true}, {Path: "Films", ReadOnly: true}}}
	cmd, e := (folderEdit{before: "Films"}).command(v)
	if e != nil || len(cmd.Roots) != 1 || !cmd.Roots[0].Primary {
		t.Fatal("primary storage lost on unrelated edit", e)
	}
	cmd, e = (folderEdit{"Home", "SSD", true}).command(v)
	if e != nil || cmd.Roots[0].Path != "SSD" || !cmd.Roots[0].Primary {
		t.Fatal("storage change lost its default", e)
	}
}
func TestFolderPickerPages(t *testing.T) {
	children := make([]string, folderPageSize+1)
	children[folderPageSize] = "最后一项"
	if page, n := folderPage(children, 0); len(page) != folderPageSize || n != 2 {
		t.Fatal(page, n)
	}
	if page, n := folderPage(children, 1); !slices.Equal(page, []string{"最后一项"}) || n != 2 {
		t.Fatal(page, n)
	}
	if page, n := folderPage(nil, 0); len(page) != 0 || n != 0 {
		t.Fatal(page, n)
	}
}
