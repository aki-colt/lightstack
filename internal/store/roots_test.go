package store

import (
	"crypto/rand"
	"crypto/sha256"
	"errors"
	"fmt"
	"path/filepath"
	"strings"
	"sync"
	"testing"
)

func testScanRoots(t *testing.T, a, b *Store) {
	t.Helper()
	ctx := t.Context()
	library := fmt.Sprintf("%x", sha256.Sum256([]byte(rand.Text())))
	other := fmt.Sprintf("%x", sha256.Sum256([]byte(rand.Text())))
	if rev, data, err := a.ScanRoots(ctx, library); err != nil || rev != "" || data != "" {
		t.Fatal("unexpected initial configuration", rev, data, err)
	}
	// Both initial creation and subsequent edits must have exactly one winner.
	var expected string
	for range 2 {
		type change struct{ revision, data string }
		wins := make(chan change, 8)
		var wg sync.WaitGroup
		for i := range cap(wins) {
			wg.Go(func() {
				db := []*Store{a, b}[i%2]
				data := fmt.Sprintf(`[{"Path":"磁盘/影片🎞/%d"}]`, i)
				rev, err := db.SetScanRoots(ctx, library, expected, data)
				if err == nil {
					wins <- change{rev, data}
				} else if !errors.Is(err, ErrConflict) || rev != "" {
					t.Errorf("unexpected loser result: %q, %v", rev, err)
				}
			})
		}
		wg.Wait()
		if len(wins) != 1 {
			t.Fatalf("got %d winning updates", len(wins))
		}
		win := <-wins
		rev, data, err := b.ScanRoots(ctx, library)
		if err != nil || rev == "" || rev == expected || rev != win.revision || data != win.data {
			t.Fatal("unexpected winner", rev, data, err)
		}
		expected = rev
	}
	if rev, data, err := a.ScanRoots(ctx, other); err != nil || rev != "" || data != "" {
		t.Fatal("configuration leaked across libraries", rev, data, err)
	}
	maxData := `["` + strings.Repeat("🎞", 16383) + `"]`
	rev, err := b.SetScanRoots(ctx, library, expected, maxData)
	if err != nil {
		t.Fatal(err)
	}
	if got, data, err := a.ScanRoots(ctx, library); err != nil || got != rev || data != maxData {
		t.Fatal("64 KiB round trip", got, len(data), err)
	}
	if _, err := a.SetScanRoots(ctx, library, rev, "[]"); err != nil {
		t.Fatal(err)
	}
	if _, err := b.SetScanRoots(ctx, library, "", "[]"); !errors.Is(err, ErrConflict) {
		t.Fatal("empty list must retain revision", err)
	}
}

func TestScanRootValidation(t *testing.T) {
	s := mustStore(t, "sqlite", ":memory:")
	ctx := t.Context()
	key := strings.Repeat("a", 64)
	for _, invalid := range []string{"", key[:63], key + "f", strings.Repeat("x", 64)} {
		if _, _, err := s.ScanRoots(ctx, invalid); !errors.Is(err, ErrInvalid) {
			t.Fatal("accepted invalid library query", err)
		}
		if _, err := s.SetScanRoots(ctx, invalid, "", "[]"); !errors.Is(err, ErrInvalid) {
			t.Fatal("accepted invalid library write", err)
		}
	}
	for _, payload := range []string{"", "{", "\"\xff\"", "[]" + strings.Repeat(" ", 65535)} {
		if _, err := s.SetScanRoots(ctx, key, "", payload); !errors.Is(err, ErrInvalid) {
			t.Fatal("accepted invalid JSON", err)
		}
	}
}

func TestScanRootUpgrade(t *testing.T) {
	file := filepath.Join(t.TempDir(), "state.db")
	ctx := t.Context()
	key := strings.Repeat("a", 64)
	old := mustStore(t, "sqlite", file)
	if err := old.SetSourceSelection(ctx, key, "", []string{"openlibrary"}); err != nil {
		t.Fatal(err)
	}
	for _, q := range []string{"DROP TABLE ls_scan_roots", "UPDATE ls_schema SET version_num=9"} {
		if _, err := old.db.ExecContext(ctx, q); err != nil {
			t.Fatal(err)
		}
	}
	if err := old.Close(); err != nil {
		t.Fatal(err)
	}
	up := mustStore(t, "sqlite", file)
	const data = `[{"Path":"书架","Storage":true}]`
	rev, err := up.SetScanRoots(ctx, key, "", data)
	if err != nil {
		t.Fatal(err)
	}
	if err := up.Close(); err != nil {
		t.Fatal(err)
	}
	reopened := mustStore(t, "sqlite", file)
	if got, cfg, err := reopened.ScanRoots(ctx, key); err != nil || got != rev || cfg != data {
		t.Fatal(got, cfg, err)
	}
	if ids, _, err := reopened.SourceSelection(ctx, key); err != nil || len(ids) != 1 || ids[0] != "openlibrary" {
		t.Fatal("lost prior preferences", ids, err)
	}
}
