package app

import (
	"context"
	"slices"
	"strings"
	"sync"
	"unicode"
	"unicode/utf8"

	"github.com/aki-colt/lightstack/internal/store"
	"github.com/aki-colt/lightstack/internal/wire"
)

type Searcher interface {
	Search(context.Context, string, string, string, int) wire.SourceResult
}

type catalog struct {
	service Searcher
	offered []wire.Provider
	mu      sync.Mutex
	active  map[*search]struct{}
}
type search struct {
	importing bool
	user      string
	cancel    context.CancelFunc
}

// ConfigureSources is startup-only. A missing operator grant disables the catalog.
func (a *App) ConfigureSources(ids []string, service Searcher) error {
	if len(ids) > 0 && service == nil {
		return store.ErrInvalid
	}
	labels := map[string]string{"openlibrary": "Open Library", "crossref": "Crossref", "artic": "芝加哥艺术博物馆"}
	var offered []wire.Provider
	for _, id := range ids {
		if labels[id] == "" {
			return store.ErrInvalid
		}
		offered = append(offered, wire.Provider{ID: id, Label: labels[id]})
		delete(labels, id)
	}
	a.catalog = &catalog{service: service, offered: offered, active: map[*search]struct{}{}}
	return nil
}

func (a *App) providers(ctx context.Context, user string, r *wire.Reply) error {
	if a.catalog == nil || len(a.catalog.offered) == 0 {
		return nil
	}
	title := a.Extensions.Discovery()
	if title == "" {
		return nil
	}
	ids, revision, e := a.db.SourceSelection(ctx, user)
	if e != nil {
		if e != store.ErrInvalid || revision == "" {
			return e
		}
		r.SourceWarning = true
	}
	_, r.CatalogFavoritesEnabled = a.catalog.service.(resultCache)
	r.DiscoveryTitle = title
	r.SourceRevision = revision
	r.Providers = slices.Clone(a.catalog.offered)
	for i, p := range r.Providers {
		r.Providers[i].Enabled = slices.Contains(ids, p.ID)
	}
	return nil
}

func validSearch(query string, page int) bool {
	return query != "" && utf8.ValidString(query) && utf8.RuneCountInString(query) <= 120 &&
		strings.IndexFunc(query, unicode.IsControl) < 0 && page >= 1 && page <= 10
}

func (a *App) catalogCommand(ctx context.Context, account, user string, c wire.Command) (wire.Reply, error) {
	var r wire.Reply
	host := a.catalog
	if host == nil || len(host.offered) == 0 || len(c.Sources) > len(host.offered) || a.Extensions.Discovery() == "" {
		return r, store.ErrInvalid
	}
	set := c.Op == "sources.set"
	requested := map[string]bool{}
	for _, id := range c.Sources {
		if requested[id] {
			return r, store.ErrInvalid
		}
		requested[id] = true
	}
	ctx, stop := context.WithCancel(ctx)
	defer stop()
	work := &search{user: user, cancel: stop, importing: c.Op == "artwork.import"}
	ids, e := a.selectProviders(ctx, work, c, requested)
	if e != nil || set {
		return r, e
	}
	defer func() { host.mu.Lock(); delete(host.active, work); host.mu.Unlock() }()
	query := strings.TrimSpace(c.Query)
	if !validSearch(query, c.Page) {
		return r, store.ErrInvalid
	}
	if c.Op == "artwork.preview" || c.Op == "artwork.import" {
		if len(c.Sources) != 1 || len(ids) != 1 || ids[0] != "artic" {
			return r, store.ErrInvalid
		}
		return a.artwork(ctx, account, user, query, c)
	}
	var group sync.WaitGroup
	r.Results = make([]wire.SourceResult, len(ids))
	for i, id := range ids {
		group.Go(func() { r.Results[i] = host.service.Search(ctx, user, id, query, c.Page) })
	}
	group.Wait()
	if ctx.Err() != nil {
		return wire.Reply{}, store.ErrConflict
	}
	return r, nil
}

// Serialize only grants and admission. Never hold the lock over a provider call.
func (a *App) selectProviders(ctx context.Context, work *search, c wire.Command, requested map[string]bool) ([]string, error) {
	host := a.catalog
	host.mu.Lock()
	defer host.mu.Unlock()
	var view wire.Reply
	if e := a.providers(ctx, work.user, &view); e != nil {
		return nil, e
	}
	if len(view.Providers) == 0 {
		return nil, store.ErrInvalid
	}
	set := c.Op == "sources.set"
	var ids []string
	for _, p := range view.Providers {
		if requested[p.ID] && (set || p.Enabled) || !set && len(requested) == 0 && p.Enabled {
			ids = append(ids, p.ID)
		}
	}
	if len(requested) > 0 && len(ids) != len(requested) {
		return nil, store.ErrInvalid
	}
	if set {
		if e := a.db.SetSourceSelection(ctx, work.user, c.Revision, ids); e != nil {
			return nil, e
		}
		keepImports := slices.Contains(ids, "artic")
		if !keepImports {
			a.downloads.cancel(work.user, "")
		}
		for job := range host.active {
			if job.user == work.user && !(job.importing && keepImports) {
				job.cancel()
			}
		}
		return nil, nil
	}
	if len(ids) == 0 {
		return nil, store.ErrInvalid
	}
	host.active[work] = struct{}{}
	return ids, nil
}
