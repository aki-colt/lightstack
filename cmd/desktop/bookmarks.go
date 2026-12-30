package main

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/aki-colt/lightstack/internal/picture"
	"github.com/aki-colt/lightstack/internal/wire"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func locationLabel(kind string, position int64) string {
	if kind == "video" || kind == "audio" {
		return timestamp(position)
	}
	return fmt.Sprintf(tr("bookmarks.pageD"), position+1)
}
func (q *progress) canMark() bool {
	return !q.closed && !q.returning && q.failed == nil && q.seeking == nil
}

func (q *progress) mayJump(previous uint64) bool { return q.canMark() && previous == q.navigation }

func pageBitmap(r wire.Reply) (*ui.Bitmap, error) {
	if !picture.Valid(r.Picture) {
		return nil, errors.New(tr("bookmarks.couldNotReadThisComicPage"))
	}
	return ui.DecodeBitmap(r.Picture)
}

// The editor takes a snapshot of the displayed position. A later page change
// or a slow reply must never move a mark while the user is typing its name.
func (x *screen) titleAndMarks(q *progress, back func(), capture func() (int64, bool), jump func(int64) bool) func() {
	feedback := ui.NewSignal("")
	mode := ui.NewSignal("")
	name, desc := ui.NewSignal(""), ui.NewSignal("")
	var selection wire.Bookmark
	var operation string
	var rows []wire.Bookmark
	var peers []wire.FamilyMark
	kind := x.current.Kind
	open := func(m wire.Bookmark) {
		feedback.Set("")
		selection = m
		operation = ""
		if m.ID == "" {
			operation = rand.Text()
		}
		name.Set(m.Name)
		desc.Set(m.Description)
		mode.Set("edit")
	}
	send := func(op string, b wire.Bookmark, author string, done func(wire.Reply)) {
		cmd := wire.Command{Op: op, Item: q.item, Bookmark: b, Target: author}
		if op == "bookmark.put" {
			cmd.Operation = operation
		}
		feedback.Set("")
		x.withFeedback(func() (wire.Reply, error) { return x.api.Run(context.Background(), cmd) }, func(r wire.Reply) {
			if !q.closed {
				done(r)
			}
		}, func(err error) {
			if !q.closed {
				feedback.Set(err.Error())
			}
		})
	}
	list := func() {
		send("bookmarks", wire.Bookmark{}, "", func(r wire.Reply) { rows = r.Bookmarks; peers = r.FamilyMarks; mode.Set("list") })
	}
	closePanel := func() { mode.Set(""); feedback.Set(""); name.Set(""); desc.Set("") }
	blocked := func() bool {
		if x.busy {
			return true
		}
		if mode.Peek() == "edit" {
			feedback.Set(tr("bookmarks.saveOrCancelTheCurrentBookmark"))
			return true
		}
		return false
	}
	leave := func() {
		if !blocked() {
			back()
		}
	}
	ui.Dynamic(func() {
		if x.cinema != nil && x.cinema.Get() && mode.Get() == "" {
			return
		}
		line(func() {
			button(tr("common.back"), leave)
			x.heading(x.current.Title)
			ui.Box().Style(s.Grow(1))
			button(tr("bookmarks.addBookmark"), func() {
				if blocked() {
					return
				}
				if !q.canMark() {
					feedback.Set(tr("bookmarks.waitingForTheCurrentPosition"))
					return
				}
				at, ok := capture()
				if !ok {
					feedback.Set(tr("bookmarks.pageOrPlaybackPositionUnavailable"))
					return
				}
				open(wire.Bookmark{Position: at})
			})
			button(tr("bookmarks.title"), func() {
				if !blocked() {
					if mode.Peek() == "list" {
						closePanel()
					} else {
						list()
					}
				}
			})
		})
	})
	ui.Dynamic(func() {
		if msg := feedback.Get(); msg != "" {
			note(msg)
		}
	})
	ui.Dynamic(func() {
		if mode.Get() == "" {
			return
		}
		styled(ui.Column().Style(full, s.Padding(14), s.Gap(10), s.Background(surface)), "form", "").Children(func() {
			switch mode.Get() {
			case "edit":
				note(locationLabel(kind, selection.Position) + tr("bookmarks.nameUpTo80CharactersDescription"))
				textField(name).Label(tr("bookmarks.bookmarkName")).Placeholder(tr("bookmarks.bookmarkName")).Style(full)
				textArea(desc).Label(tr("bookmarks.bookmarkDescription")).Placeholder(tr("bookmarks.descriptionOptional")).Style(full, s.Height(68))
				line(func() {
					primary(tr("bookmarks.saveBookmark"), func() {
						b := selection
						b.Name = strings.TrimSpace(name.Peek())
						b.Description = strings.TrimSpace(desc.Peek())
						if b.Name == "" || utf8.RuneCountInString(b.Name) > 80 || utf8.RuneCountInString(b.Description) > 500 {
							feedback.Set(tr("bookmarks.checkTheNameAndDescriptionLengths"))
							return
						}
						send("bookmark.put", b, "", func(wire.Reply) { closePanel(); x.notice.Set(tr("bookmarks.bookmarkSaved")) })
					})
					button(tr("common.cancel"), func() {
						if !x.busy {
							closePanel()
						}
					})
				})
			case "delete":
				note(tr("bookmarks.deleteBookmark") + selection.Name + tr("bookmarks.thisKeepsYourProgressAndThe"))
				line(func() {
					button(tr("common.cancel"), func() {
						if !x.busy {
							mode.Set("list")
						}
					})
					button(tr("bookmarks.confirmDeletion"), func() { send("bookmark.delete", selection, "", func(wire.Reply) { list() }) })
				})
			case "list":
				if len(rows) == 0 && len(peers) == 0 {
					note(tr("bookmarks.noBookmarksYetChooseAddBookmark"))
				}
				render := func(m wire.Bookmark, author string) {
					line(func() {
						note(locationLabel(kind, m.Position))
						ui.Text(m.Name).Style(s.Grow(1), s.FontSize(16), s.TextColor(ink), s.MaxLines(2))
						button(tr("bookmarks.jump"), func() {
							if !q.canMark() {
								return
							}
							version := q.navigation
							send("bookmark.resolve", m, author, func(r wire.Reply) {
								if q.mayJump(version) && jump(r.Bookmark.Position) {
									closePanel()
								} else {
									feedback.Set(tr("bookmarks.waitForThePlayerOrPage"))
								}
							})
						})
						if author != "" {
							return
						}
						button(tr("bookmarks.edit"), func() {
							if !x.busy {
								open(m)
							}
						})
						button(tr("bookmarks.delete"), func() {
							if !x.busy {
								selection = m
								mode.Set("delete")
							}
						})
					})
					if m.Description != "" {
						note(m.Description)
					}
				}
				if len(peers) > 0 && len(rows) > 0 {
					note(tr("bookmarks.mine"))
				}
				for _, m := range rows {
					render(m, "")
				}
				author := ""
				for _, peer := range peers {
					if author != peer.Author {
						author = peer.Author
						note(tr("bookmarks.family") + author)
					}
					render(peer.Mark, peer.Author)
				}

			}
		})
	})
	return leave
}
