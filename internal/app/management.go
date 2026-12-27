package app

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"os"
	"path"
	"strings"
	"sync"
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
	return a.refreshRoots(ctx, now, watchedOnly, nil)
}
func (a *App) refreshRoots(ctx context.Context, now time.Time, watchedOnly bool, watch func(*os.Root, string, os.FileInfo)) (result error) {
	a.publishMu.Lock()
	if a.scan.scanning {
		a.publishMu.Unlock()
		return ErrBusy
	}
	a.scan.scanning = true
	active := append([]attachedFolder(nil), a.scan.active...)
	a.publishMu.Unlock()
	defer func() { a.publishMu.Lock(); a.scan.scanning = false; a.publishMu.Unlock() }()
	round := startScanLog(a.scan.logger, watchedOnly)
	defer func() { round.finish(result) }()
	if !watchedOnly {
		if _, err := a.Media.Refresh(ctx, now, false); err != nil {
			return err
		}
	}
	roots := map[*media.Library]*media.FileIndex{}
	for i := range active {
		d := &active[i]
		if !a.watched(d.Path) || d.lib == nil {
			continue
		}
		if err := a.loadIndex(ctx, d); err != nil {
			return err
		}
		roots[d.lib] = d.index
	}
	plan := media.PlanScan(roots)
	plan.Watch = watch
	// Each worker owns a root. Only the coordinator constructs the shared read-only plan.
	var workers sync.WaitGroup
	work := make(chan attachedFolder)
	errs := make(chan error, len(active))
	for range min(2, len(active)) {
		workers.Add(1)
		go func() {
			defer workers.Done()
			for d := range work {
				if err := a.refreshOne(ctx, now, d, plan, round); err != nil {
					errs <- err
				}
			}
		}()
	}
	for _, d := range active {
		if !watchedOnly || a.watched(d.Path) {
			work <- d
		}
	}
	close(work)
	workers.Wait()
	close(errs)
	if e := <-errs; e != nil {
		return e
	}
	return ctx.Err()
}

func (a *App) indexKey(d attachedFolder) string {
	return fmt.Sprintf("%x", sha256.Sum256([]byte("scan1\x00"+a.principal("")+"\x00"+a.scope(d)+"\x00"+d.Key)))
}
func (a *App) loadIndex(ctx context.Context, d *attachedFolder) error {
	if d.index != nil {
		return nil
	}
	rows, e := a.db.FileIndex(ctx, a.indexKey(*d))
	if e != nil {
		return e
	}
	cutoff, e := a.db.LegacyCutoff(ctx, a.principal(""))
	if e != nil {
		return e
	}
	d.index = media.DecodeIndex(rows, cutoff)
	return nil
}
func (a *App) refreshOne(ctx context.Context, now time.Time, d attachedFolder, plan *media.ScanPlan, round *scanLog) (result error) {
	trace := rootLog{round: round, key: a.indexKey(d)[:12], stage: "resolve", start: time.Now()}
	d.stats = media.RefreshStats{}
	var scanError error
	defer func() { trace.record("scan.root", d.stats, errors.Join(scanError, result)) }()
	if e := ctx.Err(); e != nil {
		return e
	}
	watched := a.watched(d.Path)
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
		trace.stage = "receipts"
		began := time.Now()
		e = a.restoreFolder(ctx, &d, d.lib, plan)
		trace.restore = time.Since(began)
	}
	if e == nil {
		if watched && d.index == nil {
			if err := a.loadIndex(ctx, &d); err != nil {
				if before == nil {
					d.lib.Close()
				}
				return err
			}
			plan = media.PlanScan(map[*media.Library]*media.FileIndex{d.lib: d.index})
		}
		trace.stage = "inspect"
		local := *plan
		if round != nil {
			local.Progress = func(s media.RefreshStats) { trace.record("scan.progress", s, nil) }
		}
		d.stats, e = d.lib.RefreshIndexed(ctx, now, watched, &local)
		if e == nil && watched {
			next, delta := d.index.Delta(d.lib, d.stats.Errors == 0 && d.stats.Pending == 0)
			trace.stage = "index"
			began := time.Now()
			err := a.writeScanDelta(ctx, d, before, delta)
			trace.write = time.Since(began)
			if err != nil {
				if before == nil {
					d.lib.Close()
				}
				return err
			}
			trace.rows = len(delta)
			d.index = next
		}
	}
	if e != nil {
		scanError = e
		d.stats.Checked = now
		d.stats.Errors++
	}
	if ctx.Err() != nil {
		if before == nil && d.lib != nil {
			d.lib.Close()
		}
		return ctx.Err()
	}

	a.finishRefresh(d, before, e)
	if e == nil {
		trace.stage = "complete"
	}
	return nil
}

// The writer already holds publishMu. Invalidate the current plan rather
// than letting its old snapshot replace a committed upload or rename.
func (a *App) invalidateIndex(lib *media.Library) {
	for i := range a.scan.active {
		d := &a.scan.active[i]
		if d.lib == lib {
			d.index = nil
			d.indexEpoch++
		}
	}
}
func (a *App) writeScanDelta(ctx context.Context, d attachedFolder, before *media.Library, delta map[string]string) error {
	if len(delta) == 0 {
		return nil
	}
	a.publishMu.RLock()
	defer a.publishMu.RUnlock()
	for _, current := range a.scan.active {
		if current.Path == d.Path && current.lib == before && current.indexEpoch == d.indexEpoch {
			return a.db.PatchFileIndex(ctx, a.indexKey(d), delta)
		}
	}
	return nil
}
func (a *App) filePatch(d diskDir, remove []media.DiskMove, add []media.PreparedImport) store.IndexPatch {
	if !a.watched(d.Path) {
		return store.IndexPatch{}
	}
	return store.IndexPatch{Root: a.indexKey(d.attachedFolder), Changes: media.DiskPatch(remove, add)}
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
		if actual.indexEpoch == d.indexEpoch {
			actual.index = d.index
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
		watch := newDirectoryWatch()
		delay := a.scan.interval
		if delay <= 0 {
			delay = DefaultScanInterval
		}
		e := a.refreshRoots(ctx, time.Now(), true, watch.add)
		if e == nil {
			a.publishMu.RLock()
			var roots []wire.ScanRoot
			for _, d := range a.scan.active {
				if d.stats.Recheck > 0 {
					delay = min(delay, d.stats.Recheck)
				}
				if after != nil {
					roots = append(roots, a.scanRoot(d))
				}
			}
			a.publishMu.RUnlock()
			if after != nil {
				if err := after(roots); err != nil {
					watch.wait(ctx, 0)
					return err
				}
			}
		} else {
			// Transient database failures must not permanently stop the watcher.
			delay = 5 * time.Second
		}
		watch.wait(ctx, delay)
	}
	return ctx.Err()
}
func waitScan(ctx context.Context, delay time.Duration) {
	if delay <= 0 {
		return
	}
	timer := time.NewTimer(delay)
	defer timer.Stop()
	select {
	case <-ctx.Done():
	case <-timer.C:
	}
}
