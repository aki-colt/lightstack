package media

import (
	"context"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

func SafeEntry(parent, st os.FileInfo) bool {
	return (st.IsDir() || st.Mode().IsRegular() && !multipleLinks(st)) && SameVolume(parent, st)
}

func (l *Library) SetAliases(aliases map[string]string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.aliases = aliases
	l.byPath = nil
	for i, it := range l.Items {
		if id := aliases[it.ID]; id != "" && id != it.ID {
			x := l.files[it.ID]
			delete(l.files, it.ID)
			x.item.ID = id
			l.files[id] = x
			l.Items[i] = x.item
		}
	}
}

func (l *Library) BoundID(version string) string {
	l.mu.RLock()
	defer l.mu.RUnlock()
	if id := l.aliases[version]; id != "" {
		return id
	}
	return version
}
func (l *Library) DiskItem(name string) string {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.byPath == nil {
		l.byPath = make(map[string]string, len(l.files))
		for id, x := range l.files {
			l.byPath[filepath.ToSlash(x.name)] = id
		}
	}
	return l.byPath[name]
}

func (l *Library) PrepareDisk(ctx context.Context, rel string, info os.FileInfo) (PreparedImport, error) {
	name := filepath.FromSlash(rel)
	if info == nil || multipleLinks(info) {
		return PreparedImport{}, fs.ErrInvalid
	}
	x, e := l.inspect(ctx, name, strings.ToLower(filepath.Ext(name)), info, "")
	if e != nil || x.item.ID == "" {
		return PreparedImport{}, fs.ErrInvalid
	}
	return PreparedImport{Item: x.item, file: x, owner: l}, nil
}

// Recheck the file after the exclusive rename. Only the name and change time may differ.
func (l *Library) AtPath(in PreparedImport, relative string) (PreparedImport, error) {
	x := in.file
	x.name = filepath.FromSlash(relative)
	f, e := l.root.Open(x.name)
	if e != nil {
		return PreparedImport{}, e
	}
	defer f.Close()
	st, e := f.Stat()
	if e != nil || multipleLinks(st) || !os.SameFile(st, x.info) || st.Size() != x.info.Size() || !st.ModTime().Equal(x.info.ModTime()) {
		return PreparedImport{}, fs.ErrInvalid
	}
	x.info = st
	x.changed = changeTime(f, st)
	v := relative + "\x00" + x.digest
	if l.scope != "" {
		v = l.scope + "\x00" + v
	}
	if x.expanded {
		v += "\x00comic-static-v2"
	}
	if x.item.Kind == "video" && x.digest == "" {
		v = fmt.Sprintf("watch-v2:%s:%s:%d:%d:%d", l.scope, identity(st), st.Size(), st.ModTime().UnixNano(), x.changed)
	}
	if x.item.Kind == "audio" && l.watched {
		v = fmt.Sprintf("audio-v1\x00%s\x00%s\x00%d\x00%d\x00%d", l.scope, relative, st.Size(), st.ModTime().UnixNano(), x.changed)
	}
	x.item.ID = versionID(v)
	return PreparedImport{Item: x.item, file: x, owner: l}, nil
}

type DiskMove struct {
	Before, After  string
	Source, Target PreparedImport
}

func (l *Library) Capture(rel string) []DiskMove {
	l.mu.RLock()
	defer l.mu.RUnlock()
	var out []DiskMove
	for _, x := range l.files {
		name := filepath.ToSlash(x.name)
		if name == rel || strings.HasPrefix(name, rel+"/") {
			out = append(out, DiskMove{Before: name, Source: PreparedImport{Item: x.item, file: x, owner: l}})
		}
	}
	return out
}

// Disk changes invalidate any in-flight scan of the previous directory layout.
func (l *Library) UpdateDisk(remove []DiskMove, add []PreparedImport) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.generation++
	l.byPath = nil
	for _, m := range remove {
		delete(l.files, m.Source.Item.ID)
		for version, id := range l.aliases {
			if id == m.Source.Item.ID {
				delete(l.aliases, version)
			}
		}
	}
	kept := l.Items[:0]
	for _, it := range l.Items {
		if _, ok := l.files[it.ID]; ok {
			kept = append(kept, it)
		}
	}
	l.Items = kept
	for _, in := range add {
		x := in.file
		if l.aliases == nil {
			l.aliases = map[string]string{}
		}
		if x.item.ID != in.Item.ID {
			l.aliases[x.item.ID] = in.Item.ID
		}
		x.item = in.Item
		if _, exists := l.files[x.item.ID]; !exists {
			l.Items = append(l.Items, x.item)
		}
		l.files[x.item.ID] = x
	}
}
