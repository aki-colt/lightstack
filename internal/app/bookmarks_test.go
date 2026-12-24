package app

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/aki-colt/lightstack/internal/store"
	"github.com/aki-colt/lightstack/internal/wire"
)

func TestNamedLocations(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "book.txt")
	if err := os.WriteFile(path, []byte(strings.Repeat("窗", 800)), 0600); err != nil {
		t.Fatal(err)
	}
	db := filepath.Join(t.TempDir(), "state.db")
	ctx := t.Context()
	a, err := Open(ctx, dir, "sqlite", db)
	if err != nil {
		t.Fatal(err)
	}
	defer a.Close()
	id := a.Media.Items[0].ID
	run := func(user, op string, b wire.Bookmark, want error) wire.Reply {
		t.Helper()
		r, e := a.Run(ctx, user, "device", wire.Command{Item: id, Op: op, Bookmark: b})
		if !errors.Is(e, want) {
			t.Fatalf("%s got %v want %v", op, e, want)
		}
		return r
	}
	before := run("a", "claim", wire.Bookmark{}, nil)
	run("a", "bookmark.put", wire.Bookmark{Name: "bad", Position: 3}, store.ErrInvalid)
	b := run("a", "bookmark.put", wire.Bookmark{Name: "雨", Description: "注释", Position: 1}, nil).Bookmark
	if b.ID == "" || b.Position != 1 || b.Revision != 1 {
		t.Fatal(b)
	}
	if len(run("b", "bookmarks", wire.Bookmark{}, nil).Bookmarks) != 0 {
		t.Fatal("cross-account leak")
	}
	run("b", "bookmark.delete", b, store.ErrConflict)
	old := b
	b.Name = "云"
	b.Position = 0
	b = run("a", "bookmark.put", b, nil).Bookmark
	if b.Position != 1 || b.Revision != 2 {
		t.Fatal("edited anchor", b)
	}
	for _, op := range []string{"bookmark.resolve", "bookmark.put", "bookmark.delete"} {
		run("a", op, old, store.ErrConflict)
	}
	if r := run("a", "bookmark.resolve", b, nil); r.Bookmark != b {
		t.Fatal("incorrect jump", r.Bookmark)
	}
	if _, e := a.Run(ctx, "a", "device", wire.Command{Op: "save", Item: id, Position: 2, Epoch: before.Epoch, Seq: 1}); e != nil {
		t.Fatal(e)
	}
	if r := run("a", "claim", wire.Bookmark{}, nil); r.Position != 2 {
		t.Fatal("resume changed")
	}
	if e := os.Rename(path, path+".offline"); e != nil {
		t.Fatal(e)
	}
	run("a", "bookmark.resolve", b, store.ErrConflict)
	if e := os.Rename(path+".offline", path); e != nil {
		t.Fatal(e)
	}
	other, err := Open(ctx, dir, "sqlite", db)
	if err != nil {
		t.Fatal(err)
	}
	defer other.Close()
	a = other
	if r := run("a", "bookmarks", wire.Bookmark{}, nil); len(r.Bookmarks) != 1 || r.Bookmarks[0] != b {
		t.Fatal("missing after reopening")
	}
	run("a", "bookmark.delete", b, nil)
	run("a", "bookmark.resolve", b, store.ErrConflict)
	if r := run("a", "claim", wire.Bookmark{}, nil); r.Position != 2 {
		t.Fatal("deleted progress")
	}
}
func TestBookmarkVideoBounds(t *testing.T) {
	for _, tc := range []struct {
		duration, at int64
		ok           bool
	}{{0, 0, false}, {5000, 0, true}, {5000, 5000, true}, {5000, -1, false}, {5000, 5001, false}} {
		if validMark(wire.Item{Kind: "video", DurationMS: tc.duration}, tc.at) != tc.ok {
			t.Fatal(tc)
		}
	}
}

func TestMovieSaveCeiling(t *testing.T) {
	for _, tc := range []struct {
		duration, at int64
		ok           bool
	}{{0, 1500, true}, {32000, 32000, true}, {32000, 32001, false}, {32000, -1, false}} {
		if validProgress(wire.Item{Kind: "video", DurationMS: tc.duration}, tc.at) != tc.ok {
			t.Fatal(tc)
		}
	}
}
func TestCanceledMediaSlot(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if err := reserveMedia(ctx); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
}

func TestRecoverBookmarkOnLostReply(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "book.txt"), []byte("sample"), 0600); err != nil {
		t.Fatal(err)
	}
	db := filepath.Join(t.TempDir(), "state.db")
	c := wire.Command{Op: "bookmark.put", Operation: "same-create-request-4013", Bookmark: wire.Bookmark{Name: "year one"}}
	var first string
	for i := range 2 {
		a, e := Open(t.Context(), dir, "sqlite", db)
		if e != nil {
			t.Fatal(e)
		}
		c.Item = a.Media.Items[0].ID
		r, e := a.Run(t.Context(), "user", "session", c)
		if e != nil || r.Bookmark.ID == "" || i > 0 && first != r.Bookmark.ID {
			t.Fatal("lost response created another mark", e)
		}
		first = r.Bookmark.ID
		if i == 1 {
			c.Bookmark.Name = "changed"
			if _, e := a.Run(t.Context(), "user", "session", c); !errors.Is(e, store.ErrConflict) {
				t.Fatal(e)
			}
		}
		a.Close()
	}
}
