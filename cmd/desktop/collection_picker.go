package main

import (
	"github.com/aki-colt/lightstack/internal/wire"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"slices"
	"strings"
)

// Keep the direct-save shortcut for first use. Later saves show the existing
// folders and an explicit choice to create another one.
func (x *screen) collectionPicker(item, label, saveLabel string, save func(string), cancel func()) {
	names := x.collectionNames(item)
	initial := ""
	if len(names) > 0 {
		initial = names[0]
		if slices.Contains(names, "喜欢") {
			initial = "喜欢"
		}
	}
	chosen := ui.NewSignal(initial)
	defaultText := ""
	if x.data.Collections == nil || len(x.data.Collections.Folders) == 0 {
		defaultText = "喜欢"
	}
	name := ui.NewSignal(defaultText)
	message := ui.NewSignal("")
	submit := func() {
		target := chosen.Peek()
		if target == "" {
			target = strings.TrimSpace(name.Peek())
			if msg := collectionNameError(target, x.collectionNames("")); msg != "" {
				message.Set(msg)
				return
			}
		}
		save(target)
	}
	line(func() {
		if len(names) > 0 {
			ui.SelectNamed(chosen, append(names, ""), func(value string) string {
				if value == "" {
					return "新建收藏夹…"
				}
				return value
			}).Label("选择已有收藏夹").Style(s.Width(170))
		}
		ui.Dynamic(func() {
			if chosen.Get() == "" {
				ui.TextInput(name).OnSubmit(submit).Label(label).Placeholder("新收藏夹名称").Style(s.MinWidth(150), s.Grow(1))
			}
		})
		primary(saveLabel, submit)
		button("取消", cancel)
	})
	ui.Dynamic(func() {
		if msg := message.Get(); msg != "" {
			note(msg)
		}
	})
}

func (x *screen) organizeMembership(edge wire.Membership, close func()) {
	options := x.collectionNames(edge.Item)
	line(func() {
		if len(options) > 0 {
			target := ui.NewSignal(options[0])
			apply := func(action string) {
				x.editCollection(wire.CollectionEdit{Action: action, Edge: edge.ID, Destination: target.Peek()})
			}
			ui.Select(target, options).Label("目标收藏夹").Style(s.MinWidth(150), s.Grow(1))
			button("同时收藏到", func() { apply("linkItem") })
			primary("移动到", func() { apply("moveItem") })
		} else {
			note("已加入所有可用收藏夹。可先新建其他收藏夹。")
		}
		button("取消", close)
	})
}
