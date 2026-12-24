package media

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"image"
	"image/png"
	"path/filepath"
	"testing"
)

func TestStaticComicVersion(t *testing.T) {
	dir := t.TempDir()
	var img bytes.Buffer
	if err := png.Encode(&img, image.NewGray(image.Rect(0, 0, 2, 2))); err != nil {
		t.Fatal(err)
	}
	// The VP8L image encodes a uniform 4x2 tile.
	const tile = "RIFF\x18\x00\x00\x00WEBPVP8L\x0c\x00\x00\x00\x2f\x03\x40\x00\x00\xa8\x6f\x8d\x4a\xd6\xff\x00"
	writeArchive(t, filepath.Join(dir, "mixed.cbz"), "10.png", img.String(), "2.WEBP", tile)
	writeArchive(t, filepath.Join(dir, "original.cbz"), "10.png", img.String())
	l, err := Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	if len(l.Items) != 2 {
		t.Fatal(l.Items)
	}
	for _, it := range l.Items {
		x := l.files[it.ID]
		oldID := fmt.Sprintf("%x", sha256.Sum256([]byte(x.name+"\x00"+x.digest)))[:32]
		if x.name == "original.cbz" {
			if it.ID != oldID {
				t.Fatal("unaffected book lost its version")
			}
			continue
		}
		if it.ID == oldID || it.Pages != 2 {
			t.Fatal("changed pagination retained original version", it)
		}
		d, e := l.Detail(it.ID, 0)
		if e != nil || string(d.Picture) != tile {
			t.Fatal("natural order", e)
		}
	}
}

func TestBadNewComicPageDoesNotHideOriginalPages(t *testing.T) {
	dir := t.TempDir()
	var img bytes.Buffer
	if err := png.Encode(&img, image.NewGray(image.Rect(0, 0, 2, 2))); err != nil {
		t.Fatal(err)
	}
	for _, ext := range []string{"gif", "WEBP"} {
		writeArchive(t, filepath.Join(dir, ext+".cbz"), "1."+ext, "broken", "2.png", img.String())
	}
	l, err := Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	if len(l.Items) != 2 {
		t.Fatal(l.Items)
	}
	for _, it := range l.Items {
		x := l.files[it.ID]
		oldID := fmt.Sprintf("%x", sha256.Sum256([]byte(x.name+"\x00"+x.digest)))[:32]
		if it.ID != oldID || it.Pages != 1 {
			t.Fatal("lost original layout", it)
		}
		names, e := l.ComicNames(it.ID)
		if e != nil || len(names) != 1 || names[0] != "2.png" {
			t.Fatal(names, e)
		}
		d, e := l.Detail(it.ID, 0)
		if e != nil || !bytes.Equal(d.Picture, img.Bytes()) {
			t.Fatal("original page", e)
		}
	}
}
