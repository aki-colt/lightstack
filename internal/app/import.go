package app

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/aki-colt/lightstack/internal/media"
	"github.com/aki-colt/lightstack/internal/store"
	"github.com/aki-colt/lightstack/internal/wire"
)

const objects = ".lightstack-uploads"

var ErrForbidden = errors.New("upload not authorized")
var ErrBusy = errors.New("another upload is in progress")

type destination struct {
	scan *attachedFolder
	dir  string
	info os.FileInfo
}
type importPolicy struct {
	targets     map[string]destination
	writers     map[string]bool
	unavailable int
}
type NextFile func() (string, io.Reader, error)

func (a *App) principal(account string) string {
	return fmt.Sprintf("%x", sha256.Sum256([]byte(a.root+"\x00"+account)))
}

// ConfigureImports runs during startup. No directory is created until an
// authorized user explicitly submits a work.
func (a *App) ConfigureImports(targets, users []string) error {
	p := importPolicy{targets: map[string]destination{}, writers: map[string]bool{}, unavailable: a.imports.unavailable}
	for _, u := range users {
		if u == "" {
			return store.ErrInvalid
		}
		p.writers[u] = true
	}
	for _, v := range targets {
		label, dir, ok := strings.Cut(v, "=")
		if !ok || label == "" || strings.TrimSpace(label) != label || len(label) > 96 || strings.ContainsAny(label, "/\\:\r\n\x00") || len(dir) > 400 || p.targets[label].info != nil {
			return store.ErrInvalid
		}
		target, e := a.openDestination(dir)
		if e != nil {
			return e
		}
		info, e := target.Stat(".")
		target.Close()
		if e != nil {
			return e
		}
		p.targets[label] = destination{dir: dir, info: info}
	}
	a.imports = p
	return nil
}

func (a *App) openDestination(dir string) (*os.Root, error) {
	if !fs.ValidPath(dir) || strings.ContainsAny(dir, "\\:\x00") {
		return nil, store.ErrInvalid
	}
	root, e := os.OpenRoot(a.root)
	if e != nil {
		return nil, e
	}
	if dir == "." {
		return root, nil
	}
	for _, part := range strings.Split(dir, "/") {
		st, err := root.Lstat(part)
		if err != nil || !st.IsDir() || strings.HasPrefix(part, ".") || !filepath.IsLocal(part) {
			root.Close()
			return nil, store.ErrInvalid
		}
		next, err := root.OpenRoot(part)
		root.Close()
		if err != nil {
			return nil, err
		}
		root = next
	}
	return root, nil
}
func syncDirectory(root *os.Root) error {
	if runtime.GOOS == "windows" {
		return nil
	}
	dir, err := root.Open(".")
	if err != nil {
		return err
	}
	defer dir.Close()
	return dir.Sync()
}

func (a *App) objectRoot(d destination) (*os.Root, error) {
	var base *os.Root
	var e error
	if d.scan == nil {
		base, e = a.openDestination(d.dir)
	} else {
		base, e = os.OpenRoot(d.scan.dir)
	}
	if e != nil {
		return nil, e
	}
	defer base.Close()
	st, e := base.Stat(".")
	if e != nil || !os.SameFile(d.info, st) {
		return nil, store.ErrConflict
	}
	if e = base.Mkdir(objects, 0700); e != nil && !errors.Is(e, fs.ErrExist) {
		return nil, e
	}
	if e = syncDirectory(base); e != nil {
		return nil, e
	}
	st, e = base.Lstat(objects)
	if e != nil || !st.IsDir() {
		return nil, store.ErrInvalid
	}
	root, e := base.OpenRoot(objects)
	if e != nil {
		return nil, e
	}
	got, e := root.Stat(".")
	if e != nil || !os.SameFile(st, got) {
		root.Close()
		return nil, store.ErrConflict
	}
	return root, nil
}
func (a *App) CanUpload(account string) bool {
	a.publishMu.RLock()
	defer a.publishMu.RUnlock()
	return len(a.destinations(account)) > 0
}
func (a *App) destinations(account string) []string {
	if !a.imports.writers[account] {
		return nil
	}
	var result []string
	for k := range a.imports.targets {
		result = append(result, k)
	}
	for _, d := range a.scan.active {
		if d.lib != nil && d.Storage {
			result = append(result, d.Path)
		}
	}
	slices.Sort(result)
	for _, d := range a.scan.active {
		if d.Primary && d.Storage && d.lib != nil {
			if i := slices.Index(result, d.Path); i > 0 {
				copy(result[1:i+1], result[:i])
				result[0] = d.Path
			}
			break
		}
	}
	return result
}

func cleanUpload(m *wire.Upload) bool {
	if len(m.Operation) < 16 || len(m.Operation) > 128 || m.Count < 1 || m.Count > 512 || len(m.Folders)+len(m.CollectionIDs) > 128 || m.Year != 0 && (m.Year < 1 || m.Year > 9999) {
		return false
	}
	for _, c := range m.Operation {
		if !(c >= '0' && c <= '9' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c == '-' || c == '_') {
			return false
		}
	}
	clean := func(v *string, maxBytes int) bool {
		*v = strings.TrimSpace(*v)
		return utf8.ValidString(*v) && len(*v) <= maxBytes && !strings.ContainsRune(*v, 0)
	}
	if !clean(&m.Title, 240) || !clean(&m.Author, 1600) || !clean(&m.Alias, 1600) || !clean(&m.Tags, 1600) || !clean(&m.Summary, 12000) {
		return false
	}
	m.CollectionIDs = slices.Clone(m.CollectionIDs)
	for _, id := range m.CollectionIDs {
		if strings.TrimSpace(id) == "" || len(id) > 512 {
			return false
		}
	}
	slices.Sort(m.CollectionIDs)
	m.CollectionIDs = slices.Compact(m.CollectionIDs)
	m.Folders = slices.Clone(m.Folders)
	if len(m.Folders) == 0 {
		m.Folders = nil
	}
	for i := range m.Folders {
		if !clean(&m.Folders[i], 96) || m.Folders[i] == "" {
			return false
		}
	}
	slices.Sort(m.Folders)
	m.Folders = slices.Compact(m.Folders)
	return true
}

func (a *App) restoreImports(ctx context.Context) error {
	a.visible = map[string]wire.Item{}
	rows, e := a.db.Imports(ctx, a.principal(""))
	if e != nil {
		return e
	}
	for _, rec := range rows {
		if err := ctx.Err(); err != nil {
			return err
		}

		if strings.HasPrefix(rec.Path, visiblePrefix) {
			var item wire.Item
			if json.Unmarshal([]byte(rec.Metadata), &item) != nil || item.ID != rec.Item {
				return store.ErrInvalid
			}
			a.visible[item.ID] = item
			continue
		}
		if strings.HasPrefix(rec.Path, scopePrefix) {
			continue
		}
		if _, err := recoverIn(ctx, a.Media, rec.Path, rec); err != nil {
			if errors.Is(err, store.ErrInvalid) {
				return err
			}
			a.imports.unavailable++
		}
	}
	return ctx.Err()
}

func recoverIn(ctx context.Context, lib *media.Library, rel string, rec store.Import) (wire.Item, error) {
	var saved wire.Item
	if json.Unmarshal([]byte(rec.Metadata), &saved) != nil || saved.ID != rec.Item {
		return wire.Item{}, store.ErrInvalid
	}
	in, err := lib.RestoreImport(ctx, rel, saved.ID)
	if err != nil || in.Item.ID != saved.ID || in.Item.Pages != saved.Pages || in.Item.DurationMS != saved.DurationMS || in.Item.Kind != saved.Kind {
		return wire.Item{}, store.ErrConflict
	}
	in.Item = saved
	lib.Register(in)
	return publishedItem(lib, saved.ID)
}

func publishedItem(lib *media.Library, id string) (wire.Item, error) {
	existing, ok := lib.Lookup(id)
	if !ok {
		return wire.Item{}, store.ErrConflict
	}
	check, e := lib.File(id)
	if e != nil {
		return wire.Item{}, store.ErrConflict
	}
	check.Close()
	return existing, nil
}

func (a *App) Import(ctx context.Context, account string, m wire.Upload, next NextFile) (wire.Item, error) {
	it, err := a.importFile(ctx, account, m, next)
	if err == nil {
		a.publishMu.RLock()
		a.decorate(&it)
		a.publishMu.RUnlock()
	}
	return it, err
}

func (a *App) importFile(ctx context.Context, account string, m wire.Upload, next NextFile) (wire.Item, error) {
	if !a.CanUpload(account) {
		return wire.Item{}, ErrForbidden
	}
	if !cleanUpload(&m) || next == nil {
		return wire.Item{}, store.ErrInvalid
	}
	if !a.uploadMu.TryLock() {
		return wire.Item{}, ErrBusy
	}
	defer a.uploadMu.Unlock()
	if m.Physical && !physicalSupported {
		return wire.Item{}, store.ErrInvalid
	}
	if physicalSupported && (a.watched(m.Destination) || m.Physical) {
		return a.uploadDisk(ctx, account, m, next)
	}
	target, ok := a.imports.targets[m.Destination]
	lib, prefix := a.Media, ""
	if !ok {
		for i := range a.scan.active {
			d := &a.scan.active[i]
			if d.lib != nil && d.Storage && d.Path == m.Destination {
				if m.FolderRevision != a.scan.revision {
					return wire.Item{}, store.ErrConflict
				}
				target = destination{dir: ".", info: d.info, scan: d}
				lib, prefix = d.lib, scopePrefix+d.Key+"/"
				ok = true
				break
			}
		}
	}
	if !ok {
		return wire.Item{}, store.ErrInvalid
	}
	if err := ctx.Err(); err != nil {
		return wire.Item{}, err
	}
	// A revision binds admission only. A retry of the same accepted bytes
	// must retain its import fingerprint after unrelated folder edits.
	m.FolderRevision = ""
	name, reader, e := next()
	if e != nil {
		return wire.Item{}, store.ErrInvalid
	}
	ext, limit := uploadFormat(name, m.Count)
	if limit == 0 {
		return wire.Item{}, store.ErrInvalid
	}
	if m.Title == "" {
		m.Title = strings.TrimSpace(strings.TrimSuffix(name, path.Ext(name)))
	}
	if m.Title == "" || len(m.Title) > 240 {
		return wire.Item{}, store.ErrInvalid
	}
	root, e := a.objectRoot(target)
	if e != nil {
		return wire.Item{}, e
	}
	defer root.Close()
	key := rand.Text() + ext
	f, e := root.OpenFile(key, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if e != nil {
		return wire.Item{}, e
	}
	keep := false
	st, statErr := f.Stat()
	defer func() {
		f.Close()
		if !keep && st != nil {
			if now, err := root.Lstat(key); err == nil && os.SameFile(st, now) {
				root.Remove(key)
			}
		}
	}()
	if statErr != nil {
		return wire.Item{}, statErr
	}
	digest := sha256.New()
	h := sha256.New()
	if e = json.NewEncoder(h).Encode(m); e != nil {
		return wire.Item{}, e
	}
	io.WriteString(h, ext)
	if e = receive(ctx, io.MultiWriter(f, h, digest), m.Count, name, reader, next, limit); e != nil {
		return wire.Item{}, e
	}
	if e = f.Sync(); e != nil {
		return wire.Item{}, e
	}
	if e = f.Close(); e != nil {
		return wire.Item{}, e
	}
	if e = syncDirectory(root); e != nil {
		return wire.Item{}, e
	}
	rel := path.Join(target.dir, objects, key)
	if e = reserveMedia(ctx); e != nil {
		return wire.Item{}, e
	}
	in, e := lib.PrepareImport(ctx, rel)
	<-mediaSlots
	if e != nil {
		return wire.Item{}, store.ErrInvalid
	}
	if !in.Matches(st, fmt.Sprintf("%x", digest.Sum(nil))) {
		return wire.Item{}, store.ErrConflict
	}
	in.Item.Title, in.Item.Year = m.Title, m.Year
	in.Item.Author, in.Item.Alias, in.Item.Tags, in.Item.Summary = m.Author, m.Alias, m.Tags, m.Summary
	meta, e := json.Marshal(in.Item)
	if e != nil || len(meta) > 32768 {
		return wire.Item{}, store.ErrInvalid
	}
	rec := store.Import{Library: a.principal(""), User: a.principal(account), Operation: m.Operation, Fingerprint: fmt.Sprintf("%x", h.Sum(nil)), Item: in.Item.ID, Path: prefix + rel, Metadata: string(meta)}
	if err := ctx.Err(); err != nil {
		return wire.Item{}, err
	}
	// A transport failure can leave the outcome of COMMIT unknown. Preserve the
	// hidden object unless the database confirms this operation did not win.
	a.publishMu.Lock()
	defer a.publishMu.Unlock()
	result, e := a.db.CommitImport(ctx, rec, m.Folders, m.CollectionIDs...)
	if e != nil {
		if errors.Is(e, store.ErrConflict) || errors.Is(e, store.ErrInvalid) {
			return wire.Item{}, e
		}
		old, err := a.db.FindImport(context.WithoutCancel(ctx), rec.Library, rec.User, rec.Operation)
		keep = err != nil || old.Path == prefix+rel || old.Path == ""
		if err != nil || old.Path == "" || old.Fingerprint != rec.Fingerprint {
			return wire.Item{}, e
		}
		result = old
	}
	if result.Path != prefix+rel {
		if !strings.HasPrefix(result.Path, prefix) {
			return wire.Item{}, store.ErrConflict
		}
		if _, ok := lib.Lookup(result.Item); !ok {
			return recoverIn(ctx, lib, strings.TrimPrefix(result.Path, prefix), result)
		}
		return publishedItem(lib, result.Item)
	}
	keep = true
	lib.Register(in)
	return publishedItem(lib, in.Item.ID)
}
