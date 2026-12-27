package app

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/aki-colt/lightstack/internal/wire"
)

func TestCollectionWorkTotals(t *testing.T) {
	dir := t.TempDir()
	for _, file := range []string{"a.txt", "b.txt", "c.txt"} {
		if e := os.WriteFile(filepath.Join(dir, file), []byte(file), 0600); e != nil {
			t.Fatal(e)
		}
	}
	ctx := t.Context()
	a, e := Open(ctx, dir, "sqlite", filepath.Join(t.TempDir(), "index.db"))
	if e != nil {
		t.Fatal(e)
	}
	defer a.Close()
	run := func(c wire.Command) wire.Reply {
		t.Helper()
		r, e := a.Run(ctx, "reader", "tab", c)
		if e != nil {
			t.Fatal(c.Op, c.Collection.Action, e)
		}
		return r
	}
	view := func() wire.Reply { return run(wire.Command{Op: "library"}) }
	edit := func(c wire.CollectionEdit) {
		t.Helper()
		c.Revision = view().Collections.Revision
		run(wire.Command{Op: "collections.edit", Collection: c})
	}
	ids := map[string]bool{}
	create := func(name, parent string) string {
		t.Helper()
		edit(wire.CollectionEdit{Action: "create", Name: name, Parent: parent})
		for _, f := range view().Collections.Folders {
			if !ids[f.ID] {
				ids[f.ID] = true
				return f.ID
			}
		}
		t.Fatal("no new folder")
		return ""
	}
	root := create("Archive", "")
	left, right := create("Series", root), create("Series", root)
	shared := create("Volume", left)
	empty := create("Archive", "")
	edit(wire.CollectionEdit{Action: "link", ID: shared, Parent: right})
	items := view().Items
	save := func(id string, i int) {
		run(wire.Command{Op: "add", CollectionID: id, Item: items[i].ID})
	}
	save(shared, 0)
	save(left, 1)
	save(right, 1)
	save(right, 2)
	check := func(total, l, r, v int) {
		t.Helper()
		want := map[string]int{root: total, left: l, right: r, shared: v, empty: 0}
		for _, f := range view().Collections.Folders {
			if f.Count != want[f.ID] {
				t.Errorf("folder %s (%s) got %d want %d", f.Name, f.ID, f.Count, want[f.ID])
			}
			delete(want, f.ID)
		}
		if len(want) != 0 {
			t.Fatal("missing folders", want)
		}
	}
	check(3, 2, 3, 1)
	save(root, 0)
	check(3, 2, 3, 1)
	run(wire.Command{Op: "preferences", Enabled: false, Sort: "title"})
	for _, m := range view().Memberships {
		if m.FolderID == left {
			edit(wire.CollectionEdit{Action: "unlinkItem", Edge: m.ID})
		}
	}
	check(3, 1, 3, 1)
	edit(wire.CollectionEdit{Action: "unlink", ID: shared, Parent: right})
	check(3, 1, 2, 1)
	edit(wire.CollectionEdit{Action: "move", ID: right, Parent: root, Destination: ""})
	check(1, 1, 2, 1)
}
