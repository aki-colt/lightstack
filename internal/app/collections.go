package app

import (
	"context"
	"maps"
	"slices"
	"strings"

	"github.com/aki-colt/lightstack/internal/store"
	"github.com/aki-colt/lightstack/internal/wire"
)

func (a *App) loadCollections(ctx context.Context, user string, r *wire.Reply) ([]store.Membership, map[string]string, error) {
	tree, err := a.db.CollectionTree(ctx, user)
	if err != nil {
		return nil, nil, err
	}
	counts := make(map[string]int)
	for _, m := range tree.Edges {
		counts[m.FolderID]++
	}
	out := &wire.Collections{Revision: tree.Revision}
	for _, name := range slices.Sorted(maps.Keys(tree.Parents)) {
		out.Folders = append(out.Folders, wire.CollectionFolder{ID: name, Name: tree.Labels[name], Parents: tree.Parents[name], Count: counts[name]})
	}
	slices.SortStableFunc(out.Folders, func(a, b wire.CollectionFolder) int { return strings.Compare(a.Name, b.Name) })
	r.Collections = out
	return tree.Edges, tree.Links, nil
}

func (a *App) editCollections(ctx context.Context, user string, edit wire.CollectionEdit) error {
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
	if err := a.db.EditCollection(ctx, user, store.CollectionEdit(edit)); err != nil {
		return err
	}
	// A confirmation naming the previous folder must never remove a renamed edge.
	for k, p := range a.previews {
		if p.user == user {
			delete(a.previews, k)
		}
	}
	return nil
}
