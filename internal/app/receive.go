package app

import (
	"archive/zip"
	"context"
	"fmt"
	"io"
	"path"
	"strings"
	"unicode/utf8"

	"github.com/aki-colt/lightstack/internal/media"
	"github.com/aki-colt/lightstack/internal/picture"
	"github.com/aki-colt/lightstack/internal/store"
)

const maxComicBytes = int64(128 << 20)
const MaxBody = int64(4<<30) + 2<<20

func uploadFormat(name string, count int) (string, int64) {
	if name == "" || len(name) > 255 || !utf8.ValidString(name) || strings.HasPrefix(name, ".") || strings.ContainsAny(name, "\\/:\x00\r\n") {
		return "", 0
	}
	ext := strings.ToLower(path.Ext(name))
	if picture.Supported(ext) {
		if count > 1 {
			return ".cbz", maxComicBytes
		}
		return ext, picture.MaxBytes
	}
	if count != 1 {
		return "", 0
	}
	switch ext {
	case ".txt":
		return ext, 8 << 20
	case ".epub":
		return ext, 64 << 20
	case ".cbz":
		return ext, maxComicBytes
	}
	if media.VideoMIME(ext) != "" || media.AudioMIME(ext) != "" {
		return ext, 4 << 30
	}
	return "", 0
}

type interruptible struct {
	ctx context.Context
	r   io.Reader
}

func (r interruptible) Read(b []byte) (int, error) {
	if e := r.ctx.Err(); e != nil {
		return 0, e
	}
	return r.r.Read(b)
}

func receive(ctx context.Context, dst io.Writer, count int, name string, r io.Reader, next NextFile, limit int64) error {
	var z *zip.Writer
	if count > 1 {
		z = zip.NewWriter(dst)
	}
	for i := range count {
		if i > 0 {
			var err error
			name, r, err = next()
			if err != nil {
				return store.ErrInvalid
			}
		}
		out := dst
		maximum := limit
		if z != nil {
			ext, n := uploadFormat(name, 1)
			if n == 0 || !picture.Supported(ext) {
				return store.ErrInvalid
			}
			var err error
			out, err = z.CreateHeader(&zip.FileHeader{Name: fmt.Sprintf("%05d%s", i+1, ext), Method: zip.Store})
			if err != nil {
				return err
			}
			maximum = min(limit, n)
		}
		n, e := io.Copy(out, io.LimitReader(interruptible{ctx, r}, maximum+1))
		if e != nil {
			return e
		}
		if n == 0 || n > maximum {
			return store.ErrInvalid
		}
		limit -= n
	}
	if _, _, e := next(); e != io.EOF {
		return store.ErrInvalid
	}
	if z != nil {
		return z.Close()
	}
	return ctx.Err()
}
