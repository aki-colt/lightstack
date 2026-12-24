package app

import (
	"archive/zip"
	"bytes"
	"crypto/rand"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"image"
	"image/color"
	"image/gif"
	"image/jpeg"
	"image/png"
	"io"
	"os"
	"path/filepath"
	"testing"

	"github.com/aki-colt/lightstack/internal/store"
	"github.com/aki-colt/lightstack/internal/wire"
)

func TestStaticPictures(t *testing.T) {
	// A hand-encoded lossless 4x2 green tile.
	webp := []byte("RIFF\x18\x00\x00\x00WEBPVP8L\x0c\x00\x00\x00\x2f\x03\x40\x00\x00\xa8\x6f\x8d\x4a\xd6\xff\x00")
	tile := image.NewPaletted(image.Rect(0, 0, 4, 2), color.Palette{color.Black, color.White})
	var single, animated bytes.Buffer
	if err := gif.Encode(&single, tile, nil); err != nil {
		t.Fatal(err)
	}
	if err := gif.EncodeAll(&animated, &gif.GIF{Image: []*image.Paletted{tile, tile}, Delay: []int{1, 1}}); err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	for name, b := range map[string][]byte{"1.GIF": single.Bytes(), "2.webp": webp, "3.gif": animated.Bytes(), "4.gif": webp} {
		if err := os.WriteFile(filepath.Join(dir, name), b, 0600); err != nil {
			t.Fatal(err)
		}
	}
	ctx := t.Context()
	a, err := Open(ctx, dir, "sqlite", ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer a.Close()
	if err := a.ConfigureImports([]string{"shelf=."}, []string{"reader"}); err != nil {
		t.Fatal(err)
	}
	if got := a.Media.Snapshot(); len(got) != 2 {
		t.Fatalf("scan %v", got)
	}
	type page struct {
		name string
		data []byte
	}
	upload := func(pages ...page) (wire.Item, error) {
		m := wire.Upload{Operation: rand.Text(), Destination: "shelf", Count: len(pages)}
		return a.Import(ctx, "reader", m, func() (string, io.Reader, error) {
			if len(pages) == 0 {
				return "", nil, io.EOF
			}
			p := pages[0]
			pages = pages[1:]
			return p.name, bytes.NewReader(p.data), nil
		})
	}
	gifPage, webPage := page{"z.GIF", single.Bytes()}, page{"a.WebP", webp}
	for _, pages := range [][]page{{gifPage}, {webPage}, {gifPage, webPage}} {
		it, err := upload(pages...)
		if err != nil || int(it.Pages) != len(pages) {
			t.Fatal(it, err)
		}
		for i, p := range pages {
			got, e := a.Run(ctx, "reader", "test", wire.Command{Op: "page", Item: it.ID, Position: int64(i)})
			if e != nil || !bytes.Equal(got.Picture, p.data) {
				t.Fatal("page", i, e)
			}
		}
	}
	for _, bad := range []page{{"a.png", webp}, {"a.webp", single.Bytes()}, {"a.gif", animated.Bytes()}} {
		if _, err := upload(bad); err == nil {
			t.Error("accepted invalid upload", bad.name)
		}
		if _, err := upload(gifPage, bad); err == nil {
			t.Error("accepted invalid comic", bad.name)
		}
	}
	if n := len(a.Media.Snapshot()); n != 5 {
		t.Fatal("wrong number of publications", n)
	}
}

func TestRestoreMixedComicReceipt(t *testing.T) {
	ctx := t.Context()
	dir := t.TempDir()
	db := filepath.Join(t.TempDir(), "state.db")
	if err := os.Mkdir(filepath.Join(dir, objects), 0700); err != nil {
		t.Fatal(err)
	}
	open := func() *App {
		a, e := Open(ctx, dir, "sqlite", db)
		if e != nil {
			t.Fatal(e)
		}
		t.Cleanup(func() { a.Close() })
		if e := a.ConfigureImports([]string{"shelf=."}, []string{"reader"}); e != nil {
			t.Fatal(e)
		}
		return a
	}
	a := open()
	tile := image.NewPaletted(image.Rect(0, 0, 4, 2), color.Palette{color.Black, color.White})
	var jpg, pngPage, single bytes.Buffer
	if err := jpeg.Encode(&jpg, tile, nil); err != nil {
		t.Fatal(err)
	}
	if err := png.Encode(&pngPage, tile); err != nil {
		t.Fatal(err)
	}
	if err := gif.Encode(&single, tile, nil); err != nil {
		t.Fatal(err)
	}
	archive := func(gifBytes []byte) []byte {
		var buf bytes.Buffer
		z := zip.NewWriter(&buf)
		for i, name := range []string{"1.gif", "2.jpg", "3.png"} {
			w, err := z.Create(name)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := w.Write([][]byte{gifBytes, jpg.Bytes(), pngPage.Bytes()}[i]); err != nil {
				t.Fatal(err)
			}
		}
		if err := z.Close(); err != nil {
			t.Fatal(err)
		}
		return buf.Bytes()
	}
	content := archive(single.Bytes())
	rel := objects + "/old.cbz"
	if err := os.WriteFile(filepath.Join(dir, rel), content, 0600); err != nil {
		t.Fatal(err)
	}
	version := fmt.Sprintf("%s\x00%x", rel, sha256.Sum256(content))
	id := fmt.Sprintf("%x", sha256.Sum256([]byte(version)))[:32]
	old := wire.Item{ID: id, Kind: "comic", Title: "Original", Pages: 2}
	meta, err := json.Marshal(old)
	if err != nil {
		t.Fatal(err)
	}
	rec := store.Import{Library: a.principal(""), User: a.principal("reader"), Operation: rand.Text(), Fingerprint: rand.Text(), Item: id, Path: rel, Metadata: string(meta)}
	if _, e := a.db.CommitImport(ctx, rec, nil); e != nil {
		t.Fatal(e)
	}
	upload := func(b []byte) (wire.Item, error) {
		m := wire.Upload{Operation: rand.Text(), Destination: "shelf", Count: 1}
		return a.Import(ctx, "reader", m, source("new.cbz", b))
	}
	if _, err := upload(archive([]byte("bad"))); err == nil {
		t.Fatal("new upload silently discarded bad GIF")
	}
	current, err := upload(content)
	if err != nil || current.Pages != 3 {
		t.Fatal(current, err)
	}
	a.Close()
	a = open()
	if got, ok := a.Media.Lookup(id); !ok || got != old {
		t.Fatalf("receipt did not recover %v", got)
	}
	for item, pages := range map[string][][]byte{id: {jpg.Bytes(), pngPage.Bytes()}, current.ID: {single.Bytes(), jpg.Bytes(), pngPage.Bytes()}} {
		for i, expected := range pages {
			op := "page"
			if i == 0 {
				op = "claim"
			}
			r, e := a.Run(ctx, "reader", "session", wire.Command{Op: op, Item: item, Position: int64(i)})
			if e != nil || !bytes.Equal(r.Picture, expected) {
				t.Fatal("shifted page", item, i, e)
			}
		}
	}
	a.Close()
	tile.SetColorIndex(0, 0, 1)
	single.Reset()
	if err := gif.Encode(&single, tile, nil); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, rel), archive(single.Bytes()), 0600); err != nil {
		t.Fatal(err)
	}
	a = open()
	if _, ok := a.Media.Lookup(id); ok {
		t.Fatal("changed archive accepted for old receipt")
	}
	if _, ok := a.Media.Lookup(current.ID); !ok {
		t.Fatal("unrelated upload missing")
	}
}
