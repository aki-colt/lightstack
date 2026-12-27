package store

import (
	"errors"
	"path/filepath"
	"testing"
)

func TestDuplicateCollectionsAndUpgrade(t *testing.T) {
	ctx := t.Context()
	file := filepath.Join(t.TempDir(), "state.db")
	s := mustStore(t, "sqlite", file)
	for _, q := range []string{
		"DROP TABLE ls_collection_labels",
		"UPDATE ls_schema SET version_num=14",
		"INSERT INTO ls_collection_parents VALUES('u','shelf','')",
		"INSERT INTO ls_collection_parents VALUES('u','child','shelf')",
		"INSERT INTO ls_memberships(edge_id,account_id,folder_id,item_id,created_order) VALUES('edge','u','shelf','book',0)",
	} {
		if _, e := s.db.ExecContext(ctx, q); e != nil {
			t.Fatal(e)
		}
	}
	s = mustStore(t, "sqlite", file)
	tree := func() CollectionTree {
		r, e := s.CollectionTree(ctx, "u")
		if e != nil {
			t.Fatal(e)
		}
		return r
	}
	if r := tree(); r.Labels["shelf"] != "shelf" || r.Parents["child"][0] != "shelf" || r.Edges[0].ID != "edge" {
		t.Fatal(r)
	}
	edit := func(c CollectionEdit) {
		c.Revision = tree().Revision
		if e := s.EditCollection(ctx, "u", c); e != nil {
			t.Fatal(e)
		}
	}
	edit(CollectionEdit{Action: "create", Name: "shelf"})
	var id string
	for k, n := range tree().Labels {
		if n == "shelf" && k != "shelf" {
			id = k
		}
	}
	if id == "" {
		t.Fatal(tree())
	}
	if _, e := s.Add(ctx, "u", "shelf", "book"); !errors.Is(e, ErrInvalid) {
		t.Fatal("ambiguous add", e)
	}
	if _, e := s.AddTarget(ctx, "u", CollectionTarget{ID: id}, "book", tree().Revision); e != nil {
		t.Fatal(e)
	}
	edit(CollectionEdit{Action: "rename", ID: "shelf", Name: "renamed"})
	edit(CollectionEdit{Action: "rename", ID: id, Name: "renamed"})
	r := tree()
	if r.Labels["shelf"] != "renamed" || r.Labels[id] != "renamed" || r.Parents["child"][0] != "shelf" || len(r.Edges) != 2 || r.Edges[0].FolderID == r.Edges[1].FolderID {
		t.Fatal(r)
	}
	if _, e := s.AddTarget(ctx, "other", CollectionTarget{ID: id}, "book", ""); !errors.Is(e, ErrInvalid) {
		t.Fatal("foreign ID", e)
	}

	rec := Import{Library: "lib", User: "u", Operation: "op", Item: "second", Path: "x", Fingerprint: "test", Metadata: "{}"}
	if _, e := s.CommitImport(ctx, rec, nil, id); e != nil {
		t.Fatal(e)
	}
	if e := s.AddLinkTarget(ctx, "u", CollectionTarget{ID: id}, linkID(500), "{}"); e != nil {
		t.Fatal(e)
	}
	for _, m := range tree().Edges {
		if m.Item != "book" && m.FolderID != id {
			t.Fatal(m)
		}
	}
}
