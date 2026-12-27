package store

import (
	"context"
	"database/sql"
	"errors"
)

// Root keys include the installation, pinned directory and logical scope.
// Slot keys are fixed-length hashes so long and case-sensitive paths work on all engines.
func (s *Store) FileIndex(ctx context.Context, root string) (map[string]string, error) {
	rows, err := s.db.QueryContext(ctx, s.bind("SELECT slot_id,record_json FROM ls_file_index WHERE root_id=?"), root)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	records := map[string]string{}
	for rows.Next() {
		var key, value string
		if err := rows.Scan(&key, &value); err != nil {
			return nil, err
		}
		records[key] = value
	}
	return records, rows.Err()
}

// An empty value deletes a stale observation, never a work or user record.
func (s *Store) PatchFileIndex(ctx context.Context, root string, changes map[string]string) error {
	if len(changes) == 0 {
		return nil
	}
	return s.atomic(ctx, func(tx *sql.Tx) error { return s.writeIndex(ctx, tx, IndexPatch{root, changes}) })
}

type IndexPatch struct {
	Root    string
	Changes map[string]string
}

func (s *Store) writeIndex(ctx context.Context, tx *sql.Tx, p IndexPatch) error {
	if len(p.Changes) == 0 {
		return nil
	}
	root, changes := p.Root, p.Changes
	del, e := tx.PrepareContext(ctx, s.bind("DELETE FROM ls_file_index WHERE root_id=? AND slot_id=?"))
	if e != nil {
		return e
	}
	defer del.Close()
	put, e := tx.PrepareContext(ctx, s.bind("INSERT INTO ls_file_index(root_id,slot_id,record_json) VALUES(?,?,?)"))
	if e != nil {
		return e
	}
	defer put.Close()
	for k, v := range changes {
		if _, e = del.ExecContext(ctx, root, k); e != nil {
			return e
		}
		if v != "" {
			if _, e = put.ExecContext(ctx, root, k, v); e != nil {
				return e
			}
		}
	}
	return nil
}

func (s *Store) LegacyCutoff(ctx context.Context, library string) (int64, error) {
	var ns int64
	e := s.db.QueryRowContext(ctx, s.bind("SELECT cutoff_ns FROM ls_scan_upgrade WHERE library_id=?"), library).Scan(&ns)
	if errors.Is(e, sql.ErrNoRows) {
		return 0, nil
	}
	return ns, e
}
