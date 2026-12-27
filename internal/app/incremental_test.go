//go:build darwin || linux

package app

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/aki-colt/lightstack/internal/wire"
)

func TestIncrementalWatch(t *testing.T) {
	ctx := t.Context()
	home, one, two, db := t.TempDir(), t.TempDir(), t.TempDir(), filepath.Join(t.TempDir(), "index.db")
	start := func() *App {
		a, e := Open(ctx, home, "sqlite", db)
		if e != nil {
			t.Fatal(e)
		}
		if e = a.ConfigureImports(nil, []string{"owner"}); e != nil {
			t.Fatal(e)
		}
		e = a.ConfigureManaged(ctx, FolderGrants{Trees: []string{"One=" + one, "Two=" + two}, Managers: []string{"owner"}, WatchStorage: []string{"One", "Two"}, Initial: []wire.ScanRoot{{Path: "One", Storage: true, Primary: true}, {Path: "Two", Storage: true}}, WatchPrefix: "nas-"})
		if e != nil {
			t.Fatal(e)
		}
		return a
	}
	a := start()
	defer func() { a.Close() }()
	now := time.Now().Add(2 * time.Minute)
	pass := func() {
		t.Helper()
		if e := a.refresh(ctx, now, true); e != nil {
			t.Fatal(e)
		}
		now = now.Add(time.Minute)
	}
	run := func(c wire.Command) wire.Reply {
		t.Helper()
		r, e := a.Run(ctx, "owner", "client", c)
		if e != nil {
			t.Fatal(e)
		}
		return r
	}
	view := func() wire.Reply { return run(wire.Command{Op: "library"}) }
	write := func(name string) {
		if e := os.WriteFile(name, []byte("chapter one"), 0600); e != nil {
			t.Fatal(e)
		}
	}
	src := filepath.Join(one, "first.txt")
	dst := filepath.Join(two, "second.txt")
	write(src)
	write(filepath.Join(two, "ongoing.partial.txt"))
	if r := run(wire.Command{Op: "disk.list", FolderPath: "One", Revision: view().FolderRevision}); len(r.Disk.Entries) != 1 {
		t.Fatal("missing before scan")
	}
	pass()
	pass()
	if len(view().Items) != 1 {
		t.Fatal(view().Items)
	}
	id := view().Items[0].ID
	run(wire.Command{Op: "add", Item: id, Folder: "Read"})
	restart := func() { a.Close(); a = start(); pass() }
	restart()
	check := func() {
		t.Helper()
		r := view()
		if len(r.Items) != 1 || r.Items[0].ID != id || len(r.Memberships) != 1 {
			t.Fatalf("identity lost: %+v", r.Items)
		}
	}
	check()
	if roots := run(wire.Command{Op: "folders.list"}).Folders.Roots; roots[0].Reused+roots[1].Reused != 1 {
		t.Fatal(roots)
	}
	if e := os.Rename(src, dst); e != nil {
		t.Fatal(e)
	}
	pass()
	check()
	restart()
	check()
	write(src)
	pass()
	pass()
	if len(view().Items) != 2 || len(view().Memberships) != 1 {
		t.Fatal("copy associated with original")
	}
	if err := os.Remove(dst); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(src, dst); err != nil {
		t.Fatal(err)
	}
	restart()
	if len(view().Items) != 1 || len(view().Memberships) != 0 {
		t.Fatal("stale or linked entry exposed")
	}
}
