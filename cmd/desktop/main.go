// Command desktop shares a single Go view between native windows and browsers.
package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/aki-colt/lightstack/internal/client"
	"github.com/aki-colt/lightstack/internal/extensions/settings"
	"github.com/aki-colt/lightstack/internal/wire"
	"github.com/aki-colt/lightstack/web"
	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type backend interface {
	Run(context.Context, wire.Command) (wire.Reply, error)
}
type screen struct {
	covers          coverCache
	cinema          *ui.Signal[bool]
	collectionTrail []string
	switcher        *librarySwitcher
	api             backend
	remote          *client.Remote
	instance        string
	close           func()
	context         *ui.Context
	page, notice    *ui.Signal[string]
	busy            bool
	data, entry     wire.Reply
	current         wire.Item
	density         string
	tab             string
	generation      uint64
	announce        func()
}

var (
	ink     = s.Palette.Text
	quiet   = s.Palette.TextMuted
	accent  = s.Palette.Accent
	paper   = s.Palette.Background
	surface = s.Palette.Surface
	full    = s.Width(s.Fill)
)

func main() {
	x := setup()
	if x.close != nil {
		defer x.close()
	}
	mygo.App.WhenReady(func() {
		mygo.NewWindow(mygo.WindowOptions{Title: "LightStack", Width: 960, Height: 740, Content: ui.View(x.view)})
	})
	if e := mygo.App.Run(); e != nil {
		log.Fatal(e)
	}
}
func button(label string, fn func()) ui.Element {
	return ui.Button(label).Style(s.Radius(3), s.FontSize(14), s.PaddingX(14), s.PaddingY(9)).OnClick(fn)
}
func primary(label string, fn func()) {
	button(label, fn).Style(s.Background(accent), s.TextColor(s.Palette.AccentText), s.Hover(s.Background(s.Palette.AccentHover)), s.Pressed(s.Background(s.Palette.AccentPressed)))
}
func heading(text string) { ui.Text(text).Style(s.FontSize(25), s.TextColor(ink), s.MaxLines(2)) }
func note(text string)    { ui.Text(text).Style(s.FontSize(14), s.TextColor(quiet)) }
func line(body func()) {
	ui.Row().Style(full, s.Align(s.Center), s.Wrap(true), s.Gap(10)).Children(body)
}

var brandMark = ui.MustParseSVG([]byte(web.Logo))

func (x *screen) view() {
	x.cinema = ui.NewSignal(false)
	x.context = ui.Current()
	x.applyTheme("system")
	x.page = ui.NewSignal("loading")
	x.notice = ui.NewSignal("正在读取资料库…")
	if x.remote != nil {
		x.watchSessions()
	}
	ui.Column().Style(full, s.Height(s.Fill), s.Background(paper)).Children(func() {
		ui.Dynamic(func() {
			if x.cinema.Get() {
				return
			}
			ui.Row().Style(full, s.Background(surface), s.Padding(18), s.Align(s.Center), s.Gap(12)).Children(func() {
				ui.Image(brandMark).Style(s.Width(34), s.Height(34)).Label("LightStack").Tooltip("LightStack")
				ui.Box().Style(s.Grow(1))
				ui.Dynamic(func() {
					p := x.page.Get()
					if p != "login" && p != "loading" {
						if x.remote != nil {
							x.accountLabel()
						} else {
							note("本机资料库")
						}
						if (p == "library" || p == "devices") && x.remote != nil {
							button("退出", x.logout)
						}
					}
				})
			})
		})
		ui.ScrollView().Style(full, s.Grow(1)).Children(func() {
			ui.Column().Style(full, s.MaxWidth(func() float32 {
				if x.cinema.Get() {
					return 10000
				}
				return 1040
			}), s.AlignSelf(s.Center), s.Padding(func() float32 {
				if x.cinema.Get() {
					return 0
				}
				return 22
			}), s.Gap(func() float32 {
				if x.cinema.Get() {
					return 0
				}
				return 16
			})).Children(func() {
				ui.Dynamic(func() {
					switch x.page.Get() {
					case "login":
						x.login()
					case "connections":
						x.connections()
					case "library":
						x.library()
					case "devices":
						x.devices()
					case "folders":
						x.folders()
					case "downloads":
						x.downloads()
					case "upload":
						x.upload()
					case "reader":
						x.reader()
					case "movie":
						x.player()
					case "error":
						button("重新连接", x.start)
						x.connectionButton()
					}
				})
				ui.Dynamic(func() {
					if !x.cinema.Get() {
						ui.Text(func() string { return x.notice.Get() }).Style(s.FontSize(14), s.TextColor(quiet))
					}
				})
			})
		})
	})
	x.context.After(time.Millisecond, x.initialConnection)
}

// Keep all view transitions on the UI thread, including error handling.
func (x *screen) async(work func() (wire.Reply, error), done func(wire.Reply)) {
	x.withFeedback(work, done, nil)
}
func (x *screen) withFeedback(work func() (wire.Reply, error), done func(wire.Reply), failed func(error)) {
	if x.busy {
		return
	}
	x.busy = true
	generation := x.generation
	go func() {
		r, e := work()
		x.context.Post(func() {
			if x.generation != generation {
				return
			}
			x.busy = false
			if e != nil {
				if errors.Is(e, client.ErrLogin) || errors.Is(e, client.ErrStale) || errors.Is(e, client.ErrLogoutUnconfirmed) {
					x.signedOut()
					if errors.Is(e, client.ErrLogoutUnconfirmed) && x.remote.StorageWarning() {
						x.notice.Set("本机已关闭会话，凭据清除和服务器撤销均未确认。请在其他设备检查并撤销。")
						return
					}
				} else if failed != nil {
					failed(e)
					return
				} else if x.page.Peek() == "loading" {
					x.page.Set("error")
				}
				x.notice.Set(e.Error())
				return
			}
			x.notice.Set("")
			done(r)
		})
	}()
}
func (x *screen) send(c wire.Command, done func(wire.Reply)) {
	switch c.Op {
	case "add", "preview", "unlink":
		c.Shelf = x.data.Shelf
	}
	x.async(func() (wire.Reply, error) {
		result, err := x.api.Run(context.Background(), c)
		if err != nil && c.Op == "library" && c.Shelf != "" && !errors.Is(err, client.ErrLogin) && !errors.Is(err, client.ErrStale) {
			return x.api.Run(context.Background(), wire.Command{Op: "library"})
		}
		if err != nil && strings.HasPrefix(c.Op, "family.") && !errors.Is(err, client.ErrLogin) && !errors.Is(err, client.ErrStale) {
			return result, errors.New("家庭操作未完成，请核对账号或刷新后重试")
		}
		if c.Op == "sources.search" && err != nil && !errors.Is(err, client.ErrLogin) && !errors.Is(err, client.ErrStale) {
			return wire.Reply{}, errors.New("搜索未完成，请刷新并检查来源设置或连接")
		}
		if c.Op == "sources.set" && err != nil && !errors.Is(err, client.ErrLogin) && !errors.Is(err, client.ErrStale) {
			return wire.Reply{}, errors.New("来源设置未确认，请刷新后核对并重试")
		}
		return result, err
	}, done)
}
func (x *screen) login() {
	name, key := ui.NewSignal(""), ui.NewSignal("")
	remember, deviceName := ui.NewSignal(false), ui.NewSignal("")
	ui.Column().Style(s.MaxWidth(380), full, s.Gap(16), s.PaddingTop(45)).Children(func() {
		heading("连接资料库")
		if x.remote != nil {
			note(strings.TrimSuffix(x.remote.Base, "/api/v1/"))
		}
		ui.TextInput(name).Label("账号").Placeholder("账号").Style(full)
		ui.TextInput(key).Password(true).Label("访问密钥").Placeholder("访问密钥").Style(full)
		ui.Checkbox(remember, "记住此设备 30 天")
		ui.Dynamic(func() {
			if remember.Get() {
				ui.TextInput(deviceName).Label("设备名称").Placeholder("设备名称（可选）").Style(full)
				note(deviceHint())
			}
		})
		primary("登录", func() {
			if x.busy {
				return
			}
			v := wire.Login{Account: strings.TrimSpace(name.Peek()), Key: key.Peek(), Remember: remember.Peek()}
			if v.Remember {
				v.DeviceName = strings.TrimSpace(deviceName.Peek())
				if len([]rune(v.DeviceName)) > 64 {
					x.notice.Set("设备名称最多 64 字")
					return
				}
			}
			key.Set("")
			x.async(func() (wire.Reply, error) { return wire.Reply{}, x.remote.Login(context.Background(), v) }, x.signedIn)
		})
		button("使用已记住的设备", x.renew)
		x.connectionButton()
	})
}
func (x *screen) logout() {
	x.async(func() (wire.Reply, error) { return wire.Reply{}, x.remote.Logout(context.Background()) }, func(wire.Reply) {
		x.broadcast()
		x.signedOut()
	})
}
func (x *screen) refresh() {
	x.send(wire.Command{Op: "library", Shelf: x.data.Shelf}, x.showLibrary)
}
func (x *screen) syncLibrary(r wire.Reply) {
	if r.Shelf != x.data.Shelf {
		x.collectionTrail = nil
	}
	if r.Account != x.data.Account {
		x.covers.reset()
		x.collectionTrail = nil
	}
	r.Memberships = append(r.Memberships, r.InactiveMemberships...)
	x.data = r
	device := settings.NewDevice(x.instance, r.Account)
	x.density = device.Load()
	x.applyTheme(device.Appearance())
}
func (x *screen) showLibrary(r wire.Reply) {
	x.syncLibrary(r)
	if x.page.Peek() == "library" {
		x.page.Set("loading")
	}
	x.page.Set("library")
	if x.remote != nil && x.remote.StorageWarning() {
		x.notice.Set("系统凭据管理器不可用。本次仅在内存保留登录，重启可能恢复之前的账号，请检查设备列表。")
	}
}
func (x *screen) update(c wire.Command) { x.send(c, func(wire.Reply) { x.refresh() }) }
func (x *screen) open(it wire.Item) {
	x.send(wire.Command{Op: "claim", Item: it.ID}, func(r wire.Reply) {
		x.current = it
		x.entry = r
		if it.Kind != "video" && it.Kind != "audio" {
			x.page.Set("reader")
		} else {
			x.page.Set("movie")
		}
	})
}
func (x *screen) library() {
	if x.tab == discoveryTab && !hasDiscovery(x.data) {
		x.tab = ""
	}
	tab := ui.NewSignal(x.tab)
	filters := newLibraryControls()
	directory := ui.NewSignal("")
	discovery := newDiscoveryControls(x.data.Providers)
	choose := func(t string) {
		if x.busy {
			return
		}
		x.tab = t
		if x.data.Shelf != "" && t != "收藏夹" && t != "资源库" {
			x.send(wire.Command{Op: "library"}, x.showLibrary)
			return
		}
		tab.Set(t)
	}
	x.navigation(tab, choose)
	ui.Dynamic(func() {
		if x.data.SourceWarning {
			note("来源设置暂时不可用，外部检索已关闭。请刷新或重新选择来源。")
		}
		if x.data.Unavailable > 0 {
			note(fmt.Sprintf("有 %d 件已入库作品不可用，请检查存储位置或文件版本。", x.data.Unavailable))
		}
		switch tab.Get() {
		case discoveryTab:
			x.discovery(discovery, func() { choose("设置") })
		case "原始目录":
			if len(x.data.DiskRoots) == 0 {
				x.byDirectory(directory)
			} else {
				legacy := ui.NewSignal(false)
				ui.Dynamic(func() {
					if legacy.Get() {
						button("返回磁盘目录", func() { legacy.Set(false) })
						x.byDirectory(directory)
					} else {
						x.diskPanel(nil).render()
						tool("其他目录与旧版托管作品", func() { legacy.Set(true) })
					}
				})
			}
		case "收藏夹":
			x.favorites()
		case "设置":
			x.preferences()
		default:
			x.familyShelves()
			x.libraryResults(filters)
		}
	})
}
func (x *screen) favorites() {
	x.familyShelves()
	x.collectionBrowser()
}
func mediaAction(kind string) (string, string) {
	switch kind {
	case "image":
		return "单图", "查看"
	case "comic":
		return "漫画", "阅读"
	case "book":
		return "文稿", "阅读"
	case "audio":
		return "音频", "播放"
	default:
		return "视频", "播放"
	}
}
func (x *screen) row(it wire.Item, edge *wire.Membership) {
	x.workRow(it, edge, ui.NewSignal(""))
}

func (x *screen) workRow(it wire.Item, edge *wire.Membership, selected *ui.Signal[string], memberships ...wire.Membership) {
	mode := ui.NewSignal("")
	gap := 14
	if x.density == "compact" {
		gap = 8
	}
	var action wire.Command
	info := func() {
		if mode.Peek() == "info" {
			mode.Set("")
			return
		}
		if !it.Deferred {
			mode.Set("info")
			return
		}
		x.send(wire.Command{Op: "metadata", Item: it.ID}, func(r wire.Reply) {
			if r.Metadata != nil && r.Metadata.ID == it.ID && x.page.Peek() == "library" {
				r.Metadata.Resume = it.Resume
				it = *r.Metadata
				mode.Set("info")
			}
		})
	}
	label, op := mediaAction(it.Kind)
	key := it.ID
	if edge != nil {
		label = edge.Folder
		key = edge.ID
		if len(memberships) > 1 {
			labels := make([]string, len(memberships))
			for i, e := range memberships {
				labels[i] = e.Folder
			}
			label = strings.Join(labels, " / ")
		}
	}
	pick := func() { selected.Set(key) }
	menu := func(m *ui.Menu) {
		pick()
		if it.ID != "" {
			if it.Kind != "online" {
				m.Item(op).OnClick(func() { x.open(it) })
			}
			m.Item("资料").OnClick(info)
		}
		if edge == nil {
			m.Item("收藏").OnClick(func() { mode.Set("add") })
			return
		}
		commands := func(m *ui.Menu, member wire.Membership) {
			choose := func() { mode.Set(""); edge = &member; action = wire.Command{} }
			if x.data.Collections != nil && len(x.data.Collections.Folders) > 1 {
				m.Item("整理作品").OnClick(func() { choose(); mode.Set("organize") })
			}
			if x.data.Extension.ID != "" {
				m.Item(x.data.Extension.Label).OnClick(func() {
					choose()
					action = wire.Command{Op: "preview", Edge: edge.ID, Revision: x.data.Extension.Revision}
					x.send(action, func(r wire.Reply) { action.Preview = r.Preview; action.Op = "unlink"; mode.Set("remove") })
				})
			} else if x.data.Collections != nil {
				m.Item("从这个收藏夹移除").OnClick(func() { choose(); mode.Set("remove") })
			}
		}
		if len(memberships) < 2 {
			commands(m, *edge)
			return
		}
		for _, member := range memberships {
			m.Submenu("收藏夹 · "+member.Folder, func(sub *ui.Menu) { commands(sub, member) })
		}
	}
	ui.Column().Style(full, s.Padding(gap), s.Gap(8), s.Background(func() s.Color {
		if edge != nil && selected.Get() == key {
			return selectedWash
		}
		return surface
	})).Children(func() {
		card := ui.Row().Style(full, s.Wrap(true), s.Align(s.Center), s.Gap(10)).Focusable().Label("作品操作").PopoverMenu(menu)
		if edge != nil {
			card.OnClick(pick)
			if x.data.Collections != nil {
				card.Drag(*edge)
			}
		} else {
			card.OnClick(info)
		}
		card.Children(func() {
			x.workTitle(it, label)
			if it.Year != 0 {
				note(fmt.Sprint(it.Year))
			}
			if it.Kind == "online" {
				x.linkButton(it.ExternalURL)
			} else if it.ID != "" {
				tool(op, func() { x.open(it) }).Style(s.TextColor(accent))
			}
			moreMenu(menu)
		})
		if it.Resume > 0 {
			switch it.Kind {
			case "video", "audio":
				prefix := "上次看到"
				if it.Kind == "audio" {
					prefix = "上次听到"
				}
				label := prefix + " " + timestamp(it.Resume)
				if it.Resume < 1000 {
					label = prefix + "不足 1 秒"
				}
				if it.DurationMS > 0 {
					label += " / " + timestamp(it.DurationMS)
				}
				note(label)
			case "book", "comic":
				note(fmt.Sprintf("上次读到第 %d 页  ·  共 %d 页", it.Resume+1, it.Pages))
			}
		}
		ui.Dynamic(func() {
			switch mode.Get() {
			case "edit":
				x.editPanel(it, func() { mode.Set("") })
			case "info":
				if it.Directory != "" {
					note("目录  /" + it.Directory)
				}
				if x.data.CanEditMedia && it.Kind != "online" && it.ID != "" {
					button("编辑资料", func() { mode.Set("edit") })
				}
				if it.Kind == "online" {
					ui.Text(it.ExternalURL).Style(full, s.TextColor(accent), s.FontSize(14)).Selectable()
				}
				for _, pair := range [][2]string{{"作者", it.Author}, {"别名", it.Alias}, {"标签", it.Tags}, {"简介", it.Summary}} {
					if pair[1] != "" {
						note(pair[0] + "  " + pair[1])
					}
				}
			case "add":
				x.collectionPicker(it.ID, "收藏夹名称", "保存", func(folder, id string, create bool) {
					cmd := wire.Command{CollectionID: id, NewCollection: create, Op: "add", Item: it.ID, Folder: folder}
					if c := x.data.Collections; c != nil {
						cmd.Revision = c.Revision
					}
					x.update(cmd)
				}, func() { mode.Set("") })
			case "organize":
				x.organizeMembership(*edge, func() { mode.Set("") })
			case "remove":
				line(func() {
					note("仅从「" + edge.Folder + "」移除，保留文件和其他收藏。")
					primary("确认移除", func() {
						if action.Op == "unlink" {
							x.update(action)
						} else {
							x.editCollection(wire.CollectionEdit{Action: "unlinkItem", Edge: edge.ID})
						}
					})
					button("取消", func() { mode.Set("") })
				})
			}
		})
	})
}
func (x *screen) preferences() {
	x.familySettings()
	x.connectionButton()
	if x.data.CanManageFolders {
		button("扫描与存储", func() {
			if !x.busy {
				x.notice.Set("")
				x.page.Set("folders")
			}
		})
	}
	heading("显示和收藏")
	x.themeSelector()
	line(func() {
		note("当前设备的列表密度")
		for _, p := range []struct{ id, title string }{{"compact", "紧凑"}, {"comfortable", "宽松"}} {
			label := p.title
			if x.density == p.id {
				label = "✓ " + label
			}
			button(label, func() {
				if settings.NewDevice(x.instance, x.data.Account).Save(p.id) != nil {
					x.notice.Set("设备设置保存失败")
					return
				}
				x.refresh()
			})
		}
	})
	line(func() {
		note("账号收藏排序")
		for _, v := range []string{"recent", "title"} {
			label := map[string]string{"recent": "最近添加", "title": "标题"}[v]
			if x.data.Sort == v {
				label = "✓ " + label
			}
			button(label, func() { x.update(wire.Command{Op: "preferences", Enabled: x.data.Enabled, Sort: v}) })
		}
	})
	line(func() {
		label := "开启收藏整理"
		if x.data.Enabled {
			label = "停用收藏整理"
		}
		button(label, func() { x.update(wire.Command{Op: "preferences", Enabled: !x.data.Enabled, Sort: x.data.Sort}) })
		note(x.data.Extension.Version)
	})
	if x.remote != nil {
		button("管理登录设备", func() {
			if !x.busy {
				x.page.Set("devices")
			}
		})
	}
	if len(x.data.Providers) > 0 {
		x.sourcePreferences()
	}
}
