package main

import (
	"crypto/sha256"
	"fmt"
	"github.com/aki-colt/lightstack/internal/wire"
	"strings"
)

// Snapshots from older servers do not carry separate identifiers.
func folderKey(f wire.CollectionFolder) string {
	if f.ID != "" {
		return f.ID
	}
	return f.Name
}
func membershipKey(m wire.Membership) string {
	if m.FolderID != "" {
		return m.FolderID
	}
	return m.Folder
}

func (g collectionIndex) label(id string) string {
	if label := g.labels[id]; label != "" {
		return label
	}
	return id
}

func (g collectionIndex) breadcrumb(ids []string) string {
	var parts []string
	for _, id := range ids {
		parts = append(parts, g.cardName(id))
	}
	return strings.Join(parts, "  /  ")
}

func (g collectionIndex) cardName(id string) string {
	if ref := g.suffix[id]; ref != "" {
		return g.folders[id].Name + ref
	}
	return g.folders[id].Name
}

// Only ambiguous labels need a path. A short stable suffix distinguishes
// siblings, including the same collection reachable via multiple paths.
func (g collectionIndex) buildLabels() {
	count := map[string]int{}
	for _, f := range g.folders {
		count[f.Name]++
	}
	used := map[string]int{}
	for _, id := range g.ids {
		f := g.folders[id]
		label := f.Name
		if count[f.Name] > 1 {
			parent := id
			for depth := 0; depth < 8; depth++ {
				p := g.folders[parent].Parents
				if len(p) == 0 || p[0] == "" {
					break
				}
				parent = p[0]
				label = g.folders[parent].Name + " / " + label
			}
		}
		g.labels[id] = label
		used[label]++
	}
	for _, id := range g.ids {
		label := g.labels[id]
		if used[label] > 1 || len(g.folders[id].Parents) > 1 && count[g.folders[id].Name] > 1 {
			hash := sha256.Sum256([]byte(id))
			g.suffix[id] = fmt.Sprintf(" · %x", hash[:4])
			g.labels[id] += g.suffix[id]
		}
	}
}
func (x *screen) shelfIndex() collectionIndex {
	if x.data.Collections == nil {
		return collectionIndex{}
	}
	return indexCollections(x.data.Collections.Folders)
}

// Typed names can create new folders, but must never choose between duplicates.
func (g collectionIndex) resolveUpload(raw, selected []string) (names, ids []string, ok bool) {
	ids = append(ids, selected...)
	for _, name := range raw {
		match := ""
		for id, f := range g.folders {
			if f.Name != name {
				continue
			}
			if match != "" {
				return nil, nil, false
			}
			match = id
		}
		if match == "" {
			names = append(names, name)
		} else {
			ids = append(ids, match)
		}
	}
	return names, ids, true
}
