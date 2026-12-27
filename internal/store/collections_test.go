package store

import (
	"crypto/rand"
	"errors"
	"slices"
	"testing"
)

func testCollectionTree(t *testing.T, s, b *Store) {
	t.Helper()
	ctx, user := t.Context(), rand.Text()
	snapshot := func() CollectionTree {
		t.Helper()
		c, err := b.CollectionTree(ctx, user)
		if err != nil {
			t.Fatal(err)
		}
		return c
	}
	key := func(label string) string {
		if label == "" {
			return ""
		}
		for id, v := range snapshot().Labels {
			if label == v {
				return id
			}
		}
		t.Fatalf("unknown collection %q", label)
		return ""
	}
	change := func(edit CollectionEdit, accept bool) {
		edit.Parent = key(edit.Parent)
		if edit.Action != "create" && edit.Name != "" {
			edit.ID = key(edit.Name)
			edit.Name = ""
		}
		if edit.Action == "rename" {
			edit.Name = edit.Destination
			edit.Destination = ""
		} else {
			edit.Destination = key(edit.Destination)
		}
		t.Helper()
		before := snapshot()
		edit.Revision = before.Revision
		err := s.EditCollection(ctx, user, edit)
		if accept != (err == nil) {
			t.Fatalf("%+v: %v", edit, err)
		}
		if (snapshot().Revision != before.Revision) != accept {
			t.Fatalf("clock not atomic for %v", edit)
		}
	}
	empty := snapshot()
	change(CollectionEdit{Action: "create", Name: "书架"}, true)
	if _, err := b.AddAtRevision(ctx, user, "stale", "story", empty.Revision); !errors.Is(err, ErrConflict) {
		t.Fatal("stale add", err)
	}
	if err := b.EditCollection(ctx, user, CollectionEdit{Action: "rename", Name: "书架", Destination: "lost", Revision: empty.Revision}); !errors.Is(err, ErrConflict) {
		t.Fatal("stale edit", err)
	}
	change(CollectionEdit{Action: "create", Name: "章", Parent: "书架"}, true)
	change(CollectionEdit{Action: "create", Name: "页", Parent: "章"}, true)
	change(CollectionEdit{Action: "link", Name: "书架", Parent: "页"}, false)
	change(CollectionEdit{Action: "move", Name: "书架", Destination: "章"}, false)
	change(CollectionEdit{Action: "link", Name: "页", Parent: "书架"}, true)
	change(CollectionEdit{Action: "link", Name: "页", Parent: "书架"}, false)
	change(CollectionEdit{Action: "delete", Name: "书架"}, false)
	change(CollectionEdit{Action: "rename", Name: "页", Destination: " "}, false)
	change(CollectionEdit{Action: "unlink", Name: "书架"}, false)
	change(CollectionEdit{Action: "unlink", Name: "章", Parent: "书架"}, true)
	change(CollectionEdit{Action: "move", Name: "章", Destination: "书架"}, true)
	change(CollectionEdit{Action: "create", Name: "已读"}, true)
	id, err := b.AddAtRevision(ctx, user, "章", "story", snapshot().Revision)
	if err != nil {
		t.Fatal(err)
	}
	change(CollectionEdit{Action: "rename", Name: "章", Destination: "节"}, true)
	tree := snapshot()
	if len(tree.Edges) != 1 || tree.Edges[0].Folder != "节" || len(tree.Parents[key("页")]) != 2 || !slices.Contains(tree.Parents[key("页")], key("节")) || !slices.Equal(tree.Parents[key("节")], []string{key("书架")}) {
		t.Fatal(tree)
	}
	change(CollectionEdit{Action: "unlink", Name: "页", Parent: "节"}, true)
	change(CollectionEdit{Action: "delete", Name: "节"}, false)
	change(CollectionEdit{Action: "linkItem", Edge: id.ID, Destination: "已读"}, true)
	change(CollectionEdit{Action: "moveItem", Edge: id.ID, Destination: "已读"}, false)
	change(CollectionEdit{Action: "moveItem", Edge: id.ID, Destination: "书架"}, true)
	change(CollectionEdit{Action: "unlinkItem", Edge: id.ID}, false)
	if tree := snapshot(); len(tree.Edges) != 2 {
		t.Fatal(tree)
	}
	change(CollectionEdit{Action: "delete", Name: "节"}, true)
	other := rand.Text()
	if c, err := s.CollectionTree(ctx, other); err != nil || len(c.Parents) != 0 {
		t.Fatal(c, err)
	}
	change(CollectionEdit{Action: "create", Name: "独立"}, true)
	if err := s.AddLink(ctx, user, "独立", linkID(500), "{}"); err != nil {
		t.Fatal(err)
	}
	online := snapshot().Edges[0]
	change(CollectionEdit{Action: "moveItem", Edge: online.ID, Destination: "已读"}, true)
	moved := snapshot()
	if moved.Links[online.Item] != "{}" || moved.Edges[0].ID == online.ID || moved.Edges[0].Folder != "已读" {
		t.Fatal(moved)
	}
	change(CollectionEdit{Action: "unlinkItem", Edge: moved.Edges[0].ID}, true)
	if len(snapshot().Links) != 0 {
		t.Fatal("orphaned link")
	}
	change(CollectionEdit{Action: "delete", Name: "独立"}, true)
	// Concurrent changes from the same revision cannot both commit.
	rev := snapshot().Revision
	winner := make(chan error, 2)
	edit := func(c *Store, name string) {
		winner <- c.EditCollection(ctx, user, CollectionEdit{Action: "create", Name: name, Revision: rev})
	}
	go edit(s, "one")
	go edit(b, "two")
	a1, a2 := <-winner, <-winner
	if !(a1 == nil && errors.Is(a2, ErrConflict) || a2 == nil && errors.Is(a1, ErrConflict)) {
		t.Fatal(a1, a2)
	}
}
