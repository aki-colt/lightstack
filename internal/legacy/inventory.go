// Package legacy reads frozen, offline copies of the previous library format.
package legacy

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"path"
	"runtime"
	"strings"

	"github.com/aki-colt/lightstack/internal/media"
)

var ErrInput = errors.New("invalid or unsupported migration input")

type Inventory struct {
	Version int
	Prefix  string
	Files   []File
}
type File struct {
	Path, SHA256 string
	Size, ModNS  int64
	Inode        uint64
}

func validPrefix(s string) bool {
	return s == "" || strings.HasPrefix(s, "@NAS/") && fs.ValidPath(s) && !strings.ContainsAny(s, "\\:\x00")
}
func (v Inventory) Valid() bool {
	if v.Version != 1 || !validPrefix(v.Prefix) || len(v.Files) == 0 || len(v.Files) > 200000 {
		return false
	}
	seen := map[string]bool{}
	for _, f := range v.Files {
		raw, err := hex.DecodeString(f.SHA256)
		if err != nil || len(raw) != 32 || f.SHA256 != strings.ToLower(f.SHA256) || !fs.ValidPath(f.Path) || f.Path == "." || strings.ContainsAny(f.Path, "\\:\x00") || len(f.Path) > 4096 || f.Inode == 0 || f.Size <= 0 || seen[f.Path] {
			return false
		}
		seen[f.Path] = true
	}
	return true
}

func Export(ctx context.Context, lib *media.Library, prefix string) ([]byte, error) {
	if runtime.GOOS != "linux" || !validPrefix(prefix) {
		return nil, ErrInput
	}
	v := Inventory{Version: 1, Prefix: prefix}
	for _, it := range lib.Snapshot() {
		if e := ctx.Err(); e != nil {
			return nil, e
		}
		src, e := lib.Source(it.ID)
		if e != nil {
			return nil, e
		}
		v.Files = append(v.Files, File{Path: src.Path, SHA256: src.SHA256, Size: src.Info.Size(), ModNS: src.Info.ModTime().UnixNano(), Inode: inode(src.Info)})
	}
	if !v.Valid() {
		return nil, ErrInput
	}
	return json.Marshal(v)
}
func key(parts ...string) string {
	return fmt.Sprintf("%x", sha256.Sum256([]byte(strings.Join(parts, "\x00"))))[:24]
}
func (f File) identity(prefix string) (string, string) {
	name := path.Join(prefix, f.Path)
	version := key(fmt.Sprintf("%s/%d/%d/%d", name, f.Inode, f.Size, f.ModNS))
	switch strings.ToLower(path.Ext(name)) {
	case ".mp4":
		return version, version
	case ".txt", ".epub":
		return key("小说", name), version
	case ".jpg", ".jpeg", ".png":
		return key("单图", name), version
	case ".cbz":
		parts := strings.Split(name, "/")
		for i, x := range parts {
			if (x == "漫画" || strings.EqualFold(x, "comics")) && i+2 < len(parts) {
				return "", version
			}
		}
		return key("漫画", name), version
	}
	return "", version
}
