package store

import (
	"context"
	"database/sql"
	"errors"
)

func (s *Store) Subtitle(ctx context.Context, user, id string) (string, error) {
	var v string
	err := s.db.QueryRowContext(ctx, s.bind("SELECT choice FROM ls_subtitles WHERE account_id=? AND item_id=?"), user, id).Scan(&v)
	if errors.Is(err, sql.ErrNoRows) {
		return "auto", nil
	}
	return v, err
}

func (s *Store) SetSubtitle(ctx context.Context, user, id, value string) error {
	stmt := "INSERT INTO ls_subtitles(account_id,item_id,choice) VALUES(?,?,?)"
	if s.dialect == "mariadb" {
		stmt += " ON DUPLICATE KEY UPDATE choice=VALUES(choice)"
	} else {
		stmt += " ON CONFLICT(account_id,item_id) DO UPDATE SET choice=excluded.choice"
	}
	_, err := s.db.ExecContext(ctx, s.bind(stmt), user, id, value)
	return err
}
