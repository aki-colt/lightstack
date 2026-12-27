package store

import (
	"crypto/rand"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
)

func sampleImport() Import {
	return Import{Library: rand.Text(), User: rand.Text(), Operation: rand.Text(), Fingerprint: rand.Text(), Item: rand.Text(), Path: "漫画/风景.cbz", Metadata: `{"title":"星空🎞","year":2024}`}
}

func testImports(t *testing.T, a, b *Store) {
	t.Helper()
	ctx := t.Context()
	in := sampleImport()
	if v, err := b.FindImport(ctx, in.Library, in.User, in.Operation); err != nil || v != (Import{}) {
		t.Fatal(v, err)
	}
	v, err := a.CommitImport(ctx, in, []string{"影视", "追更✨", "影视"})
	if err != nil || v != in {
		t.Fatal(v, err)
	}
	if got, err := b.FindImport(ctx, in.Library, in.User, in.Operation); err != nil || got != in {
		t.Fatal(got, err)
	}
	edges, err := b.List(ctx, in.User)
	if err != nil || len(edges) != 2 || edges[0].Item != in.Item || edges[1].Item != in.Item {
		t.Fatal(edges, err)
	}
	if err := b.Unlink(ctx, in.User, edges[0].ID); err != nil {
		t.Fatal(err)
	}
	// An exact retry is still a retry, even without a new staging path.
	for _, same := range []bool{true, false} {
		retry := in
		if !same {
			retry.Item, retry.Path = rand.Text(), "other.cbz"
		}
		got, err := b.CommitImport(ctx, retry, []string{"影视", "追更✨"})
		if err != nil || got != in {
			t.Fatal(got, err)
		}
	}
	conflict := in
	conflict.Fingerprint = rand.Text()
	if _, err := a.CommitImport(ctx, conflict, []string{"other"}); !errors.Is(err, ErrConflict) {
		t.Fatal(err)
	}
	if got, err := a.List(ctx, in.User); err != nil || len(got) != 1 || got[0] != edges[1] {
		t.Fatal("replayed membership mutation", got, err)
	}
	other := conflict
	other.User = "account-" + rand.Text()
	if _, err := a.CommitImport(ctx, other, nil); err != nil {
		t.Fatal(err)
	}
	separate := conflict
	separate.Library = rand.Text()
	if _, err := a.CommitImport(ctx, separate, nil); err != nil {
		t.Fatal(err)
	}
	if got, err := b.Imports(ctx, separate.Library); err != nil || len(got) != 1 || got[0] != separate {
		t.Fatal(got, err)
	}
	if other.User < in.User {
		in, other = other, in
	}
	if got, err := b.Imports(ctx, in.Library); err != nil || len(got) != 2 || got[0] != in || got[1] != other {
		t.Fatal(got, err)
	}
	large := sampleImport()
	large.Metadata = "\"" + strings.Repeat("🎞", 8191) + "ab\""
	large.Path = strings.Repeat("a", 512)
	folders := make([]string, 128)
	for i := range folders {
		folders[i] = fmt.Sprintf("%096d", i)
	}
	if _, err := a.CommitImport(ctx, large, folders); err != nil {
		t.Fatal(err)
	}
	if got, err := b.FindImport(ctx, large.Library, large.User, large.Operation); err != nil || got != large {
		t.Fatal("large metadata", err)
	}
	if got, err := b.List(ctx, large.User); err != nil || len(got) != 128 {
		t.Fatal(len(got), err)
	}
}

func testConcurrentImports(t *testing.T, a, b *Store) {
	t.Helper()
	ctx := t.Context()
	in := sampleImport()
	var wg sync.WaitGroup
	const clients = 8
	results := make(chan Import, clients)
	for i := range clients {
		wg.Go(func() {
			db := []*Store{a, b}[i%2]
			attempt := in
			attempt.Item = rand.Text()
			attempt.Path = attempt.Item + ".txt"
			v, err := db.CommitImport(ctx, attempt, []string{"first", "second"})
			if err != nil {
				t.Error(err)
				return
			}
			results <- v
		})
	}
	wg.Wait()
	close(results)
	if len(results) != clients {
		t.Fatal("missing response")
	}
	first := <-results
	for v := range results {
		if v != first {
			t.Fatal("duplicate receipts")
		}
	}
	if got, err := a.Imports(ctx, in.Library); err != nil || len(got) != 1 || got[0] != first {
		t.Fatal(got, err)
	}
	if got, err := b.List(ctx, in.User); err != nil || len(got) != 2 || got[0].Item != first.Item || got[1].Item != first.Item {
		t.Fatal(got, err)
	}
}

func TestImportValidationAndRollback(t *testing.T) {
	s := mustStore(t, "sqlite", ":memory:")
	ctx := t.Context()
	in := sampleImport()
	reject := func(v Import, folders []string) {
		t.Helper()
		if _, err := s.CommitImport(ctx, v, folders); !errors.Is(err, ErrInvalid) {
			t.Fatal("accepted invalid import", err)
		}
	}
	for _, name := range []string{"", "/abs", "./bad", "../escape", "a/../b", "x\\y", "C:/abs", "a\x00b", strings.Repeat("a", 513)} {
		bad := in
		bad.Path = name
		reject(bad, nil)
	}
	for _, metadata := range []string{"", "{", "\"\xff\"", "\"" + strings.Repeat("x", 32767) + "\""} {
		bad := in
		bad.Metadata = metadata
		reject(bad, nil)
	}
	reject(in, []string{"a", " "})
	reject(in, []string{strings.Repeat("字", 33)})
	reject(in, strings.Fields(strings.Repeat("a ", 129)))
	if _, err := s.db.Exec(`CREATE TRIGGER reject_second BEFORE INSERT ON ls_memberships WHEN EXISTS (SELECT 1 FROM ls_collection_labels WHERE account_id=NEW.account_id AND folder_id=NEW.folder_id AND label='bad') BEGIN SELECT RAISE(ABORT,'test failure'); END`); err != nil {
		t.Fatal(err)
	}
	if _, err := s.CommitImport(ctx, in, []string{"ok", "bad"}); err == nil {
		t.Fatal("accepted failed relationship")
	}
	if got, err := s.Imports(ctx, in.Library); err != nil || len(got) != 0 {
		t.Fatal(got, err)
	}
	if got, err := s.List(ctx, in.User); err != nil || len(got) != 0 {
		t.Fatal(got, err)
	}
	if got, err := s.CommitImport(ctx, in, []string{"ok"}); err != nil || got != in {
		t.Fatal(got, err)
	}
}

func TestImportUpgradeAndSnapshot(t *testing.T) {
	file := filepath.Join(t.TempDir(), "state.db")
	db, err := sql.Open("sqlite", file)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	s := &Store{db: db, dialect: "sqlite"}
	for _, stmt := range []string{"CREATE TABLE ls_schema(singleton INTEGER PRIMARY KEY, version_num INTEGER NOT NULL)", "INSERT INTO ls_schema VALUES (1,5)"} {
		if _, err := db.Exec(stmt); err != nil {
			t.Fatal(err)
		}
	}
	for v := 1; v <= 5; v++ {
		for _, stmt := range s.migration(v) {
			if _, err := db.Exec(stmt); err != nil {
				t.Fatal(err)
			}
		}
	}
	ctx := t.Context()
	mark := Bookmark{Name: "书签", Position: 7}
	saved, err := s.CreateBookmarkOnce(ctx, "u", "item", "op", mark)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	snapshot, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	up := mustStore(t, "sqlite", file)
	in := sampleImport()
	if _, err := up.CommitImport(ctx, in, []string{"新收藏"}); err != nil {
		t.Fatal(err)
	}
	if err := up.Close(); err != nil {
		t.Fatal(err)
	}
	reopened := mustStore(t, "sqlite", file)
	if got, err := reopened.FindImport(ctx, in.Library, in.User, in.Operation); err != nil || got != in {
		t.Fatal(got, err)
	}
	if got, err := reopened.CreateBookmarkOnce(ctx, "u", "item", "op", mark); err != nil || got != saved {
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
	for db, version := range map[*sql.DB]int{old: 5, reopened.db: schemaVersion} {
		var actual int
		var id string
		if err := db.QueryRow(`SELECT version_num,r.bookmark_id FROM ls_schema,ls_bookmark_receipts r JOIN ls_bookmarks b ON r.bookmark_id=b.bookmark_id WHERE b.location_value=7`).Scan(&actual, &id); err != nil || actual != version || id != saved.ID {
			t.Fatal(actual, id, err)
		}
	}
	var count int
	if err := old.QueryRow("SELECT COUNT(*) FROM sqlite_schema WHERE name='ls_imports'").Scan(&count); err != nil || count != 0 {
		t.Fatal(count, err)
	}
}
