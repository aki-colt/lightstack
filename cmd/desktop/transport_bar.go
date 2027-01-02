package main

import (
	"fmt"
	"math"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type transportBar struct {
	ratio                *ui.Signal[float64]
	duration             *ui.Signal[int64]
	playing              *ui.Signal[bool]
	scrubbing, adjusting bool
	toggle               func()
	jump                 func(int64) bool
	movie                *ui.VideoPlayer
	videoOnly            bool
	extra                func()
	focus                ui.Element
	wide                 *ui.Signal[bool]
	hidden, boosting     *ui.Signal[bool]
	wake, releaseHold    func()
}

func newTransportBar(toggle func(), jump func(int64) bool) *transportBar {
	return &transportBar{
		wide: ui.NewSignal(false), hidden: ui.NewSignal(false), boosting: ui.NewSignal(false),
		wake: func() {}, releaseHold: func() {},
		ratio: ui.NewSignal(0.0), duration: ui.NewSignal(int64(0)), playing: ui.NewSignal(false),
		toggle: toggle, jump: jump,
	}
}

func timelineMS(f float64, d int64) int64 {
	return int64(math.Round(min(1, max(0, f)) * float64(max(0, d))))
}

func (b *transportBar) sync(at, d int64, playing bool) {
	b.playing.Set(playing)
	if b.scrubbing {
		return
	}
	b.duration.Set(d)
	if d > 0 {
		b.ratio.Set(min(1, max(0, float64(at)/float64(d))))
	}
}

func (b *transportBar) seek(at int64) {
	b.wake()
	d := b.duration.Peek()
	if d <= 0 {
		return
	}
	at = max(0, min(at, d))
	if b.jump(at) {
		b.ratio.Set(float64(at) / float64(d))
	}
}

func (b *transportBar) step(delta int64) {
	b.seek(timelineMS(b.ratio.Peek(), b.duration.Peek()) + delta)
}

func (b *transportBar) finish(cancel bool) {
	if !b.scrubbing {
		return
	}
	b.scrubbing = false
	b.wake()
	if !cancel {
		b.seek(timelineMS(b.ratio.Peek(), b.duration.Peek()))
	}
}

func (b *transportBar) keyboard() {
	ctx := ui.Current()
	for _, key := range []ui.Key{ui.KeySpace, ui.KeyK} {
		ui.Shortcut(0, key, func() {
			if !ctx.ShortcutRepeated() {
				b.toggle()
			}
		})
	}
	ui.Shortcut(0, ui.KeyLeft, func() { b.step(-5000) })
	ui.Shortcut(0, ui.KeyRight, func() { b.step(5000) })
	ui.Shortcut(0, ui.KeyJ, func() { b.step(-10000) })
	ui.Shortcut(0, ui.KeyL, func() { b.step(10000) })
	for digit := 0; digit < 10; digit++ {
		ui.Shortcut(0, ui.Key0+ui.Key(digit), func() { b.seek(b.duration.Peek() * int64(digit) / 10) })
	}
	ui.Shortcut(0, ui.KeyHome, func() { b.seek(0) })
	ui.Shortcut(0, ui.KeyEnd, func() { b.seek(b.duration.Peek()) })
}

func (b *transportBar) render() {
	b.keyboard()
	b.focus = styled(ui.Column().Focusable().AutoFocus().Label(tr("player.playbackControls")).Style(full, s.Padding(12), s.Gap(5), s.Background(func() s.Color {
		if b.movie != nil && b.wide.Get() {
			return s.RGBA(10, 15, 19, .82)
		}
		return barColor
	})), "player", "player.bar")
	if b.movie != nil {
		b.focus.Style(s.Position(func() s.PositionMode {
			if b.wide.Get() {
				return s.Absolute
			}
			return s.Relative
		}), s.Bottom(0), s.Invisible(b.hidden))
		b.trackActivity()
	}
	b.focus.Children(func() {
		slider := styled(ui.Slider(b.ratio, 0, 1), "slider", "player.seek").Label(tr("player.playbackProgress")).Style(full)
		slider.OnKey(func(k ui.KeyEvent) bool {
			if k.Mods != 0 {
				return false
			}
			switch k.Key {
			case ui.KeyLeft:
				b.step(-5000)
			case ui.KeyRight:
				b.step(5000)
			default:
				return false
			}
			return true
		})
		hover := ui.NewSignal(float32(-1))
		slider.OnPointer(func(ev ui.PointerEvent) {
			switch ev.Kind {
			case ui.PointerPress:
				hover.Set(-1)
				b.scrubbing = ev.Button == 0
			case ui.PointerRelease:
				b.finish(false)
				b.focus.Focus()
			case ui.PointerCancel:
				b.finish(true)
			}
		}).OnChange(func() {
			if !b.scrubbing {
				b.seek(timelineMS(b.ratio.Peek(), b.duration.Peek()))
			}
		})
		width := slider.Size()
		slider.OnHover(func(in bool) {
			if !in {
				hover.Set(-1)
			}
		}).OnPointerMove(func(x, y float32) {
			b.wake()
			if !b.scrubbing {
				hover.Set(x)
			}
		})
		ui.Dynamic(func() {
			if hover.Get() < 0 || b.duration.Peek() <= 0 {
				return
			}
			ui.Text(func() string {
				f := float64(hover.Get()-8) / float64(max(1, width.Get().Width-16))
				return timestamp(timelineMS(f, b.duration.Get()))
			}).Style(s.Position(s.Absolute), s.Left(func() float32 { return min(max(0, width.Get().Width-72), max(0, hover.Get()-32)) }), s.Top(-26), s.FontSize(13), s.Background(barColor), s.TextColor(playerInk()), s.Padding(6))
		})
		ui.Row().Style(full, s.Wrap(true), s.Align(s.Center), s.Gap(5)).Children(func() {
			ui.Dynamic(func() {
				if b.playing.Get() {
					b.icon(tr("player.pause"), tr("player.spaceK"), pauseIcon, b.toggle)
				} else {
					b.icon(tr("library.play"), tr("player.spaceK"), playIcon, b.toggle)
				}
			})
			subTool("transport", "−10", func() { b.focus.Focus(); b.step(-10000) }, s.TextColor(playerInk())).Tooltip(tr("player.back10SJ"))
			subTool("transport", "+10", func() { b.focus.Focus(); b.step(10000) }, s.TextColor(playerInk())).Tooltip(tr("player.forward10SL"))
			ui.Text(func() string {
				d := b.duration.Get()
				if d <= 0 {
					return tr("player.loading")
				}
				return fmt.Sprintf("%s / %s", timestamp(timelineMS(b.ratio.Get(), d)), timestamp(d))
			}).Style(s.FontSize(14), s.TextColor(playerInk()))
			ui.Box().Style(s.Grow(1))
			ui.Row().Style(s.Wrap(true), s.Align(s.Center), s.Gap(4)).Children(func() {
				if b.movie != nil {
					b.videoOptions()
				}
				if b.extra != nil {
					b.extra()
				}
			})
		})
		if b.videoOnly {
			ui.Text(tr("player.aacVideoOnly")).Style(full, s.FontSize(13), s.TextColor(playerInk()))
		}
	})
}
