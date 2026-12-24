package main

import (
	"fmt"
	"time"

	"github.com/aki-colt/lightstack/internal/wire"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func (x *screen) save(at int64, back bool) {
	if x.busy {
		return
	}
	x.entry.Seq++
	c := wire.Command{Op: "save", Item: x.current.ID, Epoch: x.entry.Epoch, Seq: x.entry.Seq, Position: at}
	x.send(c, func(wire.Reply) {
		if back {
			x.refresh()
		} else {
			x.notice.Set("进度已同步")
		}
	})
}
func (x *screen) reader() {
	pos, text := ui.NewSignal(x.entry.Position), ui.NewSignal(x.entry.Text)
	line(func() { button("返回", x.refresh); heading(x.current.Title) })
	move := func(delta int64) {
		n := pos.Peek() + delta
		if n < 0 || n >= x.current.Pages {
			return
		}
		x.send(wire.Command{Op: "page", Item: x.current.ID, Position: n}, func(r wire.Reply) {
			pos.Set(n)
			text.Set(r.Text)
			x.save(n, false)
		})
	}
	ui.Column().Style(full, s.Background(white), s.Padding(22), s.Gap(16)).Children(func() {
		ui.Text(func() string { return text.Get() }).Style(full, s.TextColor(ink), s.FontSize(18), s.LineHeight(1.7)).Selectable()
	})
	line(func() {
		button("上一页", func() { move(-1) })
		ui.Text(func() string { return fmt.Sprintf("%d / %d", pos.Get()+1, x.current.Pages) }).Style(s.TextColor(quiet))
		button("下一页", func() { move(1) })
	})
}
func timestamp(ms int64) string { return fmt.Sprintf("%02d:%02d", ms/60000, ms/1000%60) }
func (x *screen) player() {
	line(func() { button("返回", x.refresh); heading(x.current.Title) })
	p, stop, e := x.movie(x.current.ID)
	if e != nil {
		note("播放器不可用，请检查运行环境。")
		return
	}
	clock := ui.NewSignal(int64(0))
	comments := ui.NewSignal(true)
	subs := ui.NewSignal(true)
	ready := false
	closed := false
	var cancel func()
	ui.OnCleanup(func() {
		closed = true
		if cancel != nil {
			cancel()
		}
		p.Close()
		stop()
	})
	ui.Box().Style(full, s.Height(385), s.Background(s.RGB(11, 17, 21))).Children(func() {
		ui.Video(p).Fit(ui.Contain).Style(full, s.Height(s.Fill))
		ui.Dynamic(func() {
			pos := clock.Get()
			if comments.Get() {
				count := 0
				for _, c := range x.entry.Comments {
					if c.MS > pos {
						break
					}
					if pos-c.MS < 7000 && count < 4 {
						ui.Text(c.Text).Style(s.Position(s.Absolute), s.Left(s.Percent(71-float32(pos-c.MS)/130)), s.Top(18+count*32), s.TextColor(white), s.FontSize(18), s.Padding(4), s.Background(s.RGBA(0, 0, 0, 0.65)))
						count++
					}
				}
			}
			if subs.Get() {
				for _, c := range x.entry.Captions {
					if c.Start <= pos && pos < c.End {
						ui.Column().Style(s.Position(s.Absolute), s.Bottom(18), full, s.Align(s.Center)).Children(func() {
							ui.Text(c.Text).Style(s.TextColor(white), s.FontSize(19), s.Padding(5), s.Background(s.RGBA(0, 0, 0, 0.75)))
						})
						break
					}
				}
			}
		})
	})
	seek := func(by int64) {
		if !ready {
			return
		}
		at := max(0, p.Position().Milliseconds()+by)
		if d := p.Duration().Milliseconds(); d > 0 {
			at = min(d, at)
		}
		p.Seek(time.Duration(at) * time.Millisecond)
		x.save(at, false)
	}
	line(func() {
		primary("播放 / 暂停", func() {
			if p.Playing() {
				p.Pause()
				if ready {
					x.save(p.Position().Milliseconds(), false)
				}
			} else {
				p.Play()
			}
		})
		button("退 10 秒", func() { seek(-10000) })
		button("进 10 秒", func() { seek(10000) })
		ui.Text(func() string { return timestamp(clock.Get()) + " / " + timestamp(p.Duration().Milliseconds()) }).Style(s.TextColor(quiet))
		if len(x.entry.Captions) > 0 {
			button("字幕", func() { subs.Set(!subs.Peek()) })
		}
		if len(x.entry.Comments) > 0 {
			button("弹幕", func() { comments.Set(!comments.Peek()) })
		}
	})
	line(func() {
		button("保存并返回", func() {
			if ready {
				p.Pause()
				x.save(p.Position().Milliseconds(), true)
			} else {
				x.refresh()
			}
		})
	})
	last := time.Now()
	var tick func()
	tick = func() {
		if closed {
			return
		}
		if p.Err() != nil {
			x.notice.Set("无法播放，请检查权限、网络或编码。")
			return
		}
		if !ready && p.Ready() {
			ready = true
			if x.entry.Position > 0 {
				p.Seek(time.Duration(x.entry.Position) * time.Millisecond)
			}
		}
		pos := p.Position().Milliseconds()
		clock.Set(pos)
		if ready && time.Since(last) > 5*time.Second && p.Playing() && !x.busy {
			x.save(pos, false)
			last = time.Now()
		}
		cancel = x.context.After(66*time.Millisecond, tick)
	}
	cancel = x.context.After(66*time.Millisecond, tick)
}
