package app

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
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
	Path, Key string
	Storage   bool
}
type attachedFolder struct {
	savedFolder
	tree
	lib     *media.Library
	missing int
}
type folderPolicy struct {
	trees    map[string]tree
	managers map[string]bool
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
	for _, name := range excluded {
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
	if len(mounts) == 0 {
		return nil
	}
	if len(mounts) > 64 || len(managers) == 0 || a.scan.trees != nil {
		return store.ErrInvalid
	}
	p := folderPolicy{trees: map[string]tree{}, managers: map[string]bool{}}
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
		if entry, err := os.Lstat(base); err == nil && entry.IsDir() && entry.Mode()&os.ModeSymlink == 0 {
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
	next := make([]attachedFolder, 0, len(saved))
	for _, f := range saved {
		item := attachedFolder{savedFolder: f}
		dir, err := a.resolveFolder(f.Path)
		if err == nil && dir.key() == f.Key {
			item.tree = dir
			if err = a.indexFolder(ctx, &item); err != nil {
				if ctx.Err() != nil {
					return ctx.Err()
				}
				item.lib = nil
			}
		}
		if item.lib != nil {
			if e := a.Media.Attach(item.Key, item.lib); e != nil {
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
	if base.info == nil {
		return tree{}, store.ErrInvalid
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
	v := &wire.FolderView{Path: logical}
	if logical == "" {
		for label, t := range a.scan.trees {
			if t.info != nil {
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
			if d.IsDir() && d.Type()&os.ModeSymlink == 0 && validFolder(d.Name()) && len(logical)+1+len(d.Name()) <= 400 {
				v.Children = append(v.Children, d.Name())
			}
		}
	}
	slices.Sort(v.Children)
	a.publishMu.RLock()
	defer a.publishMu.RUnlock()
	v.Revision = a.scan.revision
	for _, d := range a.scan.active {
		v.Roots = append(v.Roots, wire.ScanRoot{Path: d.Path, Storage: d.Storage, Offline: d.lib == nil})
	}
	return wire.Reply{Folders: v}, nil
}

func (a *App) indexFolder(ctx context.Context, d *attachedFolder) error {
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
	rows, err := a.db.Imports(ctx, a.principal(""))
	if err != nil {
		return err
	}
	for _, row := range rows {
		relative, ok := strings.CutPrefix(row.Path, scopePrefix+d.Key+"/")
		if !ok {
			continue
		}
		if _, err := recoverIn(ctx, lib, relative, row); err != nil {
			d.missing++
		}
	}
	if e := ctx.Err(); e != nil {
		return e
	}
	d.lib = lib
	return nil
}

func (a *App) folderCommand(ctx context.Context, account string, c wire.Command) (wire.Reply, error) {
	if !a.scan.managers[account] {
		return wire.Reply{}, ErrForbidden
	}
	if c.Op == "folders.list" {
		return a.folderView(ctx, c.FolderPath)
	}
	if !a.uploadMu.TryLock() {
		return wire.Reply{}, ErrBusy
	}
	defer a.uploadMu.Unlock()
	if c.Revision != a.scan.revision {
		return wire.Reply{}, store.ErrConflict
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
	for _, r := range c.Roots {
		d := attachedFolder{savedFolder: savedFolder{Path: r.Path, Storage: r.Storage}}
		for _, old := range a.scan.active {
			if old.Path == r.Path {
				d = old
				d.Storage = r.Storage
				break
			}
		}
		reconnect := d.lib == nil && r.Path == c.FolderPath
		fresh := d.Key == ""
		if fresh || reconnect {
			t, err := a.resolveFolder(r.Path)
			if err != nil {
				return wire.Reply{}, err
			}
			if !fresh && d.Key != t.key() {
				return wire.Reply{}, store.ErrConflict
			}
			d.tree, d.Key = t, t.key()
			d.missing = 0
		}
		for _, other := range next {
			if d.Key == other.Key || overlaps(d.Path, other.Path) || d.info != nil && other.info != nil && os.SameFile(d.info, other.info) {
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
			a.Media.Detach(old.Key)
			old.lib.Close()
		}
	}
	for _, d := range next {
		if d.lib != nil && !slices.ContainsFunc(a.scan.active, func(old attachedFolder) bool { return old.lib == d.lib }) {
			if e := a.Media.Attach(d.Key, d.lib); e != nil {
				return e
			}
		}
	}
	a.scan.active, a.scan.revision = next, rev
	return nil
}
