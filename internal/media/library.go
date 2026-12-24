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

	"github.com/aki-colt/lightstack/internal/metadata"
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
}
type Library struct {
	root  *os.Root
	files map[string]file
	Items []Item
}

func (l *Library) Close() error { return l.root.Close() }

func Open(dir string) (*Library, error) {
	root, err := os.OpenRoot(dir)
	if err != nil {
		return nil, err
	}
	l := &Library{root: root, files: make(map[string]file)}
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
		if ext != ".mp4" && ext != ".txt" {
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
	if !info.Mode().IsRegular() || info.Size() == 0 {
		return nil
	}
	if ext == ".txt" && info.Size() > maxText {
		return nil
	}
	h := sha256.New()
	var pages int64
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
	if ext == ".txt" {
		item.Kind = "book"
	}
	l.Items = append(l.Items, item)
	l.files[id] = file{item, name, digest, info}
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
	st, e := f.Stat()
	if e != nil || !os.SameFile(x.info, st) || st.Size() != x.info.Size() || !st.ModTime().Equal(x.info.ModTime()) {
		f.Close()
		return nil, errors.New("resource changed")
	}
	return f, nil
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
	if e != nil || !os.SameFile(st, after) {
		return nil
	}
	b, e := io.ReadAll(io.LimitReader(f, (2<<20)+1))
	if e != nil || len(b) > 2<<20 {
		return nil
	}
	return b
}
func (l *Library) Detail(id string, page int64) (Detail, error) {
	f, e := l.File(id)
	if e != nil {
		return Detail{}, e
	}
	defer f.Close()
	x := l.files[id]
	if x.item.Kind == "book" {
		if page < 0 || page >= x.item.Pages {
			return Detail{}, fs.ErrInvalid
		}
		data, e := io.ReadAll(io.LimitReader(f, maxText+1))
		if e != nil {
			return Detail{}, e
		}
		if fmt.Sprintf("%x", sha256.Sum256(data)) != x.digest {
			return Detail{}, fs.ErrInvalid
		}
		text := []rune(string(data))
		start := page * pageRunes
		return Detail{Text: string(text[start:min(int64(len(text)), start+pageRunes)])}, nil
	}
	if err := l.verifyTrackVersion(f, x); err != nil {
		return Detail{}, err
	}
	vtt := strings.TrimSuffix(x.name, filepath.Ext(x.name)) + ".vtt"
	return Detail{Comments: comments(l.aux(x.name+".danmaku.json"), x.digest), Captions: captions(l.aux(vtt))}, nil
}

// Only tracks with matching bytes should accompany a previously indexed file.
func (l *Library) verifyTrackVersion(f *os.File, x file) error {
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return err
	}
	if hex.EncodeToString(h.Sum(nil)) != x.digest {
		return fs.ErrInvalid
	}
	return nil
}
