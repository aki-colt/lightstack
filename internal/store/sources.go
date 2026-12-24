package store

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/json"
	"errors"
)

func (s *Store) SourceSelection(ctx context.Context, user string) ([]string, string, error) {
	if validate(user) != nil {
		return nil, "", ErrInvalid
	}
	ctx, cancel := context.WithTimeout(ctx, operationTimeout)
	defer cancel()
	var data, rev string
	err := s.db.QueryRowContext(ctx, s.bind("SELECT selection_json,revision_id FROM ls_source_grants WHERE account_id=?"), user).Scan(&data, &rev)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, "", nil
	}
	if err != nil {
		return nil, "", err
	}
	var ids []string
	if json.Unmarshal([]byte(data), &ids) != nil || len(ids) > 128 || validate(ids...) != nil {
		return nil, rev, ErrInvalid
	}
	return ids, rev, nil
}

func (s *Store) SetSourceSelection(ctx context.Context, user, expected string, ids []string) error {
	if validate(user) != nil || len(ids) > 128 || validate(ids...) != nil {
		return ErrInvalid
	}
	ctx, cancel := context.WithTimeout(ctx, operationTimeout)
	defer cancel()
	payload, e := json.Marshal(ids)
	if e != nil || len(payload) > 16384 {
		return ErrInvalid
	}
	rev := rand.Text()
	if expected != "" {
		const q = "UPDATE ls_source_grants SET selection_json=?,revision_id=? WHERE account_id=? AND revision_id=?"
		return changed(s.db.ExecContext(ctx, s.bind(q), string(payload), rev, user, expected))
	}
	// Verify our nonce rather than relying on dialect-specific affected-row counts.
	insert := "INSERT INTO ls_source_grants(account_id,selection_json,revision_id) VALUES(?,?,?) "
	if s.dialect == "mariadb" {
		insert += "ON DUPLICATE KEY UPDATE revision_id=revision_id"
	} else {
		insert += "ON CONFLICT(account_id) DO NOTHING"
	}
	return s.atomic(ctx, func(tx *sql.Tx) error {
		if _, e := tx.ExecContext(ctx, s.bind(insert), user, string(payload), rev); e != nil {
			return e
		}
		var won string
		if e := tx.QueryRowContext(ctx, s.bind("SELECT revision_id FROM ls_source_grants WHERE account_id=?"), user).Scan(&won); e != nil {
			return e
		}
		if won != rev {
			return ErrConflict
		}
		return nil
	})
}
