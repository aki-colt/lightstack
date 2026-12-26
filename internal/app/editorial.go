package app

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"github.com/aki-colt/lightstack/internal/store"
	"github.com/aki-colt/lightstack/internal/wire"
)

func (a *App) canEditMedia(account string) bool {
	return a.scan.managers[account] || a.imports.writers[account]
}

func (a *App) decorate(it *wire.Item) {
	it.MetadataRevision = it.ID
	if v, ok := a.visible[it.ID]; ok {
		it.Title, it.Author, it.Tags, it.Summary, it.Alias, it.Year = v.Title, v.Author, v.Tags, v.Summary, v.Alias, v.Year
	}
	if e, ok := a.editorial[it.ID]; ok {
		if e.MetadataRevision != "" {
			it.MetadataRevision = e.MetadataRevision
		}
		if e.Title != "" {
			it.Title = e.Title
		}
		if e.Year != 0 || e.MetadataRevision != "" {
			it.Year = e.Year
		}
		it.Author, it.Alias, it.Tags, it.Summary = e.Author, e.Alias, e.Tags, e.Summary
	}
}
func (a *App) editMedia(ctx context.Context, account string, c wire.Command) error {
	if !a.canEditMedia(account) {
		return ErrForbidden
	}
	u := c.Upload
	fields := wire.Upload{Count: 1, Operation: rand.Text(), Title: u.Title, Author: u.Author, Year: u.Year, Tags: u.Tags, Alias: u.Alias, Summary: u.Summary}
	if !cleanUpload(&fields) || fields.Title == "" {
		return store.ErrInvalid
	}
	a.publishMu.Lock()
	defer a.publishMu.Unlock()
	it, ok := a.Media.Lookup(c.Item)
	if !ok {
		return store.ErrConflict
	}
	a.decorate(&it)
	if it.MetadataRevision != c.Revision {
		return store.ErrConflict
	}
	next := wire.Item{ID: it.ID, Title: fields.Title, Author: fields.Author, Year: fields.Year, Tags: fields.Tags, Alias: fields.Alias, Summary: fields.Summary, MetadataRevision: rand.Text()}
	b, e := json.Marshal(next)
	if e != nil {
		return e
	}
	if e = a.db.ReplaceEditorial(ctx, a.principal(""), it.ID, a.editorialRaw[it.ID], string(b)); e != nil {
		return e
	}
	a.editorial[it.ID] = next
	a.editorialRaw[it.ID] = string(b)
	return nil
}
