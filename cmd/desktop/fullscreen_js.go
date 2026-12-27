package main

import (
	"syscall/js"

	"github.com/egoist/mygo/ui"
)

func changeFullscreen(on bool) {
	d := js.Global().Get("document")
	el := d.Get("documentElement")
	if on && el.Get("requestFullscreen").Truthy() {
		el.Call("requestFullscreen").Call("catch", js.Global().Get("Boolean"))
	} else if !on && d.Get("fullscreenElement").Equal(el) {
		d.Call("exitFullscreen").Call("catch", js.Global().Get("Boolean"))
	}
}
func watchFullscreen(on *ui.Signal[bool]) {
	d := js.Global().Get("document")
	f := js.FuncOf(func(js.Value, []js.Value) any {
		if !d.Get("fullscreenElement").Truthy() {
			on.Set(false)
		}
		return nil
	})
	d.Call("addEventListener", "fullscreenchange", f)
	ui.OnCleanup(func() { d.Call("removeEventListener", "fullscreenchange", f); f.Release() })
}
