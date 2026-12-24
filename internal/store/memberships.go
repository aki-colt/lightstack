package store

import (
	"context"
	"crypto/rand"
	"database/sql"
)

type Membership struct {
	ID, Folder, Item string
}

func (s *Store) List(ctx context.Context, user string) ([]Membership, error) {
	if err := validate(user); err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(ctx, operationTimeout)
	defer cancel()
	const stmt = `SELECT edge_id,folder_id,item_id FROM ls_memberships WHERE account_id=? ORDER BY created_order DESC,folder_id,item_id`
	rows, err := s.db.QueryContext(ctx, s.bind(stmt), user)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Membership{}
	for rows.Next() {
		var m Membership
		if err := rows.Scan(&m.ID, &m.Folder, &m.Item); err != nil {
			return nil, err
		}
		out = append(out, m)
	}
	return out, rows.Err()
}

func (s *Store) Add(ctx context.Context, user, folder, item string) (Membership, error) {
	if err := validate(user, folder, item); err != nil {
		return Membership{}, err
	}
	ctx, cancel := context.WithTimeout(ctx, operationTimeout)
	defer cancel()
	const read = `SELECT edge_id FROM ls_memberships WHERE account_id=? AND folder_id=? AND item_id=?`
	m := Membership{Folder: folder, Item: item}
	err := s.atomic(ctx, func(tx *sql.Tx) error {
		if err := s.addMembership(ctx, tx, user, folder, item); err != nil {
			return err
		}
		return tx.QueryRowContext(ctx, s.bind(read), user, folder, item).Scan(&m.ID)
	})
	if err != nil {
		return Membership{}, err
	}
	return m, nil
}

func (s *Store) addMembership(ctx context.Context, tx *sql.Tx, user, folder, item string) error {
	// Updating a per-account clock first serializes assignments without
	// depending on wall time. Duplicate Adds keep the original edge order.
	clock := "INSERT INTO ls_membership_clock(account_id,ticks) VALUES(?,1) "
	stmt := `INSERT INTO ls_memberships(edge_id,account_id,folder_id,item_id,created_order)
 VALUES(?,?,?,?,(SELECT ticks FROM ls_membership_clock WHERE account_id=?)) `
	if s.dialect == "mariadb" {
		clock += "ON DUPLICATE KEY UPDATE ticks=ticks+1"
		stmt += "ON DUPLICATE KEY UPDATE edge_id=edge_id"
	} else {
		clock += "ON CONFLICT(account_id) DO UPDATE SET ticks=ls_membership_clock.ticks+1"
		stmt += "ON CONFLICT(account_id,folder_id,item_id) DO NOTHING"
	}

	if _, err := tx.ExecContext(ctx, s.bind(clock), user); err != nil {
		return err
	}
	_, err := tx.ExecContext(ctx, s.bind(stmt), rand.Text(), user, folder, item, user)
	return err
}

// Unlink targets the exact edge. Re-adding an item generates a new ID, so a
// delayed removal cannot affect a recreated membership or any other folder.
func (s *Store) Unlink(ctx context.Context, user, membershipID string) error {
	if err := validate(user, membershipID); err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(ctx, operationTimeout)
	defer cancel()
	const stmt = `DELETE FROM ls_memberships WHERE account_id=? AND edge_id=?`
	return changed(s.db.ExecContext(ctx, s.bind(stmt), user, membershipID))
}
