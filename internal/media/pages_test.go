package media

import (
	"archive/zip"
	"bytes"
	"fmt"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
)

func writeArchive(t testing.TB, name string, parts ...string) {
	t.Helper()
	var buf bytes.Buffer
	w := zip.NewWriter(&buf)
	for i := 0; i < len(parts); i += 2 {
		f, err := w.CreateHeader(&zip.FileHeader{Name: parts[i], Method: zip.Store})
		if err != nil {
			t.Fatal(err)
		}
		if _, err := f.Write([]byte(parts[i+1])); err != nil {
			t.Fatal(err)
		}
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(name, buf.Bytes(), 0600); err != nil {
		t.Fatal(err)
	}
}

func TestRefuseCorruptBodyInValidComic(t *testing.T) {
	dir := t.TempDir()
	var img bytes.Buffer
	if err := png.Encode(&img, image.NewGray(image.Rect(0, 0, 3, 3))); err != nil {
		t.Fatal(err)
	}
	truncated := img.Bytes()[:33]
	if _, err := png.DecodeConfig(bytes.NewReader(truncated)); err != nil {
		t.Fatal("fixture must have a valid header", err)
	}
	name := filepath.Join(dir, "book.cbz")
	writeArchive(t, name, "1.png", img.String(), "2.png", string(truncated))
	l, err := Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	if len(l.Items) != 1 || l.Items[0].Pages != 2 {
		t.Fatal(l.Items)
	}
	id := l.Items[0].ID
	if _, err := l.Detail(id, 1); err == nil {
		t.Fatal("accepted a truncated picture with a valid ZIP checksum")
	}

	if err := l.CheckPage(id, 1); err == nil {
		t.Fatal("corrupt page accepted for progress")
	}
	if err := l.CheckPage(id, 0); err != nil {
		t.Fatal(err)
	}
	first, err := l.Detail(id, 0)
	if err != nil {
		t.Fatal(err)
	}
	first.Picture[0] ^= 1
	second, err := l.Detail(id, 0)
	if err != nil || !bytes.Equal(second.Picture, img.Bytes()) {
		t.Fatal("mutable result poisoned cached page", err)
	}
	if err := os.Rename(name, name+".old"); err != nil {
		t.Fatal(err)
	}
	writeArchive(t, name, "1.png", string(truncated))
	if err := l.CheckPage(id, 0); err == nil {
		t.Fatal("served a cached page for a stale version")
	}
}

func writeEPUB(t testing.TB, name, text string) {
	t.Helper()
	writeArchive(t, name,
		"mimetype", "application/epub+zip",
		"META-INF/container.xml", `<container><rootfiles><rootfile full-path="main.opf"/></rootfiles></container>`,
		"main.opf", `<package><manifest><item id="a" href="a.xhtml" media-type="application/xhtml+xml"/></manifest><spine><itemref idref="a"/></spine></package>`,
		"a.xhtml", "<html><body>"+text+"</body></html>")
}

func TestEPUBPageCache(t *testing.T) {
	dir := t.TempDir()
	text := strings.Repeat("窗", 359) + "🌙下页"
	for i := range maxCachedReads + 1 {
		writeEPUB(t, filepath.Join(dir, fmt.Sprintf("book%d.epub", i)), text)
	}
	l, err := Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	if len(l.Items) != maxCachedReads+1 {
		t.Fatal(l.Items)
	}
	var wg sync.WaitGroup
	for i := range 12 {
		wg.Go(func() {
			page := int64(i % 2)
			want := []string{strings.TrimSuffix(text, "下页"), "下页"}[page]
			d, err := l.Detail(l.Items[0].ID, page)
			if err != nil || d.Text != want {
				t.Errorf("page %d mismatch: %v", page, err)
			}
		})
	}
	wg.Wait()
	if len(l.pages.entries) != 1 {
		t.Fatal("same book cached more than once")
	}
	for _, it := range l.Items {
		if err := l.CheckPage(it.ID, 1); err != nil {
			t.Fatal(err)
		}
	}
	if len(l.pages.entries) != maxCachedReads {
		t.Fatal("cache exceeded entry budget")
	}
	last := l.Items[len(l.Items)-1]
	if err := os.Remove(filepath.Join(dir, l.files[last.ID].name)); err != nil {
		t.Fatal(err)
	}
	if _, err := l.Detail(last.ID, 1); err == nil {
		t.Fatal("stale cache entry survived file removal")
	}
}

func TestTextCacheByteLimit(t *testing.T) {
	dir := t.TempDir()
	data := bytes.Repeat([]byte("x"), maxText)
	for _, name := range []string{"a.txt", "b.txt", "c.txt"} {
		if err := os.WriteFile(filepath.Join(dir, name), data, 0600); err != nil {
			t.Fatal(err)
		}
	}
	l, err := Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	for _, it := range l.Items {
		d, err := l.Detail(it.ID, it.Pages-1)
		if err != nil || len(d.Text) != maxText%pageRunes {
			t.Fatal("invalid last page", err)
		}
	}
	var used int
	for _, entry := range l.pages.entries {
		used += entry.size()
	}
	if used > maxCachedBytes || len(l.pages.entries) == 0 {
		t.Fatal("cache byte limit", used)
	}
}

func BenchmarkCachedEPUBPage(b *testing.B) {
	dir := b.TempDir()
	writeEPUB(b, filepath.Join(dir, "book.epub"), strings.Repeat("x", maxText))
	l, err := Open(dir)
	if err != nil {
		b.Fatal(err)
	}
	defer l.Close()
	if len(l.Items) != 1 {
		b.Fatal(l.Items)
	}
	it := l.Items[0]
	if err := l.CheckPage(it.ID, 0); err != nil {
		b.Fatal(err)
	}
	var page int64
	b.ReportAllocs()
	for b.Loop() {
		d, err := l.Detail(it.ID, page)
		if err != nil || len(d.Text) == 0 {
			b.Fatal(err)
		}
		page = (page + 1) % it.Pages
	}
}
