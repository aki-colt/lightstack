package media

import (
	"context"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// RefreshStats describes the latest completed pass without exposing paths.
type RefreshStats struct {
	Checked                                          time.Time
	Indexed, Reused, Pending, Ignored, Links, Errors int
}
type observation struct {
	info    os.FileInfo
	changed int64
	indexed bool
	record  file
	first   time.Time
}

func Temporary(name string) bool {
	if strings.HasPrefix(name, ".") || strings.HasPrefix(name, "~") || strings.HasSuffix(name, "~") {
		return true
	}
	for segment := range strings.SplitSeq(strings.ToLower(name), ".") {
		switch segment {
		case "part", "partial", "tmp", "temp", "incomplete", "download", "crdownload", "aria2", "filepart", "opdownload", "!qb", "!ut", "partdownload":
			return true
		}
	}
	return false
}

// Walk only the requested path components, without listing any ancestor.
func openFixed(dir string) (*os.Root, error) {
	vol := filepath.VolumeName(dir)
	if !filepath.IsAbs(dir) {
		return nil, fs.ErrInvalid
	}
	root, e := os.OpenRoot(vol + string(os.PathSeparator))
	if e != nil {
		return nil, e
	}
	for part := range strings.SplitSeq(filepath.ToSlash(dir[len(vol):]), "/") {
		if part == "" {
			continue
		}
		st, e := root.Lstat(part)
		if e != nil || !st.IsDir() || st.Mode()&os.ModeSymlink != 0 {
			root.Close()
			return nil, fs.ErrInvalid
		}
		child, e := root.OpenRoot(part)
		root.Close()
		if e != nil {
			return nil, e
		}
		inside, e := child.Stat(".")
		if e != nil || !os.SameFile(inside, st) {
			child.Close()
			return nil, fs.ErrInvalid
		}
		root = child
	}
	return root, nil
}

// OpenWatched pins a protected tree without reading files still being copied.
func OpenWatched(dir, key string, private ...os.FileInfo) (*Library, error) {
	root, err := openFixed(dir)
	if err != nil {
		return nil, err
	}
	return &Library{root: root, scope: key, files: map[string]file{}, private: private}, nil
}

// CheckTree validates ancestors without listing their contents.
func CheckTree(dir string) (os.FileInfo, error) {
	root, err := openFixed(dir)
	if err != nil {
		return nil, err
	}
	defer root.Close()
	return root.Stat(".")
}

func (l *Library) Count() int {
	l.mu.RLock()
	defer l.mu.RUnlock()
	return len(l.Items)
}

// Refresh builds an independent index. Existing file handles continue to work
// while scanning. Publication preserves imports committed during this pass.
func (l *Library) Refresh(ctx context.Context, now time.Time, settle bool) (RefreshStats, error) {
	l.refreshMu.Lock()
	defer l.refreshMu.Unlock()
	r := RefreshStats{Checked: now.UTC()}
	root := l.root
	origin, err := root.Stat(".")
	if err != nil {
		return r, err
	}
	files := map[string]file{}
	var items []Item
	next := make(map[string]observation)
	err = fs.WalkDir(root.FS(), ".", func(path string, d fs.DirEntry, err error) error {
		if e := ctx.Err(); e != nil {
			return e
		}
		if err != nil {
			if path == "." {
				return err
			}
			r.Errors++
			return nil
		}
		if path == "." {
			return nil
		}
		if Temporary(d.Name()) {
			r.Ignored++
			if d.IsDir() {
				return fs.SkipDir
			}
			return nil
		}
		if d.Type()&os.ModeSymlink != 0 {
			r.Links++
			return nil
		}
		name := filepath.FromSlash(path)
		info, e := root.Lstat(name)
		if e != nil {
			r.Errors++
			if d.IsDir() {
				return fs.SkipDir
			}
			return nil
		}
		if !SameVolume(origin, info) || info.Mode()&os.ModeSymlink != 0 {
			r.Links++
			if d.IsDir() {
				return fs.SkipDir
			}
			return nil
		}
		if info.IsDir() {
			return nil
		}
		ext := strings.ToLower(filepath.Ext(name))
		if !info.Mode().IsRegular() || multipleLinks(info) || !supported(ext) && audioMIME(ext) == "" {
			r.Ignored++
			return nil
		}
		if info.Size() == 0 || settle && now.Sub(info.ModTime()) < time.Minute {
			r.Pending++
			return nil
		}
		f, e := root.Open(name)
		if e != nil {
			r.Errors++
			return nil
		}
		actual, e := f.Stat()
		if e != nil || !os.SameFile(info, actual) {
			f.Close()
			r.Errors++
			return nil
		}
		obs := observation{info: actual, changed: changeTime(f, actual)}
		f.Close()
		old := l.previous[name]
		if old.info == nil || !os.SameFile(old.info, actual) || old.info.Size() != actual.Size() || !old.info.ModTime().Equal(actual.ModTime()) || old.changed != obs.changed {
			old = observation{first: now}
		}
		obs.first = old.first
		if settle && now.Sub(obs.first) < time.Minute {
			next[name] = obs
			r.Pending++
			return nil
		}
		if old.indexed && obs.changed != 0 {
			obs = old
			r.Reused++
		} else {
			var x file
			if settle && audioMIME(ext) != "" {
				x, e = l.inspectAudio(ctx, name, ext, actual)
			} else {
				expected := actual
				if !settle {
					expected = nil
				}
				x, e = l.inspect(ctx, name, ext, expected, "")
			}
			if e != nil {
				r.Errors++
				return nil
			}
			if x.item.ID != "" && (x.changed != obs.changed || !os.SameFile(x.info, actual) || x.info.Size() != actual.Size() || !x.info.ModTime().Equal(actual.ModTime())) {
				r.Pending++
				return nil
			}
			obs.record = x
			obs.indexed = true
			r.Indexed++
		}
		next[name] = obs
		x := obs.record
		if x.item.ID == "" {
			r.Ignored++
			return nil
		}
		files[x.item.ID] = x
		items = append(items, x.item)

		return nil
	})
	if err != nil {
		return r, err
	}
	if err = ctx.Err(); err != nil {
		return r, err
	}
	if settle {
		check, e := CheckTree(root.Name())
		if e != nil || !os.SameFile(origin, check) {
			return r, fs.ErrInvalid
		}
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.closed {
		return r, fs.ErrClosed
	}
	for _, it := range l.Items {
		prev := l.files[it.ID]
		if filepath.Base(filepath.Dir(prev.name)) == ".lightstack-uploads" {
			files[it.ID] = prev
			items = append(items, it)
		} else if x, ok := files[it.ID]; ok {
			x.item = it
			files[it.ID] = x
		}
	}
	for i := range items {
		items[i] = files[items[i].ID].item
	}
	l.previous = next
	l.Items, l.files = items, files
	return r, nil
}
