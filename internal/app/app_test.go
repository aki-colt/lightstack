package app

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/aki-colt/lightstack/internal/store"
	"github.com/aki-colt/lightstack/internal/wire"
)

func TestTwoClients(t *testing.T) {
	ctx := context.Background()
	tmp := t.TempDir()
	if err := os.WriteFile(filepath.Join(tmp, "sample.txt"), make([]byte, 800), 0600); err != nil {
		t.Fatal(err)
	}
	a, e := Open(ctx, tmp, "sqlite", filepath.Join(t.TempDir(), "state.db"))
	if e != nil {
		t.Fatal(e)
	}
	defer a.Close()
	run := func(c wire.Command) wire.Reply {
		t.Helper()
		r, e := a.Run(ctx, "reader", "device", c)
		if e != nil {
			t.Fatal(e)
		}
		return r
	}
	index := run(wire.Command{Op: "library"})
	id := index.Items[0].ID
	if _, e := a.Run(ctx, "reader", "device", wire.Command{Op: "page", Item: id, Position: index.Items[0].Pages}); !errors.Is(e, store.ErrInvalid) {
		t.Fatal(e)
	}
	first := run(wire.Command{Op: "claim", Item: id})
	run(wire.Command{Op: "save", Item: id, Epoch: first.Epoch, Seq: 1, Position: 1})
	if _, err := a.Run(ctx, "reader", "other", wire.Command{Op: "save", Item: id, Epoch: first.Epoch, Seq: 2}); !errors.Is(err, store.ErrConflict) {
		t.Fatal("unbound claim", err)
	}
	second := run(wire.Command{Op: "claim", Item: id})
	if second.Position != 1 {
		t.Fatal(second)
	}
	if _, err := a.Run(ctx, "reader", "device", wire.Command{Op: "save", Item: id, Epoch: first.Epoch, Seq: 2}); !errors.Is(err, store.ErrConflict) {
		t.Fatal(err)
	}
	for _, name := range []string{"A", "B"} {
		run(wire.Command{Op: "add", Item: id, Folder: name})
	}
	rows := run(wire.Command{Op: "library"}).Memberships
	if len(rows) != 2 {
		t.Fatal(rows)
	}
	q := wire.Command{Op: "preview", Edge: rows[0].ID, Revision: index.Extension.Revision}
	pre := run(q)
	q.Op = "unlink"
	q.Preview = pre.Preview
	if _, e := a.Run(ctx, "reader", "other", q); e == nil {
		t.Fatal("unbound preview")
	}
	run(q)
	r := run(wire.Command{Op: "library"})
	if len(r.Memberships) != 1 || r.Memberships[0].ID != rows[1].ID {
		t.Fatal(r)
	}
	run(wire.Command{Op: "add", Item: id, Folder: rows[0].Folder})
	if _, e := a.Run(ctx, "reader", "device", q); e == nil {
		t.Fatal("replayed preview")
	}
	q = wire.Command{Op: "preferences", Enabled: false, Sort: "title"}
	run(q)
	if r := run(wire.Command{Op: "library"}); r.Extension.ID != "" || r.Sort != "title" {
		t.Fatal(r)
	}
}

func TestSeparateLibraries(t *testing.T) {
	ctx := context.Background()
	dsn := filepath.Join(t.TempDir(), "state.db")
	for n := range 2 {
		dir := t.TempDir()
		if err := os.WriteFile(filepath.Join(dir, "book.txt"), []byte("reader"), 0600); err != nil {
			t.Fatal(err)
		}
		a, e := Open(ctx, dir, "sqlite", dsn)
		if e != nil {
			t.Fatal(e)
		}
		r, e := a.Run(ctx, "user", "device", wire.Command{Op: "library"})
		if e != nil || len(r.Memberships) > 0 {
			t.Fatal(n, r, e)
		}
		if _, e = a.Run(ctx, "user", "device", wire.Command{Op: "add", Folder: "A", Item: r.Items[0].ID}); e != nil {
			t.Fatal(e)
		}
		a.Close()
	}
}
