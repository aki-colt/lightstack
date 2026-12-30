package store

import (
	"context"
	"crypto/rand"
	"database/sql"
	"errors"
	"os"
	"path/filepath"
	"sync"
	"testing"
)

func mustStore(t *testing.T, driver, dsn string) *Store {
	t.Helper()
	s, err := Open(t.Context(), driver, dsn)
	if err != nil {
		t.Fatalf("%s open: %v", driver, err)
	}
	t.Cleanup(func() {
		if err := s.Close(); err != nil {
			t.Error(err)
		}
	})
	return s
}

// Network tests opt in with a dedicated, disposable database per backend.
// Never truncate a shared database: every run uses a distinct account.
func TestContract(t *testing.T) {
	for _, tc := range []struct{ driver, env string }{
		{"sqlite", ""}, {"postgres", "LIGHTSTACK_TEST_POSTGRES"}, {"mariadb", "LIGHTSTACK_TEST_MARIADB"},
	} {
		t.Run(tc.driver, func(t *testing.T) {
			dsn := filepath.Join(t.TempDir(), "state.db")
			if tc.env != "" {
				dsn = os.Getenv(tc.env)
				if dsn == "" {
					t.Skip("Set " + tc.env + " to an isolated test database")
				}
			}
			s := mustStore(t, tc.driver, dsn)
			peer := mustStore(t, tc.driver, dsn)
			ctx := t.Context()
			user := rand.Text()
			{
				initial, rev, err := s.WebThemes(ctx, user)
				if err != nil || initial != "{}" || rev != "" {
					t.Fatal(initial, rev, err)
				}
				first, err := s.SaveWebThemes(ctx, user, "sample", "")
				if err != nil || first == "" {
					t.Fatal(err)
				}
				if got, v, err := peer.WebThemes(ctx, user); err != nil || got != "sample" || v != first {
					t.Fatal(got, v, err)
				}
				if _, err := peer.SaveWebThemes(ctx, user, "second", first); err != nil {
					t.Fatal(err)
				}
				for _, stale := range []string{"", first} {
					if _, err := s.SaveWebThemes(ctx, user, "lost", stale); !errors.Is(err, ErrConflict) {
						t.Fatal("stale themes", err)
					}
				}
				if other, _, err := s.WebThemes(ctx, user+"x"); err != nil || other != "{}" {
					t.Fatal("cross-account", err)
				}
			}
			const family = "{\"demo\":{}}"
			if err := s.SaveFamilyState(ctx, user, family, ""); err != nil {
				t.Fatal(err)
			}
			payload, revision, err := peer.FamilyState(ctx, user)
			if err != nil || payload != family || revision == "" {
				t.Fatal("family not persisted", err)
			}
			if err = s.SaveFamilyState(ctx, user, "{}", revision); err != nil {
				t.Fatal(err)
			}
			for _, stale := range []string{"", revision} {
				if err := peer.SaveFamilyState(ctx, user, family, stale); !errors.Is(err, ErrConflict) {
					t.Fatal("stale household write", err)
				}
			}
			const item = "册/一"
			for _, choice := range []string{"off", "test-track", "auto"} {
				if err := s.SetSubtitle(ctx, user, item, choice); err != nil {
					t.Fatal(err)
				}
				if got, err := peer.Subtitle(ctx, user, item); err != nil || got != choice {
					t.Fatal(got, err)
				}
				if got, err := peer.Subtitle(ctx, user+"-peer", item); err != nil || got != "auto" {
					t.Fatal(got, err)
				}
			}
			initial, err := s.Read(ctx, user, item)
			if err != nil || initial != (Progress{}) {
				t.Fatal(initial, err)
			}
			first, err := s.Claim(ctx, user, item)
			if err != nil || first != (Progress{Epoch: 1}) {
				t.Fatal(first, err)
			}
			if _, err := s.Save(ctx, user, item, first.Epoch, 1, 9000); err != nil {
				t.Fatal(err)
			}
			second, err := peer.Claim(ctx, user, item)
			if err != nil || second != (Progress{Epoch: 2, Position: 9000}) {
				t.Fatal(second, err)
			}
			if _, err := s.Save(ctx, user, item, first.Epoch, 2, 11000); !errors.Is(err, ErrConflict) {
				t.Fatalf("old epoch: %v", err)
			}
			saved, err := peer.Save(ctx, user, item, second.Epoch, 2, 6000)
			if err != nil || saved != (Progress{Epoch: 2, Seq: 2, Position: 6000}) {
				t.Fatal(saved, err)
			}
			if _, err := peer.Save(ctx, user, item, second.Epoch, 1, 9500); !errors.Is(err, ErrConflict) {
				t.Fatalf("out of order: %v", err)
			}
			for _, identity := range [][2]string{{user + "x", item}, {user, item + "x"}} {
				if got, err := s.Read(ctx, identity[0], identity[1]); err != nil || got != (Progress{}) {
					t.Fatalf("cross-scope progress: %v %v", got, err)
				}
			}
			visible := map[string]int64{}
			if err := s.VisitPositions(ctx, user, func(id string, at int64) { visible[id] = at }); err != nil || visible[item] != 6000 {
				t.Fatal("missing confirmed rewind", visible, err)
			}
			if err := s.VisitPositions(ctx, user+"x", func(id string, at int64) { t.Fatal("foreign progress", id) }); err != nil {
				t.Fatal(err)
			}
			a, err := s.Add(ctx, user, "周末🎞", item)
			if err != nil || a.ID == "" {
				t.Fatal(a, err)
			}
			again, err := peer.Add(ctx, user, a.Folder, item)
			if err != nil || a != again {
				t.Fatal(again, err)
			}
			b, err := s.Add(ctx, user, "在追", item)
			if err != nil || b.ID == a.ID {
				t.Fatal(b, err)
			}
			if err := peer.Unlink(ctx, user+"x", a.ID); !errors.Is(err, ErrConflict) {
				t.Fatalf("unauthorized unlink: %v", err)
			}
			if err := s.Unlink(ctx, user, a.ID); err != nil {
				t.Fatal(err)
			}
			got, err := peer.List(ctx, user)
			if err != nil || len(got) != 1 || got[0] != b {
				t.Fatal(got, err)
			}
			replaced, err := peer.Add(ctx, user, a.Folder, item)
			if err != nil || replaced.ID == a.ID {
				t.Fatal(replaced, err)
			}
			if err := s.Unlink(ctx, user, a.ID); !errors.Is(err, ErrConflict) {
				t.Fatalf("stale removal: %v", err)
			}
			reopened := mustStore(t, tc.driver, dsn)
			if got, err := reopened.List(ctx, user); err != nil || len(got) != 2 {
				t.Fatal(got, err)
			}
			if got, err := reopened.Read(ctx, user, item); err != nil || got != saved {
				t.Fatal(got, err)
			}
			if on, order, err := s.Preferences(ctx, user); err != nil || !on || order != "recent" {
				t.Fatal(on, order, err)
			}
			if err := s.SetPreferences(ctx, user, false, "title"); err != nil {
				t.Fatal(err)
			}
			if err := s.SetPreferences(ctx, user, true, "density"); !errors.Is(err, ErrInvalid) {
				t.Fatal(err)
			}
			if on, order, err := peer.Preferences(ctx, user); err != nil || on || order != "title" {
				t.Fatal(on, order, err)
			}
			if on, order, err := peer.Preferences(ctx, user+"x"); err != nil || !on || order != "recent" {
				t.Fatal(on, order, err)
			}
			if err := peer.SetPreferences(ctx, user, true, "recent"); err != nil {
				t.Fatal(err)
			}
			if on, order, err := s.Preferences(ctx, user); err != nil || !on || order != "recent" {
				t.Fatal(on, order, err)
			}
			testRecent(t, s, peer, user+"-recent")
			testCollectionTree(t, s, peer)
			testLinks(t, s, peer)
			testLinkLimit(t, s, peer)
			testConcurrentWrites(t, s, peer, user)
			testBookmarks(t, s, peer)
			testBookmarkRace(t, s, peer)
			testBookmarkReceipts(t, s, peer)
			testImports(t, s, peer)
			testConcurrentImports(t, s, peer)
			testDevices(t, s, peer)
			testSourceSelection(t, s, peer, user)
			testScanRoots(t, s, peer)
			const record = `{"Title":"秋日 🍁","Year":2026}`
			if err := s.PutEditorial(ctx, user, item, record); err != nil {
				t.Fatal(err)
			}
			if err := s.PutEditorial(ctx, user, item, "{}"); err == nil {
				t.Fatal("overwritten editorial record")
			}
			if rows, err := peer.Editorial(ctx, user); err != nil || rows[item] != record {
				t.Fatal("metadata mismatch", err)
			}
			if rows, err := peer.Editorial(ctx, user+"-other"); err != nil || len(rows) != 0 {
				t.Fatal("library scope mismatch", err)
			}
		})
	}
}

func testConcurrentWrites(t *testing.T, a, b *Store, user string) {
	t.Helper()
	ctx := t.Context()
	const parallel = 8
	const item = "race"
	participants := []*Store{a, b}
	var wg sync.WaitGroup
	epochs := make(chan int64, parallel)
	ids := make(chan string, parallel)
	for i := range parallel {
		wg.Go(func() {
			db := participants[i%2]
			claim, err := db.Claim(ctx, user, item)
			if err != nil {
				t.Error(err)
				return
			}
			epochs <- claim.Epoch
			edge, err := db.Add(ctx, user, "series", item)
			if err != nil {
				t.Error(err)
				return
			}
			ids <- edge.ID
		})
	}
	wg.Wait()
	close(epochs)
	close(ids)
	seen := map[int64]bool{}
	for n := range epochs {
		seen[n] = true
	}
	if len(seen) != parallel || !seen[parallel] {
		t.Fatalf("lost claims: %v", seen)
	}
	unique := map[string]bool{}
	for id := range ids {
		unique[id] = true
	}
	if len(unique) != 1 {
		t.Fatalf("duplicate memberships: %v", unique)
	}
	wins := make(chan bool, parallel)
	for i := range parallel {
		wg.Go(func() {
			_, err := participants[i%2].Save(ctx, user, item, parallel, 1, int64(100+i))
			if err == nil {
				wins <- true
			} else if !errors.Is(err, ErrConflict) {
				t.Error(err)
			}
		})
	}
	wg.Wait()
	if len(wins) != 1 {
		t.Fatalf("expected one winner, got %d", len(wins))
	}
}

func TestRejectInvalid(t *testing.T) {
	ctx := t.Context()
	for _, driver := range []string{"unknown", "postgres", "mariadb", "sqlite"} {
		if _, err := Open(ctx, driver, ""); err == nil {
			t.Fatalf("opened empty DSN for %s", driver)
		}
	}
	db := mustStore(t, "sqlite", ":memory:")
	if _, err := db.Save(ctx, "u", "i", 1, 1, -1); err == nil {
		t.Fatal("negative position")
	}
	if _, err := db.Add(ctx, "u", "", "i"); err == nil {
		t.Fatal("blank folder")
	}
	if _, err := db.Claim(ctx, "", "i"); err == nil {
		t.Fatal("blank user")
	}
	canceled, cancel := context.WithCancel(ctx)
	cancel()
	if _, err := db.Add(canceled, "u", "f", "i"); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
}

func TestUnsupportedSchema(t *testing.T) {
	file := filepath.Join(t.TempDir(), "state.db")
	db := mustStore(t, "sqlite", file)
	if _, err := db.db.Exec("UPDATE ls_schema SET version_num=99"); err != nil {
		t.Fatal(err)
	}
	if _, err := Open(t.Context(), "sqlite", file); !errors.Is(err, ErrSchema) {
		t.Fatalf("expected refusal, got %v", err)
	}
	var v int
	if err := db.db.QueryRow("SELECT version_num FROM ls_schema").Scan(&v); err != nil || v != 99 {
		t.Fatal(v, err)
	}
}

func TestUpgradeAndReopen(t *testing.T) {
	file := filepath.Join(t.TempDir(), "state.db")
	db, err := sql.Open("sqlite", file)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	ctx := t.Context()
	edge := Membership{ID: "old", FolderID: "folder", Folder: "folder", Item: "item"}
	for _, stmt := range []string{
		"CREATE TABLE ls_schema (singleton INTEGER PRIMARY KEY, version_num INTEGER NOT NULL)",
		"INSERT INTO ls_schema VALUES (1,1)",
		"CREATE TABLE ls_memberships(edge_id TEXT PRIMARY KEY,account_id TEXT NOT NULL,folder_id TEXT NOT NULL,item_id TEXT NOT NULL,UNIQUE(account_id,folder_id,item_id))",
		"INSERT INTO ls_memberships VALUES ('old','u','folder','item')",
		"CREATE TABLE ls_progress(account_id TEXT NOT NULL,item_id TEXT NOT NULL,epoch BIGINT NOT NULL,write_seq BIGINT NOT NULL,location_value BIGINT NOT NULL,PRIMARY KEY(account_id,item_id))",
		"INSERT INTO ls_progress VALUES ('u','item',12,4,67890)",
	} {
		if _, err := db.Exec(stmt); err != nil {
			t.Fatal(err)
		}
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	// Snapshot a fully closed database. The test restores to a separate
	// location and never overwrites a database with post-migration writes.
	snapshot, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	up := mustStore(t, "sqlite", file)
	if err := up.SetPreferences(ctx, "u", false, "title"); err != nil {
		t.Fatal(err)
	}
	if err := up.Close(); err != nil {
		t.Fatal(err)
	}
	reopened := mustStore(t, "sqlite", file)
	if on, order, err := reopened.Preferences(ctx, "u"); err != nil || on || order != "title" {
		t.Fatal(on, order, err)
	}
	if got, err := reopened.List(ctx, "u"); err != nil || len(got) != 1 || got[0] != edge {
		t.Fatal(got, err)
	}
	if c, err := reopened.CollectionTree(ctx, "u"); err != nil || len(c.Parents["folder"]) != 1 || c.Parents["folder"][0] != "" {
		t.Fatal("missing migrated folder", err)
	}
	if p, err := reopened.Read(ctx, "u", "item"); err != nil || p != (Progress{Epoch: 12, Seq: 4, Position: 67890}) {
		t.Fatal(p, err)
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
	var version int
	var id string
	var p Progress
	err = old.QueryRowContext(ctx, `SELECT version_num,edge_id,epoch,write_seq,location_value
 FROM ls_schema CROSS JOIN ls_progress CROSS JOIN ls_memberships`).Scan(&version, &id, &p.Epoch, &p.Seq, &p.Position)
	if err != nil || version != 1 || id != edge.ID || p != (Progress{Epoch: 12, Seq: 4, Position: 67890}) {
		t.Fatal(version, id, p, err)
	}
}

func testRecent(t *testing.T, first, second *Store, user string) {
	t.Helper()
	ctx := t.Context()
	a, err := first.Add(ctx, user, "A", "x")
	if err != nil {
		t.Fatal(err)
	}
	b, err := second.Add(ctx, user, "Z", "z")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := first.Add(ctx, user, a.Folder, a.Item); err != nil {
		t.Fatal(err)
	}
	got, err := second.List(ctx, user)
	if err != nil || len(got) != 2 || got[0] != b || got[1] != a {
		t.Fatalf("expected latest new membership first, got %v, %v", got, err)
	}
	if err := first.Unlink(ctx, user, a.ID); err != nil {
		t.Fatal(err)
	}
	readded, err := second.Add(ctx, user, a.Folder, a.Item)
	if err != nil {
		t.Fatal(err)
	}
	got, err = first.List(ctx, user)
	if err != nil || len(got) != 2 || got[0] != readded || got[1] != b {
		t.Fatalf("expected re-created membership first, got %v, %v", got, err)
	}
}

func testSourceSelection(t *testing.T, a, b *Store, user string) {
	t.Helper()
	ctx := t.Context()
	if selection, rev, e := a.SourceSelection(ctx, user); e != nil || len(selection) != 0 || rev != "" {
		t.Fatal(selection, rev, e)
	}
	if err := a.SetSourceSelection(ctx, user, "", []string{"a", "b"}); err != nil {
		t.Fatal(err)
	}
	if err := b.SetSourceSelection(ctx, user, "", nil); !errors.Is(err, ErrConflict) {
		t.Fatal("stale empty", err)
	}
	selected, rev, e := b.SourceSelection(ctx, user)
	if e != nil || len(selected) != 2 || selected[1] != "b" || rev == "" {
		t.Fatal(selected, e)
	}
	if err := b.SetSourceSelection(ctx, user, rev, nil); err != nil {
		t.Fatal(err)
	}
	if err := a.SetSourceSelection(ctx, user, rev, selected); !errors.Is(err, ErrConflict) {
		t.Fatal("stale enable", err)
	}
	if selected, next, e := a.SourceSelection(ctx, user); e != nil || len(selected) != 0 || next == rev {
		t.Fatal("unexpected grants", e)
	}

	if _, e := a.db.ExecContext(ctx, a.bind("UPDATE ls_source_grants SET selection_json='bad' WHERE account_id=?"), user); e != nil {
		t.Fatal(e)
	}
	ids, rev, e := a.SourceSelection(ctx, user)
	if !errors.Is(e, ErrInvalid) || len(ids) != 0 || rev == "" {
		t.Fatal("corrupt grants should be off and resettable", e)
	}
	if e = a.SetSourceSelection(ctx, user, rev, nil); e != nil {
		t.Fatal(e)
	}
}
