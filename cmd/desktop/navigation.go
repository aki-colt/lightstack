package main

import (
	"github.com/aki-colt/lightstack/internal/addons"
	"github.com/aki-colt/lightstack/internal/wire"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var wash = s.RGBA(85, 150, 155, .10)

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
					slot := addons.Slot(key)
					if key == discoveryTab {
						slot = "nav.discovery"
					}
					x.skin.Tab(slot, label, click, func() {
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
			styled(ui.Row().Style(s.MaxWidth(s.Percent(100)), s.Wrap(true), s.Align(s.Center), s.Gap(4)), "toolbar", "").Children(func() {
				if x.data.DownloadsEnabled {
					navCommand("nav.downloads", func() {
						if !x.busy {
							x.notice.Set("")
							x.page.Set("downloads")
						}
					})
				}
				navCommand("nav.refresh", func() {
					if !x.busy {
						x.covers.reset()
						x.refresh()
					}
				})
				navCommand("nav.settings", func() { choose("nav.settings") }, s.TextColor(func() s.Color {
					if tab.Get() == "nav.settings" {
						return accent
					}
					return quiet
				}))
				if len(x.data.Destinations) > 0 {
					uploadAction("nav.upload", tr("nav.upload"), func() {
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
	menuTrigger(tr("disk.more")).PopoverMenuButton(menu)
}
