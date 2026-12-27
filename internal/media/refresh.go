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
	VideoHashTime                                    time.Duration
	VideoHashBytes, VideoProbeBytes                  int64
	VideoHashes, LegacyVideos, Visited               int
	Recheck                                          time.Duration
	ReadBytes                                        int64
	Checked                                          time.Time
	Indexed, Reused, Pending, Ignored, Links, Errors int
}
type observation struct {
	key     string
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
	return &Library{watched: true, root: root, scope: key, files: map[string]file{}, private: private}, nil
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
	return l.RefreshIndexed(ctx, now, settle, nil)
}

func (l *Library) RefreshIndexed(ctx context.Context, now time.Time, settle bool, plan *ScanPlan) (RefreshStats, error) {
	l.refreshMu.Lock()
	defer l.refreshMu.Unlock()
	l.mu.RLock()
	generation := l.generation
	current := make(map[string]file, len(l.files))
	for _, x := range l.files {
		current[x.name] = x
	}
	l.mu.RUnlock()
	r := RefreshStats{Checked: now.UTC()}
	meter := scanMeter{stats: &r, next: time.Now().Add(30 * time.Second)}
	if plan != nil {
		meter.report = plan.Progress
	}
	root := l.root
	origin, err := root.Stat(".")
	if err != nil {
		return r, err
	}
	files := map[string]file{}
	var items []Item
	next := make(map[string]observation)
	err = fs.WalkDir(root.FS(), ".", func(path string, d fs.DirEntry, err error) error {
		if path != "." {
			r.Visited++
		}
		meter.tick()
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
			if settle && plan != nil && plan.Watch != nil {
				plan.Watch(root, ".", origin)
			}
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
			if settle && plan != nil && plan.Watch != nil {
				plan.Watch(root, name, info)
			}
			return nil
		}
		ext := strings.ToLower(filepath.Ext(name))
		if !info.Mode().IsRegular() || multipleLinks(info) || !supported(ext) && audioMIME(ext) == "" {
			r.Ignored++
			return nil
		}
		if info.Size() == 0 {
			r.Pending++
			return nil
		}
		if l.isPrivate(info) {
			r.Ignored++
			return nil
		}
		obs, e := observe(root, name, info)
		if e != nil {
			r.Errors++
			return nil
		}
		actual := obs.info
		old := l.previous[name]
		if old.info == nil || !os.SameFile(old.info, actual) || old.info.Size() != actual.Size() || !old.info.ModTime().Equal(actual.ModTime()) || old.changed != obs.changed {
			old = observation{first: now}
		}
		obs.first = old.first
		if prev, ok := current[name]; ok && obs.changed != 0 && prev.changed == obs.changed && os.SameFile(prev.info, actual) && prev.info.ModTime().Equal(actual.ModTime()) && prev.info.Size() == actual.Size() {
			old = obs
			old.record = prev
			old.indexed = true
		}
		if !old.indexed && settle {
			if hit, ok := plan.reuse(l, name, obs); ok {
				old = obs
				old.indexed = true
				old.record = hit
			}
		}
		if !old.indexed && settle && (now.Sub(obs.first) < 3*time.Second || now.Sub(actual.ModTime()) < time.Minute) {
			delay := max(3*time.Second-now.Sub(obs.first), time.Minute-now.Sub(actual.ModTime()), time.Second)
			if r.Recheck == 0 || r.Recheck > delay {
				r.Recheck = delay
			}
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
				x, e = l.inspectAudioMetered(ctx, name, ext, actual, &meter)
			} else {
				expected := actual
				if !settle {
					expected = nil
				}
				quick := settle
				if plan != nil && plan.roots[l] != nil && plan.roots[l].LegacyUntil != 0 && actual.ModTime().UnixNano() <= plan.roots[l].LegacyUntil {
					quick = false
				}
				if settle && !quick && VideoMIME(ext) != "" {
					r.LegacyVideos++
				}
				x, e = l.scanOne(ctx, name, ext, expected, quick, &meter)
			}
			if e != nil {
				r.Errors++
				return nil
			}
			if x.item.ID != "" && (x.changed != obs.changed || !os.SameFile(x.info, actual) || x.info.Size() != actual.Size() || !x.info.ModTime().Equal(actual.ModTime())) {
				r.Pending++
				return nil
			}
			if settle && x.item.ID != "" && plan != nil && plan.roots[l] != nil && actual.ModTime().UnixNano() > plan.roots[l].LegacyUntil && x.item.Kind != "video" && l.BoundID(x.item.ID) == x.item.ID && obs.key != "" {
				// A new physical copy at a vacated path must not inherit a moved work.
				x.item.ID = versionID(x.item.ID + "\x00" + obs.key + "\x00" + actual.ModTime().UTC().String())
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
		if settle && len(items)%32 == 0 {
			l.publishNew(generation, files, items[len(items)-32:])
		}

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
	if generation != l.generation {
		r.Pending++
		r.Recheck = time.Second
		return r, nil
	}
	for i, it := range items {
		if id := l.aliases[it.ID]; id != "" && id != it.ID {
			x := files[it.ID]
			delete(files, it.ID)
			x.item.ID = id
			files[id] = x
			items[i] = x.item
		}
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
	l.byPath = nil
	l.Items, l.files = items, files
	return r, nil
}
