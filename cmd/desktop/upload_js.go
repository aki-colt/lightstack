package main

import (
	"context"
	"encoding/json"
	"syscall/js"

	"github.com/aki-colt/lightstack/internal/client"
	"github.com/aki-colt/lightstack/internal/wire"
)

type chosenFile struct {
	name string
	file js.Value
}

func (x *screen) chooseFiles(done func([]chosenFile, error)) {
	doc := js.Global().Get("document")
	input := doc.Call("createElement", "input")
	input.Set("type", "file")
	input.Set("multiple", true)
	input.Set("accept", ".mp4,.webm,.mkv,.mov,.m4v,.mp3,.flac,.wav,.m4a,.aac,.ogg,.oga,.opus,.txt,.epub,.cbz,.jpeg,.jpg,.png,.gif,.webp")
	input.Set("hidden", true)
	doc.Get("body").Call("appendChild", input)
	var finish js.Func
	finish = js.FuncOf(func(this js.Value, args []js.Value) any {
		defer finish.Release()
		input.Set("onchange", js.Null())
		input.Set("oncancel", js.Null())
		list := input.Get("files")
		var files []chosenFile
		for i := 0; i < list.Length(); i++ {
			v := list.Index(i)
			files = append(files, chosenFile{v.Get("name").String(), v})
		}
		input.Call("remove")
		x.context.Post(func() { done(files, nil) })
		return nil
	})
	input.Set("onchange", finish)
	input.Set("oncancel", finish)
	input.Call("click")
}

// Hand File objects directly to Fetch so WASM never copies full videos.
func (x *screen) uploadFiles(ctx context.Context, m wire.Upload, files []chosenFile) (wire.Reply, error) {
	view := x.remote.ViewID()
	if view == "" {
		return wire.Reply{}, client.ErrLogin
	}
	meta, e := json.Marshal(m)
	if e != nil {
		return client.UploadReply(400, nil)
	}
	form := js.Global().Get("FormData").New()
	form.Call("append", "manifest", string(meta))
	for _, f := range files {
		form.Call("append", "file", f.file, f.name)
	}
	c := js.Global().Get("AbortController").New()
	defer context.AfterFunc(ctx, func() { c.Call("abort") })()
	options := map[string]any{"method": "POST", "credentials": "same-origin", "mode": "same-origin", "redirect": "error", "body": form, "signal": c.Get("signal"), "headers": map[string]any{"X-Lightstack": "1", "X-Lightstack-View": view}}
	result := settle(js.Global().Call("fetch", x.remote.Base+"upload", options))
	if !result.Truthy() {
		return client.UploadReply(0, nil)
	}
	status := result.Get("status").Int()
	if status != 200 {
		return client.UploadReply(status, nil)
	}
	body := settle(result.Call("text"))
	if x.remote.ViewID() != view {
		return wire.Reply{}, client.ErrStale
	}
	if body.Type() != js.TypeString {
		return client.UploadReply(0, nil)
	}
	return client.UploadReply(status, []byte(body.String()))
}

func settle(promise js.Value) js.Value {
	result := make(chan js.Value, 1)
	ok := js.FuncOf(func(this js.Value, args []js.Value) any { result <- args[0]; return nil })
	fail := js.FuncOf(func(js.Value, []js.Value) any { result <- js.Undefined(); return nil })
	defer ok.Release()
	defer fail.Release()
	promise.Call("then", ok, fail)
	return <-result
}
