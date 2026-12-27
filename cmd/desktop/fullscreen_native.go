//go:build !js

package main

import (
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

func changeFullscreen(on bool) {
	if w := mygo.FocusedWindow(); w != nil {
		w.SetFullScreen(on)
	}
}
func watchFullscreen(on *ui.Signal[bool]) {
	if w := mygo.FocusedWindow(); w != nil {
		ui.OnCleanup(w.OnLeaveFullScreen(func() { on.Set(false) }))
	}
}
