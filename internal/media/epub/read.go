// Package epub reads a bounded, text-only subset of unencrypted EPUB books.
// Resources remain inside the archive and are never executed or fetched.
package epub

import (
	"archive/zip"
	"bytes"
	"encoding/binary"
	"errors"
	"io"
	"io/fs"
	"net/url"
	"path"
	"strings"
	"unicode/utf8"
)

const (
	MaxArchiveSize = 64 << 20
	maxFiles       = 2048
	maxMetadata    = 1 << 20
	maxChapter     = 10 << 20
	maxText        = 8 << 20
)

var errBook = errors.New("invalid, unsupported or oversized EPUB")

type book map[string]*zip.File

// Read returns normalized UTF-8 prose in linear spine order, or no text on failure.
func Read(r io.ReaderAt, size int64) (string, error) {
	return ReadChapters(r, size, nil)
}

// ReadChapters also reports linear chapter boundaries for offline migration.
// The callback must not retain the raw archive data.
func ReadChapters(r io.ReaderAt, size int64, visit func(string, []byte, int, string)) (string, error) {
	b, err := open(r, size)
	if err != nil {
		return "", errBook
	}
	container, err := b.read("META-INF/container.xml", maxMetadata)
	if err != nil {
		return "", errBook
	}
	file, err := rootfile(container)
	if err != nil {
		return "", errBook
	}
	data, err := b.read(file, maxMetadata)
	if err != nil {
		return "", errBook
	}
	chapters, err := spine(data, path.Dir(file))
	if err != nil {
		return "", errBook
	}
	var out prose
	offset := 0
	for _, name := range chapters {
		start := out.text.Len()
		data, err := b.read(name, maxChapter)
		if err != nil || out.chapter(data) != nil {
			return "", errBook
		}
		if visit != nil && start < out.text.Len() {
			chunk := out.text.String()[start:]
			text := strings.TrimLeft(chunk, "\n")
			visit(name, data, offset+len(chunk)-len(text), text)
			offset += utf8.RuneCountInString(chunk)
		}
	}
	if out.text.Len() == 0 {
		return "", errBook
	}
	return out.text.String(), nil
}

// Check the central directory budget before archive/zip allocates its index.
// Multi-disk, prefixed and ZIP64 archives are outside this small-book profile.
func boundedDirectory(r io.ReaderAt, size int64) bool {
	if r == nil || size < 22 || size > MaxArchiveSize {
		return false
	}
	tail := make([]byte, min(size, 22+65535))
	if _, err := r.ReadAt(tail, size-int64(len(tail))); err != nil {
		return false
	}
	i := bytes.LastIndex(tail, []byte("PK\x05\x06"))
	if i < 0 || len(tail)-i < 22 {
		return false
	}
	end := tail[i:]
	le := binary.LittleEndian
	count := le.Uint16(end[10:])
	length, offset := le.Uint32(end[12:]), le.Uint32(end[16:])
	return le.Uint32(end[4:]) == 0 && count > 0 && count <= maxFiles && count == le.Uint16(end[8:]) &&
		len(end) == 22+int(le.Uint16(end[20:])) && length <= 2<<20 && int64(offset)+int64(length) == size-int64(len(end))
}

func open(r io.ReaderAt, size int64) (book, error) {
	if !boundedDirectory(r, size) {
		return nil, errBook
	}
	z, err := zip.NewReader(r, size)
	if err != nil || len(z.File) == 0 || len(z.File) > maxFiles {
		return nil, errBook
	}
	first := z.File[0]
	if first.Name != "mimetype" || first.Method != zip.Store {
		return nil, errBook
	}
	b := book{}
	var compressed, expanded uint64
	for _, f := range z.File {
		name := strings.TrimSuffix(f.Name, "/")
		if !validName(name) || b[name] != nil || f.NonUTF8 || f.Flags&1 != 0 ||
			!f.Mode().IsRegular() && !f.Mode().IsDir() ||
			f.Method != zip.Store && f.Method != zip.Deflate ||
			strings.EqualFold(name, "META-INF/encryption.xml") || strings.EqualFold(name, "META-INF/rights.xml") ||
			f.UncompressedSize64 > MaxArchiveSize-expanded || f.CompressedSize64 > uint64(size)-compressed ||
			f.UncompressedSize64 > 1<<20 && f.UncompressedSize64 > 250*f.CompressedSize64 {
			return nil, errBook
		}
		expanded += f.UncompressedSize64
		compressed += f.CompressedSize64
		b[name] = f
	}
	mime, err := b.read("mimetype", 64)
	if err != nil || string(mime) != "application/epub+zip" {
		return nil, errBook
	}
	return b, nil
}

func (b book) read(name string, maxBytes int64) ([]byte, error) {
	f := b[name]
	if f == nil || !f.Mode().IsRegular() || f.UncompressedSize64 > uint64(maxBytes) {
		return nil, errBook
	}
	rc, err := f.Open()
	if err != nil {
		return nil, errBook
	}
	defer rc.Close()
	data, err := io.ReadAll(io.LimitReader(rc, maxBytes+1))
	if err != nil || uint64(len(data)) != f.UncompressedSize64 || !utf8.Valid(data) {
		return nil, errBook
	}
	return data, nil
}

func validName(s string) bool {
	return len(s) <= 1024 && s != "." && fs.ValidPath(s) && !strings.ContainsAny(s, ":\\?#\x00\r\n")
}

// Decode individual URI components without letting an escape create a separator.
func localRef(raw string) (string, error) {
	if len(raw) > 3072 {
		return "", errBook
	}
	parts := strings.Split(strings.TrimPrefix(raw, "./"), "/")
	for i, part := range parts {
		s, err := url.PathUnescape(part)
		if err != nil || strings.Contains(s, "/") || !validName(s) {
			return "", errBook
		}
		parts[i] = s
	}
	name := strings.Join(parts, "/")
	if !validName(name) {
		return "", errBook
	}
	return name, nil
}
