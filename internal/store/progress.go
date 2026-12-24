package store

import (
	"context"
	"database/sql"
	"errors"
)

// Epoch changes on takeover. Seq orders saves within that epoch. Position
// may move backwards when a viewer rewinds or returns to an earlier page.
type Progress struct {
	Epoch, Seq, Position int64
}

const readProgress = `SELECT epoch, write_seq, location_value FROM ls_progress WHERE account_id=? AND item_id=?`

func (s *Store) Read(ctx context.Context, user, item string) (Progress, error) {
	if err := validate(user, item); err != nil {
		return Progress{}, err
	}
	ctx, cancel := context.WithTimeout(ctx, operationTimeout)
	defer cancel()
	var p Progress
	err := s.db.QueryRowContext(ctx, s.bind(readProgress), user, item).Scan(&p.Epoch, &p.Seq, &p.Position)
	if errors.Is(err, sql.ErrNoRows) {
		return Progress{}, nil
	}
	return p, err
}

// VisitPositions streams one account's saved offsets without claiming a writer.
// The visitor runs during the read and must not issue other database calls.
func (s *Store) VisitPositions(ctx context.Context, user string, visit func(string, int64)) error {
	if validate(user) != nil || visit == nil {
		return ErrInvalid
	}
	ctx, cancel := context.WithTimeout(ctx, operationTimeout)
	defer cancel()
	const query = "SELECT item_id,location_value FROM ls_progress WHERE account_id=? AND location_value>0"
	rows, err := s.db.QueryContext(ctx, s.bind(query), user)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var id string
		var pos int64
		if err := rows.Scan(&id, &pos); err != nil {
			return err
		}
		visit(id, pos)
	}
	return rows.Err()
}

func (s *Store) Claim(ctx context.Context, user, item string) (Progress, error) {
	return s.claim(ctx, user, item, nil)
}

// ClaimAt rolls back the takeover if a page changed while it was loading.
func (s *Store) ClaimAt(ctx context.Context, user, item string, expected int64) (Progress, error) {
	return s.claim(ctx, user, item, &expected)
}

func (s *Store) claim(ctx context.Context, user, item string, expected *int64) (Progress, error) {
	if err := validate(user, item); err != nil {
		return Progress{}, err
	}
	ctx, cancel := context.WithTimeout(ctx, operationTimeout)
	defer cancel()
	stmt := `INSERT INTO ls_progress(account_id,item_id,epoch,write_seq,location_value) VALUES(?,?,1,0,0) `
	if s.dialect == "mariadb" {
		stmt += "ON DUPLICATE KEY UPDATE epoch=epoch+1, write_seq=0"
	} else {
		stmt += "ON CONFLICT(account_id,item_id) DO UPDATE SET epoch=ls_progress.epoch+1, write_seq=0"
	}
	var p Progress
	err := s.atomic(ctx, func(tx *sql.Tx) error {
		if _, err := tx.ExecContext(ctx, s.bind(stmt), user, item); err != nil {
			return err
		}
		if err := tx.QueryRowContext(ctx, s.bind(readProgress), user, item).Scan(&p.Epoch, &p.Seq, &p.Position); err != nil {
			return err
		}
		if expected != nil && p.Position != *expected {
			return ErrConflict
		}
		return nil
	})
	if err != nil {
		return Progress{}, err
	}
	return p, nil
}

func (s *Store) Save(ctx context.Context, user, item string, epoch, seq, position int64) (Progress, error) {
	if validate(user, item) != nil || epoch <= 0 || seq <= 0 || position < 0 {
		return Progress{}, ErrInvalid
	}
	ctx, cancel := context.WithTimeout(ctx, operationTimeout)
	defer cancel()
	const stmt = `UPDATE ls_progress SET write_seq=?,location_value=?
 WHERE account_id=? AND item_id=? AND epoch=? AND write_seq<?`
	if err := changed(s.db.ExecContext(ctx, s.bind(stmt), seq, position, user, item, epoch, seq)); err != nil {
		return Progress{}, err
	}
	return Progress{Epoch: epoch, Seq: seq, Position: position}, nil
}
