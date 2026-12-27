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
