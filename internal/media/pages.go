package media

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/aki-colt/lightstack/internal/media/epub"
	"github.com/aki-colt/lightstack/internal/picture"
)

const (
	maxCachedReads = 8
	maxCachedBytes = 16 << 20
)

// A small LRU shared by book text and verified compressed image pages.
// Never retain decoded bitmaps or a rune-sized copy of the entire book.
type pageCache struct {
	mu      sync.Mutex
	entries []pageEntry
}

type pageEntry struct {
	id      string
	page    int64
	image   []byte
	text    string
	offsets []int32
}

func (p pageEntry) size() int { return cap(p.image) + len(p.text) + cap(p.offsets)*4 }

func (p pageEntry) detail(page int64) Detail {
	if p.image != nil {
		return Detail{Picture: bytes.Clone(p.image)}
	}
	return Detail{Text: strings.Clone(p.text[p.offsets[page]:p.offsets[page+1]])}
}

func (c *pageCache) remember(p pageEntry) {
	// Keep the most recent prefix that still fits alongside this entry.
	total := p.size()
	if total > maxCachedBytes {
		return
	}
	for i, entry := range c.entries {
		total += entry.size()
		if i >= maxCachedReads-1 || total > maxCachedBytes {
			clear(c.entries[i:])
			c.entries = c.entries[:i]
			break
		}
	}
	c.entries = append(c.entries, pageEntry{})
	copy(c.entries[1:], c.entries)
	c.entries[0] = p
}

// CheckPage requires an indexed text or comic page that can actually be read.
func (l *Library) CheckPage(id string, position int64) error {
	owner, x, ok := l.lookup(id)
	if !ok {
		return fs.ErrInvalid
	}
	_, err := l.readPage(owner, x, position)
	return err
}

func (l *Library) readPage(owner *Library, x file, page int64) (pageEntry, error) {
	id := x.item.ID
	if page < 0 || page >= x.item.Pages {
		return pageEntry{}, fs.ErrInvalid
	}
	key := page
	if x.item.Kind == "book" {
		key = 0
	}
	// Serialize expensive misses and revalidate the file even on a cache hit.
	c := &l.pages
	c.mu.Lock()
	defer c.mu.Unlock()
	f, err := owner.openFile(x)
	if err != nil {
		return pageEntry{}, err
	}
	defer f.Close()
	for i, entry := range c.entries {
		if entry.id == id && entry.page == key {
			copy(c.entries[1:i+1], c.entries[:i])
			c.entries[0] = entry
			return entry, nil
		}
	}
	entry := pageEntry{id: id, page: key}
	switch x.item.Kind {
	case "image":
		entry.image, err = readPicture(f, strings.ToLower(filepath.Ext(x.name)))
	case "comic":
		entry.image, err = comicPage(f, x, page)
	default:
		entry.text, err = readText(f, x)
		if err == nil {
			err = entry.paginate(x.item.Pages)
		}
	}
	if err != nil {
		return pageEntry{}, err
	}
	if !x.matches(f) {
		return pageEntry{}, fs.ErrInvalid
	}
	c.remember(entry)
	return entry, nil
}

func readPicture(r io.Reader, ext string) ([]byte, error) {
	data, err := io.ReadAll(io.LimitReader(r, picture.MaxBytes+1))
	if err != nil || !picture.Decodable(data) || (ext == ".png") != (data[0] == 0x89) {
		return nil, fs.ErrInvalid
	}
	return data, nil
}

func readText(f *os.File, x file) (string, error) {
	if strings.EqualFold(filepath.Ext(x.name), ".epub") {
		text, err := epub.Read(f, x.info.Size())
		if err != nil {
			return "", err
		}
		return strings.Clone(text), nil
	}
	data, err := io.ReadAll(io.LimitReader(f, maxText+1))
	if err != nil {
		return "", err
	}
	if fmt.Sprintf("%x", sha256.Sum256(data)) != x.digest {
		return "", fs.ErrInvalid
	}
	return string(data), nil
}

// Offsets fit in int32 because both text formats are bounded to 8 MiB.
func (p *pageEntry) paginate(pages int64) error {
	p.offsets = make([]int32, 0, pages+1)
	n := 0
	for i := range p.text {
		if n%pageRunes == 0 {
			p.offsets = append(p.offsets, int32(i))
		}
		n++
	}
	if int64(len(p.offsets)) != pages {
		return fs.ErrInvalid
	}
	p.offsets = append(p.offsets, int32(len(p.text)))
	return nil
}
