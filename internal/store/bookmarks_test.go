package store

import (
	"crypto/rand"
	"database/sql"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
)

func testBookmarks(t *testing.T, a, b *Store) {
	ctx, user, item := t.Context(), rand.Text(), "书📚/第1版"
	original := Bookmark{Name: strings.Repeat("🎞", 80), Description: strings.Repeat("🗒", 500), Position: 21}
	saved, err := a.PutBookmark(ctx, user, item, original)
	if err != nil || saved.ID == "" || saved.Revision != 1 {
		t.Fatal(saved, err)
	}
	original.ID, original.Revision = saved.ID, 1
	if saved != original {
		t.Fatal("unexpected saved value")
	}
	for _, scope := range [][2]string{{user + "x", item}, {user, item + "x"}} {
		u, i := scope[0], scope[1]
		if got, err := b.Bookmarks(ctx, u, i); err != nil || len(got) != 0 {
			t.Fatal(got, err)
		}
		if _, err := b.PutBookmark(ctx, u, i, saved); !errors.Is(err, ErrConflict) {
			t.Fatal("cross-scope edit", err)
		}
		if err := b.DeleteBookmark(ctx, u, i, saved.ID, 1); !errors.Is(err, ErrConflict) {
			t.Fatal("cross-scope delete", err)
		}
	}
	if got, err := b.Bookmarks(ctx, user, item); err != nil || len(got) != 1 || got[0] != original {
		t.Fatal(got, err)
	}
	edit := saved
	edit.Name, edit.Description, edit.Position = "  转折 👩‍💻  ", " 前文\r\n后续 🎞  ", 0
	changed, err := b.PutBookmark(ctx, user, item, edit)
	if err != nil || changed != (Bookmark{ID: saved.ID, Name: "转折 👩‍💻", Description: "前文\r\n后续 🎞", Position: 21, Revision: 2}) {
		t.Fatal(changed, err)
	}
	if _, err := a.PutBookmark(ctx, user, item, saved); !errors.Is(err, ErrConflict) {
		t.Fatal("stale edit", err)
	}
	if err := a.DeleteBookmark(ctx, user, item, saved.ID, 1); !errors.Is(err, ErrConflict) {
		t.Fatal("stale delete", err)
	}
	for _, at := range []int64{0, 21, 0} {
		if _, err := b.PutBookmark(ctx, user, item, Bookmark{Name: "段落", Position: at}); err != nil {
			t.Fatal(err)
		}
	}
	got, err := a.Bookmarks(ctx, user, item)
	if err != nil || len(got) != 4 || got[0].Position != 0 || got[2].Position != 21 || got[0].ID >= got[1].ID || got[2].ID >= got[3].ID {
		t.Fatal(got, err)
	}
	if err := a.DeleteBookmark(ctx, user, item, saved.ID, 2); err != nil {
		t.Fatal(err)
	}
	if err := b.DeleteBookmark(ctx, user, item, saved.ID, 2); !errors.Is(err, ErrConflict) {
		t.Fatal("replayed delete", err)
	}
	if _, err := b.PutBookmark(ctx, user, item, changed); !errors.Is(err, ErrConflict) {
		t.Fatal("resurrected deleted bookmark", err)
	}
	if left, err := a.Bookmarks(ctx, user, item); err != nil || len(left) != 3 {
		t.Fatal(left, err)
	}
}

func TestBookmarkValidation(t *testing.T) {
	s := mustStore(t, "sqlite", ":memory:")
	ctx := t.Context()
	for i, b := range []Bookmark{
		{}, {Name: "  "}, {Name: "a\nb"}, {Name: "a\rb"}, {Name: "a\x00b"}, {Name: "\xff"},
		{Name: strings.Repeat("片", 81)}, {Name: "ok", Description: strings.Repeat("🎞", 501)},
		{Name: "ok", Description: "a\x00b"}, {Name: "ok", Description: "\xfe"}, {Name: "ok", Position: -1},
		{Name: "ok", Revision: 1}, {Name: "ok", ID: "absent"}, {Name: "ok", ID: "absent", Revision: -1},
	} {
		if _, err := s.PutBookmark(ctx, "u", "i", b); !errors.Is(err, ErrInvalid) {
			t.Errorf("case %d: %v", i, err)
		}
	}
	if err := s.DeleteBookmark(ctx, "u", "i", "id", 0); !errors.Is(err, ErrInvalid) {
		t.Fatal(err)
	}
	if _, err := s.Bookmarks(ctx, "", "i"); !errors.Is(err, ErrInvalid) {
		t.Fatal(err)
	}
	if _, err := s.PutBookmark(ctx, "u", "", Bookmark{Name: "title"}); !errors.Is(err, ErrInvalid) {
		t.Fatal(err)
	}
}

func testBookmarkRace(t *testing.T, a, b *Store) {
	ctx, user, item := t.Context(), rand.Text(), "v1"
	var first Bookmark
	for i := range 199 {
		v, err := a.PutBookmark(ctx, user, item, Bookmark{Name: "内容", Position: int64(i)})
		if err != nil {
			t.Fatal(i, err)
		}
		if i == 0 {
			first = v
		}
	}
	clients := []*Store{a, b}
	var wg sync.WaitGroup
	const writers = 8
	created := make(chan Bookmark, writers)
	edited := make(chan Bookmark, writers)
	for i := range writers {
		wg.Go(func() {
			db := clients[i%2]
			if v, err := db.PutBookmark(ctx, user, item, Bookmark{Name: "最后一个"}); err == nil {
				created <- v
			} else if !errors.Is(err, ErrInvalid) {
				t.Error(err)
			}
			input := first
			input.Name = "改名"
			if v, err := db.PutBookmark(ctx, user, item, input); err == nil {
				edited <- v
			} else if !errors.Is(err, ErrConflict) {
				t.Error(err)
			}
		})
	}
	wg.Wait()
	if len(created) != 1 || len(edited) != 1 {
		t.Fatalf("winners create=%d edit=%d", len(created), len(edited))
	}
	if got, err := a.Bookmarks(ctx, user, item); err != nil || len(got) != 200 {
		t.Fatal(len(got), err)
	}
	if _, err := a.PutBookmark(ctx, user, item+"x", Bookmark{Name: "其他版本"}); err != nil {
		t.Fatal(err)
	}
	if _, err := a.PutBookmark(ctx, user+"x", item, Bookmark{Name: "其他账号"}); err != nil {
		t.Fatal(err)
	}
	op := rand.Text()
	if _, err := a.CreateBookmarkOnce(ctx, user, item, op, Bookmark{Name: "补位"}); !errors.Is(err, ErrInvalid) {
		t.Fatal(err)
	}
	v := <-edited
	if err := b.DeleteBookmark(ctx, user, item, v.ID, v.Revision); err != nil {
		t.Fatal(err)
	}
	if err := a.DeleteBookmark(ctx, user, item, v.ID, v.Revision); !errors.Is(err, ErrConflict) {
		t.Fatal(err)
	}
	// A failed reservation rolls its receipt back. A successful replay at
	// full capacity returns the prior bookmark without reserving another slot.
	extra, err := b.CreateBookmarkOnce(ctx, user, item, op, Bookmark{Name: "补位"})
	if err != nil {
		t.Fatal(err)
	}
	if retry, err := a.CreateBookmarkOnce(ctx, user, item, op, Bookmark{Name: "补位"}); err != nil || retry != extra {
		t.Fatal(retry, err)
	}
	if _, err := a.PutBookmark(ctx, user, item, Bookmark{Name: "超限"}); !errors.Is(err, ErrInvalid) {
		t.Fatal(err)
	}
}

func TestBookmarksUpgradeAndSnapshot(t *testing.T) {
	ctx := t.Context()
	file := filepath.Join(t.TempDir(), "v3.db")
	db, err := sql.Open("sqlite", file)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	s := &Store{db: db, dialect: "sqlite"}
	statements := []string{"CREATE TABLE ls_schema(singleton INTEGER PRIMARY KEY, version_num INTEGER NOT NULL)", "INSERT INTO ls_schema VALUES (1,3)"}
	for v := 1; v <= 3; v++ {
		statements = append(statements, s.migration(v)...)
	}
	statements = append(statements,
		"INSERT INTO ls_settings VALUES ('u',false,'title')",
		"INSERT INTO ls_membership_clock VALUES ('u',9)",
		"INSERT INTO ls_memberships VALUES ('edge','u','folder','item',9)",
		"INSERT INTO ls_progress VALUES ('u','item',2,5,901)")
	for _, stmt := range statements {
		if _, err := db.ExecContext(ctx, stmt); err != nil {
			t.Fatal(err)
		}
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	snapshot, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	up := mustStore(t, "sqlite", file)
	op, input := rand.Text(), Bookmark{Name: "重启前", Position: 901}
	v, err := up.CreateBookmarkOnce(ctx, "u", "item", op, input)
	if err != nil {
		t.Fatal(err)
	}
	if err := up.Close(); err != nil {
		t.Fatal(err)
	}
	after := mustStore(t, "sqlite", file)
	if replay, err := after.CreateBookmarkOnce(ctx, "u", "item", op, input); err != nil || replay != v {
		t.Fatal("receipt lost after reopening", replay, err)
	}
	if got, err := after.Bookmarks(ctx, "u", "item"); err != nil || len(got) != 1 || got[0] != v {
		t.Fatal(got, err)
	}
	restored := filepath.Join(t.TempDir(), "restored.db")
	if err := os.WriteFile(restored, snapshot, 0600); err != nil {
		t.Fatal(err)
	}
	old, err := sql.Open("sqlite", restored)
	if err != nil {
		t.Fatal(err)
	}
	defer old.Close()
	for db, version := range map[*sql.DB]int{old: 3, after.db: schemaVersion} {
		var actual int
		err := db.QueryRowContext(ctx, `SELECT version_num FROM ls_schema,ls_progress,ls_settings,ls_membership_clock,ls_memberships
 WHERE epoch=2 AND write_seq=5 AND location_value=901 AND sort_order='title' AND enabled=false AND ticks=9 AND edge_id='edge' AND created_order=9`).Scan(&actual)
		if err != nil || actual != version {
			t.Fatal(actual, version, err)
		}
	}
	var count int
	if err := old.QueryRowContext(ctx, "SELECT COUNT(*) FROM sqlite_schema WHERE name LIKE 'ls_bookmark%'").Scan(&count); err != nil || count != 0 {
		t.Fatal(count, err)
	}
}

func testBookmarkReceipts(t *testing.T, a, b *Store) {
	ctx, user, item, op := t.Context(), rand.Text(), "edition", rand.Text()
	input := Bookmark{Name: " 晨光🌙 ", Description: " 片段 ", Position: 12}
	const parallel = 8
	results := make(chan Bookmark, parallel)
	var wg sync.WaitGroup
	for i := range parallel {
		wg.Go(func() {
			db := []*Store{a, b}[i%2]
			v, err := db.CreateBookmarkOnce(ctx, user, item, op, input)
			if err != nil {
				t.Error(err)
				return
			}
			results <- v
		})
	}
	wg.Wait()
	close(results)
	first := <-results
	if first.ID == "" || first.Revision != 1 || first.Name != "晨光🌙" || first.Description != "片段" {
		t.Fatal(first)
	}
	for v := range results {
		if v != first {
			t.Fatal("duplicate receipts", first, v)
		}
	}
	for _, scope := range [][2]string{{user + "x", item}, {user, item + "x"}} {
		v, err := b.CreateBookmarkOnce(ctx, scope[0], scope[1], op, input)
		if err != nil || v.ID == first.ID {
			t.Fatal("receipt scope", v, err)
		}
	}
	conflict := func(in Bookmark) {
		t.Helper()
		if _, err := b.CreateBookmarkOnce(ctx, user, item, op, in); !errors.Is(err, ErrConflict) {
			t.Fatal("expected conflicting replay", err)
		}
	}
	other := input
	other.Position++
	conflict(other)
	other = input
	other.Name += "x"
	conflict(other)
	other = input
	other.Description += "y"
	conflict(other)
	if _, err := a.CreateBookmarkOnce(ctx, user, item, op, first); !errors.Is(err, ErrInvalid) {
		t.Fatal(err)
	}
	if _, err := a.CreateBookmarkOnce(ctx, user, item, "", input); !errors.Is(err, ErrInvalid) {
		t.Fatal(err)
	}
	// An edit that leaves the text unchanged still invalidates the receipt.
	edited, err := b.PutBookmark(ctx, user, item, first)
	if err != nil {
		t.Fatal(err)
	}
	conflict(input)
	if err := b.DeleteBookmark(ctx, user, item, edited.ID, edited.Revision); err != nil {
		t.Fatal(err)
	}
	conflict(input)
	if got, err := a.Bookmarks(ctx, user, item); err != nil || len(got) != 0 {
		t.Fatal("replay recreated a deleted bookmark", got, err)
	}
}
