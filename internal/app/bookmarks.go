package app

import (
	"context"

	"github.com/aki-colt/lightstack/internal/store"
	"github.com/aki-colt/lightstack/internal/wire"
)

func validMark(item wire.Item, at int64) bool {
	if item.Kind == "image" {
		return false
	}
	if item.Kind == "video" || item.Kind == "audio" {
		return at >= 0 && item.DurationMS > 0 && at <= item.DurationMS
	}
	return at >= 0 && at < item.Pages
}

func (a *App) bookmarks(ctx context.Context, user string, item wire.Item, c wire.Command) (out wire.Reply, err error) {
	b := c.Bookmark
	if c.Op == "bookmark.delete" {
		return out, a.db.DeleteBookmark(ctx, user, item.ID, b.ID, b.Revision)
	}
	if c.Op == "bookmark.put" || c.Op == "bookmark.resolve" {
		f, e := a.Media.File(item.ID)
		if e != nil {
			return out, store.ErrConflict
		}
		f.Close()
	}
	if c.Op == "bookmark.put" {
		if b.ID == "" && !validMark(item, b.Position) {
			return out, store.ErrInvalid
		}
		if b.ID == "" && item.Kind == "comic" && a.Media.CheckPage(item.ID, b.Position) != nil {
			return out, store.ErrInvalid
		}
		var saved store.Bookmark
		var e error
		if c.Operation != "" {
			saved, e = a.db.CreateBookmarkOnce(ctx, user, item.ID, c.Operation, store.Bookmark(b))
		} else {
			saved, e = a.db.PutBookmark(ctx, user, item.ID, store.Bookmark(b))
		}
		out.Bookmark = wire.Bookmark(saved)
		return out, e
	}
	rows, e := a.db.Bookmarks(ctx, user, item.ID)
	if e != nil {
		return out, e
	}
	for _, row := range rows {
		if c.Op == "bookmark.resolve" {
			if row.ID == b.ID && row.Revision == b.Revision && validMark(item, row.Position) {
				if item.Kind == "comic" && a.Media.CheckPage(item.ID, row.Position) != nil {
					return out, store.ErrConflict
				}
				out.Bookmark = wire.Bookmark(row)
				return out, nil
			}
			continue
		}
		out.Bookmarks = append(out.Bookmarks, wire.Bookmark(row))
	}
	if c.Op == "bookmark.resolve" {
		return out, store.ErrConflict
	}
	return out, nil
}
