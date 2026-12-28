//go:build !js

package main

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/aki-colt/lightstack/internal/wire"
)

func TestOfflineClientReopensWithoutServer(t *testing.T) {
	media := t.TempDir()
	state := filepath.Join(t.TempDir(), "local.db")
	if err := os.WriteFile(filepath.Join(media, "offline.txt"), []byte("Offline story"), 0600); err != nil {
		t.Fatal(err)
	}
	open := func() *screen {
		x, err := openLocal(media, state, "", nil, nil, nil)
		if err != nil {
			t.Fatal(err)
		}
		if x.remote != nil {
			t.Fatal("unexpected network client")
		}
		return x
	}
	x := open()
	run := func(c wire.Command) wire.Reply {
		t.Helper()
		r, e := x.api.Run(context.Background(), c)
		if e != nil {
			t.Fatal(c.Op, e)
		}
		return r
	}
	lib := run(wire.Command{Op: "library"})
	if len(lib.Items) != 1 {
		t.Fatal("no local book")
	}
	id := lib.Items[0].ID
	if run(wire.Command{Op: "page", Item: id}).Text == "" {
		t.Fatal("empty book")
	}
	meta := run(wire.Command{Op: "metadata", Item: id}).Metadata
	run(wire.Command{Op: "metadata.set", Item: id, Revision: meta.MetadataRevision, Upload: wire.Upload{Title: "Local book"}})
	run(wire.Command{Op: "add", Item: id, Folder: "Favorites", Revision: lib.Collections.Revision})
	run(wire.Command{Op: "bookmark.put", Item: id, Bookmark: wire.Bookmark{Name: "Start"}})
	x.close()
	x = open()
	defer x.close()
	after := run(wire.Command{Op: "library"})
	if len(after.Memberships) != 1 || after.Items[0].Title != "Local book" || len(run(wire.Command{Op: "bookmarks", Item: id}).Bookmarks) != 1 {
		t.Fatal("offline state lost")
	}
}
