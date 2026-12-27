package media

import (
	"context"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/aki-colt/lightstack/internal/picture"
)

func supported(ext string) bool {
	switch ext {
	case ".txt", ".epub", ".cbz":
		return true
	}
	return picture.Supported(ext) || VideoMIME(ext) != "" || audioMIME(ext) != ""
}

type checkedReader struct {
	ctx    context.Context
	reader io.ReaderAt
}

func (r checkedReader) ReadAt(buf []byte, off int64) (int, error) {
	if err := r.ctx.Err(); err != nil {
		return 0, err
	}
	return r.reader.ReadAt(buf, off)
}

// PreparedImport is a validated, unpublished file. The owner may supply
// descriptive metadata before registering it in its original library.
type PreparedImport struct {
	Item  Item
	file  file
	owner *Library
}

// Matches verifies both the original upload handle and the received bytes.
func (in PreparedImport) Matches(info os.FileInfo, digest string) bool {
	return info != nil && in.file.info != nil && in.file.digest == digest && os.SameFile(in.file.info, info)
}

func (l *Library) Register(in PreparedImport) {
	x, it := in.file, in.Item
	if in.owner != l || it.ID != x.item.ID || it.Kind != x.item.Kind || it.Pages != x.item.Pages || it.DurationMS != x.item.DurationMS {
		return
	}
	// Preparation and publication straddle the owner's database transaction.
	// A replacement in between must not become a visible catalog entry.
	st, err := l.importInfo(x.name)
	if err != nil || !os.SameFile(st, x.info) {
		return
	}
	f, err := l.root.Open(x.name)
	if err != nil {
		return
	}
	defer f.Close()
	if !x.matches(f) {
		return
	}
	x.item = it
	l.mu.Lock()
	defer l.mu.Unlock()
	if _, exists := l.files[it.ID]; l.closed || exists {
		return
	}
	l.byPath = nil
	l.files[it.ID] = x
	l.Items = append(l.Items, it)
}

func (l *Library) importInfo(name string) (os.FileInfo, error) {
	path := filepath.ToSlash(name)
	if len(path) > 4096 || !fs.ValidPath(path) || !filepath.IsLocal(name) || strings.ContainsAny(path, ":\\\x00") {
		return nil, fs.ErrInvalid
	}
	parts := strings.Split(path, "/")
	if len(parts) < 2 || parts[len(parts)-2] != ".lightstack-uploads" {
		return nil, fs.ErrInvalid
	}
	var current string
	for i, part := range parts {
		current = filepath.Join(current, part)
		st, err := l.root.Lstat(current)
		if err != nil || st.Mode()&os.ModeSymlink != 0 {
			return nil, fs.ErrInvalid
		}
		if i == len(parts)-1 && st.Mode().IsRegular() {
			return st, nil
		}
		if !st.IsDir() {
			return nil, fs.ErrInvalid
		}
	}
	return nil, fs.ErrInvalid
}

func (l *Library) PrepareImport(ctx context.Context, relative string) (PreparedImport, error) {
	return l.prepareImport(ctx, relative, "")
}

// RestoreImport revalidates the bytes and pagination associated with a stored receipt.
func (l *Library) RestoreImport(ctx context.Context, relative, receiptID string) (PreparedImport, error) {
	if receiptID == "" {
		return PreparedImport{}, fs.ErrInvalid
	}
	return l.prepareImport(ctx, relative, receiptID)
}

func (l *Library) prepareImport(ctx context.Context, relative, receiptID string) (PreparedImport, error) {
	if err := ctx.Err(); err != nil {
		return PreparedImport{}, err
	}
	name := filepath.FromSlash(relative)
	st, err := l.importInfo(name)
	if err != nil {
		return PreparedImport{}, err
	}
	x, err := l.inspect(ctx, name, strings.ToLower(filepath.Ext(name)), st, receiptID)
	if ctx.Err() != nil {
		return PreparedImport{}, ctx.Err()
	}
	if err != nil {
		return PreparedImport{}, err
	}
	if x.item.ID == "" || receiptID != "" && receiptID != x.item.ID {
		return PreparedImport{}, fs.ErrInvalid
	}
	if latest, e := l.importInfo(name); e != nil || !os.SameFile(x.info, latest) {
		return PreparedImport{}, fs.ErrInvalid
	}
	return PreparedImport{Item: x.item, file: x, owner: l}, nil
}
