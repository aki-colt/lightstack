// Package app owns the library use cases shared by HTTP and local clients.
package app

import (
	"context"
	"crypto/rand"
	"errors"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/aki-colt/lightstack/internal/extensions"
	"github.com/aki-colt/lightstack/internal/extensions/settings"
	"github.com/aki-colt/lightstack/internal/media"
	"github.com/aki-colt/lightstack/internal/store"
	"github.com/aki-colt/lightstack/internal/wire"
)

type approval struct {
	user, session, edge, revision string
	expires                       time.Time
}
type App struct {
	Media      *media.Library
	Extensions *extensions.Host
	db         *store.Store
	mu         sync.Mutex
	previews   map[string]approval
}

func Open(ctx context.Context, dir, driver, dsn string) (*App, error) {
	lib, e := media.Open(dir)
	if e != nil {
		return nil, e
	}
	db, e := store.Open(ctx, driver, dsn)
	if e != nil {
		lib.Close()
		return nil, e
	}
	return &App{Media: lib, db: db, Extensions: extensions.New(), previews: map[string]approval{}}, nil
}
func (a *App) Close() error { return errors.Join(a.db.Close(), a.Media.Close()) }

func (a *App) Run(ctx context.Context, user, session string, c wire.Command) (r wire.Reply, e error) {
	if session == "" || user == "" {
		return r, store.ErrInvalid
	}
	r.Account = user
	switch c.Op {
	case "library":
		return a.library(ctx, user)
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
		return a.collection(ctx, user, session, c)
	}
	item, ok := a.Media.Lookup(c.Item)
	if !ok {
		return r, store.ErrInvalid
	}
	switch c.Op {
	case "claim":
		p, err := a.db.Claim(ctx, user, c.Item)
		if err != nil {
			return r, err
		}
		r.Epoch, r.Position = p.Epoch, p.Position
		r.Detail, e = a.Media.Detail(item.ID, p.Position)
	case "page":
		if item.Kind != "book" {
			return r, store.ErrInvalid
		}
		r.Detail, e = a.Media.Detail(item.ID, c.Position)
		r.Position = c.Position
	case "save":
		if c.Position < 0 || item.Kind == "book" && c.Position >= item.Pages || item.Kind == "video" && c.Position > 7*24*3600*1000 {
			return r, store.ErrInvalid
		}
		_, e = a.db.Save(ctx, user, item.ID, c.Epoch, c.Seq, c.Position)
	case "add":
		if strings.TrimSpace(c.Folder) == "" || len(c.Folder) > 96 {
			return r, store.ErrInvalid
		}
		_, e = a.db.Add(ctx, user, strings.TrimSpace(c.Folder), c.Item)
	default:
		e = store.ErrInvalid
	}
	return r, e
}
func (a *App) library(ctx context.Context, user string) (r wire.Reply, e error) {
	r.Account = user
	r.Enabled, r.Sort, e = a.db.Preferences(ctx, user)
	if e != nil {
		return r, e
	}
	if r.Enabled {
		r.Extension = a.Extensions.View()
	}
	r.Items = a.Media.Items
	rows, err := a.db.List(ctx, user)
	if err != nil {
		return r, err
	}
	for _, edge := range rows {
		r.Memberships = append(r.Memberships, wire.Membership(edge))
	}
	if r.Sort == "title" {
		sort.SliceStable(r.Memberships, func(i, j int) bool {
			left, _ := a.Media.Lookup(r.Memberships[i].Item)
			right, _ := a.Media.Lookup(r.Memberships[j].Item)
			return left.Title < right.Title
		})
	}
	return r, nil
}

// Confirmations are short-lived and scoped to the current session and activation.
func (a *App) collection(ctx context.Context, user, session string, c wire.Command) (r wire.Reply, e error) {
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
	for id, p := range a.previews {
		if now.After(p.expires) {
			delete(a.previews, id)
		}
	}
	e = a.Extensions.WithRevision(c.Revision, func() error {
		if c.Op == "unlink" {
			p, ok := a.previews[c.Preview]
			if !ok || p.user != user || p.session != session || p.edge != c.Edge || p.revision != c.Revision {
				return store.ErrConflict
			}
			delete(a.previews, c.Preview)
			return a.db.Unlink(ctx, user, c.Edge)
		}
		rows, err := a.db.List(ctx, user)
		if err != nil {
			return err
		}
		for _, row := range rows {
			if row.ID == c.Edge {
				if _, ok := a.Media.Lookup(row.Item); !ok || len(a.previews) >= 512 {
					return store.ErrConflict
				}
				r.Preview = rand.Text()
				a.previews[r.Preview] = approval{user, session, row.ID, c.Revision, now.Add(time.Minute)}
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
