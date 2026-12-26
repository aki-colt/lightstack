package app

import (
	"context"
	"os"
	"path"
	"strings"
	"time"

	"github.com/aki-colt/lightstack/internal/media"
	"github.com/aki-colt/lightstack/internal/store"
	"github.com/aki-colt/lightstack/internal/wire"
)

func (a *App) readOnly(logical string) bool {
	mount, _, _ := strings.Cut(logical, "/")
	return a.scan.readonly[mount]
}
func (a *App) watched(logical string) bool {
	mount, _, _ := strings.Cut(logical, "/")
	return a.scan.watched[mount]
}
func (a *App) scope(d attachedFolder) string {
	if a.scan.scopePrefix != "" && a.watched(d.Path) {
		return a.scan.scopePrefix + d.Path
	}
	return d.Key
}

func (a *App) scanRoot(d attachedFolder) wire.ScanRoot {
	r := wire.ScanRoot{Path: d.Path, Storage: d.Storage, Primary: d.Primary, ReadOnly: a.readOnly(d.Path), Watching: a.watched(d.Path), Offline: d.lib == nil, Pending: d.stats.Pending, Ignored: d.stats.Ignored + d.stats.Links, Reused: d.stats.Reused, Errors: d.stats.Errors}
	if d.lib != nil {
		r.Count = d.lib.Count()
	}
	if !d.stats.Checked.IsZero() {
		r.Checked = d.stats.Checked.Unix()
	}
	return r
}

func (a *App) viewFor(ctx context.Context, account, logical string) (wire.Reply, error) {
	r, e := a.folderView(ctx, logical)
	if e == nil {
		r.Folders.CanCreate = logical != "" && !r.Folders.ReadOnly && a.imports.writers[account]
	}
	return r, e
}

func (a *App) createDirectory(ctx context.Context, account string, c wire.Command) (wire.Reply, error) {
	if !a.imports.writers[account] || a.readOnly(c.FolderPath) {
		return wire.Reply{}, ErrForbidden
	}
	name := strings.TrimSpace(c.Folder)
	if !validFolder(name) || len(c.FolderPath)+1+len(name) > 400 {
		return wire.Reply{}, store.ErrInvalid
	}
	t, e := a.resolveFolder(c.FolderPath)
	if e != nil {
		return wire.Reply{}, e
	}
	parent, e := os.OpenRoot(t.dir)
	if e != nil {
		return wire.Reply{}, store.ErrInvalid
	}
	defer parent.Close()
	st, e := parent.Stat(".")
	if e != nil || !os.SameFile(st, t.info) {
		return wire.Reply{}, store.ErrConflict
	}
	if e = parent.Mkdir(name, 0700); e != nil {
		return wire.Reply{}, store.ErrInvalid
	}
	return a.viewFor(ctx, account, path.Join(c.FolderPath, name))
}

// RefreshFolders is also the manual refresh path. Files are read outside the
// publication lock. A detached snapshot cannot reinsert its former folder.
func (a *App) RefreshFolders(ctx context.Context, now time.Time) error {
	return a.refresh(ctx, now, false)
}
func (a *App) refresh(ctx context.Context, now time.Time, watchedOnly bool) error {
	a.publishMu.Lock()
	if a.scan.scanning {
		a.publishMu.Unlock()
		return ErrBusy
	}
	a.scan.scanning = true
	active := append([]attachedFolder(nil), a.scan.active...)
	a.publishMu.Unlock()
	defer func() { a.publishMu.Lock(); a.scan.scanning = false; a.publishMu.Unlock() }()
	if !watchedOnly {
		if _, err := a.Media.Refresh(ctx, now, false); err != nil {
			return err
		}
	}
	for _, d := range active {
		if e := ctx.Err(); e != nil {
			return e
		}
		watched := a.watched(d.Path)
		if watchedOnly && !watched {
			continue
		}
		t, e := a.resolveFolder(d.Path)
		if e == nil && d.Key != "" && t.key() != d.Key {
			e = store.ErrConflict
		}
		before := d.lib
		if e == nil && d.lib == nil {
			d.tree = t
			d.Key = t.key()
			d.missing = 0
			e = a.indexFolder(ctx, &d)
		}
		if e == nil && d.restorePending {
			e = a.restoreFolder(ctx, &d, d.lib)
		}
		if e == nil {
			d.stats, e = d.lib.Refresh(ctx, now, watched)
		}
		if e != nil {
			d.stats = media.RefreshStats{Checked: now, Errors: 1}
		}
		if ctx.Err() != nil {
			if before == nil && d.lib != nil {
				d.lib.Close()
			}
			return ctx.Err()
		}
		a.finishRefresh(d, before, e)
	}
	return nil
}

// An in-flight upload owns its destination. Never detach it under a writer.
func (a *App) finishRefresh(d attachedFolder, before *media.Library, scanErr error) {
	a.uploadMu.Lock()
	defer a.uploadMu.Unlock()
	a.publishMu.Lock()
	defer a.publishMu.Unlock()
	for i := range a.scan.active {
		actual := &a.scan.active[i]
		if actual.Path != d.Path || actual.lib != before || actual.Key != "" && actual.Key != d.Key {
			continue
		}
		actual.stats = d.stats
		if scanErr != nil {
			if before != nil {
				a.Media.Detach(a.scope(*actual))
				before.Close()
				actual.lib = nil
			}
			break
		}
		if before == nil {
			if e := a.Media.Attach(a.scope(d), d.lib); e != nil {
				break
			}
			actual.tree, actual.Key, actual.lib = d.tree, d.Key, d.lib
		}
		actual.missing, actual.restorePending = d.missing, d.restorePending
		return
	}
	if before == nil && d.lib != nil {
		d.lib.Close()
	}
}

// WatchFolders never uses an external source or the download queue.
func (a *App) WatchFolders(ctx context.Context, after func([]wire.ScanRoot) error) error {
	for ctx.Err() == nil {
		e := a.refresh(ctx, time.Now(), true)
		if e != nil && e != ErrBusy {
			return e
		}
		if e == nil && after != nil {
			a.publishMu.RLock()
			var roots []wire.ScanRoot
			for _, d := range a.scan.active {
				roots = append(roots, a.scanRoot(d))
			}
			a.publishMu.RUnlock()
			if e := after(roots); e != nil {
				return e
			}
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(time.Minute):
		}
	}
	return ctx.Err()
}
