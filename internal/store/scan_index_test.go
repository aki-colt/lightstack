package store

import (
	"path/filepath"
	"testing"
)

func TestIndexUpgrade(t *testing.T) {
	ctx := t.Context()
	file := filepath.Join(t.TempDir(), "state.db")
	s := mustStore(t, "sqlite", file)
	if ns, e := s.LegacyCutoff(ctx, "lib"); e != nil || ns != 0 {
		t.Fatal(ns, e)
	}
	for _, q := range []string{"DROP TABLE ls_scan_upgrade", "DROP TABLE ls_file_index", "UPDATE ls_schema SET version_num=15", "INSERT INTO ls_scan_roots VALUES('lib','[]','initial')"} {
		if _, e := s.db.ExecContext(ctx, q); e != nil {
			t.Fatal(e)
		}
	}
	s.Close()
	s = mustStore(t, "sqlite", file)
	if ns, e := s.LegacyCutoff(ctx, "lib"); e != nil || ns == 0 {
		t.Fatal(ns, e)
	}
	if e := s.PatchFileIndex(ctx, "a", map[string]string{"x": "1", "y": "2"}); e != nil {
		t.Fatal(e)
	}
	if e := s.PatchFileIndex(ctx, "a", map[string]string{"x": "3", "y": ""}); e != nil {
		t.Fatal(e)
	}
	if rows, e := s.FileIndex(ctx, "a"); e != nil || len(rows) != 1 || rows["x"] != "3" {
		t.Fatal(rows, e)
	}
	if rows, e := s.FileIndex(ctx, "b"); e != nil || len(rows) != 0 {
		t.Fatal(rows, e)
	}
}
