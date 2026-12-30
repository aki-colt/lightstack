package main

import (
	"github.com/aki-colt/lightstack/internal/addons"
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
	ui.Dynamic(func() {
		x.themes.Get()
		layout := x.skin.Layout
		ui.Row().Style(full, s.Align(s.Center), s.Wrap(true), s.Gap(float32(layout.Gap))).Children(func() {
			link := func(label, key string) {
				active := func() bool { return tab.Get() == key || (tab.Get() == "" && key == "nav.library") }
				ui.Column().Style(s.Gap(4)).Children(func() {
					click := func() { choose(key) }
					x.skin.Tab(addons.Slot(key), label, click, func() {
						tool(label, click).Style(s.Radius(float32(layout.Radius)), s.FontSize(float32(layout.FontSize)), s.TextColor(func() s.Color {
							if active() {
								return accent
							}
							return quiet
						}))
					})
					ui.Box().Style(full, s.Height(float32(layout.Indicator)), s.Background(func() s.Color {
						if active() {
							return accent
						}
						return s.Transparent
					}))
				})
			}
			for _, t := range []string{"nav.folders", "nav.library", "nav.collections"} {
				link(tr(t), t)
			}
			if hasDiscovery(x.data) {
				link(discoveryLabel(x.data.DiscoveryTitle), discoveryTab)
			}
			ui.Box().Style(s.Grow(1))
			ui.Row().Style(s.Align(s.Center), s.Gap(4)).Children(func() {
				if x.data.DownloadsEnabled {
					tool(tr("nav.downloads"), func() {
						if !x.busy {
							x.notice.Set("")
							x.page.Set("downloads")
						}
					})
				}
				tool(tr("nav.refresh"), func() {
					if !x.busy {
						x.covers.reset()
						x.refresh()
					}
				})
				tool(tr("nav.settings"), func() { choose("nav.settings") }).Style(s.TextColor(func() s.Color {
					if tab.Get() == "nav.settings" {
						return accent
					}
					return quiet
				}))
				if len(x.data.Destinations) > 0 {
					primary(tr("nav.upload"), func() {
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
	})
}

func moreMenu(menu func(*ui.Menu)) {
	ui.Button("···").Label(tr("disk.more")).Style(s.Background(s.Transparent), s.TextColor(quiet), s.BorderWidth(0), s.FontSize(17), s.Padding(10), s.Hover(s.Background(wash))).PopoverMenuButton(menu)
}
