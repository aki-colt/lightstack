package store

import (
	"context"
	"crypto/rand"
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
			const item = "册/一"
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
			testConcurrentWrites(t, s, peer, user)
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
	db := mustStore(t, "sqlite", file)
	ctx := t.Context()
	edge, err := db.Add(ctx, "u", "folder", "item")
	if err != nil {
		t.Fatal(err)
	}
	for _, stmt := range []string{"DROP TABLE ls_settings", "UPDATE ls_schema SET version_num=1"} {
		if _, err := db.db.Exec(stmt); err != nil {
			t.Fatal(err)
		}
	}
	if err := db.Close(); err != nil {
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
}
