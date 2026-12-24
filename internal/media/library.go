// Package media indexes a read-only directory without exposing its paths.
package media

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"unicode/utf8"

	"github.com/aki-colt/lightstack/internal/media/epub"
	"github.com/aki-colt/lightstack/internal/metadata"
	"github.com/aki-colt/lightstack/internal/paths"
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
	root    *os.Root
	files   map[string]file
	Items   []Item
	private []os.FileInfo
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
		if ext != ".mp4" && ext != ".txt" && ext != ".cbz" && ext != ".epub" {
			return nil
		}
		return l.index(filepath.FromSlash(path), ext)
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
func (l *Library) index(name, ext string) error {
	f, e := l.root.Open(name)
	if e != nil {
		return e
	}
	defer f.Close()
	info, e := f.Stat()
	if e != nil {
		return e
	}
	if l.isPrivate(info) {
		return paths.ErrPrivate
	}
	if !info.Mode().IsRegular() || info.Size() == 0 {
		return nil
	}
	if ext == ".txt" && info.Size() > maxText || ext == ".cbz" && info.Size() > maxComic || ext == ".epub" && info.Size() > epub.MaxArchiveSize {
		return nil
	}
	changed := changeTime(f, info)
	h := sha256.New()
	var pages int64
	if ext == ".epub" {
		text, e := epub.Read(f, info.Size())
		if e != nil {
			return nil
		}
		pages = int64((utf8.RuneCountInString(text) + pageRunes - 1) / pageRunes)
	}
	if ext == ".cbz" {
		members, err := comicFiles(f, info.Size())
		if err != nil {
			return nil
		}
		pages = int64(len(members))
	}
	if ext == ".txt" {
		data, e := io.ReadAll(io.LimitReader(f, maxText+1))
		if e != nil {
			return e
		}
		if len(data) > maxText || !utf8.Valid(data) {
			return nil
		}
		pages = int64((utf8.RuneCount(data) + pageRunes - 1) / pageRunes)
		h.Write(data)
	} else if _, e = io.Copy(h, f); e != nil {
		return e
	}
	digest := hex.EncodeToString(h.Sum(nil))
	id := fmt.Sprintf("%x", sha256.Sum256([]byte(filepath.ToSlash(name)+"\x00"+digest)))[:32]
	meta := metadata.Parse(name)
	item := Item{ID: id, Title: meta.Title, Year: meta.Year, Kind: "video", Pages: pages}
	if item.Title == "" {
		item.Title = strings.TrimSuffix(filepath.Base(name), filepath.Ext(name))
	}
	if ext == ".epub" || ext == ".txt" {
		item.Kind = "book"
	} else if ext == ".cbz" {
		item.Kind = "comic"
	} else {
		item.DurationMS = durationMS(f, info.Size())
	}
	x := file{item, name, digest, info, changed}
	if !x.matches(f) {
		return errors.New("resource changed during indexing")
	}
	l.Items = append(l.Items, item)
	l.files[id] = x
	return nil
}

// File pins an indexed regular file, even if a path is replaced after opening.
func (l *Library) File(id string) (*os.File, error) {
	x, ok := l.files[id]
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
func (l *Library) Lookup(id string) (Item, bool) { x, ok := l.files[id]; return x.item, ok }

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
	if x, ok := l.files[id]; ok && x.item.Kind == "comic" {
		return l.comicPage(x, page)
	}
	f, e := l.File(id)
	if e != nil {
		return Detail{}, e
	}
	defer f.Close()
	x := l.files[id]
	if strings.EqualFold(filepath.Ext(x.name), ".epub") {
		text, err := epub.Read(f, x.info.Size())
		if err != nil {
			return Detail{}, err
		}
		return textPage([]rune(text), page)
	}
	if x.item.Kind == "book" {
		data, e := io.ReadAll(io.LimitReader(f, maxText+1))
		if e != nil {
			return Detail{}, e
		}
		if fmt.Sprintf("%x", sha256.Sum256(data)) != x.digest {
			return Detail{}, fs.ErrInvalid
		}
		return textPage([]rune(string(data)), page)
	}
	vtt := strings.TrimSuffix(x.name, filepath.Ext(x.name)) + ".vtt"
	return Detail{Comments: comments(l.aux(x.name+".danmaku.json"), x.digest), Captions: captions(l.aux(vtt))}, nil
}

func textPage(text []rune, page int64) (Detail, error) {
	size := int64(len(text))
	if page < 0 || page >= (size+pageRunes-1)/pageRunes {
		return Detail{}, fs.ErrInvalid
	}
	start := page * pageRunes
	return Detail{Text: string(text[start:min(size, start+pageRunes)])}, nil
}
