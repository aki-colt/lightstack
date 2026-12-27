package store

import "context"

func (s *Store) DiskAliases(ctx context.Context, library string) (map[string]string, error) {
	rows, err := s.db.QueryContext(ctx, s.bind("SELECT version_id,item_id FROM ls_disk_versions WHERE library_id=?"), library)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	aliases := map[string]string{}
	for rows.Next() {
		var version, id string
		if err := rows.Scan(&version, &id); err != nil {
			return nil, err
		}
		aliases[version] = id
	}
	return aliases, rows.Err()
}

func (s *Store) RebindVersions(ctx context.Context, library string, ids map[string]string, patches ...IndexPatch) error {
	if len(ids) == 0 {
		return nil
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	for version, id := range ids {
		if err := validate(library, version, id); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, s.bind("DELETE FROM ls_disk_versions WHERE library_id=? AND (item_id=? OR version_id=?)"), library, id, version); err != nil {
			return err
		}
	}
	for version, id := range ids {
		if version == id {
			continue
		}
		if _, err := tx.ExecContext(ctx, s.bind("INSERT INTO ls_disk_versions(library_id,version_id,item_id) VALUES(?,?,?)"), library, version, id); err != nil {
			return err
		}
	}
	for _, patch := range patches {
		if e := s.writeIndex(ctx, tx, patch); e != nil {
			return e
		}
	}
	return tx.Commit()
}
