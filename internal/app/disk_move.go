package app

import (
	"context"
	"io/fs"
	"os"
	"path"
	"strings"

	"github.com/aki-colt/lightstack/internal/media"
	"github.com/aki-colt/lightstack/internal/store"
	"github.com/aki-colt/lightstack/internal/wire"
)

func exclusive(src *os.Root, from string, dst *os.Root, to string) error {
	a, e := src.Open(".")
	if e != nil {
		return e
	}
	defer a.Close()
	b, e := dst.Open(".")
	if e != nil {
		return e
	}
	defer b.Close()
	if e = renameExclusive(a, from, b, to); e != nil {
		return store.ErrConflict
	}
	return nil
}

func (a *App) moveDisk(ctx context.Context, user string, d diskDir, c wire.Command) error {
	entry, e := d.entry(c.Folder)
	if e != nil || entry.Stamp != c.Stamp {
		return store.ErrConflict
	}
	i := strings.LastIndexByte(c.To, '/')
	if i < 1 {
		return store.ErrInvalid
	}
	name := c.To[i+1:]
	if !diskName(name) || !entry.Directory && !strings.EqualFold(path.Ext(c.Folder), path.Ext(name)) {
		return store.ErrInvalid
	}
	dst, e := a.openDisk(user, c.To[:i], c.Revision)
	if e != nil {
		return e
	}
	defer dst.Close()
	if !media.SameVolume(d.info, dst.info) {
		return store.ErrInvalid
	}
	old, next := path.Join(d.sub, c.Folder), path.Join(dst.sub, name)
	if entry.Directory {
		if strings.HasPrefix(c.To+"/", d.logical+"/"+c.Folder+"/") {
			return store.ErrInvalid
		}
		e = fs.WalkDir(d.FS(), c.Folder, func(rel string, x fs.DirEntry, err error) error {
			if err != nil || x.Name() == objects || media.Temporary(x.Name()) && x.Name() != ".DS_Store" {
				return store.ErrInvalid
			}
			st, err := d.Lstat(rel)
			if err != nil || !media.SafeEntry(d.info, st) {
				return store.ErrInvalid
			}
			return ctx.Err()
		})
		if e != nil {
			return e
		}
	}
	moves := d.lib.Capture(old)
	if now, e := d.entry(c.Folder); e != nil || now.Stamp != c.Stamp {
		return store.ErrConflict
	}
	if e = ctx.Err(); e != nil {
		return e
	}
	if e = exclusive(d.Root, c.Folder, dst.Root, name); e != nil {
		return e
	}
	committed := false
	defer func() {
		if !committed {
			if now, e := dst.entry(name); e == nil && now.Stamp == entry.Stamp {
				_ = exclusive(dst.Root, name, d.Root, c.Folder)
			}
		}
	}()
	aliases := map[string]string{}
	var add []media.PreparedImport
	for _, m := range moves {
		target, e := dst.lib.AtPath(m.Source, next+strings.TrimPrefix(m.Before, old))
		if e != nil {
			return store.ErrConflict
		}
		aliases[target.Item.ID] = m.Source.Item.ID
		target.Item = m.Source.Item
		add = append(add, target)
	}
	a.publishMu.Lock()
	defer a.publishMu.Unlock()
	if e = a.db.RebindVersions(context.WithoutCancel(ctx), a.principal(""), aliases, a.filePatch(d, moves, nil), a.filePatch(dst, nil, add)); e != nil {
		return e
	}
	committed = true
	a.invalidateIndex(d.lib)
	if d.lib != dst.lib {
		a.invalidateIndex(dst.lib)
	}
	d.lib.UpdateDisk(moves, nil)
	dst.lib.UpdateDisk(nil, add)
	return nil
}
