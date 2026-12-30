package main

import (
	"github.com/aki-colt/lightstack/internal/extensions/settings"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func (x *screen) applyTheme(mode string) {
	light, dark := ui.LightTheme(), ui.DarkTheme()
	light.Background = s.RGB(239, 243, 245)
	light.Surface = s.RGB(255, 255, 255)
	light.Text = s.RGB(26, 45, 57)
	light.TextMuted = s.RGB(81, 103, 116)
	light.Accent = s.RGB(23, 97, 96)
	light.AccentText = s.RGB(255, 255, 255)
	light.AccentHover = s.RGB(17, 79, 80)
	light.AccentPressed = s.RGB(16, 54, 59)
	dark.Background = s.RGB(19, 24, 28)
	dark.Surface = s.RGB(31, 39, 44)
	dark.SurfaceHover = s.RGB(45, 55, 61)
	dark.SurfacePressed = s.RGB(58, 70, 76)
	dark.Text = s.RGB(232, 238, 240)
	dark.TextMuted = s.RGB(171, 188, 198)
	dark.Accent = s.RGB(117, 207, 197)
	dark.AccentHover = s.RGB(148, 221, 214)
	dark.AccentPressed = s.RGB(91, 188, 179)
	dark.AccentText = s.RGB(9, 36, 36)
	p := x.data.Palette
	if !settings.NewDevice(x.instance, x.data.Account).UsePalette() {
		p = nil
	}
	if x.themes != nil {
		if selected := x.themes.Peek().Current(); selected != nil {
			p = &selected.Palette
		}
	}
	if p.Valid() {
		for target, tokens := range map[*ui.Theme]settings.Colors{light: p.Light, dark: p.Dark} {
			target.Background = s.Hex(tokens.Background)
			target.Surface = s.Hex(tokens.Surface)
			target.Accent = s.Hex(tokens.Accent)
		}
	}
	light.InactiveAccent, dark.InactiveAccent = s.Color{}, s.Color{}
	light.Focus, dark.Focus = light.Accent, dark.Accent
	switch mode {
	case "light":
		x.context.SetTheme(light)
	case "dark":
		x.context.SetTheme(dark)
	default:
		x.context.SetThemes(light, dark)
	}
}

func (x *screen) themeSelector() {
	d := settings.NewDevice(x.instance, x.data.Account)
	selected := ui.NewSignal(d.Appearance())
	if p := x.data.Palette; p.Valid() {
		enabled := ui.NewSignal(d.UsePalette())
		ui.Dynamic(func() {
			if x.themes.Get().Current() != nil {
				return
			}
			use := enabled.Get()
			label := tr("theme.useLibraryColors")
			if use {
				label = tr("theme.restoreDefaultColors")
			}
			line(func() {
				note(tr("theme.libraryColors") + p.Version)
				button(label, func() {
					if x.busy {
						return
					}
					if d.SetPalette(!use) != nil {
						x.notice.Set(tr("theme.couldNotSaveDeviceColors"))
						return
					}
					x.applyTheme(selected.Peek())
					enabled.Set(!use)
				})
			})
		})
	}
	ui.Dynamic(func() {
		current := selected.Get()
		line(func() {
			note(tr("theme.appearanceOnThisDevice"))
			for _, choice := range []struct{ id, title string }{{"system", tr("theme.system")}, {"light", tr("theme.light")}, {"dark", tr("theme.dark")}} {
				label := choice.title
				if current == choice.id {
					label = "✓ " + label
				}
				button(label, func() {
					if x.busy || current == choice.id {
						return
					}
					if d.SaveAppearance(choice.id) != nil {
						x.notice.Set(tr("theme.couldNotSaveAppearanceCheckLocal"))
						return
					}
					x.applyTheme(choice.id)
					selected.Set(choice.id)
				})
			}
		})
	})
}
