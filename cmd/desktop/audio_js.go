package main

import (
	"errors"
	"math"
	"syscall/js"
	"time"
)

// Keep decoding, seeking and range buffering in the browser.
type browserAudio struct {
	el     js.Value
	failed bool
}

func (x *screen) audioPlayer(q *progress) {
	el := js.Global().Get("document").Call("createElement", "audio")
	el.Set("preload", "auto")
	el.Set("src", x.remote.Base+"stream/"+q.item+"?view="+x.remote.ViewID())
	x.playbackControls(q, &browserAudio{el: el}, func() {})
}

func (p *browserAudio) Play() {
	promise := p.el.Call("play")
	if !promise.Truthy() {
		return
	}
	var ok, fail js.Func
	done := func(failed bool) js.Func {
		return js.FuncOf(func(js.Value, []js.Value) any {
			ok.Release()
			fail.Release()
			p.failed = failed && !p.el.Get("paused").Bool()
			return nil
		})
	}
	ok, fail = done(false), done(true)
	promise.Call("then", ok, fail)
}
func (p *browserAudio) Pause()        { p.el.Call("pause") }
func (p *browserAudio) Playing() bool { return !p.el.Get("paused").Bool() }
func (p *browserAudio) Ready() bool   { return p.el.Get("readyState").Int() >= 1 }
func (p *browserAudio) Buffering() bool {
	return p.el.Get("seeking").Bool() || p.el.Get("readyState").Int() < 2
}
func (p *browserAudio) Err() error {
	if media := p.el.Get("error"); media.Truthy() {
		return browserMediaError(media.Get("code").Int())
	}
	if p.failed {
		return errors.New("audio playback unavailable")
	}
	return nil
}
func (p *browserAudio) Duration() time.Duration {
	d := p.el.Get("duration").Float()
	if math.IsNaN(d) || d <= 0 || d > 7*24*3600 {
		return 0
	}
	return time.Duration(d * float64(time.Second))
}
func (p *browserAudio) Position() time.Duration {
	return time.Duration(p.el.Get("currentTime").Float() * float64(time.Second))
}
func (p *browserAudio) Seek(t time.Duration) { p.el.Set("currentTime", t.Seconds()) }
func (p *browserAudio) Close() {
	p.Pause()
	p.el.Call("removeAttribute", "src")
	p.el.Call("load")
}
