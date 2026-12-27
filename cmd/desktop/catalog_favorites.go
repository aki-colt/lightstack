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
	button("打开原站详情", func() {
		if err := openCatalogLink(address); err != nil {
			x.notice.Set("未能打开浏览器，请在详情中复制原站地址。")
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
			message.Set("请填写收藏夹名称，最多 96 字节。")
			return
		}
		cmd := d.request(d.rows[d.active].Page)
		cmd.CollectionID, cmd.NewCollection = id, create
		cmd.Op, cmd.HitIndex, cmd.Item, cmd.Folder = "sources.favorite", index, hit.URL, name
		message.Set("正在保存…")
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
					name = x.shelfIndex().label(id)
				}
				message.Set("已保存到「" + name + "」")
			}
		}, func(error) {
			if !closed {
				message.Set("未确认保存，请刷新收藏夹核对，或重新搜索后再试。")
			}
		})
	}
	ui.Dynamic(func() {
		if editing.Get() {
			x.collectionPicker("", "在线收藏夹名称", "保存收藏", save, func() {
				if !x.busy {
					editing.Set(false)
					message.Set("")
				}
			})
			note("只保存原站链接与资料，不下载文件。")
		} else {
			button("收藏原站条目", func() { editing.Set(true); message.Set("") })
		}
	})
	ui.Dynamic(func() {
		if msg := message.Get(); msg != "" {
			note(msg)
		}
	})
}
