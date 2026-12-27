package store

import (
	"context"
	"crypto/rand"
	"database/sql"
	"errors"
	"strings"
)

type Membership struct {
	ID, Folder, Item, FolderID string
}

func (s *Store) List(ctx context.Context, user string) ([]Membership, error) {
	if err := validate(user); err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(ctx, operationTimeout)
	defer cancel()
	const stmt = `SELECT e.edge_id,n.label,e.item_id,e.folder_id FROM ls_memberships e JOIN ls_collection_labels n ON n.account_id=e.account_id AND n.folder_id=e.folder_id WHERE e.account_id=? ORDER BY e.created_order DESC,e.folder_id,e.item_id`
	rows, err := s.db.QueryContext(ctx, s.bind(stmt), user)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Membership{}
	for rows.Next() {
		var m Membership
		if err := rows.Scan(&m.ID, &m.Folder, &m.Item, &m.FolderID); err != nil {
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
	return s.AddTarget(ctx, user, CollectionTarget{Name: folder}, item, revision)
}
func (s *Store) AddTarget(ctx context.Context, user string, target CollectionTarget, item, revision string) (Membership, error) {
	if validate(user, item) != nil || strings.HasPrefix(item, linkPrefix) {
		return Membership{}, ErrInvalid
	}
	ctx, cancel := context.WithTimeout(ctx, operationTimeout)
	defer cancel()
	const read = "SELECT e.edge_id,n.label FROM ls_memberships e JOIN ls_collection_labels n ON n.account_id=e.account_id AND n.folder_id=e.folder_id WHERE e.account_id=? AND e.folder_id=? AND e.item_id=?"
	m := Membership{Item: item}
	err := s.atomic(ctx, func(tx *sql.Tx) error {
		id, err := s.addMembership(ctx, tx, user, target, item, revision)
		if err != nil {
			return err
		}
		m.FolderID = id
		return tx.QueryRowContext(ctx, s.bind(read), user, id, item).Scan(&m.ID, &m.Folder)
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

func (s *Store) addMembership(ctx context.Context, tx *sql.Tx, user string, t CollectionTarget, item, revision string) (string, error) {
	if err := s.advanceCollection(ctx, tx, user, revision); err != nil {
		return "", err
	}
	id, e := s.resolveTarget(ctx, tx, user, t)
	if e != nil {
		return "", e
	}
	return id, s.insertMembership(ctx, tx, user, id, item)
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
