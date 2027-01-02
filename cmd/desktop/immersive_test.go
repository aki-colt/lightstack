package main

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func playerStage(t *testing.T) (*ui.Tester, *transportBar, *int) {
	t.Helper()
	var bar *transportBar
	clicks := 0
	win := ui.NewTester(func() {
		bar = newTransportBar(func() { clicks++ }, func(int64) bool { return true })
		bar.wide = ui.NewSignal(false)
		bar.movie = new(ui.VideoPlayer).SetRate(1.5)
		bar.sync(5000, 120000, true)
		ui.Column().Style(full).Children(func() {
			bar.picture(ui.Box().Style(full, s.Height(360)))
			bar.render()
		})
	}, 640, 540)
	t.Cleanup(win.Close)
	win.Frame()
	return win, bar, &clicks
}

func TestIdleVideoOverlay(t *testing.T) {
	win, b, _ := playerStage(t)
	if v := b.focus.Bounds(); v.Y != 360 {
		t.Fatal(v)
	}
	b.wide.Set(true)
	win.Frame()
	if v := b.focus.Bounds(); v.Y+v.H != 360 {
		t.Fatal("toolbar should overlay video", v)
	}
	win.Advance(3 * time.Second)
	if !b.hidden.Peek() {
		t.Fatal("idle controls visible")
	}
	win.MoveTo(ui.Point{X: 120, Y: 120})
	win.Frame()
	if b.hidden.Peek() {
		t.Fatal("mouse movement did not restore controls")
	}
	b.scrubbing = true
	win.Advance(3 * time.Second)
	if b.hidden.Peek() {
		t.Fatal("hidden during scrub")
	}
	b.finish(true)
	win.Advance(3 * time.Second)
	if !b.hidden.Peek() {
		t.Fatal("idle after scrub")
	}
	b.sync(5000, 120000, false)
	win.Frame()
	if b.hidden.Peek() {
		t.Fatal("hidden while paused")
	}
	b.sync(5000, 120000, true)
	win.Frame()
	win.Advance(3 * time.Second)
	b.wide.Set(false)
	win.Frame()
	if b.hidden.Peek() || b.focus.Bounds().Y != 360 {
		t.Fatal("failed to restore inline controls")
	}
}

func TestTouchHoldRate(t *testing.T) {
	win, b, clicks := playerStage(t)
	p := ui.Point{X: 150, Y: 90}
	for _, cancel := range []bool{false, true} {
		win.FingerDown(p)
		win.Advance(300 * time.Millisecond)
		if b.movie.Rate() != 1.5 {
			t.Fatal("early boost")
		}
		win.Advance(400 * time.Millisecond)
		if b.movie.Rate() != 2 || !b.boosting.Peek() {
			t.Fatal("no boost")
		}
		if cancel {
			win.FingerCancel()
		} else {
			win.FingerUp(p)
		}
		win.Advance(time.Second)
		if b.movie.Rate() != 1.5 || *clicks != 0 || b.wide.Peek() || b.boosting.Peek() {
			t.Fatal("hold changed playback", b.movie.Rate(), *clicks)
		}
	}
	win.FingerDown(p)
	win.FingerMove(ui.Point{X: 160, Y: 180})
	win.Advance(time.Second)
	if b.movie.Rate() != 1.5 {
		t.Fatal("drag boosted")
	}
	win.FingerCancel()
	win.FingerDown(p)
	win.Advance(time.Second)
	b.sync(5000, 120000, false)
	win.Frame()
	if b.movie.Rate() != 1.5 {
		t.Fatal("stuck after pause")
	}
	win.FingerUp(p)
}

func TestMouseHoldAndTouchReveal(t *testing.T) {
	win, b, clicks := playerStage(t)
	p := ui.Point{X: 150, Y: 90}
	win.Press(p, 0)
	win.Advance(time.Second)
	if b.movie.Rate() != 1.5 {
		t.Fatal("mouse boosted")
	}
	win.Release(p)
	win.Advance(time.Second)
	if *clicks != 1 {
		t.Fatal("mouse click lost")
	}
	b.wide.Set(true)
	win.Frame()
	win.Advance(3 * time.Second)
	win.FingerDown(p)
	win.FingerUp(p)
	win.Advance(time.Second)
	if b.hidden.Peek() || *clicks != 1 {
		t.Fatal("first tap should only reveal controls")
	}
}

func TestBoostCannotSurviveBackground(t *testing.T) {
	win, b, _ := playerStage(t)
	p := ui.Point{X: 145, Y: 78}
	win.FingerDown(p)
	win.Advance(time.Second)
	win.SetWindowHidden(true)
	win.Frame()
	if b.movie.Rate() != 1.5 || b.boosting.Peek() {
		t.Fatal("speed still overridden in background")
	}
	win.FingerCancel()
}

func TestReleaseOutsideToolbar(t *testing.T) {
	win, b, _ := playerStage(t)
	b.wide.Set(true)
	win.Frame()
	win.Press(ui.Point{X: 140, Y: b.focus.Bounds().Y + 22}, 0)
	win.Advance(3 * time.Second)
	if b.hidden.Peek() {
		t.Fatal("controls hid while pressing timeline")
	}
	win.Release(ui.Point{X: 142, Y: 10})
	win.Advance(3 * time.Second)
	if !b.hidden.Peek() {
		t.Fatal("toolbar stuck after release outside")
	}
}
