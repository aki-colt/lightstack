package media

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/binary"
	"image"
	"io"
	"io/fs"
	"path"
	"slices"
	"sort"
	"strings"
	"unicode/utf8"

	"github.com/aki-colt/lightstack/internal/picture"
)

const maxComic = 512 << 20

// Compare digit runs without parsing arbitrarily large numbers.
func natural(a, b string) bool {
	digit := func(c byte) bool { return c >= '0' && c <= '9' }
	number := func(v string) string {
		n := 0
		for n < len(v) && digit(v[n]) {
			n++
		}
		return v[:n]
	}
	for len(a) > 0 && len(b) > 0 {
		if digit(a[0]) && digit(b[0]) {
			x, y := number(a), number(b)
			i, j := strings.TrimLeft(x, "0"), strings.TrimLeft(y, "0")
			if len(i) != len(j) {
				return len(i) < len(j)
			}
			if i != j {
				return i < j
			}
			if len(x) != len(y) {
				return len(x) < len(y)
			}
			a, b = a[len(x):], b[len(y):]
		} else {
			if a[0] != b[0] {
				return a[0] < b[0]
			}
			a, b = a[1:], b[1:]
		}
	}
	return len(a) < len(b)
}

// Bound the actual central directory before archive/zip allocates its index.
// Only ordinary, single-volume ZIP files are supported.
func comicDirectory(r io.ReaderAt, n int64) bool {
	if n < 22 || n > maxComic {
		return false
	}
	tail := make([]byte, min(n, 65557))
	if _, err := r.ReadAt(tail, n-int64(len(tail))); err != nil {
		return false
	}
	i := bytes.LastIndex(tail, []byte("PK\x05\x06"))
	if i < 0 || len(tail)-i < 22 {
		return false
	}
	d := tail[i:]
	u16, u32 := binary.LittleEndian.Uint16, binary.LittleEndian.Uint32
	size, offset := int64(u32(d[12:])), int64(u32(d[16:]))
	return u32(d[4:]) == 0 && u16(d[8:]) == u16(d[10:]) && u16(d[10:]) <= 4096 &&
		int(u16(d[20:])) == len(d)-22 && size <= 512<<10 && offset+size == n-int64(len(d))
}
func comicFiles(r io.ReaderAt, n int64) ([]*zip.File, error) {
	if !comicDirectory(r, n) {
		return nil, fs.ErrInvalid
	}
	z, e := zip.NewReader(r, n)
	if e != nil || len(z.File) > 4096 {
		return nil, fs.ErrInvalid
	}
	var pages []*zip.File
	seen := map[string]bool{}
	for _, f := range z.File {
		name := strings.TrimSuffix(f.Name, "/")
		if !fs.ValidPath(name) || !utf8.ValidString(name) || strings.ContainsAny(name, "\\:\x00") || len(name) > 1024 || seen[name] || f.Flags&1 != 0 {
			return nil, fs.ErrInvalid
		}
		seen[name] = true
		if f.FileInfo().IsDir() || strings.HasPrefix(name, "__MACOSX/") || strings.HasPrefix(path.Base(name), ".") {
			continue
		}
		if !f.Mode().IsRegular() {
			return nil, fs.ErrInvalid
		}
		if picture.Supported(strings.ToLower(path.Ext(name))) {
			if !extraPage(f) && !allowedPage(f) {
				return nil, fs.ErrInvalid
			}
			pages = append(pages, f)
		}
	}
	if len(pages) == 0 {
		return nil, fs.ErrInvalid
	}
	sort.Slice(pages, func(i, j int) bool { return natural(pages[i].Name, pages[j].Name) })
	return pages, nil
}

func allowedPage(f *zip.File) bool {
	return f.UncompressedSize64 <= picture.MaxBytes && f.CompressedSize64 <= picture.MaxBytes+65536 && (f.Method == zip.Store || f.Method == zip.Deflate)
}

func extraPage(f *zip.File) bool {
	switch strings.ToLower(path.Ext(f.Name)) {
	case ".gif", ".webp":
		return true
	}
	return false
}

// A scan keeps the original pagination if an extension page cannot be
// displayed. Receipt restoration selects that layout by identity instead.
// A new upload must pass the full validation without a downgrade.
func selectComicPages(ctx context.Context, pages []*zip.File, strict, original bool) ([]*zip.File, bool) {
	if strict {
		if original {
			pages = slices.DeleteFunc(pages, extraPage)
		}
		if !validComic(ctx, pages) {
			return nil, false
		}
		return pages, slices.ContainsFunc(pages, extraPage)
	}
	var extra []*zip.File
	for _, p := range pages {
		if extraPage(p) {
			extra = append(extra, p)
		}
	}
	if len(extra) == 0 {
		return pages, false
	}
	if !validComic(ctx, extra) {
		return slices.DeleteFunc(pages, extraPage), false
	}
	return pages, true
}

func (x file) comicMembers(r io.ReaderAt) ([]*zip.File, error) {
	pages, err := comicFiles(r, x.info.Size())
	if err != nil {
		return nil, err
	}
	if !x.expanded {
		pages = slices.DeleteFunc(pages, extraPage)
	}
	if int64(len(pages)) != x.item.Pages {
		return nil, fs.ErrInvalid
	}
	return pages, nil
}

func comicPage(f io.ReaderAt, x file, page int64) ([]byte, error) {
	if page < 0 || page >= x.item.Pages {
		return nil, fs.ErrInvalid
	}
	pages, e := x.comicMembers(f)
	if e != nil {
		return nil, fs.ErrInvalid
	}
	return decodeMember(pages[page])
}

func decodeMember(f *zip.File) ([]byte, error) {
	if !allowedPage(f) {
		return nil, fs.ErrInvalid
	}
	member, e := f.Open()
	if e != nil {
		return nil, e
	}
	defer member.Close()
	b, e := io.ReadAll(io.LimitReader(member, picture.MaxBytes+1))
	if e != nil || !picture.Matches(b, strings.ToLower(path.Ext(f.Name))) {
		return nil, fs.ErrInvalid
	}
	return b, nil
}

// Bound both the total expanded ZIP payload and the amount of pixel work.
// Decode one page at a time, retaining no decoded pixels in the catalog.
func validComic(ctx context.Context, pages []*zip.File) bool {
	var total uint64
	for _, page := range pages {
		if page.UncompressedSize64 > maxComic-total {
			return false
		}
		total += page.UncompressedSize64
	}
	var pixels int64
	for _, page := range pages {
		if ctx.Err() != nil {
			return false
		}
		b, err := decodeMember(page)
		if err != nil {
			return false
		}
		c, _, err := image.DecodeConfig(bytes.NewReader(b))
		if err != nil {
			return false
		}
		pixels += int64(c.Width) * int64(c.Height)
		if pixels > 256_000_000 {
			return false
		}
	}
	return true
}
