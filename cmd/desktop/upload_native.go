//go:build !js

package main

import (
	"context"
	"errors"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"strings"

	"github.com/aki-colt/lightstack/internal/app"
	"github.com/aki-colt/lightstack/internal/client"
	"github.com/aki-colt/lightstack/internal/store"
	"github.com/aki-colt/lightstack/internal/wire"
	"github.com/egoist/mygo"
)

const canDropMedia = false

func (x *screen) installDrop(done func([]chosenFile, error)) {}

type chosenFile struct {
	relative   string
	name, path string
	info       os.FileInfo
}

// Keep the folder itself in the relative path, matching webkitRelativePath.
func directoryMedia(dir string) ([]chosenFile, error) {
	info, err := os.Lstat(dir)
	if err != nil || !info.IsDir() || !fs.ValidPath(filepath.Base(dir)) || strings.ContainsAny(filepath.Base(dir), "\\:\r\n") {
		return nil, os.ErrInvalid
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		return nil, err
	}
	defer root.Close()
	var files []chosenFile
	err = fs.WalkDir(root.FS(), ".", func(rel string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if rel == "." {
			return nil
		}
		if strings.HasPrefix(entry.Name(), ".") || entry.Type()&fs.ModeSymlink != 0 {
			if entry.IsDir() {
				return fs.SkipDir
			}
			return nil
		}
		if entry.IsDir() || !uploadMediaFile(entry.Name()) {
			return nil
		}
		info, err := entry.Info()
		if err != nil {
			return err
		}
		if !info.Mode().IsRegular() {
			return nil
		}
		if strings.ContainsAny(rel, "\\\r\n") {
			return os.ErrInvalid
		}
		files = append(files, chosenFile{relative: path.Join(filepath.Base(dir), path.Dir(rel)), name: entry.Name(), path: filepath.Join(dir, filepath.FromSlash(rel)), info: info})
		// One extra entry signals overflow without importing a partial selection.
		if len(files) > maxUploadFiles {
			return fs.SkipAll
		}
		return nil
	})
	return files, err
}

func (x *screen) chooseFiles(folder bool, done func([]chosenFile, error)) {
	opts := mygo.OpenDialogOptions{Title: tr("upload.selectMedia"), Multiple: !folder, Directory: folder}
	if folder {
		opts.Title = tr("upload.selectLocalFolder")
	} else {
		opts.Filters = []mygo.FileFilter{{Name: tr("upload.mediaFiles"), Extensions: uploadExtensions}}
	}
	go func() {
		paths, e := mygo.Dialog.Open(opts)
		var files []chosenFile
		for _, p := range paths {
			if folder {
				files, e = directoryMedia(p)
				if e == nil && len(files) == 0 {
					e = errNoMedia
				}
				break
			}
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
