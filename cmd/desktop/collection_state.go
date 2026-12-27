package main

import (
	"github.com/aki-colt/lightstack/internal/wire"
	"slices"
	"strings"
)

// A folder may have several entries. Keep the actual navigation path, not
// a single parent pointer, and only offer destinations outside the subtree.
type collectionIndex struct {
	labels, suffix map[string]string
	ids            []string
	folders        map[string]wire.CollectionFolder
	children       map[string][]string
}

func indexCollections(folders []wire.CollectionFolder) collectionIndex {
	g := collectionIndex{labels: map[string]string{}, suffix: map[string]string{}, folders: map[string]wire.CollectionFolder{}, children: map[string][]string{}}
	for _, f := range folders {
		f.ID = folderKey(f)
		g.ids = append(g.ids, f.ID)
		g.folders[f.ID] = f
	}
	slices.Sort(g.ids)
	g.buildLabels()
	slices.SortStableFunc(g.ids, func(a, b string) int { return strings.Compare(g.label(a), g.label(b)) })
	for _, id := range g.ids {
		for _, p := range g.folders[id].Parents {
			g.children[p] = append(g.children[p], id)
		}
	}
	return g
}

func (g collectionIndex) trail(current []string) []string {
	parent := ""
	for i, id := range current {
		if !slices.Contains(g.folders[id].Parents, parent) {
			return current[:i]
		}
		parent = id
	}
	return current
}

func (g collectionIndex) available(start string, ancestors bool) []string {
	blocked := map[string]bool{}
	pending := []string{start}
	for len(pending) > 0 {
		curr := pending[0]
		pending = pending[1:]
		if blocked[curr] {
			continue
		}
		blocked[curr] = true
		if ancestors {
			pending = append(pending, g.folders[curr].Parents...)
		} else {
			pending = append(pending, g.children[curr]...)
		}
	}
	var result []string
	if ancestors {
		for _, child := range g.children[start] {
			blocked[child] = true
		}
	} else {
		for _, p := range g.folders[start].Parents {
			blocked[p] = true
		}
		if !blocked[""] {
			result = append(result, "")
		}
	}
	for _, id := range g.ids {
		if !blocked[id] {
			result = append(result, id)
		}
	}
	return result
}
func (g collectionIndex) moveOptions(folder string) []string { return g.available(folder, false) }
func (g collectionIndex) linkOptions(parent string) []string { return g.available(parent, true) }

func (x *screen) collectionIDs(excludeItem string) []string {
	if x.data.Collections == nil {
		return nil
	}
	used := map[string]bool{}
	if excludeItem != "" {
		for _, m := range x.data.Memberships {
			if m.Item == excludeItem {
				used[membershipKey(m)] = true
			}
		}
	}
	var out []string
	for _, f := range x.data.Collections.Folders {
		if !used[folderKey(f)] {
			out = append(out, folderKey(f))
		}
	}
	return out
}

func collectionNameError(value string) string {
	name := strings.TrimSpace(value)
	if name == "" || len(name) > 96 {
		return tr("collections.enterACollectionNameUpTo")
	}
	return ""
}

func matchesFavorite(query, folder string, it wire.Item) bool {
	q := strings.ToLower(strings.TrimSpace(query))
	if q == "" {
		return true
	}
	for _, v := range []string{folder, it.Title, it.Tags, it.Author, it.Alias} {
		if strings.Contains(strings.ToLower(v), q) {
			return true
		}
	}
	return false
}
