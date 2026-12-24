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

func TestStateOutsideLibrary(t *testing.T) {
	dir := t.TempDir()
	state := filepath.Join(dir, "state.db")
	for _, path := range []string{state, "file:" + filepath.ToSlash(state), state + "?mode=rwc"} {
		if a, err := Open(t.Context(), dir, "sqlite", path); err == nil {
			a.Close()
			t.Errorf("accepted state in media: %s", path)
		}
	}
	if _, err := os.Stat(state); !os.IsNotExist(err) {
		t.Fatal("state written before path checks")
	}
}

func TestRejectPrivateFileAliases(t *testing.T) {
	dir := t.TempDir()
	private := filepath.Join(t.TempDir(), "private.txt")
	if err := os.WriteFile(private, []byte("sample"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Link(private, filepath.Join(dir, "book.txt")); err != nil {
		t.Skip(err)
	}
	if a, err := Open(t.Context(), dir, "sqlite", ":memory:", private); err == nil {
		a.Close()
		t.Fatal("indexed a hard link to a private file")
	}
}

func TestRejectStateSidecarAliases(t *testing.T) {
	dir := t.TempDir()
	state := filepath.Join(t.TempDir(), "state.db")
	name := filepath.Join(dir, "book.txt")
	if err := os.WriteFile(name, []byte("sample"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Link(name, state+"-shm"); err != nil {
		t.Skip(err)
	}
	if a, err := Open(t.Context(), dir, "sqlite", state); err == nil {
		a.Close()
		t.Fatal("accepted a hard link to an SQLite sidecar")
	}
}

func TestFailedClaimKeepsWriter(t *testing.T) {
	for _, name := range []string{"book.txt", "movie.mp4"} {
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			path := filepath.Join(dir, name)
			if err := os.WriteFile(path, make([]byte, 800), 0600); err != nil {
				t.Fatal(err)
			}
			a, err := Open(t.Context(), dir, "sqlite", filepath.Join(t.TempDir(), "state.db"))
			if err != nil {
				t.Fatal(err)
			}
			defer a.Close()
			c := wire.Command{Op: "claim", Item: a.Media.Items[0].ID}
			original, err := a.Run(t.Context(), "user", "old", c)
			if err != nil {
				t.Fatal(err)
			}
			if err := os.Rename(path, path+".offline"); err != nil {
				t.Fatal(err)
			}
			if _, err := a.Run(t.Context(), "user", "new", c); err == nil {
				t.Fatal("claimed missing item")
			}
			save := wire.Command{Op: "save", Item: c.Item, Epoch: original.Epoch, Seq: 1, Position: 1}
			if _, err := a.Run(t.Context(), "user", "old", save); err != nil {
				t.Fatal("failed open evicted current writer", err)
			}
		})
	}
}
