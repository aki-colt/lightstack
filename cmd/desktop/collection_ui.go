package main

import (
	"context"
	"fmt"
	"strings"

	"github.com/aki-colt/lightstack/internal/wire"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func (x *screen) collectionBrowser() {
	title := "收藏夹"
	if x.data.Extension.ID != "" {
		title = x.data.Extension.Title
	}
	snapshot := x.data.Collections
	if snapshot == nil {
		heading(title)
		x.collectionItems(x.shelfIndex(), "", "")
		return
	}
	g := indexCollections(snapshot.Folders)
	x.collectionTrail = g.trail(x.collectionTrail)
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
		options := g.linkOptions(parent)
		line(func() {
			heading(title)
			ui.TextInput(query).Placeholder("搜索收藏夹、作品或标签").Label("搜索收藏").Style(s.Width(210))
			ui.Box().Style(s.Grow(1))
			if len(options) > 0 {
				tool("关联已有", func() { mode.Set("link") })
			}
			tool("新建收藏夹", func() { mode.Set("create") })
		})
		if parent != "" {
			g.collectionPath(trail, open)
		}
		if parent != "" && len(g.children[parent]) > 0 {
			note(fmt.Sprintf("共 %d 部作品（含子夹）", g.folders[parent].Count))
		}
		ui.Dynamic(func() {
			cancel := func() { mode.Set("") }
			switch mode.Get() {
			case "create":
				collectionNameForm("", cancel, func(name string) {
					x.editCollection(wire.CollectionEdit{Action: "create", Name: name, Parent: parent})
				})
			case "link":
				note("添加一个指向已有收藏夹的入口。各入口共享其中的作品。")
				g.collectionDestination(options, "确认关联", cancel, func(name string) {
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
				covers[membershipKey(edge)] = it
			}
		}
		ui.Dynamic(func() {
			q := strings.TrimSpace(query.Get())
			var children []string
			for _, name := range g.children[parent] {
				if matchesFavorite(q, g.label(name), wire.Item{}) {
					children = append(children, name)
				}
			}
			if len(children) > 0 {
				line(func() {
					collectionPages(len(children), func(i int) {
						child := g.folders[children[i]]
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
func (g collectionIndex) collectionPath(trail []string, open func([]string)) {
	ui.Row().Style(full, s.Align(s.Center), s.Wrap(true), s.Gap(3)).Children(func() {
		link := func(label string, path []string) {
			tool(label, func() { open(path) }).Style(s.TextColor(accent), s.MaxWidth(230), s.MaxLines(1)).TooltipTruncated()
		}
		link("全部收藏", nil)
		for i, id := range trail {
			ui.Row().Style(s.Align(s.Center), s.Gap(3)).Children(func() {
				note("›")
				name := g.cardName(id)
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
func (x *screen) collectionItems(g collectionIndex, parent, query string) {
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
			edge.Folder = g.label(edge.FolderID)
		}
		if (parent == "" || membershipKey(edge) == parent) && matchesFavorite(query, edge.Folder, byID[edge.Item]) {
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
			note("没有匹配的收藏作品。")
		} else if parent == "" || g.folders[parent].Count == 0 {
			note("在资源库的作品菜单中选择「收藏」即可添加。")
		}
		return
	}
	label := "全部收藏"
	if parent != "" {
		label = "本层作品"
	}
	note(fmt.Sprintf("%s  ·  %d 项", label, len(entries)))
	selected := ui.NewSignal("")
	collectionPages(len(entries), func(i int) {
		edge := entries[i]
		it, ok := byID[edge.Item]
		if !ok {
			it.Title = "当前版本不可用"
		}
		x.workRow(it, &edge, selected, groups[edge.Item]...)
	})
}

func collectionPages(count int, row func(int)) {
	page := ui.NewSignal(0)
	ui.Dynamic(func() {
		p := page.Get()
		pages := (count + libraryPageSize - 1) / libraryPageSize
		if pages > 1 {
			line(func() {
				note(fmt.Sprintf("第 %d / %d 页", p+1, pages))
				if p > 0 {
					button("上一页", func() { page.Set(p - 1) })
				}
				if p+1 < pages {
					button("下一页", func() { page.Set(p + 1) })
				}
			})
		}
		for i := p * libraryPageSize; i < min((p+1)*libraryPageSize, count); i++ {
			row(i)
		}
	})
}

func (x *screen) collectionFolder(g collectionIndex, f wire.CollectionFolder, parent string, enter func(), cover wire.Item, selected *ui.Signal[string]) {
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
	children := len(g.children[f.ID])
	menu := func(m *ui.Menu) {
		selected.Set(f.ID)
		m.Item("打开").OnClick(enter)
		m.Item("重命名").OnClick(func() { mode.Set("rename") })
		if len(g.moveOptions(f.ID)) > 0 {
			m.Item("移动到").OnClick(func() { mode.Set("move") })
		}
		if len(f.Parents) > 1 || parent != "" {
			m.Item("移除入口").OnClick(func() { mode.Set("unlink") })
		}
		if f.Count == 0 && children == 0 {
			m.Item("删除空夹").OnClick(func() { mode.Set("delete") })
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
		card := ui.Row().Style(full, s.Align(s.Center), s.Gap(12)).Focusable().Label(g.cardName(f.ID)).OnClick(enter).PopoverMenu(menu)
		card.OnDragOver(func(edge wire.Membership, on bool) { over.Set(on && membershipKey(edge) != f.ID) })
		card.OnDrop(func(edge wire.Membership, _ ui.Point) {
			edit := favoriteDrop(edge, f.ID, x.collectionIDs(edge.Item))
			if edit.Action == "" {
				x.notice.Set("该作品已在这个收藏夹中。")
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
				ui.Text(g.cardName(f.ID)).Style(full, s.FontSize(17), s.TextColor(ink), s.MaxLines(1)).TooltipTruncated()
				summary := fmt.Sprintf("%d 部作品", f.Count)
				if children > 0 {
					summary = fmt.Sprintf("共 %d 部作品  ·  %d 个子夹", f.Count, children)
				}
				if len(f.Parents) > 1 {
					summary += fmt.Sprintf("  ·  %d 个入口", len(f.Parents))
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
				g.collectionDestination(g.moveOptions(f.ID), "确认移动", closeMenu, func(to string) { edit("move", to) })
			case "delete":
				note("删除空收藏夹「" + g.label(f.ID) + "」及其所有入口？磁盘文件不受影响。")
				line(func() { button("取消", closeMenu); primary("确认删除", func() { edit("delete", "") }) })
			case "unlink":
				if len(f.Parents) > 1 {
					note("仅移除当前位置的入口，保留其余入口和内容。")
				} else {
					note("这是唯一入口。移除后，收藏夹将回到根目录。")
				}
				line(func() { button("取消", closeMenu); primary("确认移除入口", func() { edit("unlink", "") }) })
			}
		})
	})
}

func collectionNameForm(current string, cancel func(), save func(string)) {
	value := ui.NewSignal(current)
	message := ui.NewSignal("")
	label := "确认新建"
	if current != "" {
		label = "保存名称"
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
		ui.TextInput(value).OnSubmit(submit).Label("收藏夹名称").Placeholder("收藏夹名称").Style(s.Grow(1), s.MinWidth(150))
		primary(label, submit)
		button("取消", cancel)
	})
	ui.Dynamic(func() {
		if msg := message.Get(); msg != "" {
			note(msg)
		}
	})
}

func (g collectionIndex) collectionDestination(choices []string, label string, cancel func(), save func(string)) {
	line(func() {
		if len(choices) > 0 {
			selected := ui.NewSignal(choices[0])
			ui.SelectNamed(selected, choices, func(name string) string {
				if name == "" {
					return "收藏根目录"
				}
				return g.label(name)
			}).Label("目标收藏夹").Style(s.Grow(1), s.MinWidth(150))
			primary(label, func() { save(selected.Peek()) })
		} else {
			note("暂无其他可用收藏夹，请先新建。")
		}
		button("取消", cancel)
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
		x.notice.Set("本次收藏夹修改未确认，请刷新后检查名称、目标和当前内容。")
	})
}
