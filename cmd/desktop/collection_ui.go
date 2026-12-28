package main

import (
	"context"
	"fmt"
	"strings"

	"github.com/aki-colt/lightstack/cmd/desktop/internal/mediafilter"
	"github.com/aki-colt/lightstack/cmd/desktop/internal/shelf"
	"github.com/aki-colt/lightstack/internal/locale"
	"github.com/aki-colt/lightstack/internal/wire"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func (x *screen) collectionBrowser() {
	title := tr("nav.collections")
	if x.data.Extension.ID != "" {
		title = locale.Builtin(x.data.Extension.Title, "collections.tools")
	}
	snapshot := x.data.Collections
	if snapshot == nil {
		heading(title)
		x.collectionItems(x.shelfIndex(), "", "")
		return
	}
	g := shelf.New(snapshot.Folders)
	x.collectionTrail = g.Trail(x.collectionTrail)
	current := ""
	if len(x.collectionTrail) > 0 {
		current = x.collectionTrail[len(x.collectionTrail)-1]
	}
	location := ui.NewSignal(current)
	ui.Dynamic(func() {
		parent := location.Get()
		trail := x.collectionTrail
		open := func(path []string) {
			if x.busy {
				return
			}
			x.collectionTrail = path
			id := ""
			if len(path) > 0 {
				id = path[len(path)-1]
			}
			location.Set(id)
		}
		mode := ui.NewSignal("")
		query := ui.NewSignal("")
		options := g.LinkOptions(parent)
		line(func() {
			heading(title)
			ui.TextInput(query).Placeholder(tr("collections.searchCollectionsTitlesOrTags")).Label(tr("collections.searchCollections")).Style(s.Width(210))
			ui.Box().Style(s.Grow(1))
			if len(options) > 0 {
				tool(tr("collections.linkExisting"), func() { mode.Set("link") })
			}
			tool(tr("collections.newCollectionLabel"), func() { mode.Set("create") })
		})
		if parent != "" {
			collectionPath(g, trail, open)
		}
		if parent != "" && len(g.Children(parent)) > 0 {
			note(fmt.Sprintf(tr("collections.worksIncludingSubcollectionsD"), g.Folder(parent).Count))
		}
		ui.Dynamic(func() {
			cancel := func() { mode.Set("") }
			switch mode.Get() {
			case "create":
				collectionNameForm("", cancel, func(name string) {
					x.editCollection(wire.CollectionEdit{Action: "create", Name: name, Parent: parent})
				})
			case "link":
				note(tr("collections.addAShortcutToAnExisting"))
				collectionDestination(g, options, tr("collections.confirmLink"), cancel, func(name string) {
					x.editCollection(wire.CollectionEdit{Action: "link", ID: name, Parent: parent})
				})
			}
		})
		selected := ui.NewSignal("")

		covers := map[string]wire.Item{}
		byID := map[string]wire.Item{}
		for _, it := range x.data.Items {
			if it.CoverID != "" {
				byID[it.ID] = it
			}
		}
		for _, edge := range x.data.Memberships {
			if it, ok := byID[edge.Item]; ok {
				covers[shelf.MembershipKey(edge)] = it
			}
		}
		ui.Dynamic(func() {
			q := strings.TrimSpace(query.Get())
			var children []string
			for _, name := range g.Children(parent) {
				if shelf.Matches(q, g.Label(name), wire.Item{}) {
					children = append(children, name)
				}
			}
			if len(children) > 0 {
				line(func() {
					collectionPages(len(children), func(i int) {
						child := g.Folder(children[i])
						x.collectionFolder(g, child, parent, func() { open(append(trail, child.ID)) }, covers[child.ID], selected)
					})
				})
			}
			x.collectionItems(g, parent, q)
		})
	})
}

// Keep each separator with its label when a long path wraps. Use the actual
// trail because the same folder can be reached through several parents.
func collectionPath(g shelf.Index, trail []string, open func([]string)) {
	ui.Row().Style(full, s.Align(s.Center), s.Wrap(true), s.Gap(3)).Children(func() {
		link := func(label string, path []string) {
			tool(label, func() { open(path) }).Style(s.TextColor(accent), s.MaxWidth(230), s.MaxLines(1)).TooltipTruncated()
		}
		link(tr("collections.allCollections"), nil)
		for i, id := range trail {
			ui.Row().Style(s.Align(s.Center), s.Gap(3)).Children(func() {
				note("›")
				name := g.CardName(id)
				if i == len(trail)-1 {
					ui.Text(name).Style(s.PaddingX(8), s.PaddingY(8), s.MaxWidth(230), s.FontSize(16), s.TextColor(ink), s.MaxLines(1)).TooltipTruncated()
					return
				}
				link(name, trail[:i+1])
			})
		}
	})
}

// Show the user's complete membership list at the root, including online
// links and offline entries. Nested views only show their direct members.
func (x *screen) collectionItems(g shelf.Index, parent, query string) {
	byID := map[string]wire.Item{}
	for _, it := range x.data.Links {
		byID[it.ID] = it
	}
	for _, it := range x.data.Items {
		byID[it.ID] = it
	}
	var entries []wire.Membership
	groups := map[string][]wire.Membership{}
	for _, edge := range x.data.Memberships {
		if edge.FolderID != "" {
			edge.Folder = g.Label(edge.FolderID)
		}
		if (parent == "" || shelf.MembershipKey(edge) == parent) && shelf.Matches(query, edge.Folder, byID[edge.Item]) {
			if edge.Item == "" || len(groups[edge.Item]) == 0 {
				entries = append(entries, edge)
			}
			if edge.Item != "" {
				groups[edge.Item] = append(groups[edge.Item], edge)
			}
		}
	}
	if len(entries) == 0 {
		if query != "" {
			note(tr("collections.noMatchingFavorites"))
		} else if parent == "" || g.Folder(parent).Count == 0 {
			note(tr("collections.useSaveInTheLibraryMenu"))
		}
		return
	}
	label := tr("collections.allCollections")
	if parent != "" {
		label = tr("collections.savedHere")
	}
	note(fmt.Sprintf(tr("collections.sItemsD"), label, len(entries)))
	selected := ui.NewSignal("")
	collectionPages(len(entries), func(i int) {
		edge := entries[i]
		it, ok := byID[edge.Item]
		if !ok {
			it.Title = tr("collections.versionUnavailable")
		}
		x.workRow(it, &edge, selected, groups[edge.Item]...)
	})
}

func collectionPages(count int, row func(int)) {
	page := ui.NewSignal(0)
	ui.Dynamic(func() {
		p := page.Get()
		pages := (count + mediafilter.PageSize - 1) / mediafilter.PageSize
		if pages > 1 {
			line(func() {
				note(fmt.Sprintf(tr("collections.pageDOfD"), p+1, pages))
				if p > 0 {
					button(tr("collections.previous"), func() { page.Set(p - 1) })
				}
				if p+1 < pages {
					button(tr("collections.next"), func() { page.Set(p + 1) })
				}
			})
		}
		for i := p * mediafilter.PageSize; i < min((p+1)*mediafilter.PageSize, count); i++ {
			row(i)
		}
	})
}

func (x *screen) collectionFolder(g shelf.Index, f wire.CollectionFolder, parent string, enter func(), cover wire.Item, selected *ui.Signal[string]) {
	mode := ui.NewSignal("")
	closeMenu := func() { mode.Set("") }
	edit := func(action, target string) {
		c := wire.CollectionEdit{Action: action, ID: f.ID, Parent: parent, Destination: target}
		if action == "rename" {
			c.Name = target
			c.Destination = ""
		}
		x.editCollection(c)
	}
	children := len(g.Children(f.ID))
	menu := func(m *ui.Menu) {
		selected.Set(f.ID)
		m.Item(tr("collections.open")).OnClick(enter)
		m.Item(tr("collections.rename")).OnClick(func() { mode.Set("rename") })
		if len(g.MoveOptions(f.ID)) > 0 {
			m.Item(tr("collections.moveTo")).OnClick(func() { mode.Set("move") })
		}
		if len(f.Parents) > 1 || parent != "" {
			m.Item(tr("collections.removeShortcut")).OnClick(func() { mode.Set("unlink") })
		}
		if f.Count == 0 && children == 0 {
			m.Item(tr("collections.deleteEmptyCollection")).OnClick(func() { mode.Set("delete") })
		}
	}
	over := ui.NewSignal(false)
	ui.Column().Style(s.Grow(1), s.MinWidth(248), s.Width(280), s.Gap(6), s.Padding(10), s.Background(func() s.Color {
		if over.Get() {
			return dropWash
		}
		if selected.Get() == f.ID {
			return selectedWash
		}
		return surface
	})).Children(func() {
		card := ui.Row().Style(full, s.Align(s.Center), s.Gap(12)).Focusable().Label(g.CardName(f.ID)).OnClick(enter).PopoverMenu(menu)
		card.OnDragOver(func(edge wire.Membership, on bool) { over.Set(on && shelf.MembershipKey(edge) != f.ID) })
		card.OnDrop(func(edge wire.Membership, _ ui.Point) {
			edit := favoriteDrop(edge, f.ID, shelf.Choices(x.data, edge.Item))
			if edit.Action == "" {
				x.notice.Set(tr("collections.alreadyInThisCollection"))
				return
			}
			x.editCollection(edit)
		})
		card.Children(func() {
			if cover.CoverID != "" {
				x.workCover(cover)
			} else {
				ui.Box().Style(s.Width(48), s.Height(62), s.Background(wash), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
					ui.Text(string([]rune(f.Name)[0])).Style(s.FontSize(22), s.TextColor(accent))
				})
			}
			ui.Column().Style(s.Width(0), s.Grow(1), s.Gap(5)).Children(func() {
				ui.Text(g.CardName(f.ID)).Style(full, s.FontSize(17), s.TextColor(ink), s.MaxLines(1)).TooltipTruncated()
				summary := fmt.Sprintf(tr("collections.worksD"), f.Count)
				if children > 0 {
					summary = fmt.Sprintf(tr("collections.worksDSubcollectionsD"), f.Count, children)
				}
				if len(f.Parents) > 1 {
					summary += fmt.Sprintf(tr("collections.linksD"), len(f.Parents))
				}
				note(summary)
			})
			moreMenu(menu)
		})
		ui.Dynamic(func() {
			switch mode.Get() {
			case "rename":
				collectionNameForm(f.Name, closeMenu, func(name string) { edit("rename", name) })
			case "move":
				collectionDestination(g, g.MoveOptions(f.ID), tr("collections.confirmMove"), closeMenu, func(to string) { edit("move", to) })
			case "delete":
				note(tr("collections.deleteEmptyCollectionLabel") + g.Label(f.ID) + tr("collections.andAllItsShortcutsFilesWill"))
				line(func() {
					button(tr("common.cancel"), closeMenu)
					primary(tr("bookmarks.confirmDeletion"), func() { edit("delete", "") })
				})
			case "unlink":
				if len(f.Parents) > 1 {
					note(tr("collections.removeThisShortcutOnlyOtherShortcuts"))
				} else {
					note(tr("collections.removingTheLastShortcutMovesThis"))
				}
				line(func() {
					button(tr("common.cancel"), closeMenu)
					primary(tr("collections.removeShortcutLabel"), func() { edit("unlink", "") })
				})
			}
		})
	})
}

func collectionNameForm(current string, cancel func(), save func(string)) {
	value := ui.NewSignal(current)
	message := ui.NewSignal("")
	label := tr("collections.create")
	if current != "" {
		label = tr("collections.saveName")
	}
	submit := func() {
		name := strings.TrimSpace(value.Peek())
		if name == current && name != "" {
			cancel()
			return
		}
		if msg := collectionNameError(name); msg != "" {
			message.Set(msg)
			return
		}
		save(name)
	}
	line(func() {
		ui.TextInput(value).OnSubmit(submit).Label(tr("collections.collectionName")).Placeholder(tr("collections.collectionName")).Style(s.Grow(1), s.MinWidth(150))
		primary(label, submit)
		button(tr("common.cancel"), cancel)
	})
	ui.Dynamic(func() {
		if msg := message.Get(); msg != "" {
			note(msg)
		}
	})
}

func collectionDestination(g shelf.Index, choices []string, label string, cancel func(), save func(string)) {
	line(func() {
		if len(choices) > 0 {
			selected := ui.NewSignal(choices[0])
			ui.SelectNamed(selected, choices, func(name string) string {
				if name == "" {
					return tr("collections.collectionsRoot")
				}
				return g.Label(name)
			}).Label(tr("collections.destinationCollection")).Style(s.Grow(1), s.MinWidth(150))
			primary(label, func() { save(selected.Peek()) })
		} else {
			note(tr("collections.createACollectionFirst"))
		}
		button(tr("common.cancel"), cancel)
	})
}

func (x *screen) editCollection(edit wire.CollectionEdit) {
	if x.busy || x.data.Collections == nil {
		return
	}
	edit.Revision = x.data.Collections.Revision
	cmd := wire.Command{Op: "collections.edit", Shelf: x.data.Shelf, Collection: edit}
	api := x.api
	x.withFeedback(func() (wire.Reply, error) {
		return api.Run(context.Background(), cmd)
	}, func(wire.Reply) { x.refresh() }, func(error) {
		x.notice.Set(tr("collections.changeUnconfirmedRefreshAndCheckThe"))
	})
}
