package sources

import (
	"os"
	"path/filepath"
	"testing"

	"golang.org/x/sys/windows"
)

func TestMirrorShortAndLongPaths(t *testing.T) {
	base := t.TempDir()
	mirror := filepath.Join(base, "Operator Packages")
	media := filepath.Join(base, "Media Library")
	for _, dir := range []string{mirror, media} {
		if err := os.Mkdir(dir, 0700); err != nil {
			t.Fatal(err)
		}
	}
	ptr, err := windows.UTF16PtrFromString(mirror)
	if err != nil {
		t.Fatal(err)
	}
	var buf [32768]uint16
	n, err := windows.GetShortPathName(ptr, &buf[0], uint32(len(buf)))
	if err != nil || n == 0 || int(n) >= len(buf) {
		t.Fatal(err)
	}
	short := windows.UTF16ToString(buf[:n])
	grants := []string{"openlibrary"}
	if CheckMirror(mirror, short, grants) == nil {
		t.Fatal("same physical directory accepted using a short alias")
	}
	if CheckMirror(media, short, grants) != nil {
		t.Fatal("separate folder rejected")
	}
	if CheckMirror(base, short, grants) == nil {
		t.Fatal("nested mirror accepted")
	}
}
