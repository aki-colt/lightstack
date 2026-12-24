package store

import (
	"crypto/rand"
	"errors"
	"fmt"
	"strings"
	"testing"
)

func linkID(n int) string {
	return fmt.Sprintf("link:%064x", n)
}

func testLinks(t *testing.T, a, b *Store) {
	t.Helper()
	ctx := t.Context()
	user, other, item := rand.Text(), rand.Text(), linkID(1234)
	const payload = `{"title":"星空 🍁"}`
	media, err := a.Add(ctx, user, "A", "movie")
	if err != nil {
		t.Fatal(err)
	}
	if err := a.AddLink(ctx, user, "A", item, payload); err != nil {
		t.Fatal(err)
	}
	edges, err := b.List(ctx, user)
	if err != nil || len(edges) != 2 || edges[0].Item != item || edges[1] != media {
		t.Fatal(edges, err)
	}
	first := edges[0]
	if err := b.AddLink(ctx, user, "B", item, payload); err != nil {
		t.Fatal(err)
	}
	if err := a.AddLink(ctx, user, "A", item, "{}"); err != nil {
		t.Fatal(err)
	}
	if err := b.AddLink(ctx, other, "A", item, "{}"); err != nil {
		t.Fatal(err)
	}
	edges, err = b.List(ctx, user)
	if err != nil || len(edges) != 3 || edges[0].Folder != "B" || edges[1] != first || edges[2] != media {
		t.Fatal(edges, err)
	}
	if err := b.Unlink(ctx, other, first.ID); !errors.Is(err, ErrConflict) {
		t.Fatal("foreign edge", err)
	}
	if err := b.Unlink(ctx, user, first.ID); err != nil {
		t.Fatal(err)
	}
	if _, links, err := a.Collection(ctx, user); err != nil || len(links) != 1 || links[item] != payload {
		t.Fatal(links, err)
	}
	// Either order must leave the new folder's edge and its metadata intact.
	done := make(chan error, 1)
	go func() { done <- a.Unlink(ctx, user, edges[0].ID) }()
	add := b.AddLink(ctx, user, "A", item, payload)
	if err := <-done; err != nil || add != nil {
		t.Fatal(err, add)
	}
	if err := a.Unlink(ctx, user, first.ID); !errors.Is(err, ErrConflict) {
		t.Fatal("stale removal of recreated link", err)
	}
	edges, err = a.List(ctx, user)
	if err != nil || len(edges) != 2 || edges[0].Folder != "A" || edges[0].Item != item || edges[1] != media {
		t.Fatal(edges, err)
	}
	if _, links, err := a.Collection(ctx, user); err != nil || links[item] != payload {
		t.Fatal(links, err)
	}
	if err := b.Unlink(ctx, user, edges[0].ID); err != nil {
		t.Fatal(err)
	}
	if _, links, err := a.Collection(ctx, user); err != nil || len(links) != 0 {
		t.Fatal("orphaned link", links, err)
	}
	if _, links, err := a.Collection(ctx, other); err != nil || len(links) != 1 || links[item] != "{}" {
		t.Fatal("foreign metadata", links, err)
	}
	if edges, err := a.List(ctx, user); err != nil || len(edges) != 1 || edges[0] != media {
		t.Fatal(edges, err)
	}
}

func testLinkLimit(t *testing.T, a, b *Store) {
	t.Helper()
	ctx, user := t.Context(), rand.Text()
	for i := range 255 {
		if err := a.AddLink(ctx, user, "A", linkID(i), "{}"); err != nil {
			t.Fatal(i, err)
		}
	}
	done := make(chan error, 1)
	go func() { done <- a.AddLink(ctx, user, "A", linkID(255), "{}") }()
	second := b.AddLink(ctx, user, "A", linkID(256), "{}")
	first := <-done
	if !(first == nil && errors.Is(second, ErrInvalid) || second == nil && errors.Is(first, ErrInvalid)) {
		t.Fatal("last link slot", first, second)
	}
	edges, err := b.List(ctx, user)
	if err != nil || len(edges) != 256 {
		t.Fatal("membership count", len(edges), err)
	}
	if _, links, err := b.Collection(ctx, user); err != nil || len(links) != 256 || links[edges[0].Item] != "{}" {
		t.Fatal("metadata count", len(links), err)
	}
	for _, folder := range []string{"A", "B"} {
		if err := a.AddLink(ctx, user, folder, linkID(0), "{}"); err != nil {
			t.Fatal("existing link at capacity", err)
		}
	}
	if err := b.Unlink(ctx, user, edges[0].ID); err != nil {
		t.Fatal(err)
	}
	if err := a.AddLink(ctx, user, "A", linkID(257), "{}"); err != nil {
		t.Fatal("released slot", err)
	}
}

func TestLinkInput(t *testing.T) {
	s := mustStore(t, "sqlite", ":memory:")
	ctx, item := t.Context(), linkID(10)
	exact := `{"title":"` + strings.Repeat("a", 4084) + `"}`
	for _, tc := range [][2]string{
		{item[5:], "{}"}, {item[:68], "{}"}, {item + "0", "{}"},
		{item[:68] + "A", "{}"}, {item[:68] + "g", "{}"},
		{item, "{"}, {item, "\"\xff\""}, {item, exact + " "},
	} {
		if err := s.AddLink(ctx, "u", "A", tc[0], tc[1]); !errors.Is(err, ErrInvalid) {
			t.Fatal("invalid link accepted", tc[0], len(tc[1]), err)
		}
	}
	if _, err := s.Add(ctx, "u", "A", item); !errors.Is(err, ErrInvalid) {
		t.Fatal("membership without metadata", err)
	}
	in := sampleImport()
	in.Item = item
	if _, err := s.CommitImport(ctx, in, []string{"A"}); !errors.Is(err, ErrInvalid) {
		t.Fatal("import with reserved identifier", err)
	}
	if err := s.AddLink(ctx, "u", "A", item, exact); err != nil {
		t.Fatal(err)
	}
	if _, links, err := s.Collection(ctx, "u"); err != nil || links[item] != exact {
		t.Fatal("boundary payload", err)
	}
}

func TestLinkCleanupRollback(t *testing.T) {
	s := mustStore(t, "sqlite", ":memory:")
	ctx := t.Context()
	if err := s.AddLink(ctx, "u", "A", linkID(1), "{}"); err != nil {
		t.Fatal(err)
	}
	edges, err := s.List(ctx, "u")
	if err != nil || len(edges) != 1 {
		t.Fatal(edges, err)
	}
	if _, err := s.db.Exec("CREATE TRIGGER reject_cleanup BEFORE DELETE ON ls_links BEGIN SELECT RAISE(ABORT,'test failure'); END"); err != nil {
		t.Fatal(err)
	}
	if err := s.Unlink(ctx, "u", edges[0].ID); err == nil {
		t.Fatal("expected cleanup failure")
	}
	if got, err := s.List(ctx, "u"); err != nil || len(got) != 1 || got[0] != edges[0] {
		t.Fatal("partial unlink", got, err)
	}
}
