//go:build !js

package main

import (
	"context"
	"strings"

	"github.com/aki-colt/lightstack/internal/client"
	"github.com/aki-colt/lightstack/internal/wire"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Keep a running local profile alive while the selected server owns its work.
type librarySwitcher struct {
	local             *screen
	address, previous string
}

func desktop(lib *screen, address string) *screen {
	sw := &librarySwitcher{local: lib}
	if address != "" {
		if r, err := client.Connect(address); err == nil {
			sw.address = strings.TrimSuffix(r.Base, "api/v1/")
		}
	}
	x := &screen{switcher: sw, close: func() {
		if sw.local != nil {
			sw.local.close()
		}
	}}
	if lib != nil {
		x.api, x.instance = lib.api, lib.instance
	}
	return x
}

func (x *screen) initialConnection() {
	if x.switcher == nil || x.api != nil {
		x.start()
		return
	}
	x.switcher.previous = ""
	x.page.Set("connections")
	if x.switcher.address == "" {
		x.notice.Set(tr("connections.useHttpsWithoutCredentialsOrQuery"))
	} else {
		x.notice.Set("")
	}
}

func (x *screen) accountLabel() {
	if x.switcher == nil {
		note(x.data.Account)
		return
	}
	ui.Text(strings.TrimSuffix(x.remote.Base, "/api/v1/")+"  ·  "+x.data.Account).Style(s.TextColor(quiet), s.FontSize(13), s.MaxLines(2), s.Shrink(1))
}

func (x *screen) connectionButton() {
	if x.switcher == nil {
		return
	}
	preferenceLink(tr("connections.switchLibrary"), nil, func() {
		if x.busy {
			return
		}
		x.switcher.previous = x.page.Peek()
		x.notice.Set("")
		x.page.Set("connections")
	})
}

func (x *screen) selectLibrary(api backend, r *client.Remote, identity string) {
	x.generation++
	x.covers.reset()
	x.collectionTrail = nil
	x.api, x.remote, x.instance = api, r, identity
	x.resetThemes()
	x.current, x.entry, x.data = wire.Item{}, wire.Reply{}, wire.Reply{}
	x.tab, x.density = "", ""
	x.applyTheme("system")
	x.page.Set("loading")
	x.notice.Set(tr("connections.loadingLibrary"))
	x.start()
}

func (x *screen) useLocal() {
	sw := x.switcher
	activate := func() { x.selectLibrary(sw.local.api, nil, sw.local.instance) }
	if x.busy {
		return
	}
	if sw.local != nil {
		activate()
		return
	}
	var lib *screen
	x.notice.Set(tr("connections.openingLocalLibrary"))
	x.async(func() (wire.Reply, error) {
		var err error
		lib, err = openLocal("", "", "", nil, nil, nil)
		return wire.Reply{}, err
	}, func(wire.Reply) { sw.local = lib; activate() })
}

func (x *screen) connections() {
	sw := x.switcher
	x.heading(tr("connections.switchLibrary"))
	line(func() {
		if sw.previous != "" {
			button(tr("common.cancel"), func() {
				if !x.busy {
					x.notice.Set("")
					x.page.Set(sw.previous)
				}
			})
		}
		if x.remote != nil || x.api == nil {
			button(tr("connections.backToLocalLibrary"), x.useLocal)
		}
	})
	note(tr("connections.switchingKeepsRememberedDevicesSignOut"))
	address := ui.NewSignal(sw.address)
	candidate := ui.NewSignal[*client.Remote](nil)
	textField(address).Label(tr("connections.serverAddress")).Placeholder("https://server.example/lightstack/").Style(full)
	var checked string
	check := func() {
		if x.busy {
			return
		}
		target := strings.TrimSpace(address.Peek())
		candidate.Set(nil)
		x.notice.Set(tr("connections.checkingServerVersionAndIdentity"))
		var r *client.Remote
		x.async(func() (wire.Reply, error) {
			var err error
			r, err = client.Inspect(context.Background(), target)
			return wire.Reply{}, err
		}, func(wire.Reply) { checked = target; candidate.Set(r) })
	}
	button(tr("connections.checkConnection"), check)
	ui.Dynamic(func() {
		r := candidate.Get()
		if r == nil || strings.TrimSpace(address.Get()) != checked {
			return
		}
		base := strings.TrimSuffix(r.Base, "api/v1/")
		note("LightStack  ·  " + base)
		note(tr("connections.instanceId") + r.InstanceID())
		if x.remote != nil && x.remote.Base == r.Base && x.remote.InstanceID() != r.InstanceID() {
			note(tr("connections.theServerAtThisAddressChanged"))
		}
		primary(tr("connections.connect"), func() {
			if x.busy || candidate.Peek() != r || strings.TrimSpace(address.Peek()) != checked {
				return
			}
			sw.address = base
			r.EnableDeviceStorage()
			x.selectLibrary(r, r, r.Base+"\x00"+r.InstanceID())
		})
	})
	if sw.previous == "" && sw.address != "" {
		check()
	}
}
