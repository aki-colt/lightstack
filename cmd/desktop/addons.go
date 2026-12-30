package main

import (
	"errors"
	"runtime"

	"github.com/aki-colt/lightstack/cmd/desktop/internal/skin"
	"github.com/aki-colt/lightstack/internal/addons"
	"github.com/aki-colt/lightstack/internal/client"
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
	x.themeRevision = ""
	x.setThemes(&addons.State{})
}

func (x *screen) loadThemes(device settings.Device) {
	if x.themes != nil && device != x.themeScope {
		x.themeScope = device
		if runtime.GOOS == "js" {
			x.syncWebThemes()
			return
		}
		state := addons.Load(device.Themes())
		x.setThemes(&state)
	}
}

func (x *screen) themeHeader() {
	state := x.themes.Get()
	mark := x.skin.Mark(brandMark).Style(s.Width(34), s.Height(34)).Label("LightStack")
	if x.data.Account != "" {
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
		d := &themeDialog{x: x, status: ui.NewSignal(""), confirm: ui.NewSignal(""), previewID: ui.NewSignal(""), preview: ui.NewSignal[*ui.Bitmap](nil), entries: ui.NewSignal[*addons.Index](nil)}
		styled(panel.Style(s.Width(s.Percent(94)), s.MaxWidth(690), s.Height(s.Percent(85)), s.MaxHeight(func() float32 {
			if d.entries.Get() == nil && len(x.themes.Get().Themes) == 0 {
				return 248
			}
			return 650
		}), s.Background(paper), s.Padding(18), s.Radius(3), s.Gap(12)), "dialog", "themes.dialog")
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
						note(themeLabel("addons.installed", "addons.onServer"))
					} else {
						note(themeLabel("addons.emptyLocal", "addons.emptyServer"))
					}
					for _, p := range st.Themes {
						d.installed(p, *st)
					}
				})
				line(func() {
					if x.data.HasAddons {
						ui.Dynamic(func() {
							if d.entries.Get() == nil {
								primary(tr("addons.browse"), d.browse)
							} else {
								tool(tr("addons.refresh"), d.browse)
							}
						})
					}
					button(tr("addons.zip"), d.importZIP)
				})
				if !x.data.HasAddons {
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

func themeLabel(local, web string) string {
	if runtime.GOOS == "js" {
		return tr(web)
	}
	return tr(local)
}

func (x *screen) applyWebThemes(r wire.Reply) bool {
	s, err := addons.ParseState(string(r.AddonData))
	if err != nil {
		return false
	}
	x.themeRevision = r.ThemeRevision
	x.setThemes(&s)
	x.applyTheme(x.themeScope.Appearance())
	return true
}

func (x *screen) syncWebThemes() {
	fail := func(error) { x.notice.Set(tr("addons.syncError")) }
	x.withFeedback(x.command(wire.Command{Op: "addons.state"}), func(r wire.Reply) {
		if !x.applyWebThemes(r) {
			fail(nil)
		}
	}, fail)
}

func (d *themeDialog) web(cmd wire.Command) {
	x := d.x
	if x.busy || d.closed {
		return
	}
	cmd.Stamp = x.themeRevision
	d.status.Set(tr("addons.loading"))
	x.withFeedback(x.command(cmd), func(r wire.Reply) {
		ok := x.applyWebThemes(r)
		if !d.closed {
			d.confirm.Set("")
			if ok {
				d.status.Set(tr("addons.serverSaved"))
			} else {
				d.status.Set(tr("addons.syncError"))
			}
		}
	}, func(err error) {
		if errors.Is(err, client.ErrConflict) {
			x.syncWebThemes()
			if !d.closed {
				d.status.Set(tr("addons.changed"))
			}
		} else if !d.closed {
			d.status.Set(tr("addons.error"))
		}
	})
}

func (d *themeDialog) importZIP() {
	if d.x.busy {
		return
	}
	gen := d.x.generation
	d.x.pickTheme(func(data []byte, err error) {
		if d.closed || gen != d.x.generation {
			return
		}
		if err != nil || d.x.busy {
			d.status.Set(tr("addons.error"))
			return
		}
		if data == nil {
			return
		}
		if runtime.GOOS == "js" {
			d.web(wire.Command{Op: "addons.import", ThemeZIP: data})
			return
		}
		next, err := d.x.themes.Peek().Import(data)
		if err != nil {
			d.status.Set(tr("addons.error"))
			return
		}
		d.save(next)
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
	change := func(op, id string, s addons.State) {
		if runtime.GOOS == "js" {
			d.web(wire.Command{Op: op, Item: id})
			return
		}
		d.save(s)
	}
	ui.Column().Style(full, s.Background(surface), s.Padding(12), s.Gap(8)).Children(func() {
		line(func() {
			ui.Text(p.Name + "  " + p.Version).Style(s.TextColor(ink))
			if snapshot.Active == p.ID {
				note(tr("addons.active"))
			}
		})
		line(func() {
			if d.confirm.Get() == p.ID {
				button(tr("addons.confirm"), func() { change("addons.remove", p.ID, snapshot.Remove(p.ID)) })
				tool(tr("addons.cancel"), func() { d.confirm.Set("") })
				return
			}
			if snapshot.Active == p.ID {
				button(tr("addons.restore"), func() { snapshot.Active = ""; change("addons.select", "", snapshot) })
			} else {
				primary(tr("addons.use"), func() { snapshot.Active = p.ID; change("addons.select", p.ID, snapshot) })
			}
			if snapshot.Previous != nil && snapshot.Previous.ID == p.ID {
				button(tr("addons.rollback"), func() { change("addons.rollback", p.ID, snapshot.Rollback(p.ID)) })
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
	if old := d.x.themes.Peek(); len(old.Themes) >= 5 && old.Find(e.ID) == nil {
		d.status.Set(tr("addons.limit"))
		return
	}
	if runtime.GOOS == "js" {
		d.web(wire.Command{Op: "addons.install", Item: e.ID, Revision: e.Package.SHA256, Enabled: enable})
		return
	}
	d.request(wire.Command{Op: "addons.package", Item: e.ID, Revision: e.Package.SHA256}, func(data []byte) bool {
		old := d.x.themes.Peek()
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
