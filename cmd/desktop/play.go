package main

import (
	"context"
	"errors"
	"fmt"
	"github.com/aki-colt/lightstack/internal/locale"
	"runtime"
	"time"

	"github.com/aki-colt/lightstack/internal/client"
	"github.com/aki-colt/lightstack/internal/wire"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Each view owns one serial queue. Only the UI thread touches its state.
// A later position replaces an unsent save, never a request to leave.
type progress struct {
	navigation              uint64
	item                    string
	epoch, seq              int64
	pending                 wire.Command
	busy, returning, closed bool
	failed                  error
	seeking                 *seekWait
	send                    func(wire.Command, func(wire.Reply, error))
	leave                   func()
	show                    func(wire.Command, wire.Reply)
	status                  func(error)
}

func (q *progress) save(at int64) {
	if q.seeking != nil || at < 0 {
		return
	}
	q.pending = wire.Command{Op: "save", Item: q.item, Position: at, Epoch: q.epoch}
	q.flush()
}

func (q *progress) requestPage(n int64) {
	q.navigation++
	q.pending = wire.Command{Op: "page", Item: q.item, Position: n}
	q.flush()
}

func (q *progress) back() {
	q.returning = true
	q.flush()
}

func (q *progress) discard() {
	if !q.closed {
		q.closed = true
		q.leave()
	}
}

func (q *progress) canRetry() bool {
	return q.failed != nil && !errors.Is(q.failed, client.ErrConflict) && q.seeking == nil && q.pending.Op != ""
}

func (q *progress) retry() {
	if !q.canRetry() {
		return
	}
	q.failed = nil
	q.flush()
}

func (q *progress) flush() {
	if q.closed || q.busy || q.failed != nil || q.seeking != nil {
		return
	}
	c := q.pending
	if c.Op == "" {
		if q.returning {
			q.discard()
		}
		return
	}
	if c.Op == "save" {
		q.seq++
		c.Seq = q.seq
	}
	q.pending = wire.Command{}
	q.busy = true
	q.send(c, func(r wire.Reply, err error) {
		if q.closed {
			return
		}
		q.busy = false
		if err != nil {
			if q.pending.Op == "" && q.seeking == nil {
				q.pending = c
			}
			q.failed = err
			q.status(err)
			return
		}
		if c.Op == "page" && q.pending.Op == "" {
			q.show(c, r)
			if q.failed != nil {
				return
			}
			q.save(c.Position)
			return
		}
		if c.Op == "save" && q.failed == nil && q.seeking == nil && q.pending.Op == "" {
			q.status(nil)
		}
		q.flush()
	})
}

type seekWait struct {
	from, target     int64
	settle, deadline time.Time
	matched          bool
}

var errSeek = locale.Error("player.seekUnconfirmedProgressWasnTSaved")

func (q *progress) beginSeek(from, target int64, now time.Time) {
	q.navigation++
	q.pending = wire.Command{}
	q.seeking = &seekWait{from: from, target: target, settle: now.Add(150 * time.Millisecond), deadline: now.Add(8 * time.Second)}
}

// Some engines briefly echo the requested time before reporting the old
// frame. Wait for consecutive samples near the target and save the reading.
func (q *progress) observe(at int64, ready bool, now time.Time) {
	w := q.seeking
	if w == nil || q.closed || q.failed != nil {
		return
	}
	if !now.Before(w.deadline) {
		q.failed = errSeek
		q.status(errSeek)
		return
	}
	ok := ready && !now.Before(w.settle) && at >= 0 && at >= w.target-750 && at <= w.target+750 && (w.target == w.from || at != w.from)
	if !ok || !w.matched {
		w.matched = ok
		return
	}
	q.seeking = nil
	q.save(at)
}

func (x *screen) newProgress() *progress {
	ctx, cancel := context.WithCancel(context.Background())
	failure := ui.NewSignal("")
	q := &progress{item: x.current.ID, epoch: x.entry.Epoch, seq: x.entry.Seq}
	confirmed := x.entry.Position
	q.leave = func() {
		for i := range x.data.Items {
			if x.data.Items[i].ID == q.item {
				x.data.Items[i].Resume = confirmed
				break
			}
		}
		if errors.Is(q.failed, client.ErrConflict) {
			x.page.Set("loading")
			x.notice.Set(tr("player.loadingProgressFromOtherDevices"))
			api := x.api
			x.withFeedback(func() (wire.Reply, error) {
				return api.Run(context.Background(), wire.Command{Op: "library"})
			}, x.showLibrary, func(error) {
				x.notice.Set(tr("player.progressMayBeOutOfDate"))
				x.page.Set("library")
			})
			return
		}
		x.notice.Set("")
		if q.failed != nil {
			x.notice.Set(tr("player.restoredTheLastConfirmedPositionRefresh"))
		}
		x.page.Set("library")
	}
	q.status = func(err error) {
		if err != nil {
			x.notice.Set("")
			failure.Set(err.Error())
		} else {
			failure.Set("")
			x.notice.Set(tr("player.progressSynced"))
		}
	}
	api := x.api
	q.send = func(c wire.Command, done func(wire.Reply, error)) {
		failure.Set("")
		if c.Op == "save" {
			x.notice.Set(tr("player.savingProgress"))
		} else {
			x.notice.Set(tr("player.loadingPage"))
		}
		go func() {
			run, stop := context.WithTimeout(ctx, 20*time.Second)
			defer stop()
			r, err := api.Run(run, c)
			x.context.Post(func() {
				if q.closed {
					return
				}
				if errors.Is(err, client.ErrLogin) || errors.Is(err, client.ErrStale) {
					q.closed = true
					x.signedOut()
					x.notice.Set(err.Error())
					return
				}
				if c.Op == "save" && err == nil {
					confirmed = c.Position
				}
				done(r, err)
			})
		}()
	}
	ui.OnCleanup(func() { q.closed = true; cancel() })
	ui.Dynamic(func() {
		if msg := failure.Get(); msg != "" {
			line(func() {
				note(msg)
				if q.canRetry() {
					button(tr("downloads.retry"), q.retry)
				}
				button(tr("player.leaveWithoutSaving"), func() {
					if x.busy {
						x.notice.Set(tr("player.bookmarkRequestPendingWaitBeforeLeaving"))
						return
					}
					q.discard()
				})
			})
		}
	})
	return q
}

func (x *screen) reader() {
	pos, text := ui.NewSignal(x.entry.Position), ui.NewSignal(x.entry.Text)
	readingStatus(x.current, pos, text)
	q := x.newProgress()
	if x.current.Kind == "image" {
		line(func() { button(tr("common.back"), q.discard); heading(x.current.Title) })
		b, err := pageBitmap(x.entry)
		if err != nil {
			note(tr("player.canTReadImage"))
			return
		}
		ui.Image(b).Fit(ui.Contain).Style(full, s.Height(530))
		return
	}
	comic := x.current.Kind == "comic"
	bitmap := ui.NewSignal[*ui.Bitmap](nil)
	show := func(n int64, r wire.Reply) {
		if comic {
			b, err := pageBitmap(r)
			if err != nil {
				q.failed = errors.New(tr("player.canTDisplayThisComicPage"))
				q.status(q.failed)
				return
			}
			bitmap.Set(b)
		} else {
			text.Set(r.Text)
		}
		pos.Set(n)
	}
	q.show = func(c wire.Command, r wire.Reply) { show(c.Position, r) }
	if comic {
		show(x.entry.Position, x.entry)
	}
	next := x.entry.Position
	jump := func(n int64) bool {
		if n < 0 || n >= x.current.Pages || q.returning || q.failed != nil {
			return false
		}
		next = n
		q.requestPage(n)
		return true
	}
	move := func(delta int64) { jump(next + delta) }
	x.titleAndMarks(q, q.back, func() (int64, bool) { return pos.Peek(), true }, jump)
	ui.Column().Style(full, s.Background(surface), s.Padding(22), s.Gap(16)).Children(func() {
		if comic {
			ui.Dynamic(func() {
				if b := bitmap.Get(); b != nil {
					ui.Image(b).Fit(ui.Contain).Style(full, s.Height(448))
				}
			})
			return
		}
		ui.Text(func() string { return text.Get() }).Style(full, s.TextColor(ink), s.FontSize(18), s.LineHeight(1.7)).Selectable()
	})
	line(func() {
		button(tr("collections.previous"), func() { move(-1) })
		ui.Text(func() string { return fmt.Sprintf("%d / %d", pos.Get()+1, x.current.Pages) }).Style(s.TextColor(quiet))
		button(tr("collections.next"), func() { move(1) })
	})
}
func timestamp(ms int64) string {
	ms = max(0, ms)
	if ms >= 3600000 {
		return fmt.Sprintf("%d:%02d:%02d", ms/3600000, ms/60000%60, ms/1000%60)
	}
	return fmt.Sprintf("%02d:%02d", ms/60000, ms/1000%60)
}

// Media Foundation may report buffering continuously while the clock advances.
// The seek still requires two settled position samples near its target.
func decoderReady(platform string, ready, buffering bool) bool {
	return ready && (!buffering || platform == "windows")
}

type playback interface {
	Play()
	Pause()
	Playing() bool
	Ready() bool
	Buffering() bool
	Err() error
	Duration() time.Duration
	Position() time.Duration
	Seek(time.Duration)
	Close()
}

func (x *screen) player() {
	q := x.newProgress()
	if x.current.Kind == "audio" {
		x.audioPlayer(q)
		return
	}
	p, stop, e := x.movie(x.current.ID)
	if e != nil {
		button(tr("common.back"), q.discard)
		note(tr("player.playerUnavailableCheckYourEnvironment"))
		return
	}
	x.playbackControls(q, p, stop)
}

func (x *screen) playbackControls(q *progress, p playback, stop func()) {
	ready := false
	position := func() int64 {
		at := p.Position().Milliseconds()
		if x.current.Kind == "audio" && x.current.DurationMS > 0 {
			at = min(at, x.current.DurationMS)
		}
		return at
	}
	back := func() {
		if q.returning || q.failed != nil {
			return
		}
		if ready && p.Err() == nil {
			p.Pause()
			q.save(position())
		}
		if q.seeking != nil {
			x.notice.Set(tr("player.confirmingSeek"))
		}
		q.back()
	}
	goTo := func(at int64) bool {
		if !ready || q.closed || q.returning || q.failed != nil {
			return false
		}
		if d := p.Duration().Milliseconds(); d > 0 {
			at = min(d, at)
		}
		q.beginSeek(p.Position().Milliseconds(), at, time.Now())
		p.Seek(time.Duration(at) * time.Millisecond)
		return true
	}
	x.titleAndMarks(q, back, func() (int64, bool) {
		if !ready || x.current.DurationMS == 0 || p.Err() != nil {
			return 0, false
		}
		p.Pause()
		at := min(p.Position().Milliseconds(), x.current.DurationMS)
		return at, at >= 0
	}, goTo)
	clock := ui.NewSignal(int64(0))
	playbackStatus(x.current, clock)
	comments := ui.NewSignal(true)
	subs := ui.NewSignal(true)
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
	toggle := func() {
		if q.closed || q.returning || q.failed != nil {
			return
		}
		if p.Playing() {
			p.Pause()
			if ready {
				q.save(position())
			}
		} else {
			p.Play()
		}
	}
	bar := newTransportBar(toggle, goTo)
	bar.wide = x.cinema
	ui.Column().Style(full, s.Background(barColor)).Children(func() {
		if movie, ok := p.(*ui.VideoPlayer); ok {
			bar.movie = movie
			size := x.context.Size()
			height := func() float32 {
				v := size.Get()
				if x.cinema.Get() {
					return max(96, v.Height-bar.height.Get())
				}
				return max(162, min(560, (v.Width-44)*9/16, v.Height-290))
			}
			picture := ui.Box().Style(full, s.Height(height), s.Background(s.RGB(11, 17, 21)))
			bar.picture(picture)
			picture.Children(func() {
				ui.Video(movie).Fit(ui.Contain).Style(full, s.Height(s.Fill))
				ui.Dynamic(func() {
					pos := clock.Get()
					if comments.Get() {
						count := 0
						for _, c := range x.entry.Comments {
							if c.MS > pos {
								break
							}
							if pos-c.MS < 7000 && count < 4 {
								ui.Text(c.Text).Style(s.Position(s.Absolute), s.Left(s.Percent(71-float32(pos-c.MS)/130)), s.Top(18+count*32), s.TextColor(s.RGB(255, 255, 255)), s.FontSize(18), s.Padding(4), s.Background(s.RGBA(0, 0, 0, 0.65)))
								count++
							}
						}
					}
					if subs.Get() {
						for _, c := range x.entry.Captions {
							if c.Start <= pos && pos < c.End {
								ui.Column().Style(s.Position(s.Absolute), s.Bottom(18), full, s.Align(s.Center)).Children(func() {
									ui.Text(c.Text).Style(s.TextColor(s.RGB(255, 255, 255)), s.FontSize(19), s.Padding(5), s.Background(s.RGBA(0, 0, 0, 0.75)))
								})
								break
							}
						}
					}
				})
			})
		}
		bar.extra = func() {
			for _, a := range []struct {
				name  string
				on    *ui.Signal[bool]
				count int
			}{{tr("player.subtitles"), subs, len(x.entry.Captions)}, {tr("player.overlayComments"), comments, len(x.entry.Comments)}} {
				if a.count > 0 {
					tool(a.name, func() { bar.focus.Focus(); a.on.Set(!a.on.Peek()) }).Style(s.TextColor(func() s.Color {
						if a.on.Get() {
							return barAccent
						}
						return s.RGB(155, 165, 170)
					}))
				}
			}
			if bar.movie != nil {
				bar.screenMode()
			}
		}
		bar.render()
	})
	last := time.Now()
	var tick func()
	tick = func() {
		if closed || q.closed {
			return
		}
		if p.Err() != nil {
			if q.failed == nil {
				q.pending = wire.Command{}
				q.failed = errors.New(tr("player.canTPlayCheckPermissionsNetwork"))
				q.status(q.failed)
			}
			return
		}
		if !ready && p.Ready() {
			ready = true
			if x.entry.Position > 0 {
				at := x.entry.Position
				if d := p.Duration().Milliseconds(); d > 0 {
					at = min(at, d)
				}
				q.beginSeek(p.Position().Milliseconds(), at, time.Now())
				p.Seek(time.Duration(at) * time.Millisecond)
			}
		}
		pos := position()
		clock.Set(pos)
		q.observe(pos, decoderReady(runtime.GOOS, p.Ready(), p.Buffering()), time.Now())
		display := pos
		if q.seeking != nil {
			display = q.seeking.target
		}
		duration := p.Duration().Milliseconds()
		if duration <= 0 {
			duration = x.current.DurationMS
		}
		bar.sync(display, duration, p.Playing())
		if ready && !bar.scrubbing && time.Since(last) > 5*time.Second && p.Playing() && !q.returning && q.failed == nil && q.seeking == nil {
			q.save(pos)
			last = time.Now()
		}
		if !q.closed {
			cancel = x.context.After(66*time.Millisecond, tick)
		}
	}
	cancel = x.context.After(66*time.Millisecond, tick)
}
