// Command desktop shares a single Go view between native windows and browsers.
package main

import (
	"context"
	"errors"
	"fmt"
	"github.com/aki-colt/lightstack/internal/locale"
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
	language        *ui.Signal[string]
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
	initLanguage()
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
	x.language = ui.NewSignal("")
	x.cinema = ui.NewSignal(false)
	x.context = ui.Current()
	x.applyTheme("system")
	x.page = ui.NewSignal("loading")
	x.notice = ui.NewSignal(tr("connections.loadingLibrary"))
	if x.remote != nil {
		x.watchSessions()
	}
	ui.Column().Style(full, s.Height(s.Fill), s.Background(paper)).Children(func() {
		ui.Dynamic(func() {
			x.language.Get()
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
							note(tr("account.localLibrary"))
						}
						if (p == "library" || p == "devices") && x.remote != nil {
							button(tr("nav.signOut"), x.logout)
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
					x.language.Get()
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
						button(tr("account.reconnect"), x.start)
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
						x.notice.Set(tr("account.signedOutLocallyCredentialDeletionAnd"))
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
			return result, errors.New(tr("family.failed"))
		}
		if c.Op == "sources.search" && err != nil && !errors.Is(err, client.ErrLogin) && !errors.Is(err, client.ErrStale) {
			return wire.Reply{}, errors.New(tr("account.searchFailedRefreshAndCheckYour"))
		}
		if c.Op == "sources.set" && err != nil && !errors.Is(err, client.ErrLogin) && !errors.Is(err, client.ErrStale) {
			return wire.Reply{}, errors.New(tr("account.sourceUpdateUnconfirmedRefreshAndCheck"))
		}
		return result, err
	}, done)
}
func (x *screen) login() {
	name, key := ui.NewSignal(""), ui.NewSignal("")
	remember, deviceName := ui.NewSignal(false), ui.NewSignal("")
	ui.Column().Style(s.MaxWidth(380), full, s.Gap(16), s.PaddingTop(45)).Children(func() {
		heading(tr("account.connectToLibrary"))
		if x.remote != nil {
			note(strings.TrimSuffix(x.remote.Base, "/api/v1/"))
		}
		ui.TextInput(name).Label(tr("account.account")).Placeholder(tr("account.account")).Style(full)
		ui.TextInput(key).Password(true).Label(tr("account.accessKey")).Placeholder(tr("account.accessKey")).Style(full)
		ui.Checkbox(remember, tr("account.rememberThisDeviceFor30Days"))
		ui.Dynamic(func() {
			if remember.Get() {
				ui.TextInput(deviceName).Label(tr("account.deviceName")).Placeholder(tr("account.deviceNameOptional")).Style(full)
				note(deviceHint())
			}
		})
		primary(tr("account.signIn"), func() {
			if x.busy {
				return
			}
			v := wire.Login{Account: strings.TrimSpace(name.Peek()), Key: key.Peek(), Remember: remember.Peek()}
			if v.Remember {
				v.DeviceName = strings.TrimSpace(deviceName.Peek())
				if len([]rune(v.DeviceName)) > 64 {
					x.notice.Set(tr("account.useUpTo64Characters"))
					return
				}
			}
			key.Set("")
			x.async(func() (wire.Reply, error) { return wire.Reply{}, x.remote.Login(context.Background(), v) }, x.signedIn)
		})
		button(tr("account.useRememberedDevice"), x.renew)
		x.connectionButton()
		x.languages()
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
		x.notice.Set(tr("account.credentialManagerUnavailableSessionKeptIn"))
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
		if x.data.Shelf != "" && t != "nav.collections" && t != "nav.library" {
			x.send(wire.Command{Op: "library"}, x.showLibrary)
			return
		}
		tab.Set(t)
	}
	x.navigation(tab, choose)
	ui.Dynamic(func() {
		if x.data.SourceWarning {
			note(tr("library.sourceSettingsUnavailableExternalSearchDisabled"))
		}
		if x.data.Unavailable > 0 {
			note(fmt.Sprintf(tr("library.unavailableWorksDCheckStorageAnd"), x.data.Unavailable))
		}
		switch tab.Get() {
		case discoveryTab:
			x.discovery(discovery, func() { choose("nav.settings") })
		case "nav.folders":
			if len(x.data.DiskRoots) == 0 {
				x.byDirectory(directory)
			} else {
				legacy := ui.NewSignal(false)
				ui.Dynamic(func() {
					if legacy.Get() {
						button(tr("library.backToDiskFolders"), func() { legacy.Set(false) })
						x.byDirectory(directory)
					} else {
						x.diskPanel(nil).render()
						tool(tr("library.otherFoldersAndManagedFiles"), func() { legacy.Set(true) })
					}
				})
			}
		case "nav.collections":
			x.favorites()
		case "nav.settings":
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
		return tr("library.image"), tr("library.view")
	case "comic":
		return tr("library.comic"), tr("library.read")
	case "book":
		return tr("library.text"), tr("library.read")
	case "audio":
		return tr("library.audio"), tr("library.play")
	default:
		return tr("library.video"), tr("library.play")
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
			m.Item(tr("library.details")).OnClick(info)
		}
		if edge == nil {
			m.Item(tr("library.save")).OnClick(func() { mode.Set("add") })
			return
		}
		commands := func(m *ui.Menu, member wire.Membership) {
			choose := func() { mode.Set(""); edge = &member; action = wire.Command{} }
			if x.data.Collections != nil && len(x.data.Collections.Folders) > 1 {
				m.Item(tr("library.organize")).OnClick(func() { choose(); mode.Set("organize") })
			}
			if x.data.Extension.ID != "" {
				m.Item(locale.Builtin(x.data.Extension.Label, "collections.removeHere")).OnClick(func() {
					choose()
					action = wire.Command{Op: "preview", Edge: edge.ID, Revision: x.data.Extension.Revision}
					x.send(action, func(r wire.Reply) { action.Preview = r.Preview; action.Op = "unlink"; mode.Set("remove") })
				})
			} else if x.data.Collections != nil {
				m.Item(tr("collections.removeHere")).OnClick(func() { choose(); mode.Set("remove") })
			}
		}
		if len(memberships) < 2 {
			commands(m, *edge)
			return
		}
		for _, member := range memberships {
			m.Submenu(tr("library.collection")+member.Folder, func(sub *ui.Menu) { commands(sub, member) })
		}
	}
	ui.Column().Style(full, s.Padding(gap), s.Gap(8), s.Background(func() s.Color {
		if edge != nil && selected.Get() == key {
			return selectedWash
		}
		return surface
	})).Children(func() {
		card := ui.Row().Style(full, s.Wrap(true), s.Align(s.Center), s.Gap(10)).Focusable().Label(tr("library.workActions")).PopoverMenu(menu)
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
				prefix := tr("library.watchedTo")
				if it.Kind == "audio" {
					prefix = tr("library.listenedTo")
				}
				label := prefix + " " + timestamp(it.Resume)
				if it.Resume < 1000 {
					label = prefix + tr("library.under1S")
				}
				if it.DurationMS > 0 {
					label += " / " + timestamp(it.DurationMS)
				}
				note(label)
			case "book", "comic":
				note(fmt.Sprintf(tr("library.lastReadPageDOfD"), it.Resume+1, it.Pages))
			}
		}
		ui.Dynamic(func() {
			switch mode.Get() {
			case "edit":
				x.editPanel(it, func() { mode.Set("") })
			case "info":
				if it.Directory != "" {
					note(tr("library.folder") + displayDirectory(it.Directory))
				}
				if x.data.CanEditMedia && it.Kind != "online" && it.ID != "" {
					button(tr("metadata.editDetails"), func() { mode.Set("edit") })
				}
				if it.Kind == "online" {
					ui.Text(it.ExternalURL).Style(full, s.TextColor(accent), s.FontSize(14)).Selectable()
				}
				for _, pair := range [][2]string{{tr("metadata.author"), it.Author}, {tr("metadata.alias"), it.Alias}, {tr("metadata.tags"), it.Tags}, {tr("metadata.summary"), it.Summary}} {
					if pair[1] != "" {
						note(pair[0] + "  " + pair[1])
					}
				}
			case "add":
				x.collectionPicker(it.ID, tr("collections.collectionName"), tr("metadata.save"), func(folder, id string, create bool) {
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
					note(tr("metadata.removeFrom") + edge.Folder + tr("metadata.onlyFilesAndOtherCollectionsWill"))
					primary(tr("metadata.remove"), func() {
						if action.Op == "unlink" {
							x.update(action)
						} else {
							x.editCollection(wire.CollectionEdit{Action: "unlinkItem", Edge: edge.ID})
						}
					})
					button(tr("common.cancel"), func() { mode.Set("") })
				})
			}
		})
	})
}
func (x *screen) preferences() {
	x.languages()
	x.familySettings()
	x.connectionButton()
	if x.data.CanManageFolders {
		button(tr("scan.scanAndStorage"), func() {
			if !x.busy {
				x.notice.Set("")
				x.page.Set("folders")
			}
		})
	}
	heading(tr("settings.displayAndCollections"))
	x.themeSelector()
	line(func() {
		note(tr("settings.listDensityOnThisDevice"))
		for _, p := range []struct{ id, title string }{{"compact", tr("settings.compact")}, {"comfortable", tr("settings.spacious")}} {
			label := p.title
			if x.density == p.id {
				label = "✓ " + label
			}
			button(label, func() {
				if settings.NewDevice(x.instance, x.data.Account).Save(p.id) != nil {
					x.notice.Set(tr("settings.couldNotSaveDeviceSettings"))
					return
				}
				x.refresh()
			})
		}
	})
	line(func() {
		note(tr("settings.collectionOrder"))
		for _, v := range []string{"recent", "title"} {
			label := map[string]string{"recent": tr("settings.recentlyAdded"), "title": tr("settings.title")}[v]
			if x.data.Sort == v {
				label = "✓ " + label
			}
			button(label, func() { x.update(wire.Command{Op: "preferences", Enabled: x.data.Enabled, Sort: v}) })
		}
	})
	line(func() {
		label := tr("settings.enableCollectionTools")
		if x.data.Enabled {
			label = tr("settings.disableCollectionTools")
		}
		button(label, func() { x.update(wire.Command{Op: "preferences", Enabled: !x.data.Enabled, Sort: x.data.Sort}) })
		note(x.data.Extension.Version)
	})
	if x.remote != nil {
		button(tr("settings.manageDevices"), func() {
			if !x.busy {
				x.page.Set("devices")
			}
		})
	}
	if len(x.data.Providers) > 0 {
		x.sourcePreferences()
	}
}
