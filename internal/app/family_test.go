package app

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/aki-colt/lightstack/internal/wire"
)

func TestFamilySharing(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "book.txt"), []byte("story"), 0600); err != nil {
		t.Fatal(err)
	}
	db := filepath.Join(t.TempDir(), "state.db")
	ctx := t.Context()
	a, err := Open(ctx, dir, "sqlite", db)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { a.Close() }()
	do := func(name string, c wire.Command) wire.Reply {
		t.Helper()
		r, e := a.Run(ctx, name, "tab", c)
		if e != nil {
			t.Fatalf("%s %s: %v", name, c.Op, e)
		}
		return r
	}
	deny := func(name string, c wire.Command) {
		t.Helper()
		if _, e := a.Run(ctx, name, "tab", c); e == nil {
			t.Fatalf("allowed %s %s", name, c.Op)
		}
	}
	home := wire.Command{Op: "library"}
	item := do("amy", home).Items[0].ID
	do("amy", wire.Command{Op: "add", Folder: "Books", Item: item})
	mark := do("amy", wire.Command{Op: "bookmark.put", Item: item, Bookmark: wire.Bookmark{Name: "Start"}}).Bookmark
	marks := wire.Command{Op: "bookmarks", Item: item}
	peer := wire.Command{Op: "library", Shelf: "amy"}
	deny("ben", peer)
	do("amy", wire.Command{Op: "family.create"})
	do("amy", wire.Command{Op: "family.invite", Target: "ben"})
	inv := do("ben", home).Family.Incoming[0]
	accept := wire.Command{Op: "family.accept", Invitation: inv.ID}
	deny("eve", accept)
	deny("ben", peer)
	if len(do("ben", marks).FamilyMarks) != 0 {
		t.Fatal("pending exposure")
	}
	do("ben", accept)
	deny("ben", accept)
	deny("eve", peer)
	if e := a.Close(); e != nil {
		t.Fatal(e)
	}
	a, err = Open(ctx, dir, "sqlite", db)
	if err != nil {
		t.Fatal(err)
	}
	r := do("ben", peer)
	if r.Account != "ben" || len(r.Memberships) != 1 || r.Memberships[0].Item != item {
		t.Fatal("shared shelf")
	}
	do("ben", wire.Command{Op: "collections.edit", Shelf: "amy", Collection: wire.CollectionEdit{Revision: r.Collections.Revision, Action: "create", Name: "Second"}})
	if len(do("amy", home).Collections.Folders) != 2 {
		t.Fatal("shared changes")
	}
	list := do("ben", marks)
	if len(list.Bookmarks) != 0 || len(list.FamilyMarks) != 1 || list.FamilyMarks[0].Author != "amy" {
		t.Fatal("authorship")
	}
	resolve := wire.Command{Op: "bookmark.resolve", Item: item, Target: "amy", Bookmark: mark}
	do("ben", resolve)
	deny("eve", resolve)
	deny("ben", wire.Command{Op: "bookmark.delete", Item: item, Bookmark: mark})
	deny("ben", wire.Command{Op: "bookmark.put", Item: item, Target: "amy", Bookmark: mark})
	deny("ben", wire.Command{Op: "claim", Item: item, Shelf: "amy"})
	do("ben", wire.Command{Op: "family.leave"})
	deny("ben", resolve)
	deny("ben", peer)
	if len(do("ben", marks).FamilyMarks) != 0 || len(do("amy", marks).Bookmarks) != 1 || len(do("amy", home).Memberships) != 1 {
		t.Fatal("revocation")
	}
}

// Family relationships may change while a second device has an invitation open.
func TestFamilyInvitationLifecycle(t *testing.T) {
	d := households{}
	change := func(actor, op, target, id string) error {
		return d.change(actor, wire.Command{Op: "family." + op, Target: target, Invitation: id})
	}
	must := func(actor, op, target, id string) {
		t.Helper()
		if err := change(actor, op, target, id); err != nil {
			t.Fatal(actor, op, err)
		}
	}
	must("owner", "create", "", "")
	must("other", "create", "", "")
	invite := func() string {
		t.Helper()
		must("owner", "invite", "reader", "")
		return d.view("reader").Incoming[0].ID
	}
	first := invite()
	must("owner", "cancel", "", first)
	if change("reader", "accept", "", first) == nil {
		t.Fatal("canceled invitation")
	}
	second := invite()
	must("reader", "decline", "", second)
	if change("reader", "accept", "", second) == nil {
		t.Fatal("declined invitation")
	}
	current := invite()
	must("other", "invite", "reader", "")
	if len(d.view("stranger").Incoming) != 0 {
		t.Fatal("inbox leak")
	}
	must("reader", "accept", "", current)
	if len(d.view("other").Outgoing) > 0 {
		t.Fatal("left old invitations pending")
	}
	if change("reader", "remove", "owner", "") == nil || change("reader", "disband", "", "") == nil {
		t.Fatal("member took ownership")
	}
	must("owner", "remove", "reader", "")
	if d.owner("reader") != "" {
		t.Fatal("remove failed")
	}
	id := invite()
	must("reader", "accept", "", id)
	must("owner", "disband", "", "")
	if d.owner("reader") != "" || d.owner("owner") != "" || d.owner("other") != "other" {
		t.Fatal("disband crossed households")
	}
}
