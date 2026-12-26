package media

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestWatchDuringTransfer(t *testing.T) {
	dir := t.TempDir()
	outside := t.TempDir()
	write := func(dir, name, data string) {
		p := filepath.Join(dir, name)
		if e := os.WriteFile(p, []byte(data), 0600); e != nil {
			t.Fatal(e)
		}
	}
	write(outside, "external.txt", "not in library")
	write(dir, "book.txt", "v1")
	write(dir, "book.partial.txt", "ignore")
	if e := os.Symlink(outside, filepath.Join(dir, "shortcut")); e != nil {
		t.Skip("requires symbolic links")
	}
	if _, e := OpenWatched(filepath.Join(dir, "shortcut"), "link"); e == nil {
		t.Fatal("symlink mount accepted")
	}
	l, e := OpenWatched(dir, "tracked")
	if e != nil {
		t.Fatal(e)
	}
	defer l.Close()
	now := time.Now().Add(2 * time.Minute)
	check := func(step, count, pending, reused int) {
		t.Helper()
		r, e := l.Refresh(t.Context(), now.Add(time.Duration(step)*time.Minute), true)
		if e != nil || l.Count() != count || r.Pending != pending || r.Reused != reused || r.Links != 1 {
			t.Fatalf("step %d: entries=%d %+v %v", step, l.Count(), r, e)
		}
	}
	check(0, 0, 1, 0)
	write(dir, "book.txt", "new contents")
	check(1, 0, 1, 0)
	check(2, 1, 0, 0)
	check(3, 1, 0, 1)
	if e = os.Remove(filepath.Join(dir, "book.txt")); e != nil {
		t.Fatal(e)
	}
	check(4, 0, 0, 0)
}
