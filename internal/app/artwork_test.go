package app

import (
	"bytes"
	"context"
	"crypto/rand"
	"errors"
	"image"
	"image/jpeg"
	"strings"
	"testing"

	"github.com/aki-colt/lightstack/internal/store"
	"github.com/aki-colt/lightstack/internal/wire"
)

type artStub struct {
	blockedSearch
	calls int
	jpg   []byte
}

func (s *artStub) Artwork(ctx context.Context, user, query string, page, index int, expected string) (wire.Hit, []byte, error) {
	s.calls++
	return wire.Hit{ImageID: "approved", Title: strings.Repeat("荷花", 90), Author: "artist", Tags: "Nature, Painting", Publisher: "museum", Year: 1900, URL: "https://www.artic.edu/artworks/123"}, s.jpg, nil
}

func TestArtworkPermissionsAndImport(t *testing.T) {
	ctx := t.Context()
	a, err := Open(ctx, t.TempDir(), "sqlite", ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer a.Close()
	var buf bytes.Buffer
	if e := jpeg.Encode(&buf, image.NewRGBA(image.Rect(0, 0, 3, 2)), nil); e != nil {
		t.Fatal(e)
	}
	src := &artStub{jpg: buf.Bytes()}
	ids := []string{"artic"}
	if e := a.ConfigureSources(ids, src); e != nil {
		t.Fatal(e)
	}
	if e := a.ConfigureImports([]string{"Home=."}, []string{"writer"}); e != nil {
		t.Fatal(e)
	}
	cmd := wire.Command{Op: "artwork.import", Sources: ids, Query: "Water Lilies", Page: 1, ImageID: "approved", Destination: "Home", Operation: rand.Text(), Folder: "art"}
	run := func(account string, c wire.Command, want error) wire.Reply {
		t.Helper()
		r, e := a.Run(ctx, account, "login", c)
		if !errors.Is(e, want) {
			t.Fatalf("%v got %v want %v", c.Op, e, want)
		}
		return r
	}
	run("writer", cmd, store.ErrInvalid)
	for _, user := range []string{"writer", "reader"} {
		run(user, wire.Command{Op: "sources.set", Sources: ids}, nil)
	}
	run("reader", cmd, ErrForbidden)
	other := cmd
	other.Destination = "Bad"
	run("writer", other, store.ErrInvalid)
	if src.calls != 0 {
		t.Fatal("unauthorized retrieval")
	}
	other = cmd
	other.ImageID = "wrong"
	run("writer", other, store.ErrConflict)
	preview := cmd
	preview.Op = "artwork.preview"
	data := run("reader", preview, nil)
	if !bytes.Equal(data.Picture, buf.Bytes()) || len(a.Media.Snapshot()) != 0 {
		t.Fatal("unexpected preview")
	}
	item := run("writer", cmd, nil).Imported
	if item == nil || item.Kind != "image" || item.Author != "artist" || item.Tags != "Nature, Painting" || item.Year != 1900 || !strings.Contains(item.Summary, "artic.edu/") || len(item.Title) > 240 {
		t.Fatal(item)
	}
	if retry := run("writer", cmd, nil).Imported; retry.ID != item.ID {
		t.Fatal("duplicated submission")
	}
	view := run("writer", wire.Command{Op: "library"}, nil)
	if len(view.Items) != 1 || len(view.Memberships) != 1 || view.Memberships[0].Folder != "art" {
		t.Fatal(view)
	}
	run("writer", wire.Command{Op: "sources.set", Revision: view.SourceRevision}, nil)
	run("writer", preview, store.ErrInvalid)
}
