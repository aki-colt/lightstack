package main

import (
	"context"
	"path"
	"slices"
	"strings"

	"github.com/aki-colt/lightstack/internal/wire"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type diskPanel struct {
	*screen
	view         *ui.Signal[*wire.DiskView]
	notice, mode *ui.Signal[string]
	pick         func(string)
}

func (x *screen) diskPanel(pick func(string)) *diskPanel {
	return &diskPanel{screen: x, view: ui.NewSignal(&wire.DiskView{}), notice: ui.NewSignal(""), mode: ui.NewSignal(""), pick: pick}
}
func (p *diskPanel) request(c wire.Command, done func(wire.Reply)) {
	c.Revision = p.data.FolderRevision
	p.notice.Set("正在读取目录…")
	p.withFeedback(func() (wire.Reply, error) { return p.api.Run(context.Background(), c) }, func(r wire.Reply) {
		p.notice.Set("")
		p.mode.Set("")
		done(r)
	}, func(e error) {
		p.notice.Set("操作未完成，请检查权限、同名文件或刷新目录。" + e.Error())
	})
}
func (p *diskPanel) open(dir string) {
	if p.busy {
		return
	}
	p.mode.Set("")
	if dir == "" {
		p.view.Set(&wire.DiskView{})
		return
	}
	p.request(wire.Command{Op: "disk.list", DirectoriesOnly: p.pick != nil, FolderPath: dir}, func(r wire.Reply) {
		if r.Disk != nil {
			p.view.Set(r.Disk)
		}
	})
}
func (p *diskPanel) render() {
	ui.Dynamic(func() {
		if msg := p.notice.Get(); msg != "" {
			note(msg)
		}
	})
	ui.Dynamic(func() {
		v := p.view.Get()
		if v.Path == "" {
			if p.pick != nil {
				note("选择存放位置")
			} else {
				heading("磁盘目录")
			}
			line(func() {
				for _, d := range p.data.DiskRoots {
					button(d, func() { p.open(d) })
				}
			})
			return
		}
		parts := strings.Split(v.Path, "/")
		line(func() {
			up := path.Dir(v.Path)
			if !slices.ContainsFunc(p.data.DiskRoots, func(root string) bool { return up == root || strings.HasPrefix(up, root+"/") }) {
				up = ""
			}
			button("上一级", func() { p.open(up) })
			button("存储位置", func() { p.open("") })
			for i, label := range parts {
				target := strings.Join(parts[:i+1], "/")
				if i == len(parts)-1 {
					note("/ " + label)
				} else if slices.ContainsFunc(p.data.DiskRoots, func(r string) bool { return target == r || strings.HasPrefix(target, r+"/") }) {
					button(label, func() { p.open(target) })
				}
			}
		})
		line(func() {
			if p.pick != nil {
				primary("选择当前目录", func() { p.pick(v.Path) })
			}
			if p.data.CanManageFolders {
				button("新建文件夹", func() { p.mode.Set("new") })
			}
			button("重新读取", func() { p.open(v.Path) })
		})
		ui.Dynamic(func() {
			if p.mode.Get() == "new" {
				p.nameForm("", "创建并进入", func(name string) {
					p.request(wire.Command{Op: "disk.mkdir", DirectoriesOnly: true, FolderPath: v.Path, Folder: name}, func(wire.Reply) { p.open(path.Join(v.Path, name)) })
				})
			}
		})
		items := v.Entries
		if p.pick != nil {
			items = slices.DeleteFunc(slices.Clone(items), func(e wire.DiskEntry) bool { return !e.Directory })
		}
		if len(items) == 0 {
			if p.pick != nil {
				note("没有子目录，可直接选择当前位置。")
			} else {
				note("目录为空")
			}
		}
		collectionPages(len(items), func(i int) { p.entry(v.Path, items[i]) })
	})
}

func (p *diskPanel) nameForm(old, submit string, save func(string)) {
	name := ui.NewSignal(old)
	ui.TextInput(name).Label("名称").Placeholder("输入名称").Style(full)
	line(func() {
		primary(submit, func() {
			if name.Peek() != "" {
				save(name.Peek())
			}
		})
		button("取消", func() { p.mode.Set("") })
	})
}

func (p *diskPanel) entry(dir string, e wire.DiskEntry) {
	line(func() {
		if e.Directory {
			button(e.Name, func() { p.open(path.Join(dir, e.Name)) })
			ui.Box().Style(s.Grow(1))
		} else {
			ui.Text(e.Name).Style(s.Grow(1), s.MaxLines(2), s.TextColor(ink))
			if e.Item != "" {
				button("作品", func() { p.mode.Set("item/" + e.Name) })
			} else {
				note("未整理")
			}
		}
		if p.pick == nil && p.data.CanManageFolders {
			button("整理", func() { p.mode.Set("edit/" + e.Name) })
		}
	})
	move := func(to string) {
		p.request(wire.Command{Op: "disk.move", FolderPath: dir, Folder: e.Name, To: to, Stamp: e.Stamp}, func(wire.Reply) {
			p.send(wire.Command{Op: "library"}, func(r wire.Reply) { p.syncLibrary(r); p.open(path.Dir(to)) })
		})
	}
	ui.Dynamic(func() {
		switch p.mode.Get() {
		case "item/" + e.Name:
			for _, it := range p.data.Items {
				if it.ID == e.Item {
					p.row(it, nil)
					return
				}
			}
			button("刷新资源库", p.refresh)
		case "edit/" + e.Name:
			line(func() {
				button("重命名", func() { p.mode.Set("rename/" + e.Name) })
				button("移动到", func() { p.mode.Set("move/" + e.Name) })
				button("取消", func() { p.mode.Set("") })
			})
		case "rename/" + e.Name:
			p.nameForm(e.Name, "确认改名", func(name string) {
				if !strings.Contains(name, "/") {
					move(dir + "/" + name)
				}
			})
		case "move/" + e.Name:
			note("移动「" + e.Name + "」到")
			p.screen.diskPanel(func(target string) { move(target + "/" + e.Name) }).render()
			button("取消移动", func() { p.mode.Set("") })
		}
	})
}
