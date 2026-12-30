package main

import (
	"context"
	"crypto/rand"
	"errors"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/aki-colt/lightstack/internal/client"
	"github.com/aki-colt/lightstack/internal/mediafilter"
	"github.com/aki-colt/lightstack/internal/wire"
)

func (q request) perform(ctx context.Context, s session, shelf string) (any, error) {
	c := q.cmd
	var lib wire.Reply
	switch strings.Split(q.name, ".")[0] {
	case "library", "collections", "upload", "settings", "family", "disk", "sources", "downloads", "progress":
		var e error
		lib, e = s.call(ctx, wire.Command{Op: "library", Shelf: shelf})
		if e != nil {
			return nil, e
		}
	}
	switch q.name {
	case "library.list":
		return lib.Items, nil
	case "library.search":
		works := mediafilter.Works(lib.Items, lib.Memberships)
		result := mediafilter.Filter{Query: q.args[0]}.Select(works)
		items := make([]wire.Item, 0, len(result.Indexes))
		for _, i := range result.Indexes {
			items = append(items, works[i])
		}
		return map[string]any{"items": items, "partial": result.Partial}, nil
	case "progress.get":
		for _, it := range lib.Items {
			if it.ID == q.args[0] {
				return map[string]any{"position": it.Resume, "kind": it.Kind}, nil
			}
		}
		return nil, errors.New("unknown item")
	case "progress.set":
		claim, e := s.call(ctx, wire.Command{Op: "claim", Item: c.Item})
		if e != nil {
			return nil, e
		}
		c.Epoch = claim.Epoch
	case "family.show":
		return lib.Family, nil
	case "settings.show":
		return map[string]any{"enabled": lib.Enabled, "sort": lib.Sort, "extension": lib.Extension}, nil
	case "collections.list":
		return map[string]any{"collections": lib.Collections, "memberships": lib.Memberships, "inactive": lib.InactiveMemberships, "links": lib.Links}, nil
	case "disk.roots":
		return lib.DiskRoots, nil
	case "disk.list", "disk.mkdir", "disk.move":
		c.Revision = lib.FolderRevision
	case "upload.targets":
		return lib.Destinations, nil
	case "upload.add":
		return q.sendFile(ctx, s, lib)
	case "sources.list":
		return lib.Providers, nil
	case "sources.set":
		c.Revision = lib.SourceRevision
	case "downloads.add":
		c.FolderRevision = lib.FolderRevision
	}
	if strings.HasPrefix(q.name, "collections.") {
		c.Shelf = shelf
		if lib.Collections == nil {
			return nil, client.ErrConflict
		}
		rev := lib.Collections.Revision
		if c.Op == "add" {
			c.Revision = rev
		} else if c.Collection.Action == "create" {
			c.Collection.Revision = rev
		} else if c.Collection.Revision != rev {
			return nil, client.ErrConflict
		}
		if q.name == "collections.remove" && lib.Enabled && lib.Extension.ID != "" {
			preview := wire.Command{Op: "preview", Shelf: shelf, Revision: lib.Extension.Revision, Edge: c.Collection.Edge}
			p, e := s.call(ctx, preview)
			if e != nil {
				return nil, e
			}
			c = preview
			c.Op = "unlink"
			c.Preview = p.Preview
		}
	}
	r, e := s.call(ctx, c)
	if e != nil {
		return nil, e
	}
	switch c.Op {
	case "subtitles.list", "subtitles.select":
		if r.Subtitles == nil {
			return nil, errors.New("subtitle selection unavailable")
		}
		r.Subtitles.Script = nil
		r.Subtitles.Cues = nil
		return r.Subtitles, nil
	case "metadata":
		return r.Metadata, nil
	case "page":
		return r.Detail, nil
	case "bookmarks":
		return map[string]any{"own": r.Bookmarks, "family": r.FamilyMarks}, nil
	case "bookmark.put", "bookmark.resolve":
		return r.Bookmark, nil
	case "folders.list", "folders.mkdir", "folders.scan", "folders.set":
		return r.Folders, nil
	case "disk.list", "disk.mkdir":
		return r.Disk, nil
	case "sources.search":
		return r.Results, nil
	case "downloads.list":
		return r.Downloads, nil
	case "downloads.add", "downloads.retry":
		return waitDownload(ctx, s, r.Job)
	}
	return map[string]string{"action": q.name}, nil
}

// The server cancels session-owned downloads at logout.
func waitDownload(ctx context.Context, s session, job *wire.Download) (any, error) {
	if job == nil {
		return nil, errors.New("no job")
	}
	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-ticker.C:
		}
		r, e := s.call(ctx, wire.Command{Op: "downloads.list"})
		if e != nil {
			return nil, e
		}
		i := slices.IndexFunc(r.Downloads, func(d wire.Download) bool { return d.ID == job.ID })
		if i < 0 {
			return nil, errors.New("job gone")
		}
		d := r.Downloads[i]
		switch d.Status {
		case "done":
			return d, nil
		case "failed", "canceled":
			return nil, errors.New("download ended")
		}
	}
}
func (q request) sendFile(ctx context.Context, s session, lib wire.Reply) (any, error) {
	path, dest := q.args[0], q.args[1]
	info, e := os.Lstat(path)
	if e != nil || !info.Mode().IsRegular() || strings.ContainsAny(filepath.Base(path), "/\\:\r\n") {
		return nil, usage
	}
	f, e := os.Open(path)
	if e != nil {
		return nil, usage
	}
	defer f.Close()
	current, e := f.Stat()
	if e != nil || !os.SameFile(info, current) {
		return nil, usage
	}
	m := wire.Upload{Destination: dest, Count: 1, Operation: rand.Text(), FolderRevision: lib.FolderRevision}
	if len(q.args) == 3 {
		m.Title = q.args[2]
	}
	for _, root := range lib.DiskRoots {
		if dest == root || strings.HasPrefix(dest, root+"/") {
			m.Physical = true
			m.OutputName = info.Name()
		}
	}
	result, e := s.upload(ctx, m, func() (string, io.Reader, error) { return info.Name(), f, nil })
	return result.Imported, e
}
