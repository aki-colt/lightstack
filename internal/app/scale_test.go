//go:build darwin || linux

package app

import (
	"fmt"
	"github.com/aki-colt/lightstack/internal/wire"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

func TestWatchScale(t *testing.T) {
	if os.Getenv("LIGHTSTACK_SCALE_SAMPLE") == "" {
		t.Skip("set LIGHTSTACK_SCALE_SAMPLE to a generated valid MP4")
	}
	ctx := t.Context()
	home, one, two, db := t.TempDir(), t.TempDir(), t.TempDir(), filepath.Join(t.TempDir(), "index.db")
	start := func() *App {
		a, e := Open(ctx, home, "sqlite", db)
		if e != nil {
			t.Fatal(e)
		}
		if e = a.ConfigureImports(nil, []string{"owner"}); e != nil {
			t.Fatal(e)
		}
		e = a.ConfigureManaged(ctx, FolderGrants{Trees: []string{"One=" + one, "Two=" + two}, Managers: []string{"owner"}, WatchStorage: []string{"One", "Two"}, Initial: []wire.ScanRoot{{Path: "One", Storage: true, Primary: true}, {Path: "Two", Storage: true}}, WatchPrefix: "nas-"})
		if e != nil {
			t.Fatal(e)
		}
		return a
	}
	mp4, e := os.ReadFile(os.Getenv("LIGHTSTACK_SCALE_SAMPLE"))
	if e != nil {
		t.Fatal(e)
	}
	if len(mp4) > 2<<20 {
		t.Fatal("expected a short sample")
	}
	// Append an ISO BMFF free-space box extending through EOF.
	sparse := os.Getenv("LIGHTSTACK_SCALE_DENSE") == ""
	if sparse {
		mp4 = append(mp4, 0, 0, 0, 0, 'f', 'r', 'e', 'e')
	}
	var first string
	for i := range 500 {
		d := one
		if i%2 == 1 {
			d = two
		}
		p := filepath.Join(d, fmt.Sprintf("Sample %03d.mp4", i))
		if i == 0 {
			first = p
		}
		if e = os.WriteFile(p, mp4, 0600); e != nil {
			t.Fatal(e)
		}
		if sparse {
			if e = os.Truncate(p, 32<<20); e != nil {
				t.Fatal(e)
			}
		}
	}
	a := start()
	defer func() { a.Close() }()
	now := time.Now().Add(2 * time.Minute)
	pass := func(name string, n int) {
		t.Helper()
		started := time.Now()
		if e := a.refresh(ctx, now, true); e != nil {
			t.Fatal(e)
		}
		now = now.Add(30 * time.Second)
		elapsed := time.Since(started)
		var bytes int64
		var reused, indexed int
		for _, d := range a.scan.active {
			bytes += d.stats.ReadBytes
			reused += d.stats.Reused
			indexed += d.stats.Indexed
		}
		if len(a.Media.Snapshot()) != n {
			t.Fatalf("%s items=%d indexed=%d", name, len(a.Media.Snapshot()), indexed)
		}
		var m runtime.MemStats
		runtime.ReadMemStats(&m)
		t.Logf("%s elapsed=%v indexed=%d reused=%d video_bytes=%d heap=%d", name, elapsed, indexed, reused, bytes, m.HeapAlloc)
		if name == "index" && (bytes <= 0 || bytes > 500*(2<<20)) {
			t.Fatal("expected bounded probe", bytes)
		}
		if n == 500 && name != "index" && bytes != 0 {
			t.Fatal("read unchanged content", bytes)
		}
	}
	pass("observe", 0)
	pass("index", 500)
	pass("unchanged", 500)
	a.Close()
	before := time.Now()
	a = start()
	pass("restart", 500)
	t.Log("reopen+restore", time.Since(before))
	if e := os.Rename(first, filepath.Join(two, "moved.mp4")); e != nil {
		t.Fatal(e)
	}
	pass("external_move", 500)
}
