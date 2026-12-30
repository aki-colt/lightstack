package app

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"github.com/aki-colt/lightstack/internal/wire"
)

func TestWatchInterval(t *testing.T) {
	for _, tc := range []struct{ config, want time.Duration }{{0, 10 * time.Minute}, {time.Second, time.Second}, {-1, 0}} {
		ctx := t.Context()
		a, e := Open(ctx, t.TempDir(), "sqlite", filepath.Join(t.TempDir(), "state.db"))
		if e != nil {
			t.Fatal(e)
		}
		g := FolderGrants{Trees: []string{"Root=" + t.TempDir()}, Managers: []string{"tester"}, ReadOnly: []string{"Root"}, Initial: []wire.ScanRoot{{Path: "Root"}}, ScanInterval: tc.config}
		e = a.ConfigureManaged(ctx, g)
		if tc.want == 0 {
			if e == nil {
				t.Fatal("negative interval accepted")
			}
			a.Close()
			continue
		}
		if e != nil {
			t.Fatal(e)
		}
		r, e := a.Run(ctx, "tester", "tab", wire.Command{Op: "folders.list"})
		if e != nil || time.Duration(r.Folders.ScanIntervalSeconds)*time.Second != tc.want {
			t.Fatal(r.Folders, e)
		}
		if tc.config == time.Second {
			// Time the watch loop independently of SQLite creation and migrations.
			watch, cancel := context.WithTimeout(ctx, 4*time.Second)
			n := 0
			start := time.Now()
			a.WatchFolders(watch, func([]wire.ScanRoot) error {
				n++
				if n == 2 {
					cancel()
				}
				return nil
			})
			cancel()
			if n != 2 || time.Since(start) < time.Second {
				t.Fatal("configured timer", n, time.Since(start))
			}
		}
		a.Close()
	}
}
