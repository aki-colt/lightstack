package store

import (
	"context"
	"crypto/rand"
	"database/sql"
	"errors"
)

// FamilyState is scoped to one library. Changes replace one small directory
// under a revision check, including all pending invitations.
func (s *Store) FamilyState(ctx context.Context, library string) (payload, revision string, err error) {
	err = s.db.QueryRowContext(ctx, s.bind("SELECT payload,revision_id FROM ls_families WHERE library_id=?"), library).Scan(&payload, &revision)
	if errors.Is(err, sql.ErrNoRows) {
		return "{}", "", nil
	}
	return
}

func (s *Store) SaveFamilyState(ctx context.Context, library, payload, revision string) error {
	id := rand.Text()
	if revision == "" {
		return s.firstRevision(ctx, "INSERT INTO ls_families(library_id,payload,revision_id) VALUES(?,?,?)", "SELECT revision_id FROM ls_families WHERE library_id=?", library, payload, id)
	}
	return changed(s.db.ExecContext(ctx, s.bind("UPDATE ls_families SET payload=?,revision_id=? WHERE library_id=? AND revision_id=?"), payload, id, library, revision))
}
