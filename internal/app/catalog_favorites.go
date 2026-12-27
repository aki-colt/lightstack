package app

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"unicode"

	"github.com/aki-colt/lightstack/internal/cataloglink"
	"github.com/aki-colt/lightstack/internal/store"
	"github.com/aki-colt/lightstack/internal/wire"
)

type resultCache interface {
	CachedHit(user, id, query string, page, index int) (wire.Hit, bool)
}

func linkID(address string) string { return fmt.Sprintf("link:%x", sha256.Sum256([]byte(address))) }

// A client supplies the URL only as a precondition on the cached selection.
func (a *App) favoriteLink(ctx context.Context, user string, c wire.Command) error {
	folder := strings.TrimSpace(c.Folder)
	query := strings.TrimSpace(c.Query)
	if a.catalog == nil || len(c.Sources) != 1 || (folder == "" && c.CollectionID == "") || len(folder) > 96 || strings.IndexFunc(folder, unicode.IsControl) >= 0 || !validSearch(query, c.Page) || !cataloglink.Valid(c.Item) {
		return store.ErrInvalid
	}
	cache, ok := a.catalog.service.(resultCache)
	if !ok {
		return store.ErrInvalid
	}
	a.catalog.mu.Lock()
	defer a.catalog.mu.Unlock()
	var view wire.Reply
	if err := a.providers(ctx, user, &view); err != nil {
		return err
	}
	id := c.Sources[0]
	if !slices.ContainsFunc(view.Providers, func(p wire.Provider) bool { return p.ID == id && p.Enabled }) {
		return store.ErrInvalid
	}
	h, ok := cache.CachedHit(user, id, query, c.Page, c.HitIndex)
	if !ok || h.URL != c.Item || strings.TrimSpace(h.Title) == "" {
		return store.ErrInvalid
	}
	h.ImageID = ""
	data, err := json.Marshal(h)
	if err != nil || len(data) > 4096 {
		return store.ErrInvalid
	}
	return a.db.AddLinkTarget(ctx, user, store.CollectionTarget{ID: c.CollectionID, Name: folder, Create: c.NewCollection}, linkID(h.URL), string(data))
}

func projectLinks(rows []store.Membership, links map[string]string, r *wire.Reply) map[string]string {
	titles := make(map[string]string)
	for _, edge := range rows {
		data, ok := links[edge.Item]
		if !ok || titles[edge.Item] != "" {
			continue
		}
		var hit wire.Hit
		if len(data) > 4096 || json.Unmarshal([]byte(data), &hit) != nil || hit.Title == "" || !cataloglink.Valid(hit.URL) || linkID(hit.URL) != edge.Item {
			continue
		}
		titles[edge.Item] = hit.Title
		r.Links = append(r.Links, wire.Item{ID: edge.Item, Kind: "online", ExternalURL: hit.URL, Title: hit.Title, Author: hit.Author, Year: hit.Year, Tags: hit.Tags})
	}
	return titles
}
