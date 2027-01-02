package main

import (
	"crypto/sha256"
	"fmt"
	"syscall/js"

	"github.com/aki-colt/lightstack/internal/client"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/video"
)

func setup() *screen {
	root := js.Global().Get("URL").New(".", js.Global().Get("location").Get("href")).Get("href").String()
	r, e := client.Connect(root)
	if e != nil {
		panic(e)
	}
	return &screen{api: r, remote: r, instance: r.Base}
}

// Other tabs only receive an invalidation, never an identity or credential.
func (s *screen) watchSessions() {
	bc := js.Global().Get("BroadcastChannel")
	if !bc.Truthy() {
		return
	}
	channel := bc.New(fmt.Sprintf("lightstack-%x", sha256.Sum256([]byte(s.instance))))
	s.announce = func() { channel.Call("postMessage", "invalidate") }
	listen := js.FuncOf(func(js.Value, []js.Value) any {
		s.context.Post(func() {
			if s.remote.ViewID() == "" || s.page.Peek() == "login" {
				return
			}
			s.signedOut()
			s.notice.Set(tr("client.sessionChangedInAnotherTabReconnect"))
		})
		return nil
	})
	channel.Set("onmessage", listen)
	ui.OnCleanup(func() { channel.Call("close"); listen.Release(); s.announce = nil })
}

func (s *screen) videoOnly() bool {
	n := js.Global().Get("navigator")
	return browserVideoOnly(s.entry.AudioRisk, n.Get("platform").String(), n.Get("userAgent").String())
}

func (s *screen) movie(id string) (*ui.VideoPlayer, func(), error) {
	v, e := video.OpenURL(browserMovieURL(s.remote.Base, id, s.remote.ViewID(), s.videoOnly()))
	return v, func() {}, e
}

func syncDocumentLanguage(tag string) {
	js.Global().Get("document").Get("documentElement").Set("lang", tag)
}
