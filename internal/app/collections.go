package app

import (
	"context"
	"maps"
	"slices"
	"strings"

	"github.com/aki-colt/lightstack/internal/store"
	"github.com/aki-colt/lightstack/internal/wire"
)

// Count each work once in every folder that can reach it. A folder may have
// several parents, and a work may have several placements. Grouping by work
// lets us reuse a single visited map instead of a set of works per folder.
func collectionWorkCounts(tree store.CollectionTree) map[string]int {
	placements := make(map[string][]string)
	for _, edge := range tree.Edges {
		placements[edge.Item] = append(placements[edge.Item], edge.FolderID)
	}
	counts := make(map[string]int, len(tree.Parents))
	lastWork := make(map[string]string, len(tree.Parents))
	for work, stack := range placements {
		for len(stack) > 0 {
			last := len(stack) - 1
			id := stack[last]
			stack = stack[:last]
			if id == "" || lastWork[id] == work {
				continue
			}
			lastWork[id] = work
			counts[id]++
			stack = append(stack, tree.Parents[id]...)
		}
	}
	return counts
}

func (a *App) loadCollections(ctx context.Context, user string, r *wire.Reply) ([]store.Membership, map[string]string, error) {
	tree, err := a.db.CollectionTree(ctx, user)
	if err != nil {
		return nil, nil, err
	}
	counts := collectionWorkCounts(tree)
	out := &wire.Collections{Revision: tree.Revision}
	for _, name := range slices.Sorted(maps.Keys(tree.Parents)) {
		out.Folders = append(out.Folders, wire.CollectionFolder{ID: name, Name: tree.Labels[name], Parents: tree.Parents[name], Count: counts[name]})
	}
	slices.SortStableFunc(out.Folders, func(a, b wire.CollectionFolder) int { return strings.Compare(a.Name, b.Name) })
	r.Collections = out
	return tree.Edges, tree.Links, nil
}

func (a *App) editCollections(ctx context.Context, user, shelf string, edit wire.CollectionEdit) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	if edit.Action == "unlinkItem" {
		// The host fallback is only for accounts without the extension's menu.
		enabled, _, err := a.db.Preferences(ctx, user)
		if err != nil {
			return err
		}
		if enabled && a.Extensions.View().ID != "" {
			return store.ErrConflict
		}
	}
	if err := a.db.EditCollection(ctx, shelf, store.CollectionEdit(edit)); err != nil {
		return err
	}
	// A confirmation naming the previous folder must never remove a renamed edge.
	for k, p := range a.previews {
		if p.shelf == shelf {
			delete(a.previews, k)
		}
	}
	return nil
}
