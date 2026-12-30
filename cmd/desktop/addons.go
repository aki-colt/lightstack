package main

import (
	"github.com/aki-colt/lightstack/cmd/desktop/internal/skin"
	"github.com/aki-colt/lightstack/internal/addons"
	"github.com/aki-colt/lightstack/internal/extensions/settings"
	"github.com/aki-colt/lightstack/internal/wire"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func (x *screen) resetThemes() {
	if x.manager == nil {
		return
	}
	x.manager.Set(false)
	x.themeScope = settings.Device{}
	x.setThemes(&addons.State{})
}

func (x *screen) loadThemes(device settings.Device) {
	if x.themes != nil && device != x.themeScope {
		x.themeScope = device
		state := addons.Load(device.Themes())
		x.setThemes(&state)
	}
}

func (x *screen) themeHeader() {
	state := x.themes.Get()
	mark := x.skin.Mark(brandMark).Style(s.Width(34), s.Height(34)).Label("LightStack")
	if x.data.HasAddons || len(state.Themes) > 0 {
		mark.Focusable().Tooltip(tr("addons.menu")).OnClick(func() { x.manager.Set(true) })
	} else {
		mark.Tooltip("LightStack")
	}
	if art := state.Current(); x.page.Get() == "library" && art != nil {
		x.skin.Background(addons.LibraryHeader, art.Name)
		return
	}
	ui.Box().Style(s.Grow(1))
}
func (x *screen) setThemes(state *addons.State) {
	x.skin = skin.Resolve(state.Current())
	x.themes.Set(state)
}

type themeDialog struct {
	closed                     bool
	x                          *screen
	status, confirm, previewID *ui.Signal[string]
	preview                    *ui.Signal[*ui.Bitmap]
	entries                    *ui.Signal[*addons.Index]
}

func (x *screen) themeDialog() {
	ui.Dialog(x.manager, func(panel ui.Element) {
		styled(panel.Style(s.Width(s.Percent(94)), s.MaxWidth(690), s.Height(s.Percent(85)), s.MaxHeight(650), s.Background(paper), s.Padding(18), s.Radius(3), s.Gap(12)), "dialog", "themes.dialog")
		d := &themeDialog{x: x, status: ui.NewSignal(""), confirm: ui.NewSignal(""), previewID: ui.NewSignal(""), preview: ui.NewSignal[*ui.Bitmap](nil), entries: ui.NewSignal[*addons.Index](nil)}
		ui.OnCleanup(func() { d.closed = true })
		line(func() {
			x.heading(tr("addons.themes"))
			ui.Box().Style(s.Grow(1))
			button(tr("addons.close"), func() { x.manager.Set(false) })
		})
		ui.ScrollView().Style(full, s.Grow(1)).Children(func() {
			ui.Column().Style(full, s.Gap(12)).Children(func() {
				ui.Dynamic(func() {
					st := x.themes.Get()
					if len(st.Themes) > 0 {
						note(tr("addons.installed"))
					}
					for _, p := range st.Themes {
						d.installed(p, *st)
					}
				})
				if x.data.HasAddons {
					ui.Dynamic(func() {
						title := tr("addons.browse")
						if d.entries.Get() != nil {
							title = tr("addons.refresh")
						}
						button(title, d.browse)
					})
				} else {
					note(tr("addons.offline"))
				}
				ui.Dynamic(func() {
					index := d.entries.Get()
					if index == nil {
						return
					}
					count := 0
					for _, e := range index.Entries {
						if !e.Compatible() {
							continue
						}
						count++
						d.listing(e)
					}
					if count == 0 {
						note(tr("addons.empty"))
					}
				})
			})
		})
		ui.Text(func() string { return d.status.Get() }).Style(full, s.TextColor(quiet), s.FontSize(14))
	})
}

func (d *themeDialog) save(s addons.State) {
	x := d.x
	raw, err := s.Encode()
	if err != nil || x.themeScope.SaveThemes(raw) != nil {
		d.status.Set(tr("addons.failed"))
		return
	}
	x.setThemes(&s)
	x.applyTheme(x.themeScope.Appearance())
	d.confirm.Set("")
	d.status.Set(tr("addons.saved"))
}

func (d *themeDialog) installed(p addons.Package, snapshot addons.State) {
	ui.Column().Style(full, s.Background(surface), s.Padding(12), s.Gap(8)).Children(func() {
		line(func() {
			ui.Text(p.Name + "  " + p.Version).Style(s.TextColor(ink))
			if snapshot.Active == p.ID {
				note(tr("addons.active"))
			}
		})
		line(func() {
			if d.confirm.Get() == p.ID {
				button(tr("addons.confirm"), func() { d.save(snapshot.Remove(p.ID)) })
				tool(tr("addons.cancel"), func() { d.confirm.Set("") })
				return
			}
			if snapshot.Active == p.ID {
				button(tr("addons.restore"), func() { snapshot.Active = ""; d.save(snapshot) })
			} else {
				primary(tr("addons.use"), func() { snapshot.Active = p.ID; d.save(snapshot) })
			}
			if snapshot.Previous != nil && snapshot.Previous.ID == p.ID {
				button(tr("addons.rollback"), func() { d.save(snapshot.Rollback(p.ID)) })
			}
			tool(tr("addons.remove"), func() { d.confirm.Set(p.ID) })
		})
	})
}
func (d *themeDialog) request(cmd wire.Command, accept func([]byte) bool) {
	x := d.x
	if x.busy {
		return
	}
	d.status.Set(tr("addons.loading"))
	failed := func(error) {
		if !d.closed {
			d.status.Set(tr("addons.error"))
		}
	}
	x.withFeedback(x.command(cmd), func(r wire.Reply) {
		if d.closed {
			return
		}
		d.status.Set("")
		if !accept(r.AddonData) {
			failed(nil)
		}
	}, failed)
}
func (d *themeDialog) browse() {
	d.request(wire.Command{Op: "addons.list"}, func(data []byte) bool {
		index, err := addons.Parse(data)
		if err != nil {
			return false
		}
		d.previewID.Set("")
		d.preview.Set(nil)
		d.entries.Set(&index)
		return true
	})
}
func (d *themeDialog) listing(e addons.Entry) {
	ui.Column().Style(full, s.Background(surface), s.Padding(14), s.Gap(10)).Children(func() {
		ui.Text(e.Name).Style(full, s.TextColor(ink), s.FontSize(19))
		note(e.Author + "  ·  " + e.Version)
		ui.Text(e.Description).Style(full, s.TextColor(ink), s.FontSize(15))
		note(e.Changes)
		if d.previewID.Get() == e.ID && d.preview.Get() != nil {
			ui.Image(d.preview.Get()).Fit(ui.Contain).Style(full, s.Height(172)).Label(e.Name)
		}
		line(func() {
			if d.previewID.Get() != e.ID {
				button(tr("addons.preview"), func() {
					d.request(wire.Command{Op: "addons.preview", Item: e.ID, Revision: e.Preview.SHA256}, func(data []byte) bool {
						if !e.CheckPreview(data) {
							return false
						}
						b, err := ui.DecodeBitmap(data)
						if err != nil {
							return false
						}
						d.preview.Set(b)
						d.previewID.Set(e.ID)
						return true
					})
				})
			}
			old := d.x.themes.Get().Find(e.ID)
			if old == nil {
				primary(tr("addons.useNow"), func() { d.install(e, true) })
				tool(tr("addons.install"), func() { d.install(e, false) })
			} else if addons.Newer(e.Version, old.Version) {
				primary(tr("addons.upgrade"), func() { d.install(e, false) })
			}
		})
	})
}
func (d *themeDialog) install(e addons.Entry, enable bool) {
	d.request(wire.Command{Op: "addons.package", Item: e.ID, Revision: e.Package.SHA256}, func(data []byte) bool {
		old := d.x.themes.Peek()
		if len(old.Themes) >= 5 && old.Find(e.ID) == nil {
			d.status.Set(tr("addons.limit"))
			return true
		}
		next, err := old.Install(e, data)
		if err != nil {
			return false
		}
		if enable {
			next.Active = e.ID
		}
		d.save(next)
		return true
	})
}
