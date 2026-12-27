package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"regexp"
	"unicode/utf8"
)

const (
	linkPrefix = "link:"
	linkLimit  = 256
)

var linkKey = regexp.MustCompile("^" + linkPrefix + "[0-9a-f]{64}$")

func validLink(item, payload string) bool {
	return linkKey.MatchString(item) && len(payload) <= 4096 && utf8.ValidString(payload) && json.Valid([]byte(payload))
}

// AddLink saves one verified snapshot shared by this account's folders.
// Replays cannot replace it while any membership survives.
func (s *Store) AddLink(ctx context.Context, user, folder, item, payload string) error {
	return s.AddLinkTarget(ctx, user, CollectionTarget{Name: folder}, item, payload)
}
func (s *Store) AddLinkTarget(ctx context.Context, user string, target CollectionTarget, item, payload string) error {
	if validate(user) != nil || !validLink(item, payload) {
		return ErrInvalid
	}
	ctx, cancel := context.WithTimeout(ctx, operationTimeout)
	defer cancel()
	const count = `SELECT COUNT(*),COUNT(CASE WHEN item_id=? THEN 1 END) FROM ls_links WHERE account_id=?`
	const insert = `INSERT INTO ls_links(account_id,item_id,metadata_json) VALUES(?,?,?)`
	return s.atomic(ctx, func(tx *sql.Tx) error {
		// addMembership holds the account clock until commit. A failed
		// quota check rolls back both the new edge and the clock tick.
		if _, err := s.addMembership(ctx, tx, user, target, item, ""); err != nil {
			return err
		}
		var total, present int
		if err := tx.QueryRowContext(ctx, s.bind(count), item, user).Scan(&total, &present); err != nil {
			return err
		}
		if present != 0 {
			return nil
		}
		if total >= linkLimit {
			return ErrInvalid
		}
		_, err := tx.ExecContext(ctx, s.bind(insert), user, item, payload)
		return err
	})
}

// Collection reads edges and their original online metadata in one snapshot.
// A concurrent removal and re-add cannot attach a new snapshot to an old edge.
func (s *Store) Collection(ctx context.Context, user string) ([]Membership, map[string]string, error) {
	tree, err := s.CollectionTree(ctx, user)
	return tree.Edges, tree.Links, err
}

func (s *Store) collectionItems(ctx context.Context, tx *sql.Tx, user string) ([]Membership, map[string]string, error) {
	const query = `SELECT e.edge_id,n.label,e.item_id,e.folder_id,l.metadata_json
 FROM ls_memberships e JOIN ls_collection_labels n ON n.account_id=e.account_id AND n.folder_id=e.folder_id LEFT JOIN ls_links l ON l.account_id=e.account_id AND l.item_id=e.item_id
 WHERE e.account_id=? ORDER BY e.created_order DESC,e.folder_id,e.item_id`
	rows, err := tx.QueryContext(ctx, s.bind(query), user)
	if err != nil {
		return nil, nil, err
	}
	defer rows.Close()
	var edges []Membership
	links := make(map[string]string)
	for rows.Next() {
		var edge Membership
		var payload sql.NullString
		if err := rows.Scan(&edge.ID, &edge.Folder, &edge.Item, &edge.FolderID, &payload); err != nil {
			return nil, nil, err
		}
		if payload.Valid {
			if !validLink(edge.Item, payload.String) {
				return nil, nil, ErrInvalid
			}
			links[edge.Item] = payload.String
			if len(links) > linkLimit {
				return nil, nil, ErrInvalid
			}
		}
		edges = append(edges, edge)
	}
	return edges, links, rows.Err()
}
