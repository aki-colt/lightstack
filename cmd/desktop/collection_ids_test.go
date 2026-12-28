package main

import (
	"github.com/aki-colt/lightstack/internal/wire"
	"strings"
	"testing"
)

func TestSameNamedDestinations(t *testing.T) {
	c := &wire.Collections{Folders: []wire.CollectionFolder{
		{ID: "a", Name: "Books", Parents: []string{""}},
		{ID: "b", Name: "Read", Parents: []string{""}},
		{ID: "c", Name: "Read", Parents: []string{"a"}},
		{ID: "d", Name: "Read", Parents: []string{"a"}},
	}}
	g := indexCollections(c.Folders)
	if len(g.children["a"]) != 2 || len(g.children[""]) != 2 || g.label("c") == g.label("d") || !strings.Contains(g.label("c"), "Books") {
		t.Fatal(g)
	}
	x := &screen{data: wire.Reply{Collections: c, Memberships: []wire.Membership{{Folder: "Read", FolderID: "c", Item: "book"}}}}
	choices := x.collectionIDs("book")
	if len(choices) != 3 || strings.Contains(strings.Join(choices, ""), "c") {
		t.Fatal(choices)
	}
	if msg := collectionNameError("Read"); msg != "" {
		t.Fatal(msg)
	}

	if _, _, ok := g.resolveUpload([]string{"Read"}, nil); ok {
		t.Fatal("ambiguous text selected a folder")
	}
	names, ids, ok := g.resolveUpload([]string{"Books", "New"}, []string{"d"})
	if !ok || len(names) != 1 || names[0] != "New" || len(ids) != 2 || ids[0] != "d" || ids[1] != "a" {
		t.Fatal(names, ids)
	}
}

func TestSameNameTracksStableIDsAfterRelink(t *testing.T) {
	folders := []wire.CollectionFolder{
		{ID: "a", Name: "North", Parents: []string{""}},
		{ID: "b", Name: "South", Parents: []string{""}},
		{ID: "c", Name: "Books", Parents: []string{"a", "b"}},
		{ID: "d", Name: "Books", Parents: []string{"a"}},
	}
	old := indexCollections(folders)
	path := []string{"b", "c"}
	if len(old.trail(path)) != 2 || old.cardName("c") == old.cardName("d") {
		t.Fatal("ambiguous path")
	}
	folders[2].Parents = []string{"a"}
	fresh := indexCollections(folders)
	if got := fresh.trail(path); len(got) != 1 || got[0] != "b" {
		t.Fatal(got)
	}
	if fresh.label("c") != old.label("c") {
		t.Fatal("stable ID changed label")
	}
	if membershipKey(wire.Membership{Folder: "legacy"}) != "legacy" {
		t.Fatal("legacy membership")
	}
}
