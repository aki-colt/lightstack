package main

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

const (
	controlsDelay = 2500 * time.Millisecond
	holdDelay     = 450 * time.Millisecond
)

// Keep the controls mounted so changing visibility never rebuilds shortcuts,
// the seek slider or the video player.
func (b *transportBar) trackActivity() {
	ctx := ui.Current()
	var idle func()
	background := ctx.WindowHidden()
	active := ctx.WindowActive()
	cancel := func() {
		if idle != nil {
			idle()
			idle = nil
		}
	}
	b.wake = func() {
		cancel()
		b.hidden.Set(false)
		if !b.wide.Peek() || !b.playing.Peek() {
			return
		}
		idle = ctx.After(controlsDelay, func() {
			idle = nil
			if !b.scrubbing && !b.adjusting && b.wide.Peek() && b.playing.Peek() {
				b.hidden.Set(true)
			}
		})
	}
	b.focus.OnPointerMove(func(x, y float32) { b.wake() }).ObserveInput(func(ui.InputEvent) {
		b.wake()
	})
	type mode struct{ wide, playing, away bool }
	ui.Watch(func() mode {
		return mode{b.wide.Get(), b.playing.Get(), background.Get() || !active.Get()}
	}, func(now, prev mode) {
		if !now.playing || now.away || now.wide != prev.wide {
			b.releaseHold()
		}
		b.wake()
	})
	ui.OnCleanup(cancel)
}

// A long press in MyGo consumes the release. Use the captured pointer
// instead so even a cancelled gesture can restore the selected speed.
func (b *transportBar) picture(el ui.Element) {
	ctx := ui.Current()
	var pending, hold func()
	var start ui.Point
	var previous float64
	var swallow bool
	cancelClick := func() {
		if pending != nil {
			pending()
			pending = nil
		}
	}
	b.releaseHold = func() {
		if hold != nil {
			hold()
			hold = nil
		}
		if b.boosting.Peek() {
			b.movie.SetRate(previous)
			b.boosting.Set(false)
		}
	}
	ui.OnCleanup(func() { cancelClick(); b.releaseHold() })
	el.Style(s.Cursor(func() s.CursorShape {
		if b.hidden.Get() {
			return s.CursorNone
		}
		return s.CursorDefault
	})).OnPointerMove(func(x, y float32) { b.wake() })
	el.OnPointer(func(e ui.PointerEvent) {
		switch e.Kind {
		case ui.PointerPress:
			b.releaseHold()
			// Touch screens may synthesize a hover just before a tap.
			// In full screen a tap always reveals controls without pausing.
			swallow = e.Pointer == ui.PointerTouch && b.wide.Peek() && b.playing.Peek()
			b.wake()
			if e.Pointer != ui.PointerTouch || e.Button != 0 || !b.playing.Peek() {
				return
			}
			start = e.Window
			hold = ctx.After(holdDelay, func() {
				hold = nil
				if !b.playing.Peek() {
					return
				}
				cancelClick()
				swallow = true
				previous = b.movie.Rate()
				b.movie.SetRate(2)
				b.boosting.Set(true)
				if b.wide.Peek() {
					b.hidden.Set(true)
				}
			})
		case ui.PointerMove:
			dx, dy := e.Window.X-start.X, e.Window.Y-start.Y
			if hold != nil && dx*dx+dy*dy > 12*12 {
				swallow = true
				b.releaseHold()
			}
		case ui.PointerCancel, ui.PointerRelease:
			b.releaseHold()
		}
	})
	el.OnClick(func() {
		if swallow {
			swallow = false
			return
		}
		b.focus.Focus()
		if pending != nil {
			cancelClick()
			b.fullscreen()
			return
		}
		pending = ctx.After(240*time.Millisecond, func() { pending = nil; b.toggle() })
	})
}

var boostIcon = playerGlyph("M2 5L12 12L2 19ZM12 5L22 12L12 19Z")

func (b *transportBar) speedIndicator() {
	ui.Dynamic(func() {
		if b.boosting.Get() {
			ui.Row().Style(full, s.Position(s.Absolute), s.Top(16), s.Justify(s.Center)).Children(func() {
				ui.Row().Style(s.Align(s.Center), s.Gap(6), s.Background(s.RGBA(0, 0, 0, .76)), s.Padding(8), s.Radius(4)).Children(func() {
					white := s.TextColor(s.RGB(255, 255, 255))
					ui.Icon(boostIcon).Style(s.Width(20), s.Height(20), white)
					ui.Text("2×").Style(s.FontSize(16), white)
				})
			})
		}
	})
}
