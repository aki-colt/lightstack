package app

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"slices"
	"sort"
	"strings"

	"github.com/aki-colt/lightstack/internal/store"
	"github.com/aki-colt/lightstack/internal/wire"
)

// A peer bookmark is a read-only destination. Resolving it checks current
// membership and revision; subsequent playback still belongs to the viewer.
func (a *App) familyBookmarks(ctx context.Context, account, user string, item wire.Item, c wire.Command, f *wire.Family) (wire.Reply, error) {
	if c.Op == "bookmark.resolve" && c.Target != "" {
		if !slices.Contains(f.Members, c.Target) {
			return wire.Reply{}, ErrForbidden
		}
		user = a.principal(c.Target)
	}
	r, e := a.bookmarks(ctx, user, item, c)
	if e != nil || c.Op != "bookmarks" {
		return r, e
	}
	for _, author := range f.Members {
		if author == account {
			continue
		}
		marks, err := a.db.Bookmarks(ctx, a.principal(author), item.ID)
		if err != nil {
			return wire.Reply{}, err
		}
		for _, m := range marks {
			r.FamilyMarks = append(r.FamilyMarks, wire.FamilyMark{Author: author, Mark: wire.Bookmark(m)})
		}
	}
	return r, nil
}

type household struct {
	Members []string
	Pending []wire.Invitation
}
type households map[string]*household

func (a *App) households(ctx context.Context) (households, string, error) {
	raw, rev, err := a.db.FamilyState(ctx, a.principal(""))
	if err != nil {
		return nil, "", err
	}
	var d households
	if err = json.Unmarshal([]byte(raw), &d); err != nil || d == nil {
		return nil, "", store.ErrInvalid
	}
	return d, rev, nil
}

func (d households) owner(user string) string {
	for owner, h := range d {
		if slices.Contains(h.Members, user) {
			return owner
		}
	}
	return ""
}
func (d households) view(user string) *wire.Family {
	f := &wire.Family{Owner: d.owner(user)}
	if h := d[f.Owner]; h != nil {
		f.Members = h.Members
		if user == f.Owner {
			f.Outgoing = h.Pending
		}
	} else {
		for _, h := range d {
			for _, inv := range h.Pending {
				if inv.To == user {
					f.Incoming = append(f.Incoming, inv)
				}
			}
		}
		sort.Slice(f.Incoming, func(i, j int) bool { return f.Incoming[i].From < f.Incoming[j].From })
	}
	return f
}

func (d households) withdraw(user string) {
	for _, h := range d {
		h.Pending = slices.DeleteFunc(h.Pending, func(v wire.Invitation) bool { return v.To == user })
	}
}

func (d households) change(user string, c wire.Command) error {
	owner := d.owner(user)
	h := d[owner]
	target := c.Target
	switch c.Op {
	case "family.create":
		if owner != "" {
			return store.ErrConflict
		}
		d.withdraw(user)
		d[user] = &household{Members: []string{user}}
	case "family.invite":
		if owner != user {
			return ErrForbidden
		}
		if strings.TrimSpace(target) == "" || len(target) > 64 || d.owner(target) != "" || len(h.Pending)+len(h.Members) >= 16 {
			return store.ErrInvalid
		}
		for _, i := range h.Pending {
			if i.To == target {
				return store.ErrConflict
			}
		}
		h.Pending = append(h.Pending, wire.Invitation{ID: rand.Text(), From: user, To: target})
	case "family.accept", "family.decline", "family.cancel":
		for _, home := range d {
			for i, inv := range home.Pending {
				if inv.ID != c.Invitation {
					continue
				}
				if c.Op == "family.cancel" {
					if user != inv.From {
						return ErrForbidden
					}
				} else if inv.To != user || owner != "" {
					return ErrForbidden
				}
				if c.Op == "family.accept" {
					home.Members = append(home.Members, user)
					d.withdraw(user)
				} else {
					home.Pending = slices.Delete(home.Pending, i, i+1)
				}
				return nil
			}
		}
		return store.ErrConflict
	case "family.remove", "family.leave":
		if c.Op == "family.leave" {
			target = user
		} else if owner != user {
			return ErrForbidden
		}
		if owner == "" || target == owner || !slices.Contains(h.Members, target) {
			return ErrForbidden
		}
		h.Members = slices.DeleteFunc(h.Members, func(name string) bool { return name == target })
	case "family.disband":
		if user != owner {
			return ErrForbidden
		}
		delete(d, owner)
	default:
		return store.ErrInvalid
	}
	return nil
}

func (a *App) changeFamily(ctx context.Context, user string, c wire.Command) error {
	a.familyMu.Lock()
	defer a.familyMu.Unlock()
	d, rev, e := a.households(ctx)
	if e != nil {
		return e
	}
	if e = d.change(user, c); e != nil {
		return e
	}
	raw, e := json.Marshal(d)
	if e != nil {
		return e
	}
	if e = a.db.SaveFamilyState(ctx, a.principal(""), string(raw), rev); e != nil {
		return e
	}
	a.mu.Lock()
	clear(a.previews)
	a.mu.Unlock()
	return nil
}
