//go:build !js

package main

import (
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/aki-colt/lightstack/internal/app"
	"github.com/aki-colt/lightstack/internal/client"
	"github.com/aki-colt/lightstack/internal/store"
	"github.com/aki-colt/lightstack/internal/wire"
	"github.com/egoist/mygo"
)

const canPickDirectory = false

func (x *screen) installDrop(done func([]chosenFile, error)) {}

type chosenFile struct {
	relative   string
	name, path string
	info       os.FileInfo
}

func (x *screen) chooseFiles(_ bool, done func([]chosenFile, error)) {
	go func() {
		paths, e := mygo.Dialog.Open(mygo.OpenDialogOptions{Title: tr("upload.selectMedia"), Multiple: true, Filters: []mygo.FileFilter{{Name: tr("upload.mediaFiles"), Extensions: []string{"mp4", "webm", "mkv", "mov", "m4v", "mp3", "flac", "wav", "m4a", "aac", "ogg", "oga", "opus", "txt", "epub", "cbz", "jpg", "jpeg", "png", "gif", "webp"}}}})
		var files []chosenFile
		for _, p := range paths {
			info, err := os.Lstat(p)
			if err != nil || !info.Mode().IsRegular() || strings.ContainsAny(filepath.Base(p), "\r\n") {
				e = errors.New(tr("upload.canTReadSelectedFiles"))
				break
			}
			files = append(files, chosenFile{"", filepath.Base(p), p, info})
		}
		x.context.Post(func() { done(files, e) })
	}()
}
func (x *screen) uploadFiles(ctx context.Context, m wire.Upload, files []chosenFile) (wire.Reply, error) {
	var current *os.File
	defer func() {
		if current != nil {
			current.Close()
		}
	}()
	next := func() (string, io.Reader, error) {
		if current != nil {
			current.Close()
			current = nil
		}
		if len(files) == 0 {
			return "", nil, io.EOF
		}
		selected := files[0]
		files = files[1:]
		f, e := os.Open(selected.path)
		if e != nil {
			return "", nil, e
		}
		current = f
		info, e := f.Stat()
		if e != nil || !os.SameFile(info, selected.info) || info.Size() != selected.info.Size() || !info.ModTime().Equal(selected.info.ModTime()) {
			return "", nil, store.ErrConflict
		}
		return selected.name, current, nil
	}
	if x.remote != nil {
		return x.remote.Upload(ctx, m, next)
	}
	item, err := x.api.(local).Import(ctx, "本机", m, next)
	switch {
	case err == nil:
		return wire.Reply{Imported: &item}, nil
	case errors.Is(err, store.ErrInvalid):
		return client.UploadReply(400, nil)
	case errors.Is(err, store.ErrConflict):
		return client.UploadReply(409, nil)
	case errors.Is(err, app.ErrBusy):
		return client.UploadReply(429, nil)
	}
	return client.UploadReply(0, nil)
}
