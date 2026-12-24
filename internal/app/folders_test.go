package app

import (
	"crypto/rand"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/aki-colt/lightstack/internal/store"
	"github.com/aki-colt/lightstack/internal/wire"
)

func TestManagedScanFolders(t *testing.T) {
	ctx := t.Context()
	primary, disk, state := t.TempDir(), t.TempDir(), filepath.Join(t.TempDir(), "state.db")
	for _, name := range []string{"Books", "Films", ".private"} {
		dir := filepath.Join(disk, name)
		if err := os.Mkdir(dir, 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "title.txt"), []byte("identical"), 0600); err != nil {
			t.Fatal(err)
		}
	}
	start := func(base string) *App {
		a, e := Open(ctx, primary, "sqlite", state)
		if e != nil {
			t.Fatal(e)
		}
		if e = a.ConfigureImports([]string{"Home=."}, []string{"writer"}); e != nil {
			t.Fatal(e)
		}
		if e = a.ConfigureFolders(ctx, []string{"Disk=" + base}, []string{"manager"}); e != nil {
			t.Fatal(e)
		}
		return a
	}
	a := start(disk)
	defer func() { a.Close() }()
	run := func(account string, c wire.Command) wire.Reply {
		r, e := a.Run(ctx, account, "tab", c)
		if e != nil {
			t.Fatal(c, e)
		}
		return r
	}
	lib := func() wire.Reply { return run("writer", wire.Command{Op: "library"}) }
	list := wire.Command{Op: "folders.list", FolderPath: "Disk"}
	if lib().CanManageFolders || !run("manager", wire.Command{Op: "library"}).CanManageFolders {
		t.Fatal("roles")
	}
	if _, e := a.Run(ctx, "writer", "s", list); !errors.Is(e, ErrForbidden) {
		t.Fatal(e)
	}
	if v := run("manager", list).Folders; !slices.Equal(v.Children, []string{"Books", "Films"}) {
		t.Fatal(v)
	}
	for _, p := range []string{"Disk/../Books", "Disk/.private", "Disk//Books", "Disk/a:b", "/", "Disk/Books/title.txt"} {
		if _, e := a.Run(ctx, "manager", "s", wire.Command{Op: "folders.list", FolderPath: p}); e == nil {
			t.Fatal(p)
		}
	}
	set := wire.Command{Op: "folders.set", Roots: []wire.ScanRoot{{Path: "Disk/Books", Storage: true}, {Path: "Disk/Films"}}}
	if _, e := a.Run(ctx, "writer", "s", set); !errors.Is(e, ErrForbidden) {
		t.Fatal(e)
	}
	v := run("manager", set).Folders
	if _, e := a.Run(ctx, "manager", "s", set); !errors.Is(e, store.ErrConflict) {
		t.Fatal("stale update", e)
	}
	if _, e := a.Run(ctx, "manager", "s", wire.Command{Op: "folders.set", Revision: v.Revision, Roots: []wire.ScanRoot{{Path: "Disk"}, {Path: "Disk/Books"}}}); e == nil {
		t.Fatal("overlap")
	}
	r := lib()
	if len(r.Items) != 2 || r.Items[0].ID == r.Items[1].ID || !slices.Contains(r.Destinations, "Disk/Books") || slices.Contains(r.Destinations, "Disk/Films") {
		t.Fatal(r)
	}
	m := wire.Upload{FolderRevision: r.FolderRevision, Operation: rand.Text(), Title: "extra", Count: 1, Destination: "Disk/Books", Folders: []string{"saved"}}
	upload := func() (wire.Item, error) { return a.Import(ctx, "writer", m, source("fresh.txt", []byte("new book"))) }
	item, e := upload()
	if e != nil {
		t.Fatal(e)
	}
	if len(lib().Items) != 3 {
		t.Fatal("upload missing")
	}
	run("writer", wire.Command{Op: "bookmark.put", Item: item.ID, Operation: rand.Text(), Bookmark: wire.Bookmark{Name: "read"}})
	a.Close()
	a = start(disk)
	if len(lib().Items) != 3 || len(lib().Memberships) != 1 {
		t.Fatal("restart", lib())
	}
	if more, e := upload(); e != nil || item.ID != more.ID {
		t.Fatal(more, e)
	}
	next := run("manager", wire.Command{Op: "folders.set", Revision: v.Revision, Roots: set.Roots[1:]}).Folders
	if len(lib().Items) != 1 || len(lib().Memberships) != 0 {
		t.Fatal("detach", lib())
	}
	if _, e := upload(); e == nil {
		t.Fatal("detached destination")
	}
	if files, e := os.ReadDir(filepath.Join(disk, "Books", objects)); e != nil || len(files) != 1 {
		t.Fatal(files, e)
	}
	set.Revision = next.Revision
	run("manager", set)
	if _, e := upload(); !errors.Is(e, store.ErrConflict) {
		t.Fatal("stale upload grant accepted", e)
	}
	if len(lib().Items) != 3 || len(lib().Memberships) != 1 || len(run("writer", wire.Command{Op: "bookmarks", Item: item.ID}).Bookmarks) != 1 {
		t.Fatal("reattach")
	}
	a.Close()
	if err := os.Rename(filepath.Join(disk, "Books"), filepath.Join(disk, "Original")); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(disk, "Books"), 0700); err != nil {
		t.Fatal(err)
	}
	a = start(disk)
	offline := run("manager", list).Folders
	if !offline.Roots[0].Offline || len(lib().Destinations) != 1 {
		t.Fatal("replacement disk accepted", offline)
	}
	if _, err := upload(); err == nil {
		t.Fatal("write redirected to replacement disk")
	}
	if _, err := os.Stat(filepath.Join(disk, "Books", objects)); !os.IsNotExist(err) {
		t.Fatal("replacement modified", err)
	}
	a.Close()
	a = start(t.TempDir())
	if len(lib().Items) != 0 || len(lib().Destinations) != 1 || !run("manager", list).Folders.Roots[0].Offline {
		t.Fatal("remapped disk", lib())
	}
}

func TestRejectOverlappingMediaTree(t *testing.T) {
	dir := t.TempDir()
	a, e := Open(t.Context(), dir, "sqlite", ":memory:")
	if e != nil {
		t.Fatal(e)
	}
	defer a.Close()
	if e = a.ConfigureFolders(t.Context(), []string{"Disk=" + dir}, []string{"manager"}); e == nil {
		t.Fatal("overlapping primary")
	}
}
