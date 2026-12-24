package app

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/rand"
	"errors"
	"image"
	"image/color"
	"image/png"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/aki-colt/lightstack/internal/store"
	"github.com/aki-colt/lightstack/internal/wire"
)

func source(name string, data ...[]byte) NextFile {
	return func() (string, io.Reader, error) {
		if len(data) == 0 {
			return "", nil, io.EOF
		}
		b := data[0]
		data = data[1:]
		return name, bytes.NewReader(b), nil
	}
}

func TestImportAndRestore(t *testing.T) {
	dir := t.TempDir()
	dest := filepath.Join(dir, "Books")
	if err := os.Mkdir(dest, 0700); err != nil {
		t.Fatal(err)
	}
	db := filepath.Join(t.TempDir(), "state.db")
	ctx := t.Context()
	open := func() *App {
		a, e := Open(ctx, dir, "sqlite", db)
		if e != nil {
			t.Fatal(e)
		}
		t.Cleanup(func() { a.Close() })
		if err := a.ConfigureImports([]string{"shelf=Books", "home=."}, []string{"alice"}); err != nil {
			t.Fatal(err)
		}
		return a
	}
	a := open()
	args := wire.Upload{Operation: rand.Text(), Destination: "shelf", Title: "新作", Author: "作者", Tags: "游记", Folders: []string{"A", "B"}, Count: 1}
	content := []byte("这是一份测试文档")
	read := func(user string) wire.Reply {
		r, e := a.Run(ctx, user, "device", wire.Command{Op: "library"})
		if e != nil {
			t.Fatal(e)
		}
		return r
	}
	if len(read("bob").Destinations) != 0 || len(read("alice").Destinations) != 2 {
		t.Fatal("destination access")
	}
	if _, err := a.Import(ctx, "bob", args, source("a.txt", content)); !errors.Is(err, ErrForbidden) {
		t.Fatal(err)
	}
	first, e := a.Import(ctx, "alice", args, source("a.txt", content))
	if e != nil {
		t.Fatal(e)
	}
	if first.Title != "新作" || first.Author != "作者" || len(read("alice").Memberships) != 2 || len(read("bob").Memberships) != 0 || len(read("bob").Items) != 1 {
		t.Fatal(first)
	}
	if _, e := a.Import(ctx, "alice", args, source("a.txt", []byte("different"))); !errors.Is(e, store.ErrConflict) {
		t.Fatal("different payload", e)
	}
	a.Close()
	a = open()
	r, e := a.Import(ctx, "alice", args, source("a.txt", content))
	if e != nil || r.ID != first.ID || len(read("alice").Items) != 1 {
		t.Fatal(r, e)
	}
	detail, err := a.Run(ctx, "bob", "session", wire.Command{Op: "metadata", Item: first.ID})
	if err != nil || detail.Metadata == nil || *detail.Metadata != first {
		t.Fatal("metadata mismatch", err)
	}
	book, e := a.Run(ctx, "alice", "session", wire.Command{Op: "claim", Item: first.ID})
	if e != nil || book.Text != string(content) {
		t.Fatal(book, e)
	}
	files, e := os.ReadDir(filepath.Join(dest, ".lightstack-uploads"))
	if e != nil || len(files) != 1 {
		t.Fatal(files, e)
	}
	a.Close()
	if e := os.WriteFile(filepath.Join(dest, ".lightstack-uploads", files[0].Name()), []byte("changed"), 0600); e != nil {
		t.Fatal(e)
	}
	a = open()
	if len(read("alice").Items) != 0 {
		t.Fatal("rebound a changed item")
	}
	if _, e := a.Import(ctx, "alice", args, source("a.txt", content)); !errors.Is(e, store.ErrConflict) {
		t.Fatal(e)
	}
}

func TestRejectedImport(t *testing.T) {
	dir := t.TempDir()
	a, e := Open(t.Context(), dir, "sqlite", ":memory:")
	if e != nil {
		t.Fatal(e)
	}
	defer a.Close()
	for _, bad := range []string{"x=..", "x=/", "x=../test", "x=C:/", "x=.hidden", "x=not-found"} {
		if err := a.ConfigureImports([]string{bad}, []string{"alice"}); err == nil {
			t.Fatal(bad)
		}
	}
	if err := a.ConfigureImports([]string{"home=."}, []string{"alice"}); err != nil {
		t.Fatal(err)
	}
	args := wire.Upload{Operation: rand.Text(), Destination: "home", Count: 1}
	for _, name := range []string{"../a.txt", "a\\b.txt", "movie.mp4", "bad.png", "bad.epub", "bad.cbz", "nested/1.txt", "other.bin"} {
		if _, e := a.Import(t.Context(), "alice", args, source(name, []byte("content"))); e == nil {
			t.Fatal(name)
		}
	}
	args.Count = 2
	if _, e := a.Import(t.Context(), "alice", args, source("bad.png", []byte("bad"))); e == nil {
		t.Fatal("partial comic")
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, e := a.Import(ctx, "alice", args, source("a.txt", []byte("hello"))); e == nil {
		t.Fatal("canceled")
	}
	files, _ := os.ReadDir(filepath.Join(dir, ".lightstack-uploads"))
	if len(files) != 0 || len(a.Media.Snapshot()) != 0 {
		t.Fatal(files)
	}
}

func TestImportPictureSet(t *testing.T) {
	dir := t.TempDir()
	a, e := Open(t.Context(), dir, "sqlite", ":memory:")
	if e != nil {
		t.Fatal(e)
	}
	defer a.Close()
	if err := a.ConfigureImports([]string{"home=."}, []string{"alice"}); err != nil {
		t.Fatal(err)
	}
	page := func(v uint8) []byte {
		var b bytes.Buffer
		im := image.NewGray(image.Rect(0, 0, 24, 24))
		im.SetGray(1, 1, color.Gray{Y: v})
		if e := png.Encode(&b, im); e != nil {
			t.Fatal(e)
		}
		return b.Bytes()
	}
	args := wire.Upload{Operation: rand.Text(), Destination: "home", Count: 2}
	item, e := a.Import(t.Context(), "alice", args, source("page.png", page(40), page(90)))
	if e != nil || item.Kind != "comic" || item.Pages != 2 {
		t.Fatal(item, e)
	}
	d, e := a.Media.Detail(item.ID, 1)
	if e != nil || !bytes.Equal(d.Picture, page(90)) {
		t.Fatal(e)
	}
	files, _ := os.ReadDir(filepath.Join(dir, ".lightstack-uploads"))
	z, e := zip.OpenReader(filepath.Join(dir, ".lightstack-uploads", files[0].Name()))
	if e != nil {
		t.Fatal(e)
	}
	defer z.Close()
	if len(z.File) != 2 || strings.Contains(z.File[0].Name, "page") {
		t.Fatal("untrusted archive names")
	}
}

func TestUploadIntegrityAndNormalization(t *testing.T) {
	dir := t.TempDir()
	a, e := Open(t.Context(), dir, "sqlite", ":memory:")
	if e != nil {
		t.Fatal(e)
	}
	defer a.Close()
	if e = a.ConfigureImports([]string{"library=."}, []string{"writer"}); e != nil {
		t.Fatal(e)
	}
	m := wire.Upload{Operation: rand.Text(), Destination: "library", Folders: []string{"Z", " A ", "Z"}, Count: 1}
	next := source("sample.txt", []byte("original"))
	replace := func() (string, io.Reader, error) {
		n, r, e := next()
		if e == io.EOF {
			paths, err := filepath.Glob(filepath.Join(dir, objects, "*.txt"))
			if err != nil || len(paths) != 1 {
				t.Fatal(paths, err)
			}
			if err := os.WriteFile(paths[0], []byte("replaced"), 0600); err != nil {
				t.Fatal(err)
			}
		}
		return n, r, e
	}
	if _, err := a.Import(t.Context(), "writer", m, replace); !errors.Is(err, store.ErrConflict) {
		t.Errorf("accepted changed payload: %v", err)
	}
	if len(a.Media.Snapshot()) != 0 || strings.Join(m.Folders, ",") != "Z, A ,Z" {
		t.Fatal("published changed file or mutated caller's selection", m)
	}
	for range 2 {
		if _, e := a.Import(t.Context(), "writer", m, source("sample.txt", []byte("original"))); e != nil {
			t.Fatal(e)
		}
	}
}

func TestCatalogBoundsInlineMetadata(t *testing.T) {
	rows := make([]wire.Item, 200)
	for i := range rows {
		rows[i] = wire.Item{ID: "test", Title: "Test", Summary: strings.Repeat("x", 12000)}
	}
	boundMetadata(rows)
	if rows[0].Summary == "" || rows[0].Deferred || !rows[199].Deferred || rows[199].Summary != "" || rows[199].Title != "Test" {
		t.Fatal("unbounded metadata or lost title")
	}
}
