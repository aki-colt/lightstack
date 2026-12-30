package store

import (
	"context"
	"crypto/rand"
	"database/sql"
	"errors"
)

const readThemes = "SELECT payload,revision_id FROM ls_web_themes WHERE account_id=?"

func (s *Store) WebThemes(ctx context.Context, account string) (string, string, error) {
	var raw, rev string
	err := s.db.QueryRowContext(ctx, s.bind(readThemes), account).Scan(&raw, &rev)
	if errors.Is(err, sql.ErrNoRows) {
		return "{}", "", nil
	}
	return raw, rev, err
}

func (s *Store) SaveWebThemes(ctx context.Context, account, raw, revision string) (string, error) {
	id := rand.Text()
	var err error
	if revision == "" {
		err = s.firstRevision(ctx, "INSERT INTO ls_web_themes(account_id,payload,revision_id) VALUES(?,?,?)", "SELECT revision_id FROM ls_web_themes WHERE account_id=?", account, raw, id)
	} else {
		err = changed(s.db.ExecContext(ctx, s.bind("UPDATE ls_web_themes SET payload=?,revision_id=? WHERE account_id=? AND revision_id=?"), raw, id, account, revision))
	}
	if err != nil {
		return "", err
	}
	return id, nil
}
