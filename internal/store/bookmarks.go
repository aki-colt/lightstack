package store

import (
	"context"
	"crypto/rand"
	"database/sql"
	"errors"
	"math"
	"strings"
	"unicode/utf8"
)

const bookmarkLimit = 200

type Bookmark struct {
	ID, Name, Description string
	Position, Revision    int64
}

// Bookmarks uses the immutable ID to break ties at the same page or instant.
func (s *Store) Bookmarks(ctx context.Context, user, item string) ([]Bookmark, error) {
	if err := validate(user, item); err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(ctx, operationTimeout)
	defer cancel()
	const query = `SELECT bookmark_id,display_name,note_text,location_value,revision
 FROM ls_bookmarks WHERE account_id=? AND item_id=? ORDER BY location_value,bookmark_id`
	rows, err := s.db.QueryContext(ctx, s.bind(query), user, item)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Bookmark{}
	for rows.Next() {
		var b Bookmark
		if err := rows.Scan(&b.ID, &b.Name, &b.Description, &b.Position, &b.Revision); err != nil {
			return nil, err
		}
		out = append(out, b)
	}
	return out, rows.Err()
}

func (b Bookmark) valid() bool {
	if b.Position < 0 || validate(b.Name) != nil || strings.ContainsAny(b.Name, "\r\n") || utf8.RuneCountInString(b.Name) > 80 {
		return false
	}
	if !utf8.ValidString(b.Description) || strings.ContainsRune(b.Description, 0) || utf8.RuneCountInString(b.Description) > 500 {
		return false
	}
	if b.ID == "" {
		return b.Revision == 0
	}
	return validate(b.ID) == nil && b.Revision > 0 && b.Revision < math.MaxInt64
}

func (s *Store) PutBookmark(ctx context.Context, user, item string, b Bookmark) (Bookmark, error) {
	return s.putBookmark(ctx, user, item, "", b)
}

// CreateBookmarkOnce binds retries of a client operation to its original
// bookmark. PutBookmark remains available for clients without operation IDs.
func (s *Store) CreateBookmarkOnce(ctx context.Context, user, item, operation string, b Bookmark) (Bookmark, error) {
	if validate(operation) != nil || b.ID != "" || b.Revision != 0 {
		return Bookmark{}, ErrInvalid
	}
	return s.putBookmark(ctx, user, item, operation, b)
}

func (s *Store) putBookmark(ctx context.Context, user, item, operation string, b Bookmark) (Bookmark, error) {
	b.Name = strings.TrimSpace(b.Name)
	b.Description = strings.TrimSpace(b.Description)
	if validate(user, item) != nil || !b.valid() {
		return Bookmark{}, ErrInvalid
	}
	ctx, cancel := context.WithTimeout(ctx, operationTimeout)
	defer cancel()
	err := s.atomic(ctx, func(tx *sql.Tx) error {
		if b.ID == "" {
			b.ID, b.Revision = rand.Text(), 1
			if operation != "" {
				id, err := s.reserveReceipt(ctx, tx, user, item, operation, b)
				if err != nil {
					return err
				}
				if id != b.ID {
					b.ID = id
					return nil
				}
			}
			return s.insertBookmark(ctx, tx, user, item, b)
		}
		// An edit changes only the annotation. Read its immutable anchor in
		// the same transaction instead of trusting an old client projection.
		const edit = `UPDATE ls_bookmarks SET display_name=?,note_text=?,revision=revision+1
 WHERE account_id=? AND item_id=? AND bookmark_id=? AND revision=?`
		if err := changed(tx.ExecContext(ctx, s.bind(edit), b.Name, b.Description, user, item, b.ID, b.Revision)); err != nil {
			return err
		}
		b.Revision++
		const read = `SELECT location_value FROM ls_bookmarks WHERE account_id=? AND item_id=? AND bookmark_id=?`
		return tx.QueryRowContext(ctx, s.bind(read), user, item, b.ID).Scan(&b.Position)
	})
	if err != nil {
		return Bookmark{}, err
	}
	return b, nil
}

// Reserve a slot with an atomic conditional update. A count followed by an
// insert could let concurrent connections both take the last free slot.
func (s *Store) insertBookmark(ctx context.Context, tx *sql.Tx, user, item string, b Bookmark) error {
	ensureLimit := `INSERT INTO ls_bookmark_limits(account_id,item_id,used_count) VALUES(?,?,0) `
	if s.dialect == "mariadb" {
		ensureLimit += "ON DUPLICATE KEY UPDATE used_count=used_count"
	} else {
		ensureLimit += "ON CONFLICT(account_id,item_id) DO NOTHING"
	}
	if _, err := tx.ExecContext(ctx, s.bind(ensureLimit), user, item); err != nil {
		return err
	}
	const reserve = `UPDATE ls_bookmark_limits SET used_count=used_count+1
 WHERE account_id=? AND item_id=? AND used_count<?`
	if err := changed(tx.ExecContext(ctx, s.bind(reserve), user, item, bookmarkLimit)); err != nil {
		if errors.Is(err, ErrConflict) {
			return ErrInvalid
		}
		return err
	}
	const insert = `INSERT INTO ls_bookmarks(account_id,item_id,bookmark_id,display_name,note_text,location_value,revision)
 VALUES(?,?,?,?,?,?,?)`
	_, err := tx.ExecContext(ctx, s.bind(insert), user, item, b.ID, b.Name, b.Description, b.Position, b.Revision)
	return err
}

func (s *Store) DeleteBookmark(ctx context.Context, user, item, id string, revision int64) error {
	if validate(user, item, id) != nil || revision <= 0 {
		return ErrInvalid
	}
	ctx, cancel := context.WithTimeout(ctx, operationTimeout)
	defer cancel()
	return s.atomic(ctx, func(tx *sql.Tx) error {
		const release = `UPDATE ls_bookmark_limits SET used_count=used_count-1
 WHERE account_id=? AND item_id=? AND used_count>0`
		if err := changed(tx.ExecContext(ctx, s.bind(release), user, item)); err != nil {
			return err
		}
		const remove = `DELETE FROM ls_bookmarks WHERE account_id=? AND item_id=? AND bookmark_id=? AND revision=?`
		return changed(tx.ExecContext(ctx, s.bind(remove), user, item, id, revision))
	})
}

// The receipt and slot reservation commit together. Only the transaction
// whose newly generated bookmark ID won the unique key may insert a row.
func (s *Store) reserveReceipt(ctx context.Context, tx *sql.Tx, user, item, operation string, b Bookmark) (string, error) {
	reserve := `INSERT INTO ls_bookmark_receipts(account_id,item_id,operation_id,bookmark_id)
 VALUES(?,?,?,?) `
	if s.dialect == "mariadb" {
		reserve += "ON DUPLICATE KEY UPDATE bookmark_id=bookmark_id"
	} else {
		reserve += "ON CONFLICT(account_id,item_id,operation_id) DO NOTHING"
	}
	if _, err := tx.ExecContext(ctx, s.bind(reserve), user, item, operation, b.ID); err != nil {
		return "", err
	}
	const read = `SELECT bookmark_id FROM ls_bookmark_receipts WHERE account_id=? AND item_id=? AND operation_id=?`
	var id string
	if err := tx.QueryRowContext(ctx, s.bind(read), user, item, operation).Scan(&id); err != nil {
		return "", err
	}
	if id == b.ID {
		return id, nil
	}
	// Revision one still contains the original normalized payload. Comparing
	// in Go avoids database collation and trailing-space differences.
	const prior = `SELECT display_name,note_text,location_value FROM ls_bookmarks
 WHERE account_id=? AND item_id=? AND bookmark_id=? AND revision=1`
	var saved Bookmark
	err := tx.QueryRowContext(ctx, s.bind(prior), user, item, id).Scan(&saved.Name, &saved.Description, &saved.Position)
	if errors.Is(err, sql.ErrNoRows) {
		return "", ErrConflict
	}
	if err != nil {
		return "", err
	}
	if saved.Name != b.Name || saved.Description != b.Description || saved.Position != b.Position {
		return "", ErrConflict
	}
	return id, nil
}
