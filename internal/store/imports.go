package store

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/json"
	"errors"
	"io/fs"
	"strings"
	"unicode/utf8"
)

// Import is the published result of one upload. User is the same
// library-scoped account key used by the rest of the library.
type Import struct {
	// Version is used only while publishing a visible disk receipt.
	Version                                                     string
	Library, User, Operation, Fingerprint, Item, Path, Metadata string
}

const importFields = `library_id,account_id,operation_id,fingerprint,item_id,relative_path,metadata_json`
const importKey = ` WHERE library_id=? AND account_id=? AND operation_id=?`

func (in Import) valid(folders []string) bool {
	if validate(in.Library, in.User, in.Operation, in.Fingerprint, in.Item, in.Path) != nil || len(folders) > 128 {
		return false
	}
	if strings.HasPrefix(in.Item, linkPrefix) || in.Path == "." || !fs.ValidPath(in.Path) || strings.ContainsAny(in.Path, "\\:") {
		return false
	}
	if len(in.Metadata) > 32<<10 || !utf8.ValidString(in.Metadata) || !json.Valid([]byte(in.Metadata)) {
		return false
	}
	for _, folder := range folders {
		if len(folder) > 96 || validate(folder) != nil {
			return false
		}
	}
	return true
}

func (in *Import) fields() []any {
	return []any{&in.Library, &in.User, &in.Operation, &in.Fingerprint, &in.Item, &in.Path, &in.Metadata}
}

func (s *Store) Imports(ctx context.Context, library string) ([]Import, error) {
	if err := validate(library); err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(ctx, operationTimeout)
	defer cancel()
	const query = "SELECT " + importFields + " FROM ls_imports WHERE library_id=? ORDER BY account_id,operation_id"
	rows, err := s.db.QueryContext(ctx, s.bind(query), library)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Import{}
	for rows.Next() {
		var in Import
		if err := rows.Scan(in.fields()...); err != nil {
			return nil, err
		}
		out = append(out, in)
	}
	return out, rows.Err()
}

func (s *Store) FindImport(ctx context.Context, library, user, operation string) (Import, error) {
	if err := validate(library, user, operation); err != nil {
		return Import{}, err
	}
	ctx, cancel := context.WithTimeout(ctx, operationTimeout)
	defer cancel()
	const query = "SELECT " + importFields + " FROM ls_imports" + importKey
	var in Import
	err := s.db.QueryRowContext(ctx, s.bind(query), library, user, operation).Scan(in.fields()...)
	if errors.Is(err, sql.ErrNoRows) {
		return Import{}, nil
	}
	if err != nil {
		return Import{}, err
	}
	return in, nil
}

// CommitImport publishes the receipt and all initial memberships together.
// Only the winning attempt may add edges, even if a replay supplies exactly
// the same item and path after the user has since removed a membership.
func (s *Store) CommitImport(ctx context.Context, in Import, folders []string, selected ...string) (Import, error) {
	return s.CommitIndexedImport(ctx, in, IndexPatch{}, folders, selected...)
}
func (s *Store) CommitIndexedImport(ctx context.Context, in Import, patch IndexPatch, folders []string, selected ...string) (Import, error) {
	if !in.valid(folders) || len(folders)+len(selected) > 128 {
		return Import{}, ErrInvalid
	}
	ctx, cancel := context.WithTimeout(ctx, operationTimeout)
	defer cancel()
	insert := "INSERT INTO ls_imports(" + importFields + ",attempt_id) VALUES(?,?,?,?,?,?,?,?) "
	if s.dialect == "mariadb" {
		insert += "ON DUPLICATE KEY UPDATE attempt_id=attempt_id"
	} else {
		insert += "ON CONFLICT(library_id,account_id,operation_id) DO NOTHING"
	}
	const read = "SELECT " + importFields + ",attempt_id FROM ls_imports" + importKey
	var out Import
	err := s.atomic(ctx, func(tx *sql.Tx) error {
		attempt := rand.Text()
		if _, err := tx.ExecContext(ctx, s.bind(insert), in.Library, in.User, in.Operation, in.Fingerprint, in.Item, in.Path, in.Metadata, attempt); err != nil {
			return err
		}
		var winner string
		row := tx.QueryRowContext(ctx, s.bind(read), in.Library, in.User, in.Operation)
		if err := row.Scan(append(out.fields(), &winner)...); err != nil {
			return err
		}
		if out.Fingerprint != in.Fingerprint {
			return ErrConflict
		}
		if winner != attempt {
			return nil
		}
		if err := s.writeIndex(ctx, tx, patch); err != nil {
			return err
		}
		if in.Version != "" {
			if err := validate(in.Version); err != nil {
				return err
			}
			if _, err := tx.ExecContext(ctx, s.bind("DELETE FROM ls_disk_versions WHERE library_id=? AND version_id=?"), in.Library, in.Version); err != nil {
				return err
			}
			if _, err := tx.ExecContext(ctx, s.bind("INSERT INTO ls_disk_versions(library_id,version_id,item_id) VALUES(?,?,?)"), in.Library, in.Version, in.Item); err != nil {
				return err
			}
		}
		for _, id := range selected {
			if _, err := s.addMembership(ctx, tx, in.User, CollectionTarget{ID: id}, in.Item, ""); err != nil {
				return err
			}
		}
		for _, folder := range folders {
			if _, err := s.addMembership(ctx, tx, in.User, CollectionTarget{Name: folder}, in.Item, ""); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return Import{}, err
	}
	return out, nil
}
