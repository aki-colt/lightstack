package main

import (
	"context"
	"strings"

	"github.com/aki-colt/lightstack/internal/cataloglink"
	"github.com/aki-colt/lightstack/internal/wire"
	"github.com/egoist/mygo/ui"
)

func (x *screen) linkButton(address string) {
	if !cataloglink.Valid(address) {
		return
	}
	button(tr("links.openOriginalPage"), func() {
		if err := openCatalogLink(address); err != nil {
			x.notice.Set(tr("links.couldnTOpenTheBrowserCopy"))
		}
	})
}

func (x *screen) favoriteLink(d *discoveryState, index int, hit wire.Hit) {
	editing := ui.NewSignal(false)
	message := ui.NewSignal("")
	closed := false
	ui.OnCleanup(func() { closed = true })
	save := func(name, id string, create bool) {
		if x.busy || closed {
			return
		}
		name = strings.TrimSpace(name)
		if (name == "" && id == "") || len(name) > 96 {
			message.Set(tr("links.enterACollectionNameUpTo"))
			return
		}
		cmd := d.request(d.rows[d.active].Page)
		cmd.CollectionID, cmd.NewCollection = id, create
		cmd.Op, cmd.HitIndex, cmd.Item, cmd.Folder = "sources.favorite", index, hit.URL, name
		message.Set(tr("links.saving"))
		api := x.api
		x.withFeedback(func() (wire.Reply, error) {
			if _, err := api.Run(context.Background(), cmd); err != nil {
				return wire.Reply{}, err
			}
			return api.Run(context.Background(), wire.Command{Op: "library"})
		}, func(r wire.Reply) {
			if x.tab != discoveryTab {
				x.showLibrary(r)
				return
			}
			x.data.Links, x.data.Memberships = r.Links, append(r.Memberships, r.InactiveMemberships...)
			x.data.Collections, x.data.InactiveMemberships = r.Collections, r.InactiveMemberships
			if !closed {
				editing.Set(false)
				if id != "" {
					name = x.shelfIndex().Label(id)
				}
				message.Set(tr("links.savedTo") + name + tr("common.quote"))
			}
		}, func(error) {
			if !closed {
				message.Set(tr("links.saveUnconfirmedRefreshCollectionsOrSearch"))
			}
		})
	}
	ui.Dynamic(func() {
		if editing.Get() {
			x.collectionPicker("", tr("links.onlineCollectionName"), tr("links.saveToCollection"), save, func() {
				if !x.busy {
					editing.Set(false)
					message.Set("")
				}
			})
			note(tr("links.savesTheLinkAndDetailsWithout"))
		} else {
			button(tr("links.saveOriginalLink"), func() { editing.Set(true); message.Set("") })
		}
	})
	ui.Dynamic(func() {
		if msg := message.Get(); msg != "" {
			note(msg)
		}
	})
}
