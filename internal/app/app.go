// Package app owns the library use cases shared by HTTP and local clients.
package app

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/aki-colt/lightstack/internal/addons"
	"github.com/aki-colt/lightstack/internal/extensions"
	"github.com/aki-colt/lightstack/internal/extensions/settings"
	"github.com/aki-colt/lightstack/internal/media"
	"github.com/aki-colt/lightstack/internal/paths"
	"github.com/aki-colt/lightstack/internal/store"
	"github.com/aki-colt/lightstack/internal/wire"
)

// Limit simultaneous archive parsing and bitmap decoding across all accounts.
var mediaSlots = make(chan struct{}, 2)

func reserveMedia(ctx context.Context) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	select {
	case mediaSlots <- struct{}{}:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func validProgress(it wire.Item, pos int64) bool {
	if (it.Kind == "video" || it.Kind == "audio") && it.DurationMS == 0 {
		return pos >= 0 && pos <= 7*24*3600*1000
	}
	return validMark(it, pos)
}

type approval struct {
	user, shelf, session, edge, revision string
	expires                              time.Time
}
type activeClaim struct {
	session [32]byte
	epoch   int64
}
type App struct {
	Addons       *addons.Catalog
	owner        *os.File
	familyMu     sync.RWMutex
	visible      map[string]wire.Item
	editorial    map[string]wire.Item
	editorialRaw map[string]string
	downloads    downloadQueue
	scan         folderPolicy
	private      []os.FileInfo
	blockedPaths []string
	catalog      *catalog
	uploadMu     sync.Mutex
	publishMu    sync.RWMutex
	imports      importPolicy
	root         string
	writers      map[[2]string]activeClaim
	claimMu      sync.Mutex
	Media        *media.Library
	Extensions   *extensions.Host
	db           *store.Store
	mu           sync.Mutex
	previews     map[string]approval
}

// OpenExclusive reserves persistent SQLite profiles for the process lifetime.
// Native entry points must use it before serving requests or changing state.
func OpenExclusive(ctx context.Context, dir, driver, dsn string, privateFiles ...string) (*App, error) {
	return openLibrary(ctx, true, dir, driver, dsn, privateFiles...)
}

// Open allows in-process hosts to exercise independent sessions in tests.
func Open(ctx context.Context, dir, driver, dsn string, privateFiles ...string) (*App, error) {
	return openLibrary(ctx, false, dir, driver, dsn, privateFiles...)
}

func openLibrary(ctx context.Context, exclusive bool, dir, driver, dsn string, privateFiles ...string) (*App, error) {
	root, e := filepath.Abs(dir)
	if e != nil {
		return nil, e
	}
	root, e = filepath.EvalSymlinks(root)
	if e != nil {
		return nil, e
	}
	var private []os.FileInfo
	var blocked []string
	for _, name := range privateFiles {
		path, err := paths.Private(root, name)
		if err != nil {
			return nil, err
		}
		info, err := os.Stat(path)
		if err != nil {
			return nil, paths.ErrPrivate
		}
		private = append(private, info)
		blocked = append(blocked, path)
	}
	if driver == "sqlite" {
		dsn, e = paths.State(root, dsn)
		if e != nil {
			return nil, e
		}
		files, err := paths.StateFiles(dsn)
		if err != nil {
			return nil, err
		}
		private = append(private, files...)
		if dsn != ":memory:" {
			blocked = append(blocked, dsn)
		}
	}
	lib, e := media.Open(root, private...)
	if e != nil {
		return nil, e
	}
	var owner *os.File
	if exclusive && driver == "sqlite" && dsn != ":memory:" {
		owner, e = openOwner(dsn)
		if e != nil || lockProfile(owner) != nil {
			if owner != nil {
				owner.Close()
			}
			lib.Close()
			return nil, errors.New("SQLite profile busy or unavailable")
		}
	}
	db, e := store.Open(ctx, driver, dsn)
	if e != nil {
		lib.Close()
		if owner != nil {
			owner.Close()
		}
		return nil, e
	}
	a := &App{owner: owner, private: private, blockedPaths: blocked, root: root, writers: map[[2]string]activeClaim{}, Media: lib, db: db, Extensions: extensions.New(), previews: map[string]approval{}}
	if e := a.restoreEditorial(ctx); e != nil {
		a.Close()
		return nil, e
	}
	if e := a.restoreImports(ctx); e != nil {
		a.Close()
		return nil, e
	}
	return a, nil
}
func (a *App) Close() error {
	if a.catalog != nil {
		if host, ok := a.catalog.service.(interface{ Close() }); ok {
			host.Close()
		}
	}
	a.downloads.close()
	err := errors.Join(a.db.Close(), a.Media.Close())
	if a.owner != nil {
		return errors.Join(err, a.owner.Close())
	}
	return err
}

func (a *App) Run(ctx context.Context, user, session string, c wire.Command) (r wire.Reply, e error) {
	if session == "" || user == "" {
		return r, store.ErrInvalid
	}
	account := user
	defer func() { r.Account = account }()
	user = a.principal(user)
	if strings.HasPrefix(c.Op, "family.") {
		return r, a.changeFamily(ctx, account, c)
	}
	shelf := user
	var family *wire.Family
	if c.Target != "" && c.Op != "bookmark.resolve" {
		return r, ErrForbidden
	}
	if c.Shelf != "" || c.Op == "library" || c.Op == "bookmarks" || c.Op == "bookmark.resolve" {
		a.familyMu.RLock()
		defer a.familyMu.RUnlock()
		d, _, err := a.households(ctx)
		if err != nil {
			return r, err
		}
		family = d.view(account)
		if c.Shelf != "" {
			switch c.Op {
			case "library", "add", "collections.edit", "preview", "unlink":
			default:
				return r, ErrForbidden
			}
			if !slices.Contains(family.Members, c.Shelf) {
				return r, ErrForbidden
			}
			shelf = a.principal(c.Shelf)
		}
	}
	switch c.Op {
	case "addons.state", "addons.import", "addons.install", "addons.select", "addons.remove", "addons.rollback":
		return a.webThemes(ctx, user, c)
	case "addons.list", "addons.preview", "addons.package":
		r.AddonData, e = a.Addons.Fetch(ctx, strings.TrimPrefix(c.Op, "addons."), c.Item, c.Revision)
		return r, e
	case "downloads.add", "downloads.list", "downloads.cancel", "downloads.retry", "downloads.clear":
		return a.downloadCommand(ctx, account, user, session, c)
	case "disk.list", "disk.mkdir", "disk.move":
		return a.diskCommand(ctx, account, c)
	case "metadata.set":
		return r, a.editMedia(ctx, account, c)
	case "collections.edit":
		return r, a.editCollections(ctx, user, shelf, c.Collection)
	case "folders.list", "folders.set", "folders.mkdir", "folders.scan":
		return a.folderCommand(ctx, account, c)
	case "sources.favorite":
		return r, a.favoriteLink(ctx, user, c)
	case "sources.set", "sources.search", "artwork.preview", "artwork.import":
		return a.catalogCommand(ctx, account, user, c)
	case "library":
		r, e = a.library(ctx, user, account, shelf)
		r.Shelf = c.Shelf
		r.Family = family
		if e == nil {
			if err := a.providers(ctx, user, &r); err != nil {
				r.SourceWarning = true
			}
			r.DownloadsEnabled = a.downloadsVisible(user, r)
		}
		return r, e
	case "preferences":
		a.mu.Lock()
		defer a.mu.Unlock()
		if err := (settings.Account{Enabled: c.Enabled, Sort: c.Sort}).Validate(); err != nil {
			return r, store.ErrInvalid
		}
		e = a.db.SetPreferences(ctx, user, c.Enabled, c.Sort)
		if e == nil {
			for k, p := range a.previews {
				if p.user == user {
					delete(a.previews, k)
				}
			}
		}
		return r, e
	case "preview", "unlink":
		return a.collection(ctx, user, shelf, session, c)
	}
	item, ok := a.Media.Lookup(c.Item)
	if !ok {
		return r, store.ErrInvalid
	}
	if c.Op == "thumbnail" {
		return a.thumbnail(ctx, item)
	}
	if c.Op == "subtitles.list" || c.Op == "subtitles.select" || c.Op == "claim" || c.Op == "page" || item.Kind == "comic" && (c.Op == "save" || c.Op == "bookmark.put" || c.Op == "bookmark.resolve") {
		if err := reserveMedia(ctx); err != nil {
			return r, err
		}
		defer func() { <-mediaSlots }()
	}
	key := [2]string{user, item.ID}
	peer := sha256.Sum256([]byte(session))
	switch c.Op {
	case "subtitles.list", "subtitles.select":
		choice := c.SubtitleID
		if c.Op == "subtitles.list" {
			choice, e = a.db.Subtitle(ctx, user, item.ID)
			if e != nil {
				return r, e
			}
		}
		if item.Kind != "video" || choice == "" || len(choice) > 32 {
			return r, store.ErrInvalid
		}
		tracks, err := a.Media.Subtitles(ctx, item.ID, choice)
		if err != nil {
			return r, store.ErrInvalid
		}
		if c.Op == "subtitles.select" {
			if tracks.Unavailable && choice != "auto" {
				return r, store.ErrInvalid
			}
			if err := a.db.SetSubtitle(ctx, user, item.ID, choice); err != nil {
				return r, err
			}
		}
		r.Subtitles = tracks
	case "metadata":
		a.publishMu.RLock()
		a.decorate(&item)
		a.publishMu.RUnlock()
		r.Metadata = &item
	case "bookmarks", "bookmark.put", "bookmark.resolve", "bookmark.delete":
		return a.familyBookmarks(ctx, account, user, item, c, family)
	case "claim":
		// A broken page must not displace a working reader. The transaction
		// rechecks the prepared position after media I/O.
		previous, err := a.db.Read(ctx, user, c.Item)
		if err != nil {
			return r, err
		}
		r.Detail, err = a.Media.Detail(item.ID, previous.Position)
		if err != nil {
			return r, err
		}
		a.claimMu.Lock()
		p, err := a.db.ClaimAt(ctx, user, c.Item, previous.Position)
		if err == nil {
			a.writers[key] = activeClaim{peer, p.Epoch}
		}
		a.claimMu.Unlock()
		if err != nil {
			return r, err
		}
		r.Epoch, r.Position = p.Epoch, p.Position
		if (item.Kind == "video" || item.Kind == "audio") && item.DurationMS > 0 {
			r.Position = min(r.Position, item.DurationMS)
		}

	case "page":
		if item.Kind == "video" || item.Kind == "audio" || c.Position < 0 || c.Position >= item.Pages {
			return r, store.ErrInvalid
		}
		r.Detail, e = a.Media.Detail(item.ID, c.Position)
		r.Position = c.Position
	case "save":
		a.claimMu.Lock()
		claim := a.writers[key]
		a.claimMu.Unlock()
		if claim.session != peer || claim.epoch != c.Epoch {
			return r, store.ErrConflict
		}
		if !validProgress(item, c.Position) {
			return r, store.ErrInvalid
		}
		if item.Kind == "comic" && a.Media.CheckPage(item.ID, c.Position) != nil {
			return r, store.ErrInvalid
		}
		_, e = a.db.Save(ctx, user, item.ID, c.Epoch, c.Seq, c.Position)
	case "add":
		_, e = a.db.AddTarget(ctx, shelf, store.CollectionTarget{ID: c.CollectionID, Name: strings.TrimSpace(c.Folder), Create: c.NewCollection}, c.Item, c.Revision)
	default:
		e = store.ErrInvalid
	}
	return r, e
}
func (a *App) library(ctx context.Context, user, account, shelf string) (r wire.Reply, e error) {
	r.Account = user
	r.Enabled, r.Sort, e = a.db.Preferences(ctx, user)
	if e != nil {
		return r, e
	}
	if r.Enabled {
		r.Extension = a.Extensions.View()
	}
	a.publishMu.RLock()
	defer a.publishMu.RUnlock()
	r.Palette = a.Extensions.Theme()
	r.HasAddons = a.Addons != nil
	r.CanManageFolders = a.scan.managers[account]
	r.Destinations = a.destinations(account)
	r.DiskRoots = a.disks(account)
	if len(r.Destinations) > 0 {
		r.FolderRevision = a.scan.revision
	}
	r.Unavailable = a.imports.unavailable
	for _, d := range a.scan.active {
		r.Unavailable += d.missing
	}
	r.CanEditMedia = a.canEditMedia(account)
	names := map[string]string{"": "主资料库"}
	for _, d := range a.scan.active {
		names[a.scope(d)] = d.Path
	}
	r.Items = a.Media.SnapshotAt(names)
	for i := range r.Items {
		a.decorate(&r.Items[i])
		if _, ok := a.visible[r.Items[i].ID]; ok {
			r.Items[i].Unsorted = false
		}
		if _, ok := a.editorial[r.Items[i].ID]; ok {
			r.Items[i].Unsorted = false
		}
	}
	boundMetadata(r.Items)
	if err := a.resumePositions(ctx, user, r.Items); err != nil {
		return r, err
	}
	rows, links, err := a.loadCollections(ctx, shelf, &r)
	if err != nil {
		return r, err
	}
	titles := projectLinks(rows, links, &r)
	for _, edge := range rows {
		if item, ok := a.Media.Lookup(edge.Item); ok || titles[edge.Item] != "" {
			if ok {
				titles[edge.Item] = item.Title
			}
			r.Memberships = append(r.Memberships, wire.Membership(edge))
		} else {
			r.InactiveMemberships = append(r.InactiveMemberships, wire.Membership(edge))
		}
	}
	if r.Sort == "title" {
		sort.SliceStable(r.Memberships, func(i, j int) bool {
			return titles[r.Memberships[i].Item] < titles[r.Memberships[j].Item]
		})
	}
	return r, nil
}

// Only decorate the per-request projection. Never share positions via Media.
func (a *App) resumePositions(ctx context.Context, user string, items []wire.Item) error {
	index := make(map[string]int, len(items))
	for i := range items {
		if items[i].Kind != "image" {
			index[items[i].ID] = i
		}
	}
	if len(index) == 0 {
		return nil
	}
	return a.db.VisitPositions(ctx, user, func(id string, pos int64) {
		if i, ok := index[id]; ok && validProgress(items[i], pos) {
			items[i].Resume = pos
		}
	})
}

// Confirmations are short-lived and scoped to the current session and activation.
func (a *App) collection(ctx context.Context, user, shelf, session string, c wire.Command) (r wire.Reply, e error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	enabled, _, err := a.db.Preferences(ctx, user)
	if err != nil {
		return r, err
	}
	if !enabled {
		return r, store.ErrConflict
	}
	now := time.Now()
	count := 0
	for id, p := range a.previews {
		if now.After(p.expires) || c.Op == "preview" && p.user == user && p.edge == c.Edge && p.session == session {
			delete(a.previews, id)
		} else if p.user == user {
			count++
		}
	}
	e = a.Extensions.WithRevision(c.Revision, func() error {
		if c.Op == "unlink" {
			p, ok := a.previews[c.Preview]
			if !ok || p.user != user || p.shelf != shelf || p.session != session || p.edge != c.Edge || p.revision != c.Revision {
				return store.ErrConflict
			}
			delete(a.previews, c.Preview)
			return a.db.Unlink(ctx, shelf, c.Edge)
		}
		rows, err := a.db.List(ctx, shelf)
		if err != nil {
			return err
		}
		for _, row := range rows {
			if row.ID == c.Edge {
				if count >= 16 || len(a.previews) >= 512 {
					return store.ErrConflict
				}
				r.Preview = rand.Text()
				a.previews[r.Preview] = approval{user, shelf, session, row.ID, c.Revision, now.Add(time.Minute)}
				return nil
			}
		}
		return store.ErrConflict
	})
	if errors.Is(e, extensions.ErrStale) {
		e = store.ErrConflict
	}
	return r, e
}

// Limit inline descriptions. The client can retrieve the full record on demand.
func boundMetadata(items []wire.Item) {
	budget := 1 << 20
	for i := range items {
		it := &items[i]
		size := len(it.Author) + len(it.Alias) + len(it.Tags) + len(it.Summary)
		if size <= budget {
			budget -= size
			continue
		}
		it.Deferred = true
		it.Author, it.Alias, it.Tags, it.Summary = "", "", "", ""
	}
}
