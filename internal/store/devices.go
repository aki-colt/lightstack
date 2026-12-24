package store

import (
	"context"
	"database/sql"
	"errors"
)

// Device contains one current credential digest, never the bearer cookie.
type Device struct {
	ID, User, Name, Digest, ViewDigest string
	CreatedAt, LastUsedAt, ExpiresAt   int64
}

const deviceFields = "device_id,account_id,device_name,token_digest,view_digest,created_at,last_used,expires_at"

func (d *Device) fields() []any {
	return []any{&d.ID, &d.User, &d.Name, &d.Digest, &d.ViewDigest, &d.CreatedAt, &d.LastUsedAt, &d.ExpiresAt}
}

var ErrDeviceLimit = errors.New("device limit reached")

func (s *Store) IssueDevice(ctx context.Context, scope string, d Device) error {
	return s.SwapDevices(ctx, scope, &d)
}

// SwapDevices commits retirement and issuance together. A failed account
// switch must not log out the previous device. A nil next means logout.
func (s *Store) SwapDevices(ctx context.Context, scope string, next *Device, prior ...Device) error {
	if next == nil && len(prior) == 0 {
		return nil
	}
	ctx, cancel := context.WithTimeout(ctx, operationTimeout)
	defer cancel()
	return s.atomic(ctx, func(tx *sql.Tx) error {
		const remove = "DELETE FROM ls_devices WHERE scope_id=? AND account_id=? AND device_id=?"
		for _, old := range prior {
			if _, err := tx.ExecContext(ctx, s.bind(remove), scope, old.User, old.ID); err != nil {
				return err
			}
		}
		if next == nil {
			return nil
		}
		d := *next
		if validate(scope, d.ID, d.User, d.Name, d.Digest, d.ViewDigest) != nil || d.CreatedAt <= 0 || d.LastUsedAt != d.CreatedAt || d.ExpiresAt <= d.CreatedAt {
			return ErrInvalid
		}
		if _, err := tx.ExecContext(ctx, s.bind("DELETE FROM ls_devices WHERE scope_id=? AND expires_at<=?"), scope, d.CreatedAt); err != nil {
			return err
		}
		var count int
		if err := tx.QueryRowContext(ctx, s.bind("SELECT COUNT(*) FROM ls_devices WHERE scope_id=? AND account_id=?"), scope, d.User).Scan(&count); err != nil {
			return err
		}
		if count >= 64 {
			return ErrDeviceLimit
		}
		const insert = "INSERT INTO ls_devices(scope_id," + deviceFields + ") VALUES(?,?,?,?,?,?,?,?,?)"
		_, err := tx.ExecContext(ctx, s.bind(insert), scope, d.ID, d.User, d.Name, d.Digest, d.ViewDigest, d.CreatedAt, d.LastUsedAt, d.ExpiresAt)
		return err
	})
}

func (s *Store) Device(ctx context.Context, scope, id string) (Device, error) {
	ctx, cancel := context.WithTimeout(ctx, operationTimeout)
	defer cancel()
	const query = "SELECT " + deviceFields + " FROM ls_devices WHERE scope_id=? AND device_id=?"
	var d Device
	err := s.db.QueryRowContext(ctx, s.bind(query), scope, id).Scan(d.fields()...)
	if errors.Is(err, sql.ErrNoRows) {
		return Device{}, ErrConflict
	}
	return d, err
}

func (s *Store) Devices(ctx context.Context, scope, user string, now int64) ([]Device, error) {
	ctx, cancel := context.WithTimeout(ctx, operationTimeout)
	defer cancel()
	const query = "SELECT " + deviceFields + " FROM ls_devices WHERE scope_id=? AND account_id=? AND expires_at>? ORDER BY last_used DESC,device_id"
	rows, err := s.db.QueryContext(ctx, s.bind(query), scope, user, now)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Device
	for rows.Next() {
		var d Device
		if err := rows.Scan(d.fields()...); err != nil {
			return nil, err
		}
		out = append(out, d)
	}
	return out, rows.Err()
}

// RotateDevice is a compare-and-swap. It never advances the expiry.
func (s *Store) RotateDevice(ctx context.Context, scope, id, old, next, view string, now int64) error {
	if validate(scope, id, old, next, view) != nil || next == old {
		return ErrInvalid
	}
	ctx, cancel := context.WithTimeout(ctx, operationTimeout)
	defer cancel()
	const update = `UPDATE ls_devices SET token_digest=?,view_digest=?,last_used=?
 WHERE scope_id=? AND device_id=? AND token_digest=? AND expires_at>?`
	return changed(s.db.ExecContext(ctx, s.bind(update), next, view, now, scope, id, old, now))
}

func (s *Store) RevokeDevice(ctx context.Context, scope, user, id string) error {
	ctx, cancel := context.WithTimeout(ctx, operationTimeout)
	defer cancel()
	const remove = "DELETE FROM ls_devices WHERE scope_id=? AND account_id=? AND device_id=?"
	return changed(s.db.ExecContext(ctx, s.bind(remove), scope, user, id))
}
