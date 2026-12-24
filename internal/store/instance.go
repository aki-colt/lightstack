package store

import (
	"context"
	"crypto/rand"
)

// InstanceID survives service restarts and is independent of the host name.
func (s *Store) InstanceID(ctx context.Context, scope string) (string, error) {
	q := "INSERT INTO ls_instances(scope_id,instance_id) VALUES(?,?)"
	if s.dialect == "mariadb" {
		q += " ON DUPLICATE KEY UPDATE instance_id=instance_id"
	} else {
		q += " ON CONFLICT(scope_id) DO NOTHING"
	}
	if _, err := s.db.ExecContext(ctx, s.bind(q), scope, rand.Text()); err != nil {
		return "", err
	}
	var id string
	err := s.db.QueryRowContext(ctx, s.bind("SELECT instance_id FROM ls_instances WHERE scope_id=?"), scope).Scan(&id)
	return id, err
}
