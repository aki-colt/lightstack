package main

import (
	"github.com/aki-colt/lightstack/internal/wire"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var wash = s.RGBA(85, 150, 155, .10)

func tool(label string, fn func()) ui.Element {
	return button(label, fn).Style(s.Background(s.Transparent), s.TextColor(ink), s.BorderWidth(0), s.PaddingX(8), s.PaddingY(8), s.Hover(s.Background(wash)))
}

func rule() {
	ui.Box().Style(full, s.Height(1), s.Background(s.RGBA(120, 142, 148, .22)))
}

func (x *screen) navigation(tab *ui.Signal[string], choose func(string)) {
	ui.Row().Style(full, s.Align(s.Center), s.Wrap(true), s.Gap(10)).Children(func() {
		link := func(label, key string) {
			active := func() bool { return tab.Get() == key || (tab.Get() == "" && key == "资源库") }
			ui.Column().Style(s.Gap(4)).Children(func() {
				tool(label, func() { choose(key) }).Style(s.FontSize(16), s.TextColor(func() s.Color {
					if active() {
						return accent
					}
					return quiet
				}))
				ui.Box().Style(full, s.Height(3), s.Background(func() s.Color {
					if active() {
						return accent
					}
					return s.Transparent
				}))
			})
		}
		for _, t := range []string{"原始目录", "资源库", "收藏夹"} {
			link(t, t)
		}
		if hasDiscovery(x.data) {
			link(discoveryLabel(x.data.DiscoveryTitle), discoveryTab)
		}
		ui.Box().Style(s.Grow(1))
		ui.Row().Style(s.Align(s.Center), s.Gap(4)).Children(func() {
			if x.data.DownloadsEnabled {
				tool("下载任务", func() {
					if !x.busy {
						x.notice.Set("")
						x.page.Set("downloads")
					}
				})
			}
			tool("刷新", func() {
				if !x.busy {
					x.covers.reset()
					x.refresh()
				}
			})
			tool("设置", func() { choose("设置") }).Style(s.TextColor(func() s.Color {
				if tab.Get() == "设置" {
					return accent
				}
				return quiet
			}))
			if len(x.data.Destinations) > 0 {
				primary("上传", func() {
					if !x.busy {
						x.notice.Set("")
						if x.data.Shelf != "" {
							x.send(wire.Command{Op: "library"}, func(r wire.Reply) { x.syncLibrary(r); x.page.Set("upload") })
							return
						}
						x.page.Set("upload")
					}
				})
			}
		})
	})
}

func moreMenu(menu func(*ui.Menu)) {
	ui.Button("···").Label("更多").Style(s.Background(s.Transparent), s.TextColor(quiet), s.BorderWidth(0), s.FontSize(17), s.Padding(10), s.Hover(s.Background(wash))).PopoverMenuButton(menu)
}
