// Package media indexes media directories without exposing their paths.
package media

import (
	"archive/zip"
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
	"time"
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
	key          string
	item         Item
	name, digest string
	info         os.FileInfo
	changed      int64
	expanded     bool
}
type Library struct {
	generation       uint64
	watched          bool
	aliases          map[string]string
	refreshMu        sync.Mutex
	previous         map[string]observation
	mu               sync.RWMutex
	scope            string
	attached, closed bool
	children         []*Library
	root             *os.Root
	files            map[string]file
	byPath           map[string]string
	Items            []Item
	private          []os.FileInfo
	pages            pageCache
}

func Open(dir string, private ...os.FileInfo) (*Library, error) {
	return openIndex(context.Background(), dir, "", private)
}

func openIndex(ctx context.Context, dir, key string, private []os.FileInfo) (*Library, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		return nil, err
	}
	l := &Library{scope: key, root: root, files: make(map[string]file), private: private}
	err = fs.WalkDir(root.FS(), ".", func(path string, d fs.DirEntry, err error) error {
		if e := ctx.Err(); e != nil {
			return e
		}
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
		x, err := l.inspect(ctx, filepath.FromSlash(path), ext, nil, "")
		if err == nil && x.item.ID != "" {
			l.Items = append(l.Items, x.item)
			l.files[x.item.ID] = x
		}
		return err
	})
	if err == nil {
		err = ctx.Err()
	}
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
func (l *Library) inspect(ctx context.Context, name, ext string, expected os.FileInfo, receiptID string) (file, error) {
	return l.inspectMode(ctx, name, ext, expected, receiptID, false, nil)
}

func (l *Library) inspectMode(ctx context.Context, name, ext string, expected os.FileInfo, receiptID string, quick bool, meter *scanMeter) (file, error) {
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
	var source io.ReaderAt = checkedReader{ctx, f}
	if meter != nil {
		source = scanReader{source, meter, VideoMIME(ext) != ""}
	}
	h := sha256.New()
	strict := expected != nil
	item := Item{}
	var members []*zip.File
	switch ext {
	case ".epub":
		text, e := epub.Read(source, info.Size())
		if e != nil {
			return file{}, nil
		}
		item.Kind = "book"
		item.Pages = int64((utf8.RuneCountInString(text) + pageRunes - 1) / pageRunes)
	case ".cbz":
		members, e = comicFiles(source, info.Size())
		if e != nil {
			return file{}, nil
		}
		item.Kind = "comic"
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
	case ".jpg", ".jpeg", ".png", ".gif", ".webp":
		if info.Size() > picture.MaxBytes {
			return file{}, nil
		}
		data, err := readPicture(io.NewSectionReader(source, 0, info.Size()), ext)
		if err != nil {
			return file{}, nil
		}
		item.Kind, item.Pages = "image", 1
		h.Write(data)
	default:
		if audioMIME(ext) != "" {
			ms, ok := audioHeader(source, info.Size(), ext)
			if !ok {
				return file{}, ctx.Err()
			}
			item.Kind, item.DurationMS = "audio", ms
			break
		}
		item.Kind = "video"
		item.DurationMS = movieDuration(source, info.Size(), ext, strict)
		if item.DurationMS <= 0 && (strict || ext != ".mp4") {
			return file{}, nil
		}
	}
	key := identity(f, info)
	quick = quick && item.Kind == "video" && changed != 0 && key != ""
	if !quick && ext != ".txt" && item.Kind != "image" {
		if meter != nil && item.Kind == "video" {
			meter.hashing = true
			meter.stats.VideoHashes++
			defer meter.endHash(time.Now())
		}
		if _, e = io.Copy(h, io.NewSectionReader(source, 0, info.Size())); e != nil {
			return file{}, e
		}
	}
	digest := hex.EncodeToString(h.Sum(nil))
	version := filepath.ToSlash(name) + "\x00" + digest
	if l.scope != "" {
		version = l.scope + "\x00" + version
	}
	item.ID = versionID(version)
	if quick {
		// A new watched movie has its own persistent identity. Upload receipts and
		// legacy IDs still require the original digest-based version.
		digest = ""
		version = fmt.Sprintf("watch-v2:%s:%s:%d:%d:%d", l.scope, key, info.Size(), info.ModTime().UnixNano(), changed)
	}
	expanded := false
	if item.Kind == "comic" {
		// A pre-extension receipt is valid only for the exact path, scope and
		// archive digest. A new import has no receipt and always validates all pages.
		members, expanded = selectComicPages(ctx, members, strict, receiptID == item.ID)
		if len(members) == 0 {
			return file{}, nil
		}
		item.Pages = int64(len(members))
		if expanded {
			item.ID = versionID(version + "\x00comic-static-v2")
		}
	}
	meta := metadata.Parse(name)
	item.Title, item.Year = meta.Title, meta.Year
	if item.Title == "" {
		item.Title = strings.TrimSuffix(filepath.Base(name), filepath.Ext(name))
	}
	x := file{key: key, item: item, name: name, digest: digest, info: info, changed: changed, expanded: expanded}
	if !x.matches(f) {
		return file{}, errors.New("resource changed during indexing")
	}
	return x, ctx.Err()
}

func versionID(version string) string { return fmt.Sprintf("%x", sha256.Sum256([]byte(version)))[:32] }

// File pins an indexed regular file, even if a path is replaced after opening.
func (l *Library) File(id string) (*os.File, error) {
	owner, x, ok := l.lookup(id)
	if !ok {
		return nil, fs.ErrNotExist
	}
	return owner.openFile(x)
}

func (l *Library) openFile(x file) (*os.File, error) {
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
func (l *Library) Lookup(id string) (Item, bool) { _, x, ok := l.lookup(id); return x.item, ok }

func (l *Library) aux(name string) []byte {
	return l.auxAt(l.root, name)
}
func (l *Library) auxAt(root *os.Root, name string) []byte {
	st, e := root.Lstat(name)
	if e != nil || !st.Mode().IsRegular() || st.Size() > 2<<20 {
		return nil
	}
	f, e := root.Open(name)
	if e != nil {
		return nil
	}
	defer f.Close()
	after, e := f.Stat()
	if e != nil || !os.SameFile(st, after) || l.isPrivate(after) || multipleLinks(after) || identity(f, after) == "" {
		return nil
	}
	b, e := io.ReadAll(io.LimitReader(f, (2<<20)+1))
	if e != nil || len(b) > 2<<20 {
		return nil
	}
	return b
}
func (l *Library) Detail(id string, page int64) (Detail, error) {
	owner, x, ok := l.lookup(id)
	if !ok {
		return Detail{}, fs.ErrNotExist
	}
	if x.item.Kind != "video" && x.item.Kind != "audio" {
		entry, err := l.readPage(owner, x, page)
		if err != nil {
			return Detail{}, err
		}
		return entry.detail(page), nil
	}
	f, e := owner.openFile(x)
	if e != nil {
		return Detail{}, e
	}
	defer f.Close()
	if x.item.Kind == "audio" {
		return Detail{}, nil
	}
	vtt := strings.TrimSuffix(x.name, filepath.Ext(x.name)) + ".vtt"
	track := owner.aux(x.name + ".danmaku.json")
	if len(track) > 0 && x.digest == "" {
		// Verify digest-bound sidecars only on explicit playback.
		h := sha256.New()
		if _, e = io.Copy(h, io.NewSectionReader(f, 0, x.info.Size())); e != nil || !x.matches(f) {
			return Detail{}, fs.ErrInvalid
		}
		x.digest = hex.EncodeToString(h.Sum(nil))
	}
	detail := Detail{Comments: comments(track, x.digest), Captions: captions(owner.aux(vtt))}
	if VideoMIME(strings.ToLower(filepath.Ext(x.name))) == "video/mp4" {
		_, detail.AudioRisk = MP4AudioRisk(f, x.info.Size())
	}
	return detail, nil
}
