package app

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/aki-colt/lightstack/internal/store"
	"github.com/aki-colt/lightstack/internal/wire"
)

func TestUnavailableWatchDoesNotBlockStorageChanges(t *testing.T) {
	ctx := t.Context()
	parent := t.TempDir()
	disk := filepath.Join(parent, "missing")
	inbox := t.TempDir()
	a, e := Open(ctx, t.TempDir(), "sqlite", filepath.Join(t.TempDir(), "db"))
	if e != nil {
		t.Fatal(e)
	}
	defer a.Close()
	if e = a.ConfigureImports(nil, []string{"owner"}); e != nil {
		t.Fatal(e)
	}
	if e = a.ConfigureManaged(ctx, FolderGrants{Trees: []string{"Read=" + disk, "SSD=" + inbox}, Managers: []string{"owner"}, ReadOnly: []string{"Read"}, Initial: []wire.ScanRoot{{Path: "Read"}}}); e != nil {
		t.Fatal(e)
	}
	v, e := a.Run(ctx, "owner", "s", wire.Command{Op: "folders.list"})
	if e != nil || !v.Folders.Roots[0].Offline {
		t.Fatal(e)
	}
	_, e = a.Run(ctx, "owner", "s", wire.Command{Op: "folders.set", Revision: v.Folders.Revision, FolderPath: "SSD", Roots: []wire.ScanRoot{{Path: "Read"}, {Path: "SSD", Storage: true, Primary: true}}})
	if e != nil {
		t.Fatal("unrelated change", e)
	}
	if e = os.Mkdir(disk, 0700); e != nil {
		t.Fatal(e)
	}
	if e = a.RefreshFolders(ctx, time.Now()); e != nil {
		t.Fatal(e)
	}
	v, e = a.Run(ctx, "owner", "s", wire.Command{Op: "folders.list"})
	if e != nil || v.Folders.Roots[0].Offline || !v.Folders.Roots[1].Primary {
		t.Fatal("not recovered", e)
	}
}

func TestManagedMounts(t *testing.T) {
	ctx := t.Context()
	home, disk, inbox := t.TempDir(), t.TempDir(), t.TempDir()
	db := filepath.Join(t.TempDir(), "state.db")
	start := func() *App {
		a, e := Open(ctx, home, "sqlite", db)
		if e != nil {
			t.Fatal(e)
		}
		if e = a.ConfigureImports(nil, []string{"owner"}); e != nil {
			t.Fatal(e)
		}
		e = a.ConfigureManaged(ctx, FolderGrants{Trees: []string{"Read=" + disk, "SSD=" + inbox}, Managers: []string{"owner"}, ReadOnly: []string{"Read"}, Initial: []wire.ScanRoot{{Path: "Read"}, {Path: "SSD", Storage: true, Primary: true}}})
		if e != nil {
			t.Fatal(e)
		}
		return a
	}
	for _, n := range []string{"a.txt", "job.partial.txt"} {
		file := filepath.Join(disk, n)
		if err := os.WriteFile(file, []byte("temporary media"), 0600); err != nil {
			t.Fatal(err)
		}
		past := time.Now().Add(-time.Hour)
		if err := os.Chtimes(file, past, past); err != nil {
			t.Fatal(err)
		}
	}
	a := start()
	defer func() { a.Close() }()
	run := func(c wire.Command) wire.Reply {
		r, e := a.Run(ctx, "owner", "test", c)
		if e != nil {
			t.Fatal(c.Op, e)
		}
		return r
	}
	listing := wire.Command{Op: "folders.list"}
	lib := wire.Command{Op: "library"}
	v := run(listing).Folders
	if len(v.Roots) != 2 || !v.Roots[0].ReadOnly || v.Roots[0].Storage || !v.Roots[1].Primary || len(run(lib).Destinations) != 1 {
		t.Fatal(v)
	}
	for _, c := range []wire.Command{
		{Op: "folders.mkdir", FolderPath: "Read", Folder: "new", Revision: v.Revision},
		{Op: "folders.mkdir", FolderPath: "SSD", Folder: "../outside", Revision: v.Revision},
		{Op: "folders.set", Roots: []wire.ScanRoot{{Path: "Read", Storage: true}}, Revision: v.Revision},
		{Op: "folders.set", Roots: []wire.ScanRoot{{Path: "Read", Primary: true}}, Revision: v.Revision},
	} {
		if _, e := a.Run(ctx, "owner", "test", c); e == nil {
			t.Fatal("illegal operation", c)
		}
	}
	if _, e := a.Run(ctx, "guest", "test", wire.Command{Op: "folders.scan"}); !errors.Is(e, ErrForbidden) {
		t.Fatal(e)
	}
	if _, e := os.Stat(filepath.Join(disk, "new")); !os.IsNotExist(e) {
		t.Fatal("modified read-only tree")
	}
	run(wire.Command{Op: "folders.mkdir", FolderPath: "SSD", Folder: "Library", Revision: v.Revision})
	if st, e := os.Stat(filepath.Join(inbox, "Library")); e != nil || !st.IsDir() {
		t.Fatal("directory not created")
	}
	now := time.Now()
	for i := 0; i < 3; i++ {
		if e := a.RefreshFolders(ctx, now.Add(time.Duration(i)*time.Minute)); e != nil {
			t.Fatal(e)
		}
		r := run(lib)
		if (i == 0 && len(r.Items) != 0) || (i != 0 && len(r.Items) != 1) {
			t.Fatal(i, len(r.Items))
		}
	}
	if p := run(listing).Folders.Roots[0]; p.Reused != 1 || p.Ignored != 1 || p.Count != 1 {
		t.Fatal(p)
	}
	run(wire.Command{Op: "folders.set", Revision: v.Revision, Roots: []wire.ScanRoot{{Path: "SSD/Library", Storage: true, Primary: true}}})
	if _, e := a.Run(ctx, "owner", "test", wire.Command{Op: "folders.mkdir", FolderPath: "SSD", Folder: "stale", Revision: v.Revision}); !errors.Is(e, store.ErrConflict) {
		t.Fatal(e)
	}
	a.Close()
	a = start()
	if names := run(lib).Destinations; len(names) != 1 || names[0] != "SSD/Library" || len(run(listing).Folders.Roots) != 1 {
		t.Fatal("configuration lost", names)
	}
	if _, e := os.Stat(filepath.Join(disk, "a.txt")); e != nil {
		t.Fatal(e)
	}
}
