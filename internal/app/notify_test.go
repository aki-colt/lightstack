//go:build darwin || linux || windows

package app

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/aki-colt/lightstack/internal/wire"
)

func TestWatchExternalDirectoryChanges(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 12*time.Second)
	defer cancel()
	home, dir := t.TempDir(), t.TempDir()
	a, e := Open(ctx, home, "sqlite", filepath.Join(t.TempDir(), "state.db"))
	if e != nil {
		t.Fatal(e)
	}
	defer a.Close()
	if e = a.ConfigureManaged(ctx, FolderGrants{Trees: []string{"Root=" + dir}, Managers: []string{"tester"}, ReadOnly: []string{"Root"}, Initial: []wire.ScanRoot{{Path: "Root"}}}); e != nil {
		t.Fatal(e)
	}
	sub := filepath.Join(dir, "sub")
	if e = os.Mkdir(sub, 0700); e != nil {
		t.Fatal(e)
	}
	first := filepath.Join(sub, "a.txt")
	next := filepath.Join(sub, "b.txt")
	var phase int
	var id string
	err := a.WatchFolders(ctx, func(roots []wire.ScanRoot) error {
		switch phase {
		case 0:
			phase++
			if e := os.WriteFile(first, []byte("chapter one"), 0600); e != nil {
				return e
			}
			then := time.Now().Add(-time.Hour)
			return os.Chtimes(first, then, then)
		case 1:
			if roots[0].Count != 1 {
				return nil
			}
			id = a.Media.Snapshot()[0].ID
			phase++
			return os.Rename(first, next)
		case 2:
			src, e := a.Media.Source(id)
			if e != nil || src.Path != "sub/b.txt" {
				t.Fatalf("renamed item not available: %v %v", src.Path, e)
			}
			phase++
			cancel()
		}
		return nil
	})
	if phase != 3 {
		t.Fatal(phase, err)
	}
}
