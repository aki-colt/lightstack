package media

import (
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestLibrary(t *testing.T) {
	dir := t.TempDir()
	write := func(name, data string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(dir, name), []byte(data), 0600); err != nil {
			t.Fatal(err)
		}
	}
	write("Moon.2024.1080p.mp4", "012345")
	write("Moon.2024.1080p.mp4.danmaku.json", fmt.Sprintf(`{"sha256":"%x","comments":[{"ms":40,"text":" first "},{"ms":40,"text":"first"},{"ms":-1,"text":"ignored"}]}`, sha256.Sum256([]byte("012345"))))
	write("Moon.2024.1080p.vtt", "WEBVTT\n\n00:00:00.010 --> 00:00:02.000\nClouds\n\n")
	write("book.txt", strings.Repeat("中文", 500))
	write("secret.ini", "ignored")
	l, err := Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	if len(l.Items) != 2 {
		t.Fatal(l.Items)
	}
	var movie, book Item
	for _, i := range l.Items {
		if i.Kind == "video" {
			movie = i
		} else {
			book = i
		}
	}
	if movie.Title != "Moon" || movie.Year != 2024 {
		t.Fatal(movie)
	}
	detail, err := l.Detail(movie.ID, 0)
	if err != nil || len(detail.Comments) != 1 || len(detail.Captions) != 1 || detail.Captions[0].Text != "Clouds" {
		t.Fatal(detail, err)
	}
	var s string
	for n := int64(0); n < book.Pages; n++ {
		d, e := l.Detail(book.ID, n)
		if e != nil {
			t.Fatal(e)
		}
		s += d.Text
	}
	if book.Pages < 2 || s != strings.Repeat("中文", 500) {
		t.Fatal(book)
	}
	if _, e := l.File("../secret.ini"); e == nil {
		t.Fatal("unindexed access")
	}
	write("Moon.2024.1080p.mp4", "replaced!")
	if _, e := l.File(movie.ID); e == nil {
		t.Fatal("stale version")
	}
}

func TestMovieChangedWithRestoredMtime(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "movie.mp4")
	if err := os.WriteFile(path, []byte("first!"), 0600); err != nil {
		t.Fatal(err)
	}
	l, err := Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	id := l.Items[0].ID
	stamp := l.files[id].info.ModTime()
	time.Sleep(20 * time.Millisecond)
	if err := os.WriteFile(path, []byte("second"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Chtimes(path, stamp, stamp); err != nil {
		t.Fatal(err)
	}
	if f, err := l.File(id); err == nil {
		f.Close()
		t.Fatal("stream reused an outdated video version")
	}
	if _, err := l.Detail(id, 0); err == nil {
		t.Fatal("used stale track version")
	}
}

func BenchmarkReopenVideo(b *testing.B) {
	dir := b.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "movie.mp4"), make([]byte, 16<<20), 0600); err != nil {
		b.Fatal(err)
	}
	l, err := Open(dir)
	if err != nil {
		b.Fatal(err)
	}
	defer l.Close()
	id := l.Items[0].ID
	for b.Loop() {
		if _, err := l.Detail(id, 0); err != nil {
			b.Fatal(err)
		}
	}
}
func TestRejectMismatchedSidecars(t *testing.T) {
	if len(comments([]byte(`{"sha256":"other","comments":[{"ms":0,"text":"x"}]}`), "valid")) != 0 {
		t.Fatal("wrong media")
	}
	if len(captions([]byte("WEBVTT\n\n00:00:02.000 --> 00:00:01.000\nx"))) != 0 {
		t.Fatal("invalid timing")
	}
}
