package main

import (
	"fmt"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func (b *transportBar) videoOptions() {
	m := b.movie
	if !b.videoOnly {
		b.volumeControls()
	}
	rate := ui.NewSignal(m.Rate())
	ui.Dynamic(func() {
		styled(ui.Button(fmt.Sprintf("%g×", rate.Get())).Style(s.BorderWidth(0), s.Background(s.Transparent), s.TextColor(playerInk()), s.Hover(s.Background(wash)), s.Pressed(s.Background(wash)), s.Padding(8)).Label(tr("player.speed")), "menu", "").PopoverMenuButton(func(menu *ui.Menu) {
			for _, v := range []float64{.5, .75, 1, 1.25, 1.5, 1.75, 2} {
				menu.Item(fmt.Sprintf("%g×", v)).OnClick(func() { b.releaseHold(); m.SetRate(v); rate.Set(v); b.focus.Focus() })
			}
		})
	})
}

func (b *transportBar) volumeControls() {
	m := b.movie
	volume := ui.NewSignal(m.Volume())
	muted := ui.NewSignal(m.Muted())
	ctx := ui.Current()
	adjust := func(v float64) {
		v = min(1, max(0, v))
		volume.Set(v)
		m.SetVolume(v)
		m.SetMuted(v == 0)
		muted.Set(v == 0)
	}
	mute := func() {
		if volume.Peek() == 0 {
			adjust(.5)
			return
		}
		muted.Set(!muted.Peek())
		m.SetMuted(muted.Peek())
	}
	ui.Shortcut(0, ui.KeyM, func() {
		if !ctx.ShortcutRepeated() {
			mute()
		}
	})
	ui.Shortcut(0, ui.KeyUp, func() { adjust(volume.Peek() + .05) })
	ui.Shortcut(0, ui.KeyDown, func() { adjust(volume.Peek() - .05) })
	ui.Dynamic(func() {
		if muted.Get() {
			b.icon(tr("player.unmute"), "M", muteIcon, mute)
		} else {
			b.icon(tr("player.mute"), "M", soundIcon, mute)
		}
	})
	styled(ui.Slider(volume, 0, 1).Style(s.Width(82)), "slider", "player.volume").Label(tr("player.volume")).OnChange(func() { adjust(volume.Peek()) }).OnPointer(func(e ui.PointerEvent) {
		switch e.Kind {
		case ui.PointerPress:
			b.adjusting = true
		case ui.PointerRelease, ui.PointerCancel:
			b.adjusting = false
			b.wake()
		}
		if e.Kind == ui.PointerRelease {
			b.focus.Focus()
		}
	})
}

func (b *transportBar) fullscreen() {
	b.wake()
	b.focus.Focus()
	b.wide.Set(!b.wide.Peek())
	changeFullscreen(b.wide.Peek())
}
func (b *transportBar) screenMode() {
	ctx := ui.Current()
	ui.Shortcut(0, ui.KeyF, func() {
		if !ctx.ShortcutRepeated() {
			b.fullscreen()
		}
	})
	ui.Shortcut(0, ui.KeyEscape, func() {
		if b.wide.Peek() {
			b.fullscreen()
		}
	})
	watchFullscreen(b.wide)
	ui.Dynamic(func() {
		if b.wide.Get() {
			b.icon(tr("player.exitFullScreen"), "F / Esc", shrinkIcon, b.fullscreen)
		} else {
			b.icon(tr("player.fullScreen"), "F", expandIcon, b.fullscreen)
		}
	})
	ui.OnCleanup(func() {
		if b.wide.Peek() {
			b.wide.Set(false)
			changeFullscreen(false)
		}
	})
}
