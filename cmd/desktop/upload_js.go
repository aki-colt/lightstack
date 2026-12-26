package main

import (
	"context"
	"encoding/json"
	"github.com/egoist/mygo/ui"
	"path"
	"strings"
	"syscall/js"

	"github.com/aki-colt/lightstack/internal/client"
	"github.com/aki-colt/lightstack/internal/wire"
)

const canPickDirectory = true

type chosenFile struct {
	relative string
	name     string
	file     js.Value
}

func (x *screen) chooseFiles(folder bool, done func([]chosenFile, error)) {
	doc := js.Global().Get("document")
	input := doc.Call("createElement", "input")
	input.Set("type", "file")
	input.Set("multiple", true)
	if folder {
		input.Set("webkitdirectory", true)
	}
	input.Set("accept", ".mp4,.webm,.mkv,.mov,.m4v,.mp3,.flac,.wav,.m4a,.aac,.ogg,.oga,.opus,.txt,.epub,.cbz,.jpeg,.jpg,.png,.gif,.webp")
	input.Set("hidden", true)
	doc.Get("body").Call("appendChild", input)
	var finish js.Func
	finish = js.FuncOf(func(this js.Value, args []js.Value) any {
		defer finish.Release()
		input.Set("onchange", js.Null())
		input.Set("oncancel", js.Null())
		list := input.Get("files")
		files := browserFiles(list)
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

func browserFiles(list js.Value) []chosenFile {
	var files []chosenFile
	for i := 0; i < list.Length() && len(files) <= 512; i++ {
		v := list.Index(i)
		name := v.Get("name").String()
		dir := ""
		if rel := v.Get("webkitRelativePath"); rel.Truthy() {
			dir = path.Dir(rel.String())
			if dir == "." {
				dir = ""
			}
		}
		switch strings.ToLower(path.Ext(name)) {
		case ".mp4", ".webm", ".mkv", ".mov", ".m4v", ".mp3", ".flac", ".wav", ".m4a", ".aac", ".ogg", ".oga", ".opus", ".txt", ".epub", ".cbz", ".jpeg", ".jpg", ".png", ".gif", ".webp":
			files = append(files, chosenFile{dir, name, v})
		}
	}
	return files
}

func (x *screen) installDrop(done func([]chosenFile, error)) {
	doc := js.Global().Get("document")
	on := js.FuncOf(func(_ js.Value, args []js.Value) any {
		e := args[0]
		e.Call("preventDefault")
		if e.Get("type").String() == "drop" {
			files := browserFiles(e.Get("dataTransfer").Get("files"))
			x.context.Post(func() { done(files, nil) })
		}
		return nil
	})
	for _, ev := range []string{"dragover", "drop"} {
		doc.Call("addEventListener", ev, on)
	}
	ui.OnCleanup(func() {
		for _, ev := range []string{"dragover", "drop"} {
			doc.Call("removeEventListener", ev, on)
		}
		on.Release()
	})
}
