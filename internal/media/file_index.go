package media

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// FileIndex holds observations, never a directory tree or live authorization.
// Only the scan coordinator mutates it, between passes.
type FileIndex struct {
	rows        map[string]*scanRow
	LegacyUntil int64
}
type scanRow struct {
	Name, Identity          string
	Size, Modified, Changed int64
	Item                    Item
	Digest                  string
	Expanded                bool
	Missing                 bool
}

func slot(name string) string { return fmt.Sprintf("%x", sha256.Sum256([]byte(name))) }

func DecodeIndex(data map[string]string, cutoff int64) *FileIndex {
	idx := &FileIndex{rows: make(map[string]*scanRow, len(data)), LegacyUntil: cutoff}
	if data["baseline"] == "complete" {
		idx.LegacyUntil = 0
	}
	for k, raw := range data {
		var row scanRow
		if json.Unmarshal([]byte(raw), &row) != nil || row.Item.ID == "" || row.Identity == "" || row.Changed == 0 || !fs.ValidPath(filepath.ToSlash(row.Name)) || k != slot(row.Name) {
			continue
		}
		idx.rows[row.Name] = &row
	}
	return idx
}

// DiskPatch joins a successful upload or rename to the same SQL transaction
// as its identity mapping. A restart need not wait for a scheduled scan.
func DiskPatch(remove []DiskMove, add []PreparedImport) map[string]string {
	updates := map[string]string{}
	for _, m := range remove {
		updates[slot(filepath.FromSlash(m.Before))] = ""
	}
	for _, in := range add {
		x := in.file
		x.item = in.Item
		r := rowFor(x)
		if r.Identity == "" || r.Changed == 0 {
			continue
		}
		b, _ := json.Marshal(r)
		updates[slot(x.name)] = string(b)
	}
	return updates
}
func rowFor(x file) scanRow {
	return scanRow{Name: x.name, Identity: x.key, Size: x.info.Size(), Modified: x.info.ModTime().UnixNano(), Changed: x.changed, Item: x.item, Digest: x.digest, Expanded: x.expanded}
}

type prior struct {
	owner *Library
	row   *scanRow
}
type ScanPlan struct {
	Progress func(RefreshStats)
	Watch    func(*os.Root, string, os.FileInfo)
	roots    map[*Library]*FileIndex
	files    map[string]prior
}

func PlanScan(roots map[*Library]*FileIndex) *ScanPlan {
	p := &ScanPlan{roots: roots, files: map[string]prior{}}
	for l, idx := range roots {
		for _, r := range idx.rows {
			if r.Missing {
				continue
			}
			if _, seen := p.files[r.Identity]; seen {
				p.files[r.Identity] = prior{}
				continue
			}
			p.files[r.Identity] = prior{l, r}
		}
	}
	return p
}

func (p *ScanPlan) reuse(l *Library, name string, o observation) (file, bool) {
	if p == nil || o.changed == 0 {
		return file{}, false
	}
	idx := p.roots[l]
	if idx == nil {
		return file{}, false
	}
	key := o.key
	r := idx.rows[name]
	if r == nil || r.Identity != key {
		old := p.files[key]
		r = old.row
		if r == nil || !strings.EqualFold(filepath.Ext(name), filepath.Ext(r.Name)) {
			return file{}, false
		}
		// A copied file, a changed source or an unavailable volume is not a rename.
		if _, e := old.owner.root.Lstat(r.Name); !os.IsNotExist(e) {
			return file{}, false
		}
		if origin, e := CheckTree(old.owner.root.Name()); e != nil || !old.owner.SameRoot(origin) {
			return file{}, false
		}
	} else if r.Changed != o.changed {
		return file{}, false
	}
	if r.Size != o.info.Size() || r.Modified != o.info.ModTime().UnixNano() {
		return file{}, false
	}
	return file{key: key, item: r.Item, name: name, info: o.info, changed: o.changed, digest: r.Digest, expanded: r.Expanded}, true
}

// The upload receipt may be restored before the first enumeration.
func (p *ScanPlan) Receipt(l *Library, name, id string, st os.FileInfo) (PreparedImport, bool) {
	if p == nil || l.isPrivate(st) {
		return PreparedImport{}, false
	}
	obs, e := observe(l.root, name, st)
	if e != nil {
		return PreparedImport{}, false
	}
	x, ok := p.reuse(l, name, obs)
	if !ok || x.item.ID != id {
		return PreparedImport{}, false
	}
	return PreparedImport{Item: x.item, file: x, owner: l}, true
}

// Delta returns only modified slots. A partial enumeration cannot prove absence.
// Publish the replacement snapshot only after its transaction commits.
func (idx *FileIndex) Delta(l *Library, complete bool) (*FileIndex, map[string]string) {
	next := &FileIndex{LegacyUntil: idx.LegacyUntil, rows: make(map[string]*scanRow, len(idx.rows))}
	changes := map[string]string{}
	if complete && idx.LegacyUntil != 0 {
		next.LegacyUntil = 0
		changes["baseline"] = "complete"
	}
	save := func(row scanRow) {
		next.rows[row.Name] = &row
		b, _ := json.Marshal(row)
		changes[slot(row.Name)] = string(b)
	}
	l.mu.RLock()
	defer l.mu.RUnlock()
	for _, x := range l.files {
		if x.changed == 0 || filepath.Base(filepath.Dir(x.name)) == ".lightstack-uploads" {
			continue
		}
		r := rowFor(x)
		if r.Identity == "" {
			continue
		}
		if old := idx.rows[x.name]; old != nil && *old == r {
			next.rows[x.name] = old
		} else {
			save(r)
		}
	}
	for name, r := range idx.rows {
		if next.rows[name] != nil {
			continue
		}
		if !complete {
			next.rows[name] = r
			continue
		}
		if r.Missing {
			changes[slot(name)] = ""
			continue
		}
		copy := *r
		copy.Missing = true
		save(copy)
	}
	return next, changes
}
