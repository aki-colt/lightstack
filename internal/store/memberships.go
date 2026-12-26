package store

import (
	"context"
	"crypto/rand"
	"database/sql"
	"errors"
	"strings"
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
	return s.AddAtRevision(ctx, user, folder, item, "")
}

// AddAtRevision prevents a stale picker from recreating a renamed or removed
// folder. Clients predating folder management omit the revision.
func (s *Store) AddAtRevision(ctx context.Context, user, folder, item, revision string) (Membership, error) {
	if validate(user, folder, item) != nil || strings.HasPrefix(item, linkPrefix) {
		return Membership{}, ErrInvalid
	}
	ctx, cancel := context.WithTimeout(ctx, operationTimeout)
	defer cancel()
	const read = `SELECT edge_id FROM ls_memberships WHERE account_id=? AND folder_id=? AND item_id=?`
	m := Membership{Folder: folder, Item: item}
	err := s.atomic(ctx, func(tx *sql.Tx) error {
		if err := s.addMembership(ctx, tx, user, folder, item, revision); err != nil {
			return err
		}
		return tx.QueryRowContext(ctx, s.bind(read), user, folder, item).Scan(&m.ID)
	})
	if err != nil {
		return Membership{}, err
	}
	return m, nil
}

// Write before reading membership state. This serializes additions, quota
// checks and last-edge removal across connections for the same account.
func (s *Store) advanceMembershipClock(ctx context.Context, tx *sql.Tx, user string) error {
	clock := "INSERT INTO ls_membership_clock(account_id,ticks) VALUES(?,1) "
	if s.dialect == "mariadb" {
		clock += "ON DUPLICATE KEY UPDATE ticks=ticks+1"
	} else {
		clock += "ON CONFLICT(account_id) DO UPDATE SET ticks=ls_membership_clock.ticks+1"
	}
	_, err := tx.ExecContext(ctx, s.bind(clock), user)
	return err
}

func (s *Store) addMembership(ctx context.Context, tx *sql.Tx, user, folder, item, revision string) error {
	if err := s.advanceCollection(ctx, tx, user, revision); err != nil {
		return err
	}
	if err := s.ensureCollectionFolder(ctx, tx, user, folder); err != nil {
		return err
	}
	return s.insertMembership(ctx, tx, user, folder, item)
}

func (s *Store) insertMembership(ctx context.Context, tx *sql.Tx, user, folder, item string) error {
	// Duplicate adds keep the original edge ID and order.
	stmt := `INSERT INTO ls_memberships(edge_id,account_id,folder_id,item_id,created_order)
 VALUES(?,?,?,?,(SELECT ticks FROM ls_membership_clock WHERE account_id=?)) `
	if s.dialect == "mariadb" {
		stmt += "ON DUPLICATE KEY UPDATE edge_id=edge_id"
	} else {
		stmt += "ON CONFLICT(account_id,folder_id,item_id) DO NOTHING"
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
	return s.atomic(ctx, func(tx *sql.Tx) error {
		if err := s.advanceMembershipClock(ctx, tx, user); err != nil {
			return err
		}
		return s.unlinkMembership(ctx, tx, user, membershipID)
	})
}

func (s *Store) unlinkMembership(ctx context.Context, tx *sql.Tx, user, membershipID string) error {
	const read = `SELECT item_id FROM ls_memberships WHERE account_id=? AND edge_id=?`
	const remove = `DELETE FROM ls_memberships WHERE account_id=? AND edge_id=?`
	const cleanup = `DELETE FROM ls_links WHERE account_id=? AND item_id=?
 AND NOT EXISTS (SELECT 1 FROM ls_memberships WHERE account_id=? AND item_id=?)`
	var item string
	err := tx.QueryRowContext(ctx, s.bind(read), user, membershipID).Scan(&item)
	if errors.Is(err, sql.ErrNoRows) {
		return ErrConflict
	}
	if err != nil {
		return err
	}
	if err := changed(tx.ExecContext(ctx, s.bind(remove), user, membershipID)); err != nil {
		return err
	}
	if strings.HasPrefix(item, linkPrefix) {
		_, err = tx.ExecContext(ctx, s.bind(cleanup), user, item, user, item)
	}
	return err
}
