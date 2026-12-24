// Package store persists per-account library state. Item keys identify a
// particular file version, not an editable title or a bare filesystem path.
package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	_ "github.com/go-sql-driver/mysql"
	_ "github.com/jackc/pgx/v5/stdlib"
	_ "modernc.org/sqlite"
)

var (
	ErrConflict = errors.New("stale library operation")
	ErrSchema   = errors.New("unsupported library schema")
	ErrInvalid  = errors.New("invalid library key or position")
)

const operationTimeout = 5 * time.Second

type Store struct {
	db      *sql.DB
	dialect string
}

func Open(ctx context.Context, driver, dsn string) (*Store, error) {
	name := map[string]string{"sqlite": "sqlite", "postgres": "pgx", "mariadb": "mysql"}[driver]
	if name == "" || strings.TrimSpace(dsn) == "" {
		return nil, errors.New("explicit database driver and data source required")
	}
	db, err := sql.Open(name, dsn)
	if err != nil {
		return nil, errors.New("invalid database configuration")
	}
	s := &Store{db: db, dialect: driver}
	db.SetMaxOpenConns(8)
	if driver == "sqlite" {
		// A single SQLite writer also keeps private in-memory databases coherent.
		db.SetMaxOpenConns(1)
	}
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	if err := db.PingContext(ctx); err != nil {
		db.Close()
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		// Driver messages may contain credentials, host names or filesystem paths.
		return nil, errors.New("database connection failed")
	}
	if driver == "sqlite" {
		if _, err := db.ExecContext(ctx, "PRAGMA busy_timeout=5000"); err != nil {
			db.Close()
			return nil, err
		}
	}
	if err := s.migrate(ctx); err != nil {
		db.Close()
		return nil, err
	}
	return s, nil
}

func (s *Store) Close() error { return s.db.Close() }

// bind is only used for constant statements containing positional placeholders.
func (s *Store) bind(q string) string {
	if s.dialect != "postgres" {
		return q
	}
	var n int
	for strings.Contains(q, "?") {
		n++
		q = strings.Replace(q, "?", fmt.Sprintf("$%d", n), 1)
	}
	return q
}

func validate(values ...string) error {
	for _, v := range values {
		if len(v) > 512 || !utf8.ValidString(v) || strings.ContainsRune(v, 0) || strings.TrimSpace(v) == "" {
			return ErrInvalid
		}
	}
	return nil
}

func (s *Store) atomic(ctx context.Context, fn func(*sql.Tx) error) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err := fn(tx); err != nil {
		return err
	}
	return tx.Commit()
}

func changed(result sql.Result, err error) error {
	if err != nil {
		return err
	}
	n, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if n != 1 {
		return ErrConflict
	}
	return nil
}
