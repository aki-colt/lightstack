package store

import (
	"context"
	"crypto/rand"
	"database/sql"
	"errors"
)

// Name-only callers can reuse a unique label. An explicit ID must exist,
// even if a folder with the same label was created after a deletion.
type CollectionTarget struct {
	ID, Name string
	Create   bool
}

func (s *Store) collectionLabels(ctx context.Context, tx *sql.Tx, user string) (map[string]string, error) {
	rows, err := tx.QueryContext(ctx, s.bind("SELECT folder_id,label FROM ls_collection_labels WHERE account_id=?"), user)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	names := map[string]string{}
	for rows.Next() {
		var id, label string
		if err = rows.Scan(&id, &label); err != nil {
			return nil, err
		}
		names[id] = label
	}
	return names, rows.Err()
}

func (s *Store) newFolderID(ctx context.Context, tx *sql.Tx, user, name string) (string, error) {
	if !validCollectionName(name) {
		return "", ErrInvalid
	}
	id := rand.Text()
	_, e := tx.ExecContext(ctx, s.bind("INSERT INTO ls_collection_labels(account_id,folder_id,label) VALUES(?,?,?)"), user, id, name)
	return id, e
}

// The membership clock is held for the duration of this lookup and write.
func (s *Store) resolveTarget(ctx context.Context, tx *sql.Tx, user string, t CollectionTarget) (string, error) {
	lock := ""
	if s.dialect == "mariadb" {
		lock = " FOR UPDATE"
	}
	if t.ID != "" {
		if t.Name != "" || t.Create || validate(t.ID) != nil {
			return "", ErrInvalid
		}
		var found int
		e := tx.QueryRowContext(ctx, s.bind("SELECT 1 FROM ls_collection_labels WHERE account_id=? AND folder_id=?"+lock), user, t.ID).Scan(&found)
		if errors.Is(e, sql.ErrNoRows) {
			return "", ErrInvalid
		}
		return t.ID, e
	}
	if !validCollectionName(t.Name) {
		return "", ErrInvalid
	}
	if !t.Create {
		rows, e := tx.QueryContext(ctx, s.bind("SELECT folder_id FROM ls_collection_labels WHERE account_id=? AND label=? LIMIT 2"+lock), user, t.Name)
		if e != nil {
			return "", e
		}
		var id string
		for rows.Next() {
			if id != "" {
				rows.Close()
				return "", ErrInvalid
			}
			if e = rows.Scan(&id); e != nil {
				rows.Close()
				return "", e
			}
		}
		rows.Close()
		if e = rows.Err(); e != nil {
			return "", e
		}
		if id != "" {
			return id, nil
		}
	}
	id, e := s.newFolderID(ctx, tx, user, t.Name)
	if e != nil {
		return "", e
	}
	_, e = tx.ExecContext(ctx, s.bind(insertParent), user, id, "")
	return id, e
}
