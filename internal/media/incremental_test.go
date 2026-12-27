//go:build darwin || linux

package media

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

// A legacy movie must keep its old key across the first upgrade pass,
// then be restorable without opening its body on the next launch.
func TestLegacyWatchIdentityAndDelta(t *testing.T) {
	dir := t.TempDir()
	name := filepath.Join(dir, "movie.mp4")
	if e := os.WriteFile(name, fixtureMovie(), 0600); e != nil {
		t.Fatal(e)
	}
	legacy, e := OpenScoped(t.Context(), dir, "nas-Video")
	if e != nil {
		t.Fatal(e)
	}
	id := legacy.Items[0].ID
	legacy.Close()
	now := time.Now().Add(time.Hour)
	l, e := OpenWatched(dir, "nas-Video")
	if e != nil {
		t.Fatal(e)
	}
	idx := DecodeIndex(nil, now.UnixNano())
	scan := func() RefreshStats {
		p := PlanScan(map[*Library]*FileIndex{l: idx})
		r, e := l.RefreshIndexed(t.Context(), now, true, p)
		if e != nil {
			t.Fatal(e)
		}
		now = now.Add(time.Minute)
		return r
	}
	scan()
	r := scan()
	if r.LegacyVideos != 1 || r.VideoHashes != 1 || r.VideoHashBytes != int64(len(fixtureMovie())) || r.VideoProbeBytes <= 0 || r.ReadBytes != r.VideoHashBytes+r.VideoProbeBytes {
		t.Fatal("unexpected legacy reads", r)
	}
	if len(l.Items) != 1 || l.Items[0].ID != id || l.files[id].digest == "" {
		t.Fatal("old ID changed")
	}
	_, delta := idx.Delta(l, true)
	l.Close()
	idx = DecodeIndex(delta, now.UnixNano())
	l, e = OpenWatched(dir, "nas-Video")
	if e != nil {
		t.Fatal(e)
	}
	defer l.Close()
	if r := scan(); r.Reused != 1 || r.ReadBytes != 0 || l.Items[0].ID != id {
		t.Fatal(r)
	}
	if _, d := idx.Delta(l, true); len(d) != 0 {
		t.Fatal("unchanged writes", len(d))
	}
	if idx.LegacyUntil != 0 {
		t.Fatal("legacy work was not checkpointed")
	}
	// A copied file can have an mtime older than the migration itself.
	extra := filepath.Join(dir, "added.mp4")
	if e = os.WriteFile(extra, fixtureMovie(), 0600); e != nil {
		t.Fatal(e)
	}
	old := time.Unix(10000000, 0)
	if e = os.Chtimes(extra, old, old); e != nil {
		t.Fatal(e)
	}
	scan()
	if r := scan(); r.LegacyVideos != 0 || r.VideoHashes != 0 || r.VideoHashBytes != 0 || r.VideoProbeBytes == 0 || r.Indexed != 1 || r.Reused != 1 {
		t.Fatal("new file triggered legacy read", r)
	}

}
func TestProgressRateLimit(t *testing.T) {
	var seen []int64
	var stats RefreshStats
	meter := scanMeter{stats: &stats, report: func(s RefreshStats) { seen = append(seen, s.ReadBytes) }}
	meter.tick()
	stats.ReadBytes = 42
	meter.tick()
	meter.next = time.Now().Add(-1 * time.Second)
	meter.tick()
	if len(seen) != 2 || seen[0] != 0 || seen[1] != 42 {
		t.Fatal(seen)
	}
}

func TestWatchedVideoSkipsContentDigest(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "movie.mp4")
	if e := os.WriteFile(path, fixtureMovie(), 0600); e != nil {
		t.Fatal(e)
	}
	l, e := OpenWatched(dir, "Movies")
	if e != nil {
		t.Fatal(e)
	}
	defer l.Close()
	for i := 1; i <= 2; i++ {
		if _, e = l.Refresh(t.Context(), time.Now().Add(time.Duration(i)*time.Minute), true); e != nil {
			t.Fatal(e)
		}
	}
	if len(l.Items) != 1 {
		t.Fatal(l.Items)
	}
	x := l.files[l.Items[0].ID]
	if x.digest != "" {
		t.Fatal("hashed entire new video")
	}
	if f, e := l.File(x.item.ID); e != nil {
		t.Fatal(e)
	} else {
		f.Close()
	}
	if e = os.WriteFile(path, []byte("replacement"), 0600); e != nil {
		t.Fatal(e)
	}
	if f, e := l.File(x.item.ID); e == nil {
		f.Close()
		t.Fatal("stale handle")
	}
}
