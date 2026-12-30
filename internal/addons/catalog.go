// Package addons validates data-only themes and the catalog that describes them.
package addons

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json/v2"
	"errors"
	"fmt"
	"image/jpeg"
	"regexp"
	"slices"
	"strings"
	"unicode"
)

const (
	API          = ">=1.0.0 <2.0.0"
	Host         = ">=0.0.1 <1.0.0"
	SheetHost    = ">=0.0.2 <1.0.0"
	indexLimit   = 256 << 10
	packageLimit = 192 << 10
	previewLimit = 512 << 10
)

type Asset struct{ URL, SHA256 string }
type Entry struct {
	ID, Type, Name, Author, Description, Repository string
	Version, API, LightStack, Changes               string
	Icon, Preview, Package                          Asset
	Capabilities, Permissions                       []string
}
type Index struct {
	Schema  int
	Entries []Entry
}

var (
	ErrInvalid     = errors.New("invalid add-on")
	idPattern      = regexp.MustCompile(`^[a-z][a-z0-9-]*(\.[a-z][a-z0-9-]*){2,7}$`)
	versionPattern = regexp.MustCompile(`^(0|[1-9][0-9]{0,5})\.(0|[1-9][0-9]{0,5})\.(0|[1-9][0-9]{0,5})$`)
	filename       = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9._-]{0,127}$`)
	pinned         = regexp.MustCompile(`^https://raw\.githubusercontent\.com/[A-Za-z0-9_-]+/[A-Za-z0-9_][A-Za-z0-9._-]*/([0-9a-f]{40}|[0-9a-f]{64})/[a-zA-Z0-9][a-zA-Z0-9._-]{0,127}$`)
)

func digest(data []byte) string { return fmt.Sprintf("%x", sha256.Sum256(data)) }
func label(s string, n int) bool {
	return strings.TrimSpace(s) != "" && len(s) <= n && strings.IndexFunc(s, func(r rune) bool { return unicode.IsControl(r) || unicode.In(r, unicode.Cf) }) < 0
}
func (a Asset) valid() bool {
	_, err := hex.DecodeString(a.SHA256)
	return err == nil && len(a.SHA256) == 64 && (filename.MatchString(a.URL) || pinned.MatchString(a.URL))
}
func (e Entry) Compatible() bool {
	if e.Type != "theme" || e.API != API || (e.LightStack != Host && e.LightStack != SheetHost) || e.Permissions == nil || len(e.Permissions) != 0 {
		return false
	}
	seen := map[string]bool{}
	for _, name := range e.Capabilities {
		if seen[name] || !slices.Contains([]string{"theme.palette", "theme.header", "theme.icons", "theme.layout"}, name) {
			return false
		}
		seen[name] = true
	}
	return seen["theme.palette"]
}
func (e Entry) valid() bool {
	return len(e.ID) <= 96 && idPattern.MatchString(e.ID) && versionPattern.MatchString(e.Version) && label(e.Name, 100) && label(e.Description, 600) && label(e.Changes, 600) && label(e.Author, 80) && label(e.Type, 32) && label(e.Repository, 300) && strings.HasPrefix(e.Repository, "https://") && e.Icon.valid() && e.Preview.valid() && e.Package.valid()
}
func Parse(data []byte) (Index, error) {
	var index Index
	if len(data) > indexLimit || json.Unmarshal(data, &index, json.RejectUnknownMembers(true)) != nil || index.Schema != 1 || index.Entries == nil || len(index.Entries) > 64 {
		return Index{}, ErrInvalid
	}
	seen := map[string]bool{}
	for _, e := range index.Entries {
		if !e.valid() || seen[e.ID] {
			return Index{}, ErrInvalid
		}
		seen[e.ID] = true
	}
	return index, nil
}
func validPicture(data []byte, limit int) bool {
	if len(data) == 0 || len(data) > limit {
		return false
	}
	c, err := jpeg.DecodeConfig(bytes.NewReader(data))
	if err != nil || c.Width < 1 || c.Height < 1 || c.Width > 1920 || c.Height > 1280 || c.Width*c.Height > 2000000 {
		return false
	}
	_, err = jpeg.Decode(bytes.NewReader(data))
	return err == nil
}
func (e Entry) CheckPreview(data []byte) bool {
	return e.Preview.SHA256 == digest(data) && validPicture(data, previewLimit)
}
