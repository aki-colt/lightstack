package main

import (
	"github.com/aki-colt/lightstack/internal/extensions/settings"
	"github.com/aki-colt/lightstack/internal/wire"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func (x *screen) preferences() {
	size := x.context.Size()
	ui.Column().Style(full, s.MaxWidth(890), s.AlignSelf(s.Center), s.Background(surface), s.Radius(4), s.PaddingX(func() float32 {
		if size.Get().Width < 600 {
			return 14
		}
		return 28
	})).Children(func() {
		x.preferenceSection(displayIcon, tr("settings.appearance"), func() {
			x.languages()
			x.themeSelector()
			x.densityPreference()
		})
		rule()
		x.preferenceSection(collectionIcon, tr("settings.collections"), x.collectionPreferences)
		if x.data.CanManageFolders || x.switcher != nil || x.remote != nil {
			rule()
			x.preferenceSection(libraryIcon, tr("settings.libraryDevices"), func() {
				if x.data.CanManageFolders {
					preferenceLink(tr("scan.scanAndStorage"), nil, func() {
						if !x.busy {
							x.notice.Set("")
							x.page.Set("folders")
						}
					})
				}
				x.connectionButton()
				if x.remote != nil {
					preferenceLink(tr("settings.manageDevices"), nil, func() {
						if !x.busy {
							x.page.Set("devices")
						}
					})
				}
			})
		}
		if x.data.Family != nil && x.remote != nil {
			rule()
			x.preferenceSection(familyIcon, tr("family.title"), x.familySettings)
		}
		if len(x.data.Providers) > 0 {
			rule()
			x.preferenceSection(sourceIcon, tr("discover.searchSources"), x.sourcePreferences)
		}
	})
}

func (x *screen) saveAccountSetting(c wire.Command, restore func()) {
	x.withFeedback(x.command(c), func(wire.Reply) { x.refresh() }, func(err error) {
		restore()
		x.notice.Set(err.Error())
	})
}

func (x *screen) densityPreference() {
	density := map[string]string{"compact": tr("settings.compact"), "comfortable": tr("settings.spacious")}
	x.preferenceChoice(tr("settings.listDensityOnThisDevice"), x.density, []string{"compact", "comfortable"}, func(v string) string { return density[v] }, func(v string, restore func()) {
		if settings.NewDevice(x.instance, x.data.Account).Save(v) != nil {
			restore()
			x.notice.Set(tr("settings.couldNotSaveDeviceSettings"))
			return
		}
		x.density = v
	})
}

func (x *screen) collectionPreferences() {
	order := map[string]string{"recent": tr("settings.recentlyAdded"), "title": tr("settings.title")}
	x.preferenceChoice(tr("settings.collectionOrder"), x.data.Sort, []string{"recent", "title"}, func(v string) string { return order[v] }, func(v string, restore func()) {
		x.saveAccountSetting(wire.Command{Op: "preferences", Enabled: x.data.Enabled, Sort: v}, restore)
	})
	field := x.preferenceSwitch(tr("settings.collectionTools"), x.data.Enabled, func(on bool, restore func()) {
		x.saveAccountSetting(wire.Command{Op: "preferences", Enabled: on, Sort: x.data.Sort}, restore)
	})
	if version := x.data.Extension.Version; version != "" {
		field.Tooltip(tr("settings.collectionTools") + " · " + version)
	}
}
