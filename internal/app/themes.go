package app

import (
	"context"
	"github.com/aki-colt/lightstack/internal/addons"
	"github.com/aki-colt/lightstack/internal/store"
	"github.com/aki-colt/lightstack/internal/wire"
)

// Only the authenticated principal owns a web theme set, never a shared shelf.
func (a *App) webThemes(ctx context.Context, user string, c wire.Command) (r wire.Reply, err error) {
	raw, rev, err := a.db.WebThemes(ctx, user)
	if err != nil {
		return r, err
	}
	if c.Op == "addons.state" {
		return wire.Reply{AddonData: []byte(raw), ThemeRevision: rev}, nil
	}
	if c.Stamp != rev {
		return r, store.ErrConflict
	}
	select {
	case themeSlots <- struct{}{}:
		defer func() { <-themeSlots }()
	default:
		return r, ErrBusy
	}
	s, err := addons.ParseState(raw)
	if err != nil {
		return r, err
	}
	switch c.Op {
	case "addons.install":
		s, err = a.Addons.Install(ctx, s, c.Item, c.Revision)
		if err == nil && c.Enabled {
			s.Active = c.Item
		}
	case "addons.import":
		s, err = s.Import(c.ThemeZIP)
	case "addons.select":
		if c.Item != "" && s.Find(c.Item) == nil {
			return r, store.ErrInvalid
		}
		s.Active = c.Item
	case "addons.remove":
		if s.Find(c.Item) == nil {
			return r, store.ErrInvalid
		}
		s = s.Remove(c.Item)
	case "addons.rollback":
		if s.Previous == nil || s.Previous.ID != c.Item {
			return r, store.ErrInvalid
		}
		s = s.Rollback(c.Item)
	default:
		return r, store.ErrInvalid
	}
	if err != nil {
		return r, store.ErrInvalid
	}
	raw, err = s.Encode()
	if err != nil {
		return r, store.ErrInvalid
	}
	rev, err = a.db.SaveWebThemes(ctx, user, raw, rev)
	if err != nil {
		return r, err
	}
	return wire.Reply{AddonData: []byte(raw), ThemeRevision: rev}, nil
}

// Network waits for theme installation must never occupy the media reader pool.
var themeSlots = make(chan struct{}, 2)
