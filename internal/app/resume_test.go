package app

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/aki-colt/lightstack/internal/store"
	"github.com/aki-colt/lightstack/internal/wire"
)

func TestVisibleResume(t *testing.T) {
	dir, db := t.TempDir(), filepath.Join(t.TempDir(), "state.db")
	if err := os.WriteFile(filepath.Join(dir, "Journal.txt"), []byte(strings.Repeat("草木生长。", 2000)), 0600); err != nil {
		t.Fatal(err)
	}
	start := func() *App {
		a, err := Open(t.Context(), dir, "sqlite", db)
		if err != nil {
			t.Fatal(err)
		}
		return a
	}
	a := start()
	defer func() { a.Close() }()
	run := func(user, device string, c wire.Command, want error) wire.Reply {
		t.Helper()
		r, err := a.Run(t.Context(), user, device, c)
		if !errors.Is(err, want) {
			t.Fatal(c, err)
		}
		return r
	}
	check := func(user string, n int64) string {
		t.Helper()
		r := run(user, "listing", wire.Command{Op: "library"}, nil)
		if len(r.Items) != 1 || r.Items[0].Resume != n || r.Items[0].Pages < 3 {
			t.Fatal(r.Items, n)
		}
		return r.Items[0].ID
	}
	id := check("reader", 0)
	first := run("reader", "desktop", wire.Command{Op: "claim", Item: id}, nil)
	save := wire.Command{Op: "save", Item: id, Epoch: first.Epoch, Seq: 1, Position: 2}
	run("reader", "desktop", save, nil)
	check("reader", 2)
	check("other", 0)
	save.Seq = 2
	run("reader", "desktop", save, nil)
	second := run("reader", "web", wire.Command{Op: "claim", Item: id}, nil)
	save.Seq = 3
	run("reader", "desktop", save, store.ErrConflict)
	save.Epoch, save.Seq, save.Position = second.Epoch, 1, 1
	run("reader", "web", save, nil)
	check("reader", 1)
	a.Close()
	a = start()
	check("reader", 1)
	save.Epoch = run("reader", "web", wire.Command{Op: "claim", Item: id}, nil).Epoch
	save.Position = 0
	run("reader", "web", save, nil)
	check("reader", 0)
}
