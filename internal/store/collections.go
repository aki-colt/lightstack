package store

import (
	"context"
	"database/sql"
	"errors"
	"slices"
	"strconv"
	"strings"
	"unicode"
)

type CollectionTree struct {
	Revision string
	Parents  map[string][]string
	Edges    []Membership
	Links    map[string]string
}

type CollectionEdit struct {
	Revision, Action, Name, Parent, Destination, Edge string
}

const insertParent = "INSERT INTO ls_collection_parents(account_id,folder_id,parent_id) VALUES(?,?,?)"

// Adding to a nested folder must never silently give it an extra root entry.
// The caller holds the account membership clock until the transaction commits.
func (s *Store) ensureCollectionFolder(ctx context.Context, tx *sql.Tx, user, folder string) error {
	query := "SELECT 1 FROM ls_collection_parents WHERE account_id=? AND folder_id=? LIMIT 1"
	if s.dialect == "mariadb" {
		// An import transaction may have taken a snapshot before acquiring the clock.
		query += " FOR UPDATE"
	}
	var exists int
	err := tx.QueryRowContext(ctx, s.bind(query), user, folder).Scan(&exists)
	if errors.Is(err, sql.ErrNoRows) {
		_, err = tx.ExecContext(ctx, s.bind(insertParent), user, folder, "")
	}
	return err
}

// CollectionTree projects the graph, memberships, revision and online metadata
// from the same database snapshot, including folders without any members.
func (s *Store) CollectionTree(ctx context.Context, user string) (CollectionTree, error) {
	if validate(user) != nil {
		return CollectionTree{}, ErrInvalid
	}
	ctx, cancel := context.WithTimeout(ctx, operationTimeout)
	defer cancel()
	var opts *sql.TxOptions
	if s.dialect != "sqlite" {
		opts = &sql.TxOptions{Isolation: sql.LevelRepeatableRead, ReadOnly: true}
	}
	tx, err := s.db.BeginTx(ctx, opts)
	if err != nil {
		return CollectionTree{}, err
	}
	defer tx.Rollback()
	tick, err := s.collectionTick(ctx, tx, user)
	if err != nil {
		return CollectionTree{}, err
	}
	tree := CollectionTree{Revision: strconv.FormatInt(tick, 10)}
	tree.Parents, err = s.collectionParents(ctx, tx, user)
	if err != nil {
		return CollectionTree{}, err
	}
	tree.Edges, tree.Links, err = s.collectionItems(ctx, tx, user)
	if err != nil {
		return CollectionTree{}, err
	}
	return tree, tx.Commit()
}

func (s *Store) collectionTick(ctx context.Context, tx *sql.Tx, user string) (int64, error) {
	var tick int64
	err := tx.QueryRowContext(ctx, s.bind("SELECT ticks FROM ls_membership_clock WHERE account_id=?"), user).Scan(&tick)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, nil
	}
	return tick, err
}

func (s *Store) collectionParents(ctx context.Context, tx *sql.Tx, user string) (map[string][]string, error) {
	rows, err := tx.QueryContext(ctx, s.bind("SELECT folder_id,parent_id FROM ls_collection_parents WHERE account_id=? ORDER BY folder_id,parent_id"), user)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	parents := make(map[string][]string)
	for rows.Next() {
		var name, parent string
		if err := rows.Scan(&name, &parent); err != nil {
			return nil, err
		}
		parents[name] = append(parents[name], parent)
	}
	return parents, rows.Err()
}

func (s *Store) advanceCollection(ctx context.Context, tx *sql.Tx, user, revision string) error {
	if err := s.advanceMembershipClock(ctx, tx, user); err != nil {
		return err
	}
	if revision == "" {
		return nil
	}
	tick, err := s.collectionTick(ctx, tx, user)
	if err != nil {
		return err
	}
	if revision != strconv.FormatInt(tick-1, 10) {
		return ErrConflict
	}
	return nil
}

// EditCollection uses the same account clock as ordinary additions, removals,
// uploads and online saves. A stale change rolls back the tick with the edit.
func (s *Store) EditCollection(ctx context.Context, user string, edit CollectionEdit) error {
	if validate(user, edit.Revision) != nil {
		return ErrInvalid
	}
	ctx, cancel := context.WithTimeout(ctx, operationTimeout)
	defer cancel()
	return s.atomic(ctx, func(tx *sql.Tx) error {
		if err := s.advanceCollection(ctx, tx, user, edit.Revision); err != nil {
			return err
		}
		if edit.Action == "unlinkItem" {
			if validate(edit.Edge) != nil {
				return ErrInvalid
			}
			return s.unlinkMembership(ctx, tx, user, edit.Edge)
		}
		parents, err := s.collectionParents(ctx, tx, user)
		if err != nil {
			return err
		}
		switch edit.Action {
		case "moveItem", "linkItem":
			if parents[edit.Destination] == nil || validate(edit.Edge) != nil {
				return ErrInvalid
			}
			return s.placeItem(ctx, tx, user, edit)
		case "create", "link", "move", "unlink", "rename", "delete":
			return s.editFolder(ctx, tx, user, parents, edit)
		default:
			return ErrInvalid
		}
	})
}

func (s *Store) placeItem(ctx context.Context, tx *sql.Tx, user string, edit CollectionEdit) error {
	var item string
	err := tx.QueryRowContext(ctx, s.bind("SELECT item_id FROM ls_memberships WHERE account_id=? AND edge_id=?"), user, edit.Edge).Scan(&item)
	if errors.Is(err, sql.ErrNoRows) {
		return ErrConflict
	}
	if err != nil {
		return err
	}
	var count int
	if err = tx.QueryRowContext(ctx, s.bind("SELECT COUNT(*) FROM ls_memberships WHERE account_id=? AND folder_id=? AND item_id=?"), user, edit.Destination, item).Scan(&count); err != nil {
		return err
	}
	if count > 0 {
		return ErrInvalid
	}
	if err := s.insertMembership(ctx, tx, user, edit.Destination, item); err != nil {
		return err
	}
	if edit.Action == "moveItem" {
		// A fresh edge defeats stale confirmations. Insert first to keep link metadata.
		return s.unlinkMembership(ctx, tx, user, edit.Edge)
	}
	return nil
}

func validCollectionName(name string) bool {
	return validate(name) == nil && len(name) <= 96 && strings.TrimSpace(name) == name && strings.IndexFunc(name, unicode.IsControl) < 0
}

// Walk toward the root. A shared descendant can be reached by several paths.
func cycle(parents map[string][]string, name, parent string) bool {
	seen := make(map[string]bool)
	queue := []string{parent}
	for len(queue) > 0 {
		n := queue[0]
		queue = queue[1:]
		if n == name {
			return true
		}
		if n != "" && !seen[n] {
			seen[n] = true
			queue = append(queue, parents[n]...)
		}
	}
	return false
}

func (s *Store) editFolder(ctx context.Context, tx *sql.Tx, user string, parents map[string][]string, e CollectionEdit) error {
	name, parent, dst := e.Name, e.Parent, e.Destination
	links := parents[name]
	if e.Action == "create" {
		if links != nil || !validCollectionName(name) {
			return ErrInvalid
		}
	} else if links == nil {
		return ErrInvalid
	}
	switch e.Action {
	case "rename":
		if !validCollectionName(dst) || parents[dst] != nil {
			return ErrInvalid
		}
		for _, stmt := range []string{
			"UPDATE ls_collection_parents SET folder_id=? WHERE account_id=? AND folder_id=?",
			"UPDATE ls_collection_parents SET parent_id=? WHERE account_id=? AND parent_id=?",
			"UPDATE ls_memberships SET folder_id=? WHERE account_id=? AND folder_id=?",
		} {
			if _, err := tx.ExecContext(ctx, s.bind(stmt), dst, user, name); err != nil {
				return err
			}
		}
		return nil
	case "delete":
		for _, p := range parents {
			if slices.Contains(p, name) {
				return ErrInvalid
			}
		}
		var count int
		if err := tx.QueryRowContext(ctx, s.bind("SELECT COUNT(*) FROM ls_memberships WHERE account_id=? AND folder_id=?"), user, name).Scan(&count); err != nil {
			return err
		}
		if count != 0 {
			return ErrInvalid
		}
		_, err := tx.ExecContext(ctx, s.bind("DELETE FROM ls_collection_parents WHERE account_id=? AND folder_id=?"), user, name)
		return err
	case "move", "unlink":
		if !slices.Contains(links, parent) {
			return ErrInvalid
		}
		if e.Action == "unlink" {
			if len(links) > 1 {
				return changed(tx.ExecContext(ctx, s.bind("DELETE FROM ls_collection_parents WHERE account_id=? AND folder_id=? AND parent_id=?"), user, name, parent))
			}
			// A folder must stay reachable. Only explicit deletion removes a folder.
			dst = ""
		}
	case "create", "link":
		dst = parent
	}
	if dst != "" && parents[dst] == nil || slices.Contains(links, dst) || cycle(parents, name, dst) {
		return ErrInvalid
	}
	if e.Action == "move" || e.Action == "unlink" {
		return changed(tx.ExecContext(ctx, s.bind("UPDATE ls_collection_parents SET parent_id=? WHERE account_id=? AND folder_id=? AND parent_id=?"), dst, user, name, parent))
	}
	_, err := tx.ExecContext(ctx, s.bind(insertParent), user, name, dst)
	return err
}
