package app

import (
	"errors"
	"github.com/aki-colt/lightstack/internal/store"
	"github.com/aki-colt/lightstack/internal/wire"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestMediaManagement(t *testing.T) {
	home, dir := t.TempDir(), t.TempDir()
	if e := os.Mkdir(filepath.Join(dir, "Album"), 0700); e != nil {
		t.Fatal(e)
	}
	f := filepath.Join(dir, "Album", "old.txt")
	os.WriteFile(f, []byte("hello"), 0600)
	state := filepath.Join(t.TempDir(), "state.db")
	start := func() *App {
		a, e := Open(t.Context(), home, "sqlite", state)
		if e != nil {
			t.Fatal(e)
		}
		if e = a.ConfigureManaged(t.Context(), FolderGrants{Trees: []string{"Books=" + dir}, Initial: []wire.ScanRoot{{Path: "Books"}}, Managers: []string{"admin"}}); e != nil {
			t.Fatal(e)
		}
		return a
	}
	a := start()
	defer func() { a.Close() }()
	api := func(who string, c wire.Command) (wire.Reply, error) { return a.Run(t.Context(), who, "view", c) }
	library := func() wire.Reply {
		r, e := api("admin", wire.Command{Op: "library"})
		if e != nil {
			t.Fatal(e)
		}
		return r
	}
	r := library()
	if len(r.Items) != 1 || !r.CanEditMedia {
		t.Fatal("missing management")
	}
	item := r.Items[0]
	if item.Directory != "Books/Album" {
		t.Fatal("logical folder missing", item.Directory)
	}
	edit := wire.Command{Op: "metadata.set", Item: item.ID, Revision: item.MetadataRevision, Upload: wire.Upload{Title: "Update", Author: "Editor", Alias: "Alias", Year: 2001, Tags: "a,b", Summary: "Description"}}
	if _, e := api("guest", edit); !errors.Is(e, ErrForbidden) {
		t.Fatal(e)
	}
	if _, e := api("admin", edit); e != nil {
		t.Fatal(e)
	}
	if _, e := api("admin", edit); !errors.Is(e, store.ErrConflict) {
		t.Fatal("stale edit", e)
	}
	if e := a.RefreshFolders(t.Context(), time.Now()); e != nil {
		t.Fatal(e)
	}
	a.Close()
	a = start()
	item = library().Items[0]
	if item.Title != "Update" || item.Author != "Editor" || item.Year != 2001 || item.Alias != "Alias" || item.Summary != "Description" || item.Tags != "a,b" || item.Directory != "Books/Album" {
		t.Fatal(item)
	}
	if data, _ := os.ReadFile(f); string(data) != "hello" {
		t.Fatal("original changed")
	}
}
