package main

import (
	"context"
	"runtime"
	"time"

	"github.com/aki-colt/lightstack/internal/wire"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func deviceHint() string {
	switch runtime.GOOS {
	case "js":
		return "仅在私人浏览器中使用。退出后会撤销此设备。"
	case "windows":
		return "续期凭据保存在 Windows 凭据管理器中。退出后会撤销此设备。"
	default:
		return "此系统仅在程序运行期间保留登录，关闭后需要重新登录。"
	}
}

func (x *screen) start() {
	if x.remote == nil || x.remote.ViewID() != "" {
		x.refresh()
		return
	}
	x.async(func() (wire.Reply, error) { return x.remote.Start(context.Background()) }, x.showLibrary)
}

func (x *screen) broadcast() {
	if x.announce != nil {
		x.announce()
	}
}

func (x *screen) signedIn(wire.Reply) {
	x.broadcast()
	x.page.Set("loading")
	x.refresh()
}

func (x *screen) signedOut() {
	x.covers.reset()
	x.collectionTrail = nil
	x.generation++
	x.busy = false
	x.data = wire.Reply{}
	x.applyTheme("system")
	x.entry = wire.Reply{}
	x.current = wire.Item{}
	x.tab, x.density = "", ""
	x.page.Set("login")
}

func (x *screen) renew() {
	x.async(func() (wire.Reply, error) { return x.remote.Refresh(context.Background()) }, x.signedIn)
}

func (x *screen) devices() {
	result := ui.NewSignal[*wire.Reply](nil)
	pending := ui.NewSignal("")
	show := func(r wire.Reply) {
		pending.Set("")
		result.Set(&r)
	}
	list := func() {
		x.async(func() (wire.Reply, error) { return x.remote.Devices(context.Background()) }, show)
	}
	line(func() {
		button("返回", func() {
			if !x.busy {
				x.page.Set("library")
			}
		})
		heading("登录设备")
		ui.Box().Style(s.Grow(1))
		button("刷新列表", list)
	})
	ui.Dynamic(func() {
		reply := result.Get()
		if reply == nil {
			note("正在读取设备列表…")
			return
		}
		if reply.DeviceID != "" {
			line(func() {
				button("续期登录", x.renew)
				note("仅更新当前登录，不延长 30 天期限。")
			})
		}
		if len(reply.Devices) == 0 {
			note("没有已记住的设备。登录时可选择记住此设备 30 天。")
		}
		for _, d := range reply.Devices {
			title := d.Name
			if title == "" {
				title = "未命名设备"
			}
			if d.Current {
				title += "  ·  当前设备"
			}
			ui.Column().Style(full, s.Padding(14), s.Gap(8), s.Background(surface)).Children(func() {
				line(func() {
					ui.Text(title).Style(s.Grow(1), s.FontSize(16), s.TextColor(ink))
					button("撤销", func() {
						if !x.busy {
							pending.Set(d.ID)
						}
					})
				})
				note("上次使用 " + deviceTime(d.LastUsedAt) + "   到期 " + deviceTime(d.ExpiresAt))
				ui.Dynamic(func() {
					if pending.Get() != d.ID {
						return
					}
					line(func() {
						note("撤销后，此设备需要重新登录。")
						button("取消", func() {
							if !x.busy {
								pending.Set("")
							}
						})
						primary("确认撤销", func() {
							x.async(func() (wire.Reply, error) { return x.remote.Revoke(context.Background(), d.ID) }, func(r wire.Reply) {
								if d.Current || x.remote.ViewID() == "" {
									x.broadcast()
									x.signedOut()
									x.notice.Set("此设备已撤销")
									return
								}
								show(r)
							})
						})
					})
				})
			})
		}
	})
	cancel := x.context.After(time.Millisecond, list)
	ui.OnCleanup(cancel)
}

func deviceTime(seconds int64) string {
	if seconds <= 0 {
		return "—"
	}
	return time.Unix(seconds, 0).Local().Format("2006-01-02 15:04")
}
