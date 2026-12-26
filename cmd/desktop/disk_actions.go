package main

import (
	"github.com/aki-colt/lightstack/internal/wire"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"path"
	"strings"
)

func (p *diskPanel) activate(dir string, e wire.DiskEntry) {
	if e.Directory {
		p.open(path.Join(dir, e.Name))
		return
	}
	p.selected.Set(e.Name)
	if e.Item == "" {
		p.notice.Set("此文件还未入库，扫描完成后刷新查看。")
		return
	}
	for _, it := range p.data.Items {
		if it.ID == e.Item {
			p.screen.open(it)
			return
		}
	}
	p.mode.Set("item/" + e.Name)
}

func (p *diskPanel) move(dir string, e wire.DiskEntry, to string) {
	p.request(wire.Command{Op: "disk.move", FolderPath: dir, Folder: e.Name, To: to, Stamp: e.Stamp}, func(wire.Reply) {
		if e.Directory {
			clear(p.branches)
		}
		p.send(wire.Command{Op: "library"}, func(r wire.Reply) { p.syncLibrary(r); p.open(dir) })
	})
}

func (p *diskPanel) actions(dir string, e wire.DiskEntry, add func(string, func())) {
	add("打开", func() { p.activate(dir, e) })
	if e.Item != "" {
		add("作品资料", func() { p.mode.Set("item/" + e.Name) })
	}
	if p.pick == nil && p.data.CanManageFolders {
		add("重命名", func() { p.mode.Set("rename/" + e.Name) })
		add("移动到", func() { p.mode.Set("move/" + e.Name) })
	}
}

func (p *diskPanel) commands(dir string, items []wire.DiskEntry) {
	ui.Row().Style(full, s.PaddingX(8), s.PaddingY(4), s.Wrap(true), s.Align(s.Center), s.Gap(6)).Children(func() {
		if p.pick != nil {
			primary("选择当前目录", func() { p.pick(dir) })
		}
		if p.data.CanManageFolders {
			tool("新建文件夹", func() { p.clear(); p.mode.Set("new") })
		}
		ui.Dynamic(func() {
			selected := p.selected.Get()
			for _, e := range items {
				if e.Name == selected {
					ui.Button("···").Label("所选项目操作").Style(s.Background(s.Transparent), s.BorderWidth(0)).PopoverMenuButton(func(m *ui.Menu) { p.actions(dir, e, func(label string, fn func()) { m.Item(label).OnClick(fn) }) })
					break
				}
			}
		})
		ui.Box().Style(s.Grow(1))
		tool("↻", func() { p.open(dir) }).Label("重新读取").Style(s.FontSize(18))
	})
	rule()
	ui.Dynamic(func() {
		if p.mode.Get() == "new" {
			p.nameForm("", "创建并进入", true, func(name string) {
				p.request(wire.Command{Op: "disk.mkdir", DirectoriesOnly: true, FolderPath: dir, Folder: name}, func(wire.Reply) { p.open(path.Join(dir, name)) })
			})
		}
	})
}

func (p *diskPanel) nameForm(old, submit string, directory bool, save func(string)) {
	name := ui.NewSignal(old)
	commit := func() {
		v := name.Peek()
		if v == "" || v == "." || v == ".." || strings.ContainsAny(v, "/\\") {
			p.notice.Set("请输入有效的名称")
			return
		}
		if v == old {
			p.clear()
			return
		}
		save(v)
	}
	ui.Row().Style(full, s.Wrap(true), s.Padding(6), s.Align(s.Center), s.Gap(4)).Children(func() {
		ui.TextInput(name).SetTextSelection(0, renameEnd(old, directory)).OnSubmit(commit).OnTextKey(func(k ui.TextKey) bool {
			if k.Key == ui.KeyEscape {
				p.clear()
				return true
			}
			return false
		}).Placeholder("输入名称").Label("名称").AutoFocus().Style(s.Grow(1), s.MinWidth(118))
		tool(submit, commit).Style(s.TextColor(accent))
		tool("取消", p.clear)
	})
}

func (p *diskPanel) details(dir string, e wire.DiskEntry) {
	switch p.mode.Get() {
	case "item/" + e.Name:
		tool("收起资料", p.clear)
		for _, it := range p.data.Items {
			if it.ID == e.Item {
				p.row(it, nil)
				return
			}
		}
		button("刷新资源库", p.refresh)
	case "move/" + e.Name:
		note("移动「" + e.Name + "」到")
		p.screen.diskPanel(func(target string) { p.move(dir, e, target+"/"+e.Name) }).render()
		tool("取消移动", p.clear)
	}
}

func renameEnd(name string, directory bool) int {
	if !directory {
		if stem := strings.TrimSuffix(name, path.Ext(name)); stem != "" {
			name = stem
		}
	}
	return len([]rune(name))
}
