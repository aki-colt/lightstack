package main

import (
	"github.com/aki-colt/lightstack/internal/client"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/video"
	"syscall/js"
)

func setup() *screen {
	root := js.Global().Get("URL").New(".", js.Global().Get("location").Get("href")).Get("href").String()
	r, e := client.Connect(root)
	if e != nil {
		panic(e)
	}
	return &screen{api: r, remote: r, instance: r.Base}
}
func (s *screen) movie(id string) (*ui.VideoPlayer, func(), error) {
	v, e := video.OpenURL(s.remote.Base + "stream/" + id + "?view=" + s.remote.ViewID())
	return v, func() {}, e
}
