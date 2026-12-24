// Package media indexes a read-only directory without exposing its paths.
package media

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"unicode/utf8"

	"github.com/aki-colt/lightstack/internal/media/epub"
	"github.com/aki-colt/lightstack/internal/metadata"
	"github.com/aki-colt/lightstack/internal/paths"
	"github.com/aki-colt/lightstack/internal/picture"
	"github.com/aki-colt/lightstack/internal/wire"
)

const pageRunes = 360
const maxText = 8 << 20

type Item = wire.Item
type Detail = wire.Detail
type Comment = wire.Comment
type Cue = wire.Cue
type file struct {
	item         Item
	name, digest string
	info         os.FileInfo
	changed      int64
}
type Library struct {
	mu      sync.RWMutex
	root    *os.Root
	files   map[string]file
	Items   []Item
	private []os.FileInfo
	pages   pageCache
}

func (l *Library) Close() error { return l.root.Close() }

func Open(dir string, private ...os.FileInfo) (*Library, error) {
	root, err := os.OpenRoot(dir)
	if err != nil {
		return nil, err
	}
	l := &Library{root: root, files: make(map[string]file), private: private}
	err = fs.WalkDir(root.FS(), ".", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if strings.HasPrefix(d.Name(), ".") && path != "." {
			if d.IsDir() {
				return fs.SkipDir
			}
			return nil
		}
		if !d.Type().IsRegular() {
			return nil
		}
		ext := strings.ToLower(filepath.Ext(path))
		if !supported(ext) {
			return nil
		}
		x, err := l.inspect(context.Background(), filepath.FromSlash(path), ext, nil)
		if err == nil && x.item.ID != "" {
			l.Items = append(l.Items, x.item)
			l.files[x.item.ID] = x
		}
		return err
	})
	if err != nil {
		root.Close()
		return nil, err
	}
	return l, nil
}
func (l *Library) isPrivate(info os.FileInfo) bool {
	for _, blocked := range l.private {
		if os.SameFile(info, blocked) {
			return true
		}
	}
	return false
}
func (l *Library) inspect(ctx context.Context, name, ext string, expected os.FileInfo) (file, error) {
	f, e := l.root.Open(name)
	if e != nil {
		return file{}, e
	}
	defer f.Close()
	info, e := f.Stat()
	if e != nil {
		return file{}, e
	}
	if expected != nil && !os.SameFile(info, expected) {
		return file{}, fs.ErrInvalid
	}
	if l.isPrivate(info) {
		return file{}, paths.ErrPrivate
	}
	if !supported(ext) || !info.Mode().IsRegular() || info.Size() == 0 {
		return file{}, nil
	}
	if ext == ".txt" && info.Size() > maxText || ext == ".cbz" && info.Size() > maxComic || ext == ".epub" && info.Size() > epub.MaxArchiveSize {
		return file{}, nil
	}
	changed := changeTime(f, info)
	source := checkedReader{ctx, f}
	h := sha256.New()
	strict := expected != nil
	item := Item{}
	switch ext {
	case ".epub":
		text, e := epub.Read(source, info.Size())
		if e != nil {
			return file{}, nil
		}
		item.Kind = "book"
		item.Pages = int64((utf8.RuneCountInString(text) + pageRunes - 1) / pageRunes)
	case ".cbz":
		members, err := comicFiles(source, info.Size())
		if err != nil || strict && !validComic(ctx, members) {
			return file{}, nil
		}
		item.Kind = "comic"
		item.Pages = int64(len(members))
	case ".txt":
		data, e := io.ReadAll(io.NewSectionReader(source, 0, info.Size()))
		if e != nil {
			return file{}, e
		}
		if len(data) > maxText || !utf8.Valid(data) || strict && bytes.IndexByte(data, 0) >= 0 {
			return file{}, nil
		}
		item.Kind = "book"
		item.Pages = int64((utf8.RuneCount(data) + pageRunes - 1) / pageRunes)
		h.Write(data)
	case ".jpg", ".jpeg", ".png":
		if info.Size() > picture.MaxBytes {
			return file{}, nil
		}
		data, err := readPicture(io.NewSectionReader(source, 0, info.Size()), ext)
		if err != nil {
			return file{}, nil
		}
		item.Kind, item.Pages = "image", 1
		h.Write(data)
	case ".mp4":
		item.Kind = "video"
		item.DurationMS = durationMS(source, info.Size())
		if strict && (item.DurationMS <= 0 || !validMovie(source, info.Size())) {
			return file{}, nil
		}
	}
	if ext != ".txt" && item.Kind != "image" {
		if _, e = io.Copy(h, io.NewSectionReader(source, 0, info.Size())); e != nil {
			return file{}, e
		}
	}
	digest := hex.EncodeToString(h.Sum(nil))
	id := fmt.Sprintf("%x", sha256.Sum256([]byte(filepath.ToSlash(name)+"\x00"+digest)))[:32]
	meta := metadata.Parse(name)
	item.ID, item.Title, item.Year = id, meta.Title, meta.Year
	if item.Title == "" {
		item.Title = strings.TrimSuffix(filepath.Base(name), filepath.Ext(name))
	}
	x := file{item, name, digest, info, changed}
	if !x.matches(f) {
		return file{}, errors.New("resource changed during indexing")
	}
	return x, ctx.Err()
}

// File pins an indexed regular file, even if a path is replaced after opening.
func (l *Library) File(id string) (*os.File, error) {
	x, ok := l.lookup(id)
	if !ok {
		return nil, fs.ErrNotExist
	}
	f, e := l.root.Open(x.name)
	if e != nil {
		return nil, e
	}
	if !x.matches(f) {
		f.Close()
		return nil, errors.New("resource changed")
	}
	return f, nil
}

// Reuse the indexed digest only while the same open file still has its
// original size, modification time and filesystem change time. A filesystem
// without a change clock falls back to checking the full content.
func (x file) matches(f *os.File) bool {
	st, err := f.Stat()
	if err != nil || !os.SameFile(x.info, st) || x.info.Size() != st.Size() || !x.info.ModTime().Equal(st.ModTime()) {
		return false
	}
	if x.changed != 0 {
		return changeTime(f, st) == x.changed
	}
	h := sha256.New()
	_, err = io.Copy(h, io.NewSectionReader(f, 0, st.Size()))
	return err == nil && hex.EncodeToString(h.Sum(nil)) == x.digest
}
func (l *Library) Lookup(id string) (Item, bool) { x, ok := l.lookup(id); return x.item, ok }

func (l *Library) aux(name string) []byte {
	st, e := l.root.Lstat(name)
	if e != nil || !st.Mode().IsRegular() || st.Size() > 2<<20 {
		return nil
	}
	f, e := l.root.Open(name)
	if e != nil {
		return nil
	}
	defer f.Close()
	after, e := f.Stat()
	if e != nil || !os.SameFile(st, after) || l.isPrivate(after) {
		return nil
	}
	b, e := io.ReadAll(io.LimitReader(f, (2<<20)+1))
	if e != nil || len(b) > 2<<20 {
		return nil
	}
	return b
}
func (l *Library) Detail(id string, page int64) (Detail, error) {
	x, ok := l.lookup(id)
	if ok && x.item.Kind != "video" {
		entry, err := l.readPage(id, page)
		if err != nil {
			return Detail{}, err
		}
		return entry.detail(page), nil
	}
	f, e := l.File(id)
	if e != nil {
		return Detail{}, e
	}
	defer f.Close()
	vtt := strings.TrimSuffix(x.name, filepath.Ext(x.name)) + ".vtt"
	return Detail{Comments: comments(l.aux(x.name+".danmaku.json"), x.digest), Captions: captions(l.aux(vtt))}, nil
}
