package app

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/aki-colt/lightstack/internal/store"
	"github.com/aki-colt/lightstack/internal/wire"
)

func TestCollectionCommands(t *testing.T) {
	ctx, dir := t.Context(), t.TempDir()
	file := filepath.Join(dir, "book.txt")
	if err := os.WriteFile(file, []byte("book"), 0600); err != nil {
		t.Fatal(err)
	}
	dsn := filepath.Join(t.TempDir(), "state.db")
	start := func() *App {
		t.Helper()
		a, err := Open(ctx, dir, "sqlite", dsn)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { a.Close() })
		return a
	}
	a := start()
	run := func(c wire.Command) wire.Reply {
		t.Helper()
		r, err := a.Run(ctx, "reader", "session", c)
		if err != nil {
			t.Fatalf("%v: %v", c, err)
		}
		return r
	}
	library := func() wire.Reply { return run(wire.Command{Op: "library"}) }
	edit := func(c wire.CollectionEdit) wire.Command {
		c.Revision = library().Collections.Revision
		return wire.Command{Op: "collections.edit", Collection: c}
	}
	conflict := func(c wire.Command) {
		t.Helper()
		if _, err := a.Run(ctx, "reader", "session", c); !errors.Is(err, store.ErrConflict) {
			t.Fatalf("expected conflict %v: %v", c, err)
		}
	}
	oldRevision := library().Collections.Revision
	run(edit(wire.CollectionEdit{Action: "create", Name: "parent"}))
	conflict(wire.Command{Op: "add", Item: library().Items[0].ID, Folder: "obsolete", Revision: oldRevision})
	run(edit(wire.CollectionEdit{Action: "create", Name: "child", Parent: library().Collections.Folders[0].ID}))
	stale := edit(wire.CollectionEdit{Action: "delete", ID: library().Collections.Folders[0].ID})
	run(wire.Command{Op: "add", Folder: "child", Item: library().Items[0].ID})
	conflict(stale)
	data := library()
	f := data.Collections.Folders[0]
	if f.Name != "child" || len(f.Parents) != 1 || f.Parents[0] != data.Collections.Folders[1].ID || f.Count != 1 {
		t.Fatal(f)
	}
	edge := data.Memberships[0].ID
	unlink := wire.CollectionEdit{Action: "unlinkItem", Edge: edge}
	conflict(edit(unlink))
	approval := wire.Command{Op: "preview", Edge: edge, Revision: data.Extension.Revision}
	approval.Preview = run(approval).Preview
	approval.Op = "unlink"
	run(edit(wire.CollectionEdit{Action: "rename", ID: f.ID, Name: "moved"}))
	conflict(approval)
	run(wire.Command{Op: "preferences", Enabled: false, Sort: "title"})
	run(edit(unlink))
	if err := a.Close(); err != nil {
		t.Fatal(err)
	}
	a = start()
	data = library()
	if len(data.Memberships) != 0 || len(data.Collections.Folders) != 2 || data.Collections.Folders[0].Count != 0 {
		t.Fatal("empty folder lost on restart")
	}
	other, err := a.Run(ctx, "other", "peer", wire.Command{Op: "library"})
	if err != nil || len(other.Collections.Folders) != 0 {
		t.Fatal("account leak", err)
	}
	run(edit(wire.CollectionEdit{Action: "delete", ID: f.ID}))
	run(edit(wire.CollectionEdit{Action: "delete", ID: f.Parents[0]}))
	if _, err = os.Stat(file); err != nil {
		t.Fatal(err)
	}
}
