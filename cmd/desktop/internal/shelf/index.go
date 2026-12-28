// Package shelf projects collection snapshots into navigation paths and safe choices.
package shelf

import (
	"slices"
	"strings"

	"github.com/aki-colt/lightstack/internal/wire"
)

// A folder may have several entries. Keep the actual navigation path, not
// a single parent pointer, and only offer destinations outside the subtree.
type Index struct {
	labels, suffix map[string]string
	ids            []string
	folders        map[string]wire.CollectionFolder
	children       map[string][]string
}

func New(folders []wire.CollectionFolder) Index {
	g := Index{labels: map[string]string{}, suffix: map[string]string{}, folders: map[string]wire.CollectionFolder{}, children: map[string][]string{}}
	for _, f := range folders {
		f.ID = FolderKey(f)
		g.ids = append(g.ids, f.ID)
		g.folders[f.ID] = f
	}
	slices.Sort(g.ids)
	g.buildLabels()
	slices.SortStableFunc(g.ids, func(a, b string) int { return strings.Compare(g.Label(a), g.Label(b)) })
	for _, id := range g.ids {
		for _, p := range g.folders[id].Parents {
			g.children[p] = append(g.children[p], id)
		}
	}
	return g
}

func (g Index) Trail(current []string) []string {
	parent := ""
	for i, id := range current {
		if !slices.Contains(g.folders[id].Parents, parent) {
			return current[:i]
		}
		parent = id
	}
	return current
}

func (g Index) available(start string, ancestors bool) []string {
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
func (g Index) MoveOptions(folder string) []string { return g.available(folder, false) }
func (g Index) LinkOptions(parent string) []string { return g.available(parent, true) }

func Matches(query, folder string, it wire.Item) bool {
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

// IDs and Children return read-only slices in display order.
func (g Index) IDs() []string                          { return g.ids }
func (g Index) Children(parent string) []string        { return g.children[parent] }
func (g Index) Folder(id string) wire.CollectionFolder { return g.folders[id] }
func Choices(data wire.Reply, excludeItem string) []string {
	if data.Collections == nil {
		return nil
	}
	used := map[string]bool{}
	if excludeItem != "" {
		for _, m := range data.Memberships {
			if m.Item == excludeItem {
				used[MembershipKey(m)] = true
			}
		}
	}
	var out []string
	for _, f := range data.Collections.Folders {
		if !used[FolderKey(f)] {
			out = append(out, FolderKey(f))
		}
	}
	return out
}
