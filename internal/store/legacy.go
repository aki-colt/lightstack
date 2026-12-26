package store

import (
	"context"
	"encoding/json"
	"fmt"
)

func legacySchema(key, engine string) []string {
	data := "TEXT"
	if engine != "" {
		data = "MEDIUMBLOB"
	}
	return []string{fmt.Sprintf(`CREATE TABLE IF NOT EXISTS ls_editorial (
 library_id %[1]s NOT NULL, item_id %[1]s NOT NULL, data_json %[2]s NOT NULL,
 PRIMARY KEY(library_id,item_id))%[3]s`, key, data, engine)}
}

// ReplaceEditorial compares the exact last stored record, including its revision.
func (s *Store) ReplaceEditorial(ctx context.Context, library, id, old, data string) error {
	if old == "" {
		return s.PutEditorial(ctx, library, id, data)
	}
	if validate(library, id) != nil || len(data) > 32768 || !json.Valid([]byte(data)) {
		return ErrInvalid
	}
	ctx, cancel := context.WithTimeout(ctx, operationTimeout)
	defer cancel()
	return changed(s.db.ExecContext(ctx, s.bind("UPDATE ls_editorial SET data_json=? WHERE library_id=? AND item_id=? AND data_json=?"), data, library, id, old))
}

func (s *Store) PutEditorial(ctx context.Context, library, id, data string) error {
	if validate(library, id) != nil || len(data) > 32768 || !json.Valid([]byte(data)) {
		return ErrInvalid
	}
	ctx, cancel := context.WithTimeout(ctx, operationTimeout)
	defer cancel()
	_, e := s.db.ExecContext(ctx, s.bind("INSERT INTO ls_editorial(library_id,item_id,data_json) VALUES(?,?,?)"), library, id, data)
	return e
}

func (s *Store) Editorial(ctx context.Context, library string) (map[string]string, error) {
	if validate(library) != nil {
		return nil, ErrInvalid
	}
	ctx, cancel := context.WithTimeout(ctx, operationTimeout)
	defer cancel()
	rows, e := s.db.QueryContext(ctx, s.bind("SELECT item_id,data_json FROM ls_editorial WHERE library_id=?"), library)
	if e != nil {
		return nil, e
	}
	defer rows.Close()
	data := map[string]string{}
	for rows.Next() {
		var id, value string
		if e := rows.Scan(&id, &value); e != nil {
			return nil, e
		}
		data[id] = value
	}
	return data, rows.Err()
}
