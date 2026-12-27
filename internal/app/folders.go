package app

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io/fs"
	"log/slog"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/aki-colt/lightstack/internal/media"
	"github.com/aki-colt/lightstack/internal/paths"
	"github.com/aki-colt/lightstack/internal/store"
	"github.com/aki-colt/lightstack/internal/wire"
)

const scopePrefix = ".lightstack-scans/"

type tree struct {
	dir      string
	info     os.FileInfo
	identity string
}
type savedFolder struct {
	Path, Key        string
	Storage, Primary bool
}
type attachedFolder struct {
	savedFolder
	tree
	lib            *media.Library
	restorePending bool
	indexEpoch     uint64
	index          *media.FileIndex
	missing        int
	stats          media.RefreshStats
}
type folderPolicy struct {
	logger      *slog.Logger
	interval    time.Duration
	watched     map[string]bool
	readonly    map[string]bool
	scopePrefix string
	scanning    bool
	trees       map[string]tree
	managers    map[string]bool
	// Configuration and index publication share App.publishMu.
	revision string
	active   []attachedFolder
}

func validFolder(part string) bool {
	return utf8.ValidString(part) && part != "" && len(part) <= 255 && !strings.HasPrefix(part, ".") &&
		!strings.ContainsAny(part, "/\\:") && strings.TrimSpace(part) == part && !strings.HasSuffix(part, ".") &&
		strings.IndexFunc(part, unicode.IsControl) < 0 && filepath.IsLocal(part)
}

func containsDir(base, child string) bool {
	rel, e := filepath.Rel(base, child)
	return e == nil && filepath.IsLocal(rel)
}
func overlaps(a, b string) bool {
	return containsDir(a, b) || containsDir(b, a)
}

// ConfigureFolders consumes operator grants once at startup. Database records
// cannot grant access to a tree omitted from the current command line.
func (a *App) ConfigureFolders(ctx context.Context, mounts, managers []string, excluded ...string) error {
	return a.ConfigureManaged(ctx, FolderGrants{Trees: mounts, Managers: managers, Excluded: excluded})
}

// FolderGrants separates physical access granted at startup from editable scan selections.
type FolderGrants struct {
	ScanLogger                          *slog.Logger
	ScanInterval                        time.Duration
	Trees, Managers, Excluded, ReadOnly []string
	WatchStorage                        []string
	Initial                             []wire.ScanRoot
	// Preserve existing item IDs on deployments that used named watch roots.
	WatchPrefix string
}

const DefaultScanInterval = 10 * time.Minute

func (a *App) ConfigureManaged(ctx context.Context, g FolderGrants) error {
	if g.ScanInterval == 0 {
		g.ScanInterval = DefaultScanInterval
	}
	if g.ScanInterval < time.Second || g.ScanInterval%time.Second != 0 {
		return store.ErrInvalid
	}
	mounts, managers := g.Trees, g.Managers
	for _, name := range g.Excluded {
		if name == "" {
			continue
		}
		full, e := filepath.Abs(name)
		if e != nil {
			return paths.ErrPrivate
		}
		if real, e := filepath.EvalSymlinks(full); e == nil {
			full = real
		}
		a.blockedPaths = append(a.blockedPaths, full)
	}
	if len(mounts) == 0 && len(g.Initial)+len(g.ReadOnly)+len(g.WatchStorage) > 0 {
		return store.ErrInvalid
	}
	if len(mounts) == 0 {
		return nil
	}
	if len(mounts) > 64 || len(managers) == 0 || a.scan.trees != nil {
		return store.ErrInvalid
	}
	p := folderPolicy{logger: g.ScanLogger, interval: g.ScanInterval, watched: map[string]bool{}, trees: map[string]tree{}, managers: map[string]bool{}, readonly: map[string]bool{}, scopePrefix: g.WatchPrefix}
	for _, name := range g.ReadOnly {
		p.readonly[name] = true
		p.watched[name] = true
	}
	for _, name := range g.WatchStorage {
		if p.watched[name] {
			return store.ErrInvalid
		}
		p.watched[name] = true
	}
	for _, u := range managers {
		if u == "" {
			return store.ErrInvalid
		}
		p.managers[u] = true
	}
	for _, v := range mounts {
		alias, dir, ok := strings.Cut(v, "=")
		if !ok || !validFolder(alias) || len(alias) > 64 || dir == "" || p.trees[alias].dir != "" || a.imports.targets[alias].info != nil {
			return store.ErrInvalid
		}
		base, e := filepath.Abs(dir)
		if e != nil {
			return store.ErrInvalid
		}
		t := tree{dir: base}
		if p.watched[alias] {
			if st, err := media.CheckTree(base); err == nil {
				if pinned, err := pinDirectory(base); err == nil && os.SameFile(pinned.info, st) {
					t = pinned
				}
			}
		} else if entry, err := os.Lstat(base); err == nil && entry.IsDir() && entry.Mode()&os.ModeSymlink == 0 {
			if real, err := filepath.EvalSymlinks(base); err == nil {
				base = real
				if pinned, err := pinDirectory(base); err == nil {
					t = pinned
				}
			}
		}
		if overlaps(a.root, base) {
			return paths.ErrPrivate
		}
		for _, name := range a.blockedPaths {
			if overlaps(base, name) {
				return paths.ErrPrivate
			}
		}
		for _, other := range p.trees {
			if overlaps(base, other.dir) {
				return store.ErrInvalid
			}
		}
		p.trees[alias] = t
	}
	for alias := range p.watched {
		if _, ok := p.trees[alias]; !ok {
			return store.ErrInvalid
		}
	}
	rev, raw, e := a.db.ScanRoots(ctx, a.principal(""))
	if e != nil {
		return e
	}
	var saved []savedFolder
	if raw != "" && json.Unmarshal([]byte(raw), &saved) != nil {
		return store.ErrInvalid
	}
	if len(saved) > 32 {
		return store.ErrInvalid
	}
	a.scan = p
	if rev == "" && len(g.Initial) > 0 {
		if len(g.Initial) > 32 {
			return store.ErrInvalid
		}
		for _, r := range g.Initial {
			if _, ok := p.trees[r.Path]; !ok || r.Primary && !r.Storage || r.Storage && a.readOnly(r.Path) {
				return store.ErrInvalid
			}
			var key string
			if t, e := a.resolveFolder(r.Path); e == nil {
				key = t.key()
			}
			saved = append(saved, savedFolder{Path: r.Path, Key: key, Storage: r.Storage, Primary: r.Primary})
		}
		data, e := json.Marshal(saved)
		if e != nil {
			return e
		}
		rev, e = a.db.SetScanRoots(ctx, a.principal(""), "", string(data))
		if e != nil {
			return e
		}
	}
	next := make([]attachedFolder, 0, len(saved))
	for _, f := range saved {
		if a.readOnly(f.Path) {
			f.Storage = false
			f.Primary = false
		}
		item := attachedFolder{savedFolder: f}
		dir, err := a.resolveFolder(f.Path)
		if err == nil && (dir.key() == f.Key || f.Key == "" && a.readOnly(f.Path)) {
			item.Key = dir.key()
			item.tree = dir
			if err = a.indexFolder(ctx, &item); err != nil {
				if ctx.Err() != nil {
					return ctx.Err()
				}
				item.lib = nil
			}
		}
		if item.lib != nil {
			if e := a.Media.Attach(a.scope(item), item.lib); e != nil {
				item.lib.Close()
				return e
			}
		}
		next = append(next, item)
	}
	a.scan.active, a.scan.revision = next, rev
	return nil
}

// Obtain both identities from the same open handle. Path-based stat results
// can defer reading file identifiers until the first comparison on Windows.
func pinDirectory(dir string) (tree, error) {
	f, e := os.Open(dir)
	if e != nil {
		return tree{}, store.ErrInvalid
	}
	defer f.Close()
	info, e := f.Stat()
	if e != nil || !info.IsDir() {
		return tree{}, store.ErrInvalid
	}
	id, e := directoryID(f, info)
	if e != nil {
		return tree{}, store.ErrInvalid
	}
	return tree{dir: dir, info: info, identity: id}, nil
}

func (d tree) key() string { return fmt.Sprintf("%x", sha256.Sum256([]byte(d.dir+"\x00"+d.identity))) }

// Only descend through ordinary components. Never use a client-supplied
// absolute path or a directory silently substituted for the approved tree.
func (a *App) resolveFolder(logical string) (tree, error) {
	if !fs.ValidPath(logical) || len(logical) > 400 {
		return tree{}, store.ErrInvalid
	}
	parts := strings.Split(logical, "/")
	base := a.scan.trees[parts[0]]
	if base.info == nil && a.scan.readonly[parts[0]] {
		if st, e := media.CheckTree(base.dir); e == nil {
			base.info = st
		}
	}
	if base.info == nil {
		return tree{}, store.ErrInvalid
	}
	if a.watched(logical) {
		for _, part := range parts[1:] {
			if !validFolder(part) || media.Temporary(part) {
				return tree{}, store.ErrInvalid
			}
		}
		dir := filepath.Join(base.dir, filepath.Join(parts[1:]...))
		st, err := media.CheckTree(dir)
		if err != nil || !media.SameVolume(base.info, st) {
			return tree{}, store.ErrInvalid
		}
		origin, err := media.CheckTree(base.dir)
		if err != nil || !os.SameFile(origin, base.info) {
			return tree{}, store.ErrConflict
		}
		t, e := pinDirectory(dir)
		if e != nil || !os.SameFile(t.info, st) {
			return tree{}, store.ErrConflict
		}
		return t, nil
	}
	cur := base.dir
	info, e := os.Lstat(cur)
	if e != nil || !os.SameFile(info, base.info) {
		return tree{}, store.ErrInvalid
	}
	for _, part := range parts[1:] {
		if !validFolder(part) {
			return tree{}, store.ErrInvalid
		}
		cur = filepath.Join(cur, part)
		info, e = os.Lstat(cur)
		if e != nil || !info.IsDir() || info.Mode()&os.ModeSymlink != 0 {
			return tree{}, store.ErrInvalid
		}
	}
	real, e := filepath.EvalSymlinks(cur)
	if e != nil || real != cur {
		return tree{}, store.ErrInvalid
	}
	pinned, e := pinDirectory(cur)
	if e != nil || !os.SameFile(pinned.info, info) {
		return tree{}, store.ErrConflict
	}
	return pinned, nil
}

func (a *App) folderView(ctx context.Context, logical string) (wire.Reply, error) {
	v := &wire.FolderView{ScanIntervalSeconds: int64(a.scan.interval / time.Second), Path: logical, ReadOnly: a.readOnly(logical), Watching: len(a.scan.watched) > 0}
	if logical == "" {
		for label, t := range a.scan.trees {
			if t.info != nil || a.readOnly(label) {
				v.Children = append(v.Children, label)
			}
		}
	} else {
		t, e := a.resolveFolder(logical)
		if e != nil {
			return wire.Reply{}, e
		}
		v.Parent = path.Dir(logical)
		if v.Parent == "." {
			v.Parent = ""
		}
		dir, e := os.Open(t.dir)
		if e != nil {
			return wire.Reply{}, store.ErrInvalid
		}
		defer dir.Close()
		if info, e := dir.Stat(); e != nil || !os.SameFile(info, t.info) {
			return wire.Reply{}, store.ErrConflict
		}
		entries, e := dir.ReadDir(-1)
		if e != nil {
			return wire.Reply{}, store.ErrInvalid
		}
		for _, d := range entries {
			if ctx.Err() != nil {
				return wire.Reply{}, ctx.Err()
			}
			if a.watched(logical) && media.Temporary(d.Name()) {
				continue
			}
			if d.IsDir() && d.Type()&os.ModeSymlink == 0 && validFolder(d.Name()) && len(logical)+1+len(d.Name()) <= 400 {
				v.Children = append(v.Children, d.Name())
			}
		}
	}
	slices.Sort(v.Children)
	a.publishMu.RLock()
	defer a.publishMu.RUnlock()
	v.Revision = a.scan.revision
	v.Scanning = a.scan.scanning
	for _, d := range a.scan.active {
		v.Roots = append(v.Roots, a.scanRoot(d))
	}
	return wire.Reply{Folders: v}, nil
}

func (a *App) indexFolder(ctx context.Context, d *attachedFolder) error {
	aliases, err := a.db.DiskAliases(ctx, a.principal(""))
	if err != nil {
		return err
	}
	defer func() {
		if d.lib != nil {
			d.lib.SetAliases(aliases)
		}
	}()
	if a.watched(d.Path) {
		d.restorePending = !a.readOnly(d.Path)
		lib, e := media.OpenWatched(d.dir, a.scope(*d), a.private...)
		if e != nil {
			return e
		}
		if !lib.SameRoot(d.info) {
			lib.Close()
			return store.ErrConflict
		}
		d.lib = lib
		return nil
	}
	lib, err := media.OpenScoped(ctx, d.dir, d.Key, a.private...)
	if err != nil {
		return err
	}
	defer func() {
		if d.lib == nil {
			lib.Close()
		}
	}()
	if !lib.SameRoot(d.info) {
		return store.ErrConflict
	}
	if err := a.restoreFolder(ctx, d, lib, nil); err != nil {
		return err
	}
	d.lib = lib
	return nil
}

// Managed objects are intentionally invisible to a normal directory walk.
func (a *App) restoreFolder(ctx context.Context, d *attachedFolder, lib *media.Library, plan *media.ScanPlan) error {
	d.missing = 0
	rows, err := a.db.Imports(ctx, a.principal(""))
	if err != nil {
		return err
	}
	for _, row := range rows {
		if strings.HasPrefix(row.Path, visiblePrefix+d.Key+"/") {
			var v visibleRecord
			if json.Unmarshal([]byte(row.Metadata), &v) != nil || !fs.ValidPath(v.Relative) {
				continue
			}
			parent, e := a.resolveFolder(path.Join(d.Path, path.Dir(v.Relative)))
			if e != nil {
				continue
			}
			st, e := os.Lstat(filepath.Join(parent.dir, path.Base(v.Relative)))
			if e != nil || !media.SafeEntry(parent.info, st) {
				continue
			}
			if cached, ok := plan.Receipt(lib, filepath.FromSlash(v.Relative), row.Item, st); ok {
				lib.UpdateDisk(nil, []media.PreparedImport{cached})
				continue
			}
			in, e := lib.PrepareDisk(ctx, v.Relative, st)
			if e != nil {
				continue
			}
			in, e = lib.AtPath(in, v.Relative)
			if e == nil && lib.BoundID(in.Item.ID) == row.Item {
				in.Item = v.Item
				lib.UpdateDisk(nil, []media.PreparedImport{in})
			}
			continue
		}
		relative, ok := strings.CutPrefix(row.Path, scopePrefix+d.Key+"/")
		if !ok {
			continue
		}
		if _, ok := lib.Lookup(row.Item); ok {
			continue
		}
		if _, err := recoverIn(ctx, lib, relative, row); err != nil {
			d.missing++
		}
	}
	if e := ctx.Err(); e != nil {
		return e
	}
	d.restorePending = false
	return nil
}

func (a *App) folderCommand(ctx context.Context, account string, c wire.Command) (wire.Reply, error) {
	if !a.scan.managers[account] {
		return wire.Reply{}, ErrForbidden
	}
	if c.Op == "folders.list" {
		return a.viewFor(ctx, account, c.FolderPath)
	}
	if c.Op == "folders.scan" {
		if e := a.RefreshFolders(ctx, time.Now()); e != nil {
			return wire.Reply{}, e
		}
		return a.viewFor(ctx, account, "")
	}
	if !a.uploadMu.TryLock() {
		return wire.Reply{}, ErrBusy
	}
	defer a.uploadMu.Unlock()
	if c.Revision != a.scan.revision {
		return wire.Reply{}, store.ErrConflict
	}
	if c.Op == "folders.mkdir" {
		return a.createDirectory(ctx, account, c)
	}
	if len(c.Roots) > 32 {
		return wire.Reply{}, store.ErrInvalid
	}
	var next []attachedFolder
	saved := make([]savedFolder, 0, len(c.Roots))
	var staged []*media.Library
	defer func() {
		for _, lib := range staged {
			lib.Close()
		}
	}()
	hasPrimary := false
	for _, r := range c.Roots {
		if r.Storage && a.readOnly(r.Path) {
			return wire.Reply{}, ErrForbidden
		}
		if r.Primary && (hasPrimary || !r.Storage) {
			return wire.Reply{}, store.ErrInvalid
		}
		hasPrimary = hasPrimary || r.Primary
		d := attachedFolder{savedFolder: savedFolder{Path: r.Path, Storage: r.Storage}}
		fresh := true
		for _, old := range a.scan.active {
			if old.Path == r.Path {
				fresh = false
				d = old
				d.Storage = r.Storage
				break
			}
		}
		d.Primary = r.Primary
		reconnect := d.lib == nil && r.Path == c.FolderPath
		if fresh || reconnect {
			t, err := a.resolveFolder(r.Path)
			if err != nil {
				return wire.Reply{}, err
			}
			if d.Key != "" && d.Key != t.key() {
				return wire.Reply{}, store.ErrConflict
			}
			d.tree, d.Key = t, t.key()
			d.missing = 0
		}
		for _, other := range next {
			if d.Key != "" && d.Key == other.Key || overlaps(d.Path, other.Path) || d.info != nil && other.info != nil && os.SameFile(d.info, other.info) {
				return wire.Reply{}, store.ErrInvalid
			}
		}
		if fresh || reconnect {
			if e := a.indexFolder(ctx, &d); e != nil {
				return wire.Reply{}, e
			}
			staged = append(staged, d.lib)
		}
		saved = append(saved, d.savedFolder)
		next = append(next, d)
	}
	data, e := json.Marshal(saved)
	if e != nil {
		return wire.Reply{}, e
	}
	if e = a.publishFolders(ctx, next, string(data)); e != nil {
		return wire.Reply{}, e
	}
	staged = nil
	return a.folderView(ctx, "")
}

// Build the new indexes outside the publication lock so readers can keep
// using the previous snapshot until the database accepts the edit.
func (a *App) publishFolders(ctx context.Context, next []attachedFolder, data string) error {
	a.publishMu.Lock()
	defer a.publishMu.Unlock()
	rev, e := a.db.SetScanRoots(ctx, a.principal(""), a.scan.revision, data)
	if e != nil {
		return e
	}
	for _, old := range a.scan.active {
		if old.lib != nil && !slices.ContainsFunc(next, func(n attachedFolder) bool { return n.lib == old.lib }) {
			a.Media.Detach(a.scope(old))
			old.lib.Close()
		}
	}
	for _, d := range next {
		if d.lib != nil && !slices.ContainsFunc(a.scan.active, func(old attachedFolder) bool { return old.lib == d.lib }) {
			if e := a.Media.Attach(a.scope(d), d.lib); e != nil {
				return e
			}
		}
	}
	a.scan.active, a.scan.revision = next, rev
	return nil
}
