//go:build darwin || linux

package media

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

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
