package store

import (
	"context"
	"database/sql"
	"errors"
)

// Preferences deliberately excludes local presentation state, such as density.
func (s *Store) Preferences(ctx context.Context, user string) (enabled bool, order string, err error) {
	if err := validate(user); err != nil {
		return false, "", err
	}
	ctx, cancel := context.WithTimeout(ctx, operationTimeout)
	defer cancel()
	const query = "SELECT enabled,sort_order FROM ls_settings WHERE account_id=?"
	err = s.db.QueryRowContext(ctx, s.bind(query), user).Scan(&enabled, &order)
	if errors.Is(err, sql.ErrNoRows) {
		return true, "recent", nil
	}
	return enabled, order, err
}

func (s *Store) SetPreferences(ctx context.Context, user string, enabled bool, order string) error {
	if validate(user) != nil || (order != "recent" && order != "title") {
		return ErrInvalid
	}
	ctx, cancel := context.WithTimeout(ctx, operationTimeout)
	defer cancel()
	stmt := "INSERT INTO ls_settings(account_id,enabled,sort_order) VALUES (?,?,?) "
	if s.dialect == "mariadb" {
		stmt += "ON DUPLICATE KEY UPDATE enabled=VALUES(enabled),sort_order=VALUES(sort_order)"
	} else {
		stmt += "ON CONFLICT(account_id) DO UPDATE SET enabled=excluded.enabled,sort_order=excluded.sort_order"
	}
	_, err := s.db.ExecContext(ctx, s.bind(stmt), user, enabled, order)
	return err
}
