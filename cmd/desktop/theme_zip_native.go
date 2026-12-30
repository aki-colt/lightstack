//go:build !js

package main

import (
	"github.com/aki-colt/lightstack/internal/addons"
	"github.com/egoist/mygo"
	"io"
	"os"
)

func readTheme(path string) ([]byte, error) {
	info, err := os.Lstat(path)
	if err != nil || !info.Mode().IsRegular() || info.Size() > addons.ArchiveLimit {
		return nil, addons.ErrInvalid
	}
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	opened, err := f.Stat()
	if err != nil || !os.SameFile(info, opened) {
		return nil, addons.ErrInvalid
	}
	b, err := io.ReadAll(io.LimitReader(f, addons.ArchiveLimit+1))
	if len(b) > addons.ArchiveLimit {
		return nil, addons.ErrInvalid
	}
	return b, err
}
func (x *screen) pickTheme(done func([]byte, error)) {
	title := tr("addons.zip")
	go func() {
		paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{Title: title, Filters: []mygo.FileFilter{{Name: "ZIP", Extensions: []string{"zip"}}}})
		var data []byte
		if err == nil && len(paths) == 1 {
			data, err = readTheme(paths[0])
		}
		x.context.Post(func() { done(data, err) })
	}()
}
