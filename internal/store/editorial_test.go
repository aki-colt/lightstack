package store

import (
	"database/sql"
	"os"
	"path/filepath"
	"testing"
)

func TestUpgradeVersionSixAndRestoreSeparateProfile(t *testing.T) {
	dir := t.TempDir()
	original := filepath.Join(dir, "old.db")
	db, e := sql.Open("sqlite", original)
	if e != nil {
		t.Fatal(e)
	}
	defer db.Close()
	v6 := Store{db: db, dialect: "sqlite"}
	for _, q := range []string{"CREATE TABLE ls_schema(singleton INTEGER PRIMARY KEY, version_num INTEGER NOT NULL)", "INSERT INTO ls_schema VALUES(1,6)"} {
		if _, e = db.Exec(q); e != nil {
			t.Fatal(e)
		}
	}
	for v := 1; v <= 6; v++ {
		for _, q := range v6.migration(v) {
			if _, e = db.Exec(q); e != nil {
				t.Fatal(e)
			}
		}
	}
	ctx := t.Context()
	sample := sampleImport()
	if _, e = v6.CommitImport(ctx, sample, nil); e != nil {
		t.Fatal(e)
	}
	// Populate the historical edge shape without invoking newer folder writes.
	if _, e = db.Exec("INSERT INTO ls_membership_clock(account_id,ticks) VALUES(?,1)", sample.User); e != nil {
		t.Fatal(e)
	}
	if _, e = db.Exec("INSERT INTO ls_memberships(edge_id,account_id,folder_id,item_id,created_order) VALUES('edge',?,'Shelf',?,1)", sample.User, sample.Item); e != nil {
		t.Fatal(e)
	}
	if e = v6.Close(); e != nil {
		t.Fatal(e)
	}
	b, e := os.ReadFile(original)
	if e != nil {
		t.Fatal(e)
	}
	copyPath := filepath.Join(dir, "copy.db")
	if e = os.WriteFile(copyPath, b, 0600); e != nil {
		t.Fatal(e)
	}
	up := mustStore(t, "sqlite", copyPath)
	if e = up.PutEditorial(ctx, "library", "work", "{}"); e != nil {
		t.Fatal(e)
	}
	if got, e := up.FindImport(ctx, sample.Library, sample.User, sample.Operation); e != nil || got != sample {
		t.Fatal(e)
	}
	tree, e := up.CollectionTree(ctx, sample.User)
	if e != nil || len(tree.Parents["Shelf"]) != 1 || tree.Parents["Shelf"][0] != "" || len(tree.Edges) != 1 || tree.Edges[0].ID != "edge" {
		t.Fatal(tree, e)
	}
	old, e := sql.Open("sqlite", original)
	if e != nil {
		t.Fatal(e)
	}
	defer old.Close()
	var version, count int
	if e = old.QueryRow("SELECT version_num,(SELECT count(*) FROM ls_imports) FROM ls_schema").Scan(&version, &count); e != nil || version != 6 || count != 1 {
		t.Fatal(version, count, e)
	}
	if e = old.QueryRow("SELECT count(*) FROM sqlite_schema WHERE name IN ('ls_devices','ls_editorial')").Scan(&count); e != nil || count != 0 {
		t.Fatal(count, e)
	}
}
