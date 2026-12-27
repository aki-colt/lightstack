package main

import (
	"errors"
	"strings"

	"github.com/aki-colt/lightstack/internal/wire"
)

type folderEdit struct {
	before, after string
	storage       bool
}

// Build a replacement list from the displayed revision. Offline status
// belongs to the host and is never part of a requested change.
func (e folderEdit) command(v wire.FolderView) (wire.Command, error) {
	stale := errors.New(tr("scan.folderSettingsChangedRefreshAndRetryLabel"))
	if v.Revision == "" && len(v.Roots) > 0 || e.before == "" && e.after == "" {
		return wire.Command{}, stale
	}
	cmd := wire.Command{Op: "folders.set", Revision: v.Revision}
	next := wire.ScanRoot{Path: e.after, Storage: e.storage}
	found := false
	for _, root := range v.Roots {
		if root.Path == e.before {
			found = true
			next.Primary = root.Primary && next.Storage
			if e.after != "" {
				cmd.Roots = append(cmd.Roots, next)
			}
			continue
		}
		if e.after != "" && (root.Path == e.after || strings.HasPrefix(root.Path, e.after+"/") || strings.HasPrefix(e.after, root.Path+"/")) {
			return wire.Command{}, errors.New(tr("scan.overlapsAScanFolderChooseA"))
		}
		cmd.Roots = append(cmd.Roots, wire.ScanRoot{Path: root.Path, Storage: root.Storage, Primary: root.Primary})
	}
	if e.before == "" {
		cmd.Roots = append(cmd.Roots, next)
	} else if !found {
		return wire.Command{}, stale
	}
	return cmd, nil
}

const folderPageSize = 7

func folderPage(children []string, index int) ([]string, int) {
	count := (len(children) + folderPageSize - 1) / folderPageSize
	if index < 0 || index >= count {
		return nil, count
	}
	start := index * folderPageSize
	return children[start:min(start+folderPageSize, len(children))], count
}
