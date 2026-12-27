package main

import (
	"context"
	"errors"
	"fmt"
	"path"
	"time"

	"github.com/aki-colt/lightstack/internal/client"
	"github.com/aki-colt/lightstack/internal/wire"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type folderPanel struct {
	*screen
	view     *ui.Signal[*wire.FolderView]
	message  *ui.Signal[string]
	storage  *ui.Signal[bool]
	browsing bool
	original string
}

func (x *screen) folders() {
	p := &folderPanel{screen: x, view: ui.NewSignal[*wire.FolderView](nil), message: ui.NewSignal(""), storage: ui.NewSignal(false)}
	line(func() {
		button("返回设置", x.refresh)
		heading("扫描与存储")
		ui.Box().Style(s.Grow(1))
		button("刷新目录", p.load)
	})
	ui.Dynamic(func() {
		if text := p.message.Get(); text != "" {
			note(text)
		}
	})
	ui.Dynamic(func() {
		view := p.view.Get()
		if view == nil {
			return
		}
		if p.browsing {
			p.picker(*view)
		} else {
			p.overview(*view)
		}
	})
	ui.OnCleanup(x.context.After(time.Millisecond, p.load))
}

func (p *folderPanel) load() {
	p.request(wire.Command{Op: "folders.list"}, false)
}

func (p *folderPanel) request(cmd wire.Command, browse bool) {
	if p.busy {
		return
	}
	write := cmd.Op == "folders.set"
	if cmd.Op == "folders.scan" {
		p.message.Set("正在重新扫描资料库…")
	} else if write {
		p.message.Set("正在更新目录并扫描作品，大型目录可能需要一些时间…")
	} else {
		p.message.Set("正在读取目录…")
	}
	p.withFeedback(func() (wire.Reply, error) {
		r, err := p.api.Run(context.Background(), cmd)
		if err == nil && r.Folders == nil {
			return wire.Reply{}, errors.New("missing folder settings")
		}
		return r, err
	}, func(r wire.Reply) {
		p.message.Set("")
		if browse && p.view.Peek().Revision != r.Folders.Revision {
			browse = false
			p.message.Set("目录已在别处更新，请重新选择。")
		}
		p.browsing = browse
		p.view.Set(r.Folders)
		if write || cmd.Op == "folders.scan" {
			if write {
				p.message.Set("目录设置已保存。")
			} else {
				p.message.Set("扫描完成。")
			}
			p.send(wire.Command{Op: "library"}, func(data wire.Reply) {
				if !data.CanManageFolders {
					p.showLibrary(data)
					return
				}
				p.syncLibrary(data)
			})
		}
	}, func(err error) {
		switch {
		case cmd.Op == "folders.scan":
			p.message.Set("暂时无法扫描，请检查磁盘或等待当前扫描完成。")
		case cmd.Op == "folders.mkdir":
			p.message.Set("未能创建目录，请检查名称、写入权限或刷新后重试。")
		case errors.Is(err, client.ErrConflict):
			p.message.Set("目录设置已变化，请刷新目录后重试。")
		case write:
			p.message.Set("更新未确认，请刷新目录后检查权限、磁盘状态及目录是否重叠。")
		default:
			p.message.Set("无法读取目录，请检查权限与磁盘是否在线。")
		}
	})
}

func (p *folderPanel) enter(name string) {
	p.request(wire.Command{Op: "folders.list", FolderPath: name}, true)
}

func (p *folderPanel) choose(root wire.ScanRoot) {
	if p.busy {
		return
	}
	p.original = root.Path
	p.storage.Set(root.Storage)
	p.enter("")
}

func (p *folderPanel) save(v wire.FolderView, edit folderEdit) {
	if p.busy {
		return
	}
	cmd, err := edit.command(v)
	if err != nil {
		p.message.Set(err.Error())
		return
	}
	if p.browsing {
		cmd.FolderPath = edit.after
	}
	p.request(cmd, false)
}

func (p *folderPanel) overview(v wire.FolderView) {
	line(func() {
		if v.Scanning {
			note("扫描中，请稍后刷新")
		} else {
			button("立即扫描", func() { p.request(wire.Command{Op: "folders.scan"}, false) })
		}
		ui.Box().Style(s.Grow(1))
		primary("添加扫描目录", func() { p.choose(wire.ScanRoot{}) })
	})
	note("目录对库内所有账号可见。主存储是上传的默认位置，更换时不会搬动已有文件。")
	if v.Watching {
		interval := v.ScanIntervalSeconds
		if interval > 0 {
			label := fmt.Sprintf("%d 秒", interval)
			if interval%60 == 0 {
				label = fmt.Sprintf("%d 分钟", interval/60)
			}
			note("目录变动时自动检查，每 " + label + " 定期核对。外部新增文件最后修改满一分钟且稳定后入库。")
		} else {
			note("外部新增文件稳定后自动入库。")
		}
	}
	if len(v.Roots) == 0 {
		note("尚未添加其他扫描目录。")
		return
	}
	pending := ui.NewSignal("")
	for _, root := range v.Roots {
		ui.Column().Style(full, s.Padding(14), s.Gap(8), s.Background(surface)).Children(func() {
			name := ui.Text("/"+root.Path).Style(full, s.TextColor(ink), s.FontSize(16)).Selectable()
			label, status := "用作上传位置", "仅扫描"
			if root.Storage {
				label, status = "停止接收上传", "扫描及上传"
			}
			if root.ReadOnly {
				status = "只读 · 自动扫描"
			}
			if root.Primary {
				status = "主存储 · 扫描及上传"
			}
			if root.Watching && !root.ReadOnly {
				status += " · 自动扫描"
			}
			if !root.Offline {
				status += fmt.Sprintf("  ·  %d 项", root.Count)
				if root.Pending > 0 {
					status += fmt.Sprintf("  ·  %d 项待稳定", root.Pending)
				}
				if root.Checked > 0 {
					status += "  ·  " + time.Unix(root.Checked, 0).Format("01-02 15:04")
				}
				if root.Ignored > 0 {
					status += fmt.Sprintf("  ·  跳过 %d", root.Ignored)
				}
			}
			if root.Errors > 0 {
				status += fmt.Sprintf("  ·  %d 项读取失败", root.Errors)
			}
			if root.Offline {
				status += "  ·  离线，原目录恢复后可重新选择。换盘请先移出再添加。"
			}
			note(status)
			ui.Dynamic(func() {
				if pending.Get() == root.Path {
					note("确认从扫描列表移除此目录？所有账号都将停止扫描和上传到此处，磁盘文件会保留。")
					line(func() {
						button("取消", func() { pending.Set("") })
						primary("确认移出扫描", func() { p.save(v, folderEdit{before: root.Path}) })
					})
					return
				}
				line(func() {
					button("更换目录", func() { p.choose(root) }).DescribedBy(name)
					if !root.Offline && !root.Primary && !root.ReadOnly {
						button("设为主存储", func() {
							cmd := wire.Command{Op: "folders.set", Revision: v.Revision}
							for _, r := range v.Roots {
								use := r.Path == root.Path
								cmd.Roots = append(cmd.Roots, wire.ScanRoot{Path: r.Path, Storage: r.Storage || use, Primary: use})
							}
							p.request(cmd, false)
						}).DescribedBy(name)
					}
					if !root.ReadOnly && (!root.Offline || root.Storage) {
						button(label, func() { p.save(v, folderEdit{root.Path, root.Path, !root.Storage}) }).DescribedBy(name)
					}
					button("移出扫描", func() { pending.Set(root.Path) }).DescribedBy(name)
				})
			})
		})
	}
}

func (p *folderPanel) picker(v wire.FolderView) {
	if p.original != "" {
		note("更换 /" + p.original + " 的扫描位置，原目录中的文件不会移动或删除。")
	}
	line(func() {
		button("取消选择", p.load)
		if v.Path != "" {
			button("上一级", func() { p.enter(v.Parent) })
		}
	})
	ui.Text("/"+v.Path).Style(full, s.TextColor(ink), s.FontSize(17)).Selectable()
	if v.Path != "" {
		line(func() {
			if v.ReadOnly {
				note("此位置只读")
			} else {
				ui.Checkbox(p.storage, "同时用作上传位置")
			}
			primary("选择当前目录", func() { p.save(v, folderEdit{p.original, v.Path, !v.ReadOnly && p.storage.Peek()}) })
		})
	}
	if v.CanCreate {
		name := ui.NewSignal("")
		line(func() {
			ui.TextInput(name).Label("新目录名称").Placeholder("新目录名称").Style(s.Grow(1), s.MinWidth(130))
			button("新建目录", func() {
				p.request(wire.Command{Op: "folders.mkdir", FolderPath: v.Path, Revision: v.Revision, Folder: name.Peek()}, true)
			})
		})
	}
	if len(v.Children) == 0 {
		if v.Path == "" {
			note("暂无可选位置，请检查资料库的挂载设置。")
		} else {
			note("没有可浏览的子目录。")
		}
		return
	}
	index := ui.NewSignal(0)
	ui.Dynamic(func() {
		i := index.Get()
		children, pages := folderPage(v.Children, i)
		if pages > 1 {
			line(func() {
				note(fmt.Sprintf("第 %d / %d 页", i+1, pages))
				if i > 0 {
					button("上一页", func() { index.Set(i - 1) })
				}
				if i+1 < pages {
					button("下一页", func() { index.Set(i + 1) })
				}
			})
		}
		ui.Column().Style(full, s.Padding(12), s.Gap(8), s.Background(surface)).Children(func() {
			for _, child := range children {
				line(func() {
					name := ui.Text(child).Style(s.Grow(1), s.MaxLines(2), s.FontSize(16), s.TextColor(ink)).TooltipTruncated()
					button("进入", func() { p.enter(path.Join(v.Path, child)) }).DescribedBy(name)
				})
			}
		})
	})
}
