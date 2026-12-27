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
func (x *screen) collectionPicker(item, label, saveLabel string, save func(string, string, bool), cancel func()) {
	g := x.shelfIndex()
	options := x.collectionIDs(item)
	initial := ""
	if len(options) > 0 {
		initial = options[0]
		for _, id := range options {
			if g.label(id) == "喜欢" {
				initial = id
				break
			}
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
			if msg := collectionNameError(target); msg != "" {
				message.Set(msg)
				return
			}
		}
		if chosen.Peek() == "" {
			save(target, "", true)
			return
		}
		for _, f := range x.data.Collections.Folders {
			if f.ID == target {
				save("", target, false)
				return
			}
		}
		save(target, "", false)
	}
	line(func() {
		if len(options) > 0 {
			ui.SelectNamed(chosen, append(options, ""), func(value string) string {
				if value == "" {
					return "新建收藏夹…"
				}
				return g.label(value)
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
	options := x.collectionIDs(edge.Item)
	line(func() {
		if len(options) > 0 {
			target := ui.NewSignal(options[0])
			apply := func(action string) {
				x.editCollection(wire.CollectionEdit{Action: action, Edge: edge.ID, Destination: target.Peek()})
			}
			ui.SelectNamed(target, options, x.shelfIndex().label).Label("目标收藏夹").Style(s.MinWidth(150), s.Grow(1))
			button("同时收藏到", func() { apply("linkItem") })
			primary("移动到", func() { apply("moveItem") })
		} else {
			note("已加入所有可用收藏夹。可先新建其他收藏夹。")
		}
		button("取消", close)
	})
}

func (x *screen) uploadCollections(selected *ui.Signal[[]string]) {
	g := x.shelfIndex()
	if len(g.ids) == 0 {
		return
	}
	ui.Dynamic(func() {
		ids := selected.Get()
		var choices []string
		for _, id := range g.ids {
			if !slices.Contains(ids, id) {
				choices = append(choices, id)
			}
		}
		line(func() {
			if len(choices) > 0 {
				target := ui.NewSignal(choices[0])
				ui.SelectNamed(target, choices, g.label).Label("已有收藏夹").Style(s.Grow(1), s.MinWidth(145))
				tool("加入收藏夹", func() { selected.Set(append(slices.Clone(ids), target.Peek())) })
			}
			for i, id := range ids {
				tool(g.label(id)+"  ×", func() { selected.Set(slices.Delete(slices.Clone(ids), i, i+1)) }).Tooltip("取消本次加入")
			}
		})
	})
}
