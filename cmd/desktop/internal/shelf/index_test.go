package shelf

import (
	"github.com/aki-colt/lightstack/internal/wire"
	"slices"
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
	g := New(c.Folders)
	if len(g.children["a"]) != 2 || len(g.children[""]) != 2 || g.Label("c") == g.Label("d") || !strings.Contains(g.Label("c"), "Books") {
		t.Fatal(g)
	}
	data := wire.Reply{Collections: c, Memberships: []wire.Membership{{Folder: "Read", FolderID: "c", Item: "book"}}}
	choices := Choices(data, "book")
	if len(choices) != 3 || strings.Contains(strings.Join(choices, ""), "c") {
		t.Fatal(choices)
	}
	if _, _, ok := g.ResolveUpload([]string{"Read"}, nil); ok {
		t.Fatal("ambiguous text selected a folder")
	}
	names, ids, ok := g.ResolveUpload([]string{"Books", "New"}, []string{"d"})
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
	old := New(folders)
	path := []string{"b", "c"}
	if len(old.Trail(path)) != 2 || old.CardName("c") == old.CardName("d") {
		t.Fatal("ambiguous path")
	}
	folders[2].Parents = []string{"a"}
	fresh := New(folders)
	if got := fresh.Trail(path); len(got) != 1 || got[0] != "b" {
		t.Fatal(got)
	}
	if fresh.Label("c") != old.Label("c") {
		t.Fatal("stable ID changed label")
	}
	if MembershipKey(wire.Membership{Folder: "legacy"}) != "legacy" {
		t.Fatal("legacy membership")
	}
}
func TestCollectionPathsAndChoices(t *testing.T) {
	folders := []wire.CollectionFolder{
		{Name: "B", Parents: []string{""}},
		{Name: "A", Parents: []string{""}},
		{Name: "C", Parents: []string{"A", "B"}},
		{Name: "D", Parents: []string{"C"}},
		{Name: "E", Parents: []string{""}},
	}
	index := New(folders)
	if !slices.Equal(index.children[""], []string{"A", "B", "E"}) {
		t.Fatal(index.children)
	}
	if !slices.Equal(index.Trail([]string{"B", "C", "D"}), []string{"B", "C", "D"}) {
		t.Fatal("multi-parent navigation")
	}
	if !slices.Equal(index.Trail([]string{"B", "C", "E"}), []string{"B", "C"}) {
		t.Fatal("invalid path after edit")
	}
	if !slices.Equal(index.LinkOptions("D"), []string{"E"}) {
		t.Fatal(index.LinkOptions("D"))
	}
	if !slices.Equal(index.MoveOptions("C"), []string{"", "E"}) {
		t.Fatal(index.MoveOptions("C"))
	}
	if !slices.Equal(index.MoveOptions("A"), []string{"B", "E"}) {
		t.Fatal(index.MoveOptions("A"))
	}
}
