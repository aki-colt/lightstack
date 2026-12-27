package app

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"strings"

	"github.com/aki-colt/lightstack/internal/media"
	"github.com/aki-colt/lightstack/internal/store"
	"github.com/aki-colt/lightstack/internal/wire"
)

type visibleRecord struct {
	wire.Item
	Relative string
}

const visiblePrefix = ".lightstack-visible/"

// Stage beside the destination. Never expose a partial file to the scanner.
func (a *App) uploadDisk(ctx context.Context, user string, m wire.Upload, next NextFile) (wire.Item, error) {
	var zero wire.Item

	original, reader, e := next()
	if e != nil || !diskName(original) {
		return zero, store.ErrInvalid
	}
	ext, limit := uploadFormat(original, m.Count)
	if limit == 0 {
		return zero, store.ErrInvalid
	}
	name := original
	if m.Count > 1 {
		name = strings.TrimSuffix(name, path.Ext(name)) + ".cbz"
	}
	if m.OutputName != "" {
		name = m.OutputName
	}
	if !diskName(name) || !strings.EqualFold(path.Ext(name), ext) {
		return zero, store.ErrInvalid
	}
	if m.Title == "" {
		m.Title = strings.TrimSuffix(name, path.Ext(name))
	}
	if len(m.Title) > 240 {
		return zero, store.ErrInvalid
	}
	if m.Relative != "" {
		if !a.scan.managers[user] {
			return zero, ErrForbidden
		}
		if !fs.ValidPath(m.Relative) || len(m.Destination)+1+len(m.Relative) > 400 {
			return zero, store.ErrInvalid
		}
		parts := strings.Split(m.Relative, "/")
		for _, part := range parts {
			if !diskName(part) {
				return zero, store.ErrInvalid
			}
		}
		for _, part := range parts {
			parent, e := a.openDisk(user, m.Destination, m.FolderRevision)
			if e != nil {
				return zero, e
			}
			e = parent.Mkdir(part, 0755)
			parent.Close()
			if e != nil && !errors.Is(e, fs.ErrExist) {
				return zero, store.ErrConflict
			}
			m.Destination += "/" + part
		}
	}
	d, e := a.openDisk(user, m.Destination, m.FolderRevision)
	if e != nil {
		return zero, e
	}
	defer d.Close()
	stage := ".lightstack-part-" + rand.Text() + ext
	f, e := d.OpenFile(stage, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if e != nil {
		return zero, e
	}
	st, e := f.Stat()
	defer func() {
		f.Close()
		if s, err := d.Lstat(stage); err == nil && st != nil && os.SameFile(st, s) {
			_ = d.Remove(stage)
		}
	}()
	if e != nil {
		return zero, e
	}
	h, digest := sha256.New(), sha256.New()
	m.FolderRevision = ""
	m.OutputName = name
	if e = json.NewEncoder(h).Encode(m); e != nil {
		return zero, e
	}
	if e = receive(ctx, io.MultiWriter(f, h, digest), m.Count, original, reader, next, limit); e != nil {
		return zero, e
	}
	if e = f.Sync(); e != nil {
		return zero, e
	}
	if e = f.Close(); e != nil {
		return zero, e
	}
	rec := store.Import{Library: a.principal(""), User: a.principal(user), Operation: m.Operation, Fingerprint: fmt.Sprintf("%x", h.Sum(nil)), Path: visiblePrefix + d.Key + "/" + m.Operation}
	prev, e := a.db.FindImport(ctx, rec.Library, rec.User, rec.Operation)
	if e != nil {
		return zero, e
	}
	if prev.Item != "" {
		if prev.Fingerprint != rec.Fingerprint {
			return zero, store.ErrConflict
		}
		return publishedItem(d.lib, prev.Item)
	}
	if e = reserveMedia(ctx); e != nil {
		return zero, e
	}
	in, e := d.lib.PrepareDisk(ctx, path.Join(d.sub, stage), st)
	<-mediaSlots
	if e != nil || !in.Matches(st, fmt.Sprintf("%x", digest.Sum(nil))) {
		return zero, store.ErrInvalid
	}
	if e = ctx.Err(); e != nil {
		return zero, e
	}
	t, e := a.resolveFolder(m.Destination)
	here, err := d.Stat(".")
	if e != nil || err != nil || !os.SameFile(t.info, here) {
		return zero, store.ErrConflict
	}
	if prior, err := d.Lstat(stage); err != nil || !os.SameFile(prior, st) || !media.SafeEntry(d.info, prior) {
		return zero, store.ErrConflict
	}
	if e = exclusive(d.Root, stage, d.Root, name); e != nil {
		return zero, e
	}
	rel := path.Join(d.sub, name)
	in, e = d.lib.AtPath(in, rel)
	if e != nil {
		return zero, store.ErrConflict
	}
	rec.Version = in.Item.ID
	in.Item.ID = fmt.Sprintf("%x", sha256.Sum256([]byte(rand.Text())))[:32]
	in.Item.Title, in.Item.Author, in.Item.Alias = m.Title, m.Author, m.Alias
	in.Item.Tags, in.Item.Year, in.Item.Summary = m.Tags, m.Year, m.Summary
	b, e := json.Marshal(visibleRecord{in.Item, rel})
	if e != nil {
		return zero, e
	}
	rec.Item, rec.Metadata = in.Item.ID, string(b)
	a.publishMu.Lock()
	defer a.publishMu.Unlock()
	saved, e := a.db.CommitIndexedImport(context.WithoutCancel(ctx), rec, a.filePatch(d, nil, []media.PreparedImport{in}), m.Folders, m.CollectionIDs...)
	if e != nil || saved.Item != rec.Item {
		return zero, store.ErrConflict
	}
	a.invalidateIndex(d.lib)
	a.visible[in.Item.ID] = in.Item
	d.lib.UpdateDisk(nil, []media.PreparedImport{in})
	return in.Item, nil
}
