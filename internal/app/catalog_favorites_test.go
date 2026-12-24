package app

import (
	"errors"
	"path/filepath"
	"testing"

	"github.com/aki-colt/lightstack/internal/store"
	"github.com/aki-colt/lightstack/internal/wire"
)

const catalogTestURL = "https://www.artic.edu/artworks/16568"

type savedResults struct {
	blockedSearch
	user string
}

func (s savedResults) CachedHit(user, id, query string, page, index int) (wire.Hit, bool) {
	return wire.Hit{Title: "Water Lilies", URL: catalogTestURL, Author: "Claude Monet"}, user == s.user && id == "artic" && query == "Monet" && page == 1 && index == 2
}

func TestCatalogFavorites(t *testing.T) {
	root, dsn := t.TempDir(), filepath.Join(t.TempDir(), "state.db")
	start := func() *App {
		a, e := Open(t.Context(), root, "sqlite", dsn)
		if e != nil {
			t.Fatal(e)
		}
		return a
	}
	a := start()
	defer func() { a.Close() }()
	if e := a.ConfigureSources([]string{"artic"}, savedResults{user: a.principal("reader")}); e != nil {
		t.Fatal(e)
	}
	run := func(account string, c wire.Command, want error) wire.Reply {
		t.Helper()
		r, e := a.Run(t.Context(), account, "window", c)
		if !errors.Is(e, want) {
			t.Fatalf("%s got %v want %v", c.Op, e, want)
		}
		return r
	}
	lib := wire.Command{Op: "library"}
	enable := wire.Command{Op: "sources.set", Sources: []string{"artic"}}
	save := wire.Command{Op: "sources.favorite", Sources: []string{"artic"}, Page: 1, HitIndex: 2, Query: "Monet", Item: catalogTestURL, Folder: "Art"}
	run("reader", save, store.ErrInvalid)
	run("reader", enable, nil)
	run("peer", enable, nil)
	run("peer", save, store.ErrInvalid)
	bad := save
	bad.Item += "1"
	run("reader", bad, store.ErrInvalid)
	run("reader", save, nil)
	run("reader", save, nil)
	save.Folder = "Home"
	run("reader", save, nil)
	r := run("reader", lib, nil)
	if len(r.Items) != 0 || len(r.Links) != 1 || len(r.Memberships) != 2 || len(run("peer", lib, nil).Links) != 0 {
		t.Fatal("wrong visibility")
	}
	run("reader", wire.Command{Op: "sources.set", Revision: r.SourceRevision}, nil)
	run("reader", save, store.ErrInvalid)
	other, err := Open(t.Context(), t.TempDir(), "sqlite", dsn)
	if err != nil {
		t.Fatal(err)
	}
	otherView, err := other.Run(t.Context(), "reader", "other", lib)
	other.Close()
	if err != nil || len(otherView.Links) != 0 || len(otherView.Memberships) != 0 {
		t.Fatal("cross-library link", err)
	}
	a.Close()
	a = start()
	r = run("reader", lib, nil)
	if len(r.Links) != 1 || r.Links[0].ExternalURL != catalogTestURL || r.Links[0].Title != "Water Lilies" || len(r.Memberships) != 2 {
		t.Fatal("lost online reference")
	}
	for _, edge := range r.Memberships {
		c := wire.Command{Op: "preview", Edge: edge.ID, Revision: r.Extension.Revision}
		p := run("reader", c, nil)
		c.Op, c.Preview = "unlink", p.Preview
		run("reader", c, nil)
		r = run("reader", lib, nil)
		if (len(r.Memberships) == 0) != (len(r.Links) == 0) {
			t.Fatal("orphaned link")
		}
	}
	if len(r.Links) != 0 {
		t.Fatal("link survived last relationship")
	}
}
