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
		return tr("devices.useOnlyInAPrivateBrowser")
	case "windows":
		return tr("devices.storedInWindowsCredentialManagerSigning")
	default:
		return tr("devices.thisSystemKeepsTheSessionIn")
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
	x.resetThemes()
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
		button(tr("common.back"), func() {
			if !x.busy {
				x.page.Set("library")
			}
		})
		x.heading(tr("devices.signedInDevices"))
		ui.Box().Style(s.Grow(1))
		button(tr("devices.refreshList"), list)
	})
	ui.Dynamic(func() {
		reply := result.Get()
		if reply == nil {
			note(tr("devices.loadingDevices"))
			return
		}
		if reply.DeviceID != "" {
			line(func() {
				button(tr("devices.renewSession"), x.renew)
				note(tr("devices.renewsThisSessionWithoutExtendingThe"))
			})
		}
		if len(reply.Devices) == 0 {
			note(tr("devices.noRememberedDevicesSelectRememberThis"))
		}
		for _, d := range reply.Devices {
			title := d.Name
			if title == "" {
				title = tr("devices.unnamedDevice")
			}
			if d.Current {
				title += tr("devices.thisDevice")
			}
			ui.Column().Style(full, s.Padding(14), s.Gap(8), s.Background(surface)).Children(func() {
				line(func() {
					ui.Text(title).Style(s.Grow(1), s.FontSize(16), s.TextColor(ink))
					button(tr("devices.revoke"), func() {
						if !x.busy {
							pending.Set(d.ID)
						}
					})
				})
				note(tr("devices.lastUsed") + deviceTime(d.LastUsedAt) + tr("devices.expires") + deviceTime(d.ExpiresAt))
				ui.Dynamic(func() {
					if pending.Get() != d.ID {
						return
					}
					line(func() {
						note(tr("devices.revokingThisDeviceWillRequireA"))
						button(tr("common.cancel"), func() {
							if !x.busy {
								pending.Set("")
							}
						})
						primary(tr("devices.confirmRevocation"), func() {
							x.async(func() (wire.Reply, error) { return x.remote.Revoke(context.Background(), d.ID) }, func(r wire.Reply) {
								if d.Current || x.remote.ViewID() == "" {
									x.broadcast()
									x.signedOut()
									x.notice.Set(tr("devices.deviceRevoked"))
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
