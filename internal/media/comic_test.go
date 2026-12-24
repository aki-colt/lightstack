package media

import (
	"archive/zip"
	"bytes"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"testing"
)

func comicFixture(t *testing.T, dir, file string, names ...string) {
	t.Helper()
	var buf bytes.Buffer
	z := zip.NewWriter(&buf)
	for i, name := range names {
		w, err := z.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		im := image.NewGray(image.Rect(0, 0, 2, 2))
		im.SetGray(0, 0, color.Gray{Y: byte(i)})
		if err := png.Encode(w, im); err != nil {
			t.Fatal(err)
		}
	}
	if err := z.Close(); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, file), buf.Bytes(), 0600); err != nil {
		t.Fatal(err)
	}
}
func TestComicReading(t *testing.T) {
	dir := t.TempDir()
	comicFixture(t, dir, "story.cbz", "v/10.PNG", "v/2.png", "v/1.png", "meta.xml")
	comicFixture(t, dir, "escape.cbz", "../secret.png", "sample.png")
	comicFixture(t, dir, "duplicate.cbz", "1.png", "1.png")
	if e := os.WriteFile(filepath.Join(dir, "bad.cbz"), []byte("malformed"), 0600); e != nil {
		t.Fatal(e)
	}
	l, e := Open(dir)
	if e != nil {
		t.Fatal(e)
	}
	defer l.Close()
	if len(l.Items) != 1 || l.Items[0].Kind != "comic" || l.Items[0].Pages != 3 {
		t.Fatal(l.Items)
	}
	for page, want := range []byte{2, 1, 0} {
		d, err := l.Detail(l.Items[0].ID, int64(page))
		if err != nil {
			t.Fatal(err)
		}
		im, err := png.Decode(bytes.NewReader(d.Picture))
		if err != nil {
			t.Fatal(err)
		}
		if im.At(0, 0).(color.Gray).Y != want {
			t.Fatal("incorrect natural order")
		}
	}
	if _, e := l.Detail(l.Items[0].ID, 3); e == nil {
		t.Fatal("out of range")
	}
}
func TestComicSizeAndSort(t *testing.T) {
	if !natural("s2/09.png", "s2/10.png") || !natural("1.png", "0001.png") || natural("a", "a") {
		t.Fatal("natural order")
	}
	if _, err := comicFiles(bytes.NewReader([]byte{}), 1<<33); err == nil {
		t.Fatal("oversized")
	}
}
