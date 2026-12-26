package main

import (
	"github.com/aki-colt/lightstack/internal/wire"
	"slices"
	"strings"
)

// A folder may have several entries. Keep the actual navigation path, not
// a single parent pointer, and only offer destinations outside the subtree.
type collectionIndex struct {
	names    []string
	folders  map[string]wire.CollectionFolder
	children map[string][]string
}

func indexCollections(folders []wire.CollectionFolder) collectionIndex {
	g := collectionIndex{folders: map[string]wire.CollectionFolder{}, children: map[string][]string{}}
	for _, f := range folders {
		g.names = append(g.names, f.Name)
		g.folders[f.Name] = f
	}
	slices.Sort(g.names)
	for _, name := range g.names {
		for _, p := range g.folders[name].Parents {
			g.children[p] = append(g.children[p], name)
		}
	}
	return g
}

func (g collectionIndex) trail(current []string) []string {
	parent := ""
	for i, name := range current {
		if !slices.Contains(g.folders[name].Parents, parent) {
			return current[:i]
		}
		parent = name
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
	for _, name := range g.names {
		if !blocked[name] {
			result = append(result, name)
		}
	}
	return result
}
func (g collectionIndex) moveOptions(folder string) []string { return g.available(folder, false) }
func (g collectionIndex) linkOptions(parent string) []string { return g.available(parent, true) }

func (x *screen) collectionNames(excludeItem string) []string {
	if x.data.Collections == nil {
		return nil
	}
	used := map[string]bool{}
	if excludeItem != "" {
		for _, m := range x.data.Memberships {
			if m.Item == excludeItem {
				used[m.Folder] = true
			}
		}
	}
	var out []string
	for _, f := range x.data.Collections.Folders {
		if !used[f.Name] {
			out = append(out, f.Name)
		}
	}
	slices.Sort(out)
	return out
}

func collectionNameError(value string, names []string) string {
	name := strings.TrimSpace(value)
	switch {
	case name == "" || len(name) > 96:
		return "请输入收藏夹名称，最多 96 字节。"
	case slices.Contains(names, name):
		return "已有同名收藏夹，请更换名称或直接关联已有收藏夹。"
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
