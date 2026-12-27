package main

import (
	"fmt"
	"syscall/js"

	"github.com/aki-colt/lightstack/internal/wire"
	"github.com/egoist/mygo/ui"
)

// Only the current view owns these nodes. Do not retain another account's text.
func semanticField(name string) func(string) {
	doc := js.Global().Get("document")
	if !doc.Truthy() {
		return func(string) {}
	}
	node := doc.Call("getElementById", name)
	if !node.Truthy() {
		return func(string) {}
	}
	previous := ""
	replace := func(value string) {
		if value == previous {
			return
		}
		previous = value
		node.Set("textContent", value)
		if name != "reader-position" {
			node.Set("hidden", value == "")
		}
	}
	ui.OnCleanup(func() { replace("") })
	return replace
}

func readingStatus(item wire.Item, pos *ui.Signal[int64], text *ui.Signal[string]) {
	status := semanticField("reader-position")
	body := semanticField("reader-text")
	if item.Kind == "image" {
		status(item.Title)
		return
	}
	ui.Effect(func() {
		status(fmt.Sprintf(tr("player.sPageDOfD"), item.Title, pos.Get()+1, item.Pages))
		if item.Kind == "book" {
			body(text.Get())
		}
	})
}

func playbackStatus(item wire.Item, clock *ui.Signal[int64]) {
	status := semanticField("reader-position")
	timer := semanticField("media-time")
	status(kindLabel(item.Kind) + "，" + item.Title)
	lastSecond := int64(-1)
	ui.Effect(func() {
		at := clock.Get()
		if at/1000 == lastSecond {
			return
		}
		lastSecond = at / 1000
		label := tr("player.playbackPosition") + timestamp(at)
		if item.DurationMS > 0 {
			label += tr("player.of") + timestamp(item.DurationMS)
		}
		timer(label)
	})
}
