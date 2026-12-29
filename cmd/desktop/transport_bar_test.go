package main

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestSeekClearsOldHoverTimestamp(t *testing.T) {
	win := ui.NewTester(func() {
		b := newTransportBar(func() {}, func(int64) bool { return true })
		b.sync(0, 120000, false)
		b.render()
	}, 760, 196)
	defer win.Close()
	win.Frame()
	start, finish := ui.Point{X: 120, Y: 22}, ui.Point{X: 580, Y: 22}
	win.MoveTo(start)
	win.Frame()
	var label string
	for _, v := range win.Texts() {
		if len(v) == 5 && v[2] == ':' {
			label = v
		}
	}
	if label == "" {
		t.Fatalf("expected hover at start: %v", win.Texts())
	}
	win.Press(start, 0)
	win.MoveTo(finish)
	win.Release(finish)
	win.Frame()
	if win.HasText(label) {
		t.Fatalf("stale seek hint: %v", win.Texts())
	}
}

func TestTimelineBounds(t *testing.T) {
	for _, c := range []struct {
		f    float64
		want int64
	}{{-1, 0}, {.5, 30000}, {1.4, 60000}} {
		if at := timelineMS(c.f, 60000); at != c.want {
			t.Fatal(c, at)
		}
	}
	if timelineMS(.8, 0) != 0 || timestamp(3723000) != "1:02:03" {
		t.Fatal("duration")
	}
}
func TestDirectTransport(t *testing.T) {
	var seeks []int64
	toggles := 0
	var bar *transportBar
	win := ui.NewTester(func() {
		bar = newTransportBar(func() { toggles++ }, func(at int64) bool { seeks = append(seeks, at); return true })
		bar.sync(2000, 60000, false)
		bar.render()
	}, 760, 196)
	defer win.Close()
	win.Frame()
	win.Key(0, ui.KeySpace)
	win.Key(0, ui.KeyK)
	win.Key(0, ui.KeyLeft)
	win.Key(0, ui.KeyRight)
	if toggles != 2 || len(seeks) != 2 || seeks[0] != 0 || seeks[1] != 5000 {
		t.Fatal(toggles, seeks)
	}
	bar.scrubbing = true
	bar.ratio.Set(.75)
	bar.sync(100, 60000, true)
	if bar.ratio.Peek() != .75 || len(seeks) != 2 {
		t.Fatal("clock overwrote preview")
	}
	bar.finish(false)
	if len(seeks) != 3 || seeks[2] != 45000 {
		t.Fatal(seeks)
	}
	bar.scrubbing = true
	bar.ratio.Set(.9)
	bar.finish(true)
	if len(seeks) != 3 {
		t.Fatal("cancel sought", seeks)
	}

	win.Key(0, ui.Key5)
	win.Key(0, ui.KeyJ)
	win.Key(0, ui.KeyL)
	win.Key(0, ui.Key0)
	if len(seeks) != 7 || seeks[3] != 30000 || seeks[4] != 20000 || seeks[5] != 30000 || seeks[6] != 0 {
		t.Fatal(seeks)
	}
}
