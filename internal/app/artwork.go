package app

import (
	"bytes"
	"context"
	"io"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/aki-colt/lightstack/internal/store"
	"github.com/aki-colt/lightstack/internal/wire"
)

type artworkSource interface {
	Artwork(context.Context, string, string, int, int, string) (wire.Hit, []byte, error)
}

func (a *App) prepareArtwork(account string, c wire.Command) (artworkSource, wire.Upload, error) {
	provider, ok := a.catalog.service.(artworkSource)
	if !ok || c.HitIndex < 0 || c.HitIndex >= 10 || c.ImageID == "" || len(c.ImageID) > 64 {
		return nil, wire.Upload{}, store.ErrInvalid
	}
	m := wire.Upload{FolderRevision: c.FolderRevision, Operation: c.Operation, Destination: c.Destination, Count: 1}
	if c.Op == "artwork.import" {
		a.publishMu.RLock()
		defer a.publishMu.RUnlock()
		allowed := a.destinations(account)
		if len(allowed) == 0 {
			return nil, m, ErrForbidden
		}
		if c.CollectionID != "" {
			if c.Folder != "" {
				return nil, m, store.ErrInvalid
			}
			m.CollectionIDs = []string{c.CollectionID}
		} else if strings.TrimSpace(c.Folder) != "" {
			m.Folders = []string{c.Folder}
		}
		if !slices.Contains(allowed, c.Destination) || !cleanUpload(&m) {
			return nil, m, store.ErrInvalid
		}
		if _, fixed := a.imports.targets[c.Destination]; !fixed && m.FolderRevision != a.scan.revision {
			return nil, m, store.ErrConflict
		}
	}
	return provider, m, nil
}

func (a *App) artwork(ctx context.Context, account, user, query string, c wire.Command) (wire.Reply, error) {
	var r wire.Reply
	provider, m, err := a.prepareArtwork(account, c)
	if err != nil {
		return r, err
	}
	hit, b, err := provider.Artwork(ctx, user, query, c.Page, c.HitIndex, c.ImageID)
	if err != nil {
		return r, err
	}
	if ctx.Err() != nil || hit.ImageID != c.ImageID {
		return r, store.ErrConflict
	}
	if c.Op == "artwork.preview" {
		r.Picture = b
		return r, nil
	}
	// Only trusted search metadata reaches the shared upload validator.
	title := hit.Title
	for len(title) > 240 {
		_, size := utf8.DecodeLastRuneInString(title)
		title = title[:len(title)-size]
	}
	m.Title, m.Year, m.Author, m.Tags = title, hit.Year, hit.Author, hit.Tags
	m.Summary = strings.Join([]string{hit.Title, "Art Institute of Chicago", hit.URL}, "\n")
	used := false
	item, e := a.Import(ctx, account, m, func() (string, io.Reader, error) {
		if used {
			return "", nil, io.EOF
		}
		used = true
		return "artwork.jpg", bytes.NewReader(b), nil
	})
	if e != nil {
		return r, e
	}
	r.Imported = &item
	return r, nil
}
