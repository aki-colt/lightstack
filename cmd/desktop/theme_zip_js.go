package main

import (
	"github.com/aki-colt/lightstack/internal/addons"
	"syscall/js"
)

func (x *screen) pickTheme(done func([]byte, error)) {
	doc := js.Global().Get("document")
	input := doc.Call("createElement", "input")
	input.Set("type", "file")
	input.Set("accept", ".zip")
	input.Set("hidden", true)
	doc.Get("body").Call("appendChild", input)
	var finish js.Func
	finish = js.FuncOf(func(_ js.Value, _ []js.Value) any {
		defer finish.Release()
		input.Set("onchange", js.Null())
		input.Set("oncancel", js.Null())
		files := input.Get("files")
		input.Call("remove")
		if files.Length() != 1 {
			return nil
		}
		file := files.Index(0)
		go func() {
			var data []byte
			err := addons.ErrInvalid
			if file.Get("size").Float() <= addons.ArchiveLimit {
				buffer := settle(file.Call("arrayBuffer"))
				if buffer.Truthy() && buffer.Get("byteLength").Float() <= addons.ArchiveLimit {
					data = make([]byte, buffer.Get("byteLength").Int())
					if js.CopyBytesToGo(data, js.Global().Get("Uint8Array").New(buffer)) == len(data) {
						err = nil
					}
				}
			}
			x.context.Post(func() { done(data, err) })
		}()
		return nil
	})
	input.Set("onchange", finish)
	input.Set("oncancel", finish)
	input.Call("click")
}
