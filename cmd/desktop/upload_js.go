package main

import (
	"context"
	"encoding/json"
	"path"
	"strings"
	"syscall/js"

	"github.com/aki-colt/lightstack/internal/client"
	"github.com/aki-colt/lightstack/internal/wire"
	"github.com/egoist/mygo/ui"
)

const canDropMedia = true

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
	input.Set("accept", "."+strings.Join(uploadExtensions, "."))
	input.Set("hidden", true)
	doc.Get("body").Call("appendChild", input)
	var finish js.Func
	finish = js.FuncOf(func(this js.Value, args []js.Value) any {
		defer finish.Release()
		input.Set("onchange", js.Null())
		input.Set("oncancel", js.Null())
		list := input.Get("files")
		files := browserFiles(list)
		var err error
		if list.Length() > 0 && len(files) == 0 {
			err = errNoMedia
		}
		input.Call("remove")
		x.context.Post(func() { done(files, err) })
		return nil
	})
	input.Set("onchange", finish)
	input.Set("oncancel", finish)
	input.Call("click")
}

func (f chosenFile) bytes() int64 { return int64(f.file.Get("size").Float()) }

// Send browser File objects directly. XHR reports upload progress without
// buffering movies in WASM. The web entry point restricts connections to self.
func (x *screen) uploadFiles(ctx context.Context, m wire.Upload, files []chosenFile, report reportUpload) (wire.Reply, error) {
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
	req := js.Global().Get("XMLHttpRequest").New()
	endpoint := js.Global().Get("URL").New(x.remote.Base+"upload", js.Global().Get("location").Get("href"))
	if !endpoint.Get("origin").Equal(js.Global().Get("location").Get("origin")) {
		return client.UploadReply(0, nil)
	}
	req.Call("open", "POST", endpoint.Get("href"), true)
	req.Call("setRequestHeader", "X-Lightstack", "1")
	req.Call("setRequestHeader", "X-Lightstack-View", view)
	done := make(chan struct{}, 1)
	finish := js.FuncOf(func(js.Value, []js.Value) any {
		done <- struct{}{}
		return nil
	})
	tick := js.FuncOf(func(_ js.Value, args []js.Value) any {
		e := args[0]
		// Upload load fires after the entire body is transmitted, even if
		// incremental events lacked a computable content length.
		if e.Get("type").String() == "load" {
			report(1, 1)
		} else if e.Get("lengthComputable").Bool() {
			report(int64(e.Get("loaded").Float()), int64(e.Get("total").Float()))
		}
		return nil
	})
	upload := req.Get("upload")
	upload.Set("onprogress", tick)
	upload.Set("onload", tick)
	req.Set("onloadend", finish)
	defer func() {
		req.Set("onloadend", js.Null())
		upload.Set("onprogress", js.Null())
		upload.Set("onload", js.Null())
		finish.Release()
		tick.Release()
	}()
	if ctx.Err() != nil {
		return wire.Reply{}, ctx.Err()
	}
	req.Call("send", form)
	select {
	case <-ctx.Done():
		req.Call("abort")
		return wire.Reply{}, ctx.Err()
	case <-done:
	}
	if x.remote.ViewID() != view {
		return wire.Reply{}, client.ErrStale
	}
	// Do not treat a redirected sign-in page as an upload or login result.
	if !req.Get("responseURL").Equal(endpoint.Get("href")) {
		return client.UploadReply(0, nil)
	}
	status := req.Get("status").Int()
	if status != 200 {
		return client.UploadReply(status, nil)
	}
	return client.UploadReply(status, []byte(req.Get("responseText").String()))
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
	for i := 0; i < list.Length() && len(files) <= maxUploadFiles; i++ {
		v := list.Index(i)
		name := v.Get("name").String()
		dir := ""
		if rel := v.Get("webkitRelativePath"); rel.Truthy() {
			dir = path.Dir(rel.String())
			if dir == "." {
				dir = ""
			}
		}
		if uploadMediaFile(name) && !temporaryUploadPath(dir) {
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
			var err error
			if len(files) == 0 {
				err = errNoMedia
			}
			x.context.Post(func() { done(files, err) })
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
