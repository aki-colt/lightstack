package app

import (
	"context"
	"crypto/sha256"
	"fmt"
	"os"
	"path"
	"sort"
	"strings"

	"github.com/aki-colt/lightstack/internal/media"
	"github.com/aki-colt/lightstack/internal/store"
	"github.com/aki-colt/lightstack/internal/wire"
)

type diskDir struct {
	*os.Root
	attachedFolder
	sub     string
	logical string
}

func (a *App) disks(user string) []string {
	var names []string
	if physicalSupported && a.imports.writers[user] {
		for _, d := range a.scan.active {
			if d.lib != nil && d.Storage && !a.readOnly(d.Path) {
				names = append(names, d.Path)
			}
		}
	}
	return names
}

// The caller holds uploadMu, so the active folder cannot be replaced while pinned.
func (a *App) openDisk(user, logical, rev string) (diskDir, error) {
	if !a.imports.writers[user] {
		return diskDir{}, ErrForbidden
	}
	if rev != a.scan.revision {
		return diskDir{}, store.ErrConflict
	}
	for _, d := range a.scan.active {
		if d.lib == nil || !d.Storage || a.readOnly(d.Path) || logical != d.Path && !strings.HasPrefix(logical, d.Path+"/") {
			continue
		}
		sub := strings.TrimPrefix(strings.TrimPrefix(logical, d.Path), "/")
		t, e := a.resolveFolder(logical)
		if e != nil {
			return diskDir{}, e
		}
		current, e := a.resolveFolder(d.Path)
		if e != nil || current.key() != d.Key || !media.SameVolume(d.info, t.info) {
			return diskDir{}, store.ErrConflict
		}
		root, e := os.OpenRoot(t.dir)
		if e != nil {
			return diskDir{}, store.ErrConflict
		}
		if st, e := root.Stat("."); e != nil || !os.SameFile(st, t.info) {
			root.Close()
			return diskDir{}, store.ErrConflict
		}
		return diskDir{root, d, sub, logical}, nil
	}
	return diskDir{}, ErrForbidden
}
func diskName(name string) bool {
	return validFolder(name) && !media.Temporary(name) && !strings.ContainsAny(name, "*?\"<>|")
}

func (d diskDir) entry(name string) (wire.DiskEntry, error) {
	if !diskName(name) {
		return wire.DiskEntry{}, store.ErrInvalid
	}
	st, e := d.Lstat(name)
	if e != nil || !media.SafeEntry(d.info, st) {
		return wire.DiskEntry{}, store.ErrInvalid
	}
	f, e := d.Open(name)
	if e != nil {
		return wire.DiskEntry{}, e
	}
	defer f.Close()
	now, e := f.Stat()
	if e != nil || !os.SameFile(now, st) {
		return wire.DiskEntry{}, store.ErrConflict
	}
	key, e := directoryID(f, now)
	if e != nil {
		return wire.DiskEntry{}, e
	}
	stamp := fmt.Sprintf("%x", sha256.Sum256([]byte(fmt.Sprint(key, "/", now.ModTime().UnixNano(), "/", now.Size()))))
	return wire.DiskEntry{Name: name, Stamp: stamp, Directory: now.IsDir(), Size: now.Size(), Modified: now.ModTime().Unix()}, nil
}

func (a *App) diskCommand(ctx context.Context, user string, c wire.Command) (wire.Reply, error) {
	if !physicalSupported || !a.imports.writers[user] || c.Op != "disk.list" && !a.scan.managers[user] {
		return wire.Reply{}, ErrForbidden
	}
	if !a.uploadMu.TryLock() {
		return wire.Reply{}, ErrBusy
	}
	defer a.uploadMu.Unlock()
	d, e := a.openDisk(user, c.FolderPath, c.Revision)
	if e != nil {
		return wire.Reply{}, e
	}
	defer d.Close()
	switch c.Op {
	case "disk.mkdir":
		if !diskName(c.Folder) {
			return wire.Reply{}, store.ErrInvalid
		}
		if e = d.Mkdir(c.Folder, 0755); e != nil {
			return wire.Reply{}, store.ErrConflict
		}
	case "disk.move":
		return wire.Reply{}, a.moveDisk(ctx, user, d, c)
	}
	f, e := d.Open(".")
	if e != nil {
		return wire.Reply{}, e
	}
	defer f.Close()
	entries, e := f.ReadDir(-1)
	if e != nil {
		return wire.Reply{}, e
	}
	v := &wire.DiskView{Path: c.FolderPath}
	var items map[string]string
	if !c.DirectoriesOnly {
		items = d.lib.DiskItems()
	}
	for _, row := range entries {
		if c.DirectoriesOnly && !row.IsDir() {
			continue
		}
		name := row.Name()
		if e := ctx.Err(); e != nil {
			return wire.Reply{}, e
		}
		entry, e := d.entry(name)
		if e != nil {
			continue
		}
		entry.Item = items[path.Join(d.sub, name)]
		v.Entries = append(v.Entries, entry)
	}
	sort.Slice(v.Entries, func(i, j int) bool {
		x, y := v.Entries[i], v.Entries[j]
		if x.Directory != y.Directory {
			return x.Directory
		}
		return x.Name < y.Name
	})
	return wire.Reply{Disk: v}, nil
}
