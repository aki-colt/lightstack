package store

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"unicode/utf8"
)

func validLibraryID(key string) bool {
	if len(key) != 64 {
		return false
	}
	_, err := hex.DecodeString(key)
	return err == nil
}

func validRootConfig(config string) bool {
	return len(config) <= 64<<10 && utf8.ValidString(config) && json.Valid([]byte(config))
}

// ScanRoots returns an empty revision and payload for an unconfigured library.
func (s *Store) ScanRoots(ctx context.Context, library string) (revision, config string, err error) {
	if !validLibraryID(library) {
		return "", "", ErrInvalid
	}
	ctx, cancel := context.WithTimeout(ctx, operationTimeout)
	defer cancel()
	const q = "SELECT revision_id,config_json FROM ls_scan_roots WHERE library_id=?"
	err = s.db.QueryRowContext(ctx, s.bind(q), library).Scan(&revision, &config)
	if errors.Is(err, sql.ErrNoRows) {
		return "", "", nil
	}
	if err != nil {
		return "", "", err
	}
	if validate(revision) != nil || !validRootConfig(config) {
		return "", "", ErrInvalid
	}
	return revision, config, nil
}

// SetScanRoots replaces one library's configuration only at the expected
// revision. An empty list still has a revision so old edits cannot restore it.
func (s *Store) SetScanRoots(ctx context.Context, library, expected, config string) (string, error) {
	if !validLibraryID(library) || !validRootConfig(config) || expected != "" && validate(expected) != nil {
		return "", ErrInvalid
	}
	ctx, cancel := context.WithTimeout(ctx, operationTimeout)
	defer cancel()
	next := rand.Text()
	var err error
	if expected == "" {
		const insert = "INSERT INTO ls_scan_roots(library_id,config_json,revision_id) VALUES(?,?,?)"
		const read = "SELECT revision_id FROM ls_scan_roots WHERE library_id=?"
		err = s.firstRevision(ctx, insert, read, library, config, next)
	} else {
		const update = "UPDATE ls_scan_roots SET config_json=?,revision_id=? WHERE library_id=? AND revision_id=?"
		err = changed(s.db.ExecContext(ctx, s.bind(update), config, next, library, expected))
	}
	if err != nil {
		return "", err
	}
	return next, nil
}
