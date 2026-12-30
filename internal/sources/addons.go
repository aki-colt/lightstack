package sources

import (
	"context"
	"crypto/sha256"
	"encoding/json/v2"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/aki-colt/lightstack/internal/addons"
	"github.com/aki-colt/lightstack/internal/extensions"
	lua "github.com/yuin/gopher-lua"
)

// A source package customizes the metadata of an approved connector. Its
// page envelope, item identifiers, public-domain policy and URLs stay fixed.
type sourcePackage struct{ ID, Version, Connector, Lua string }

const term = `(?:title|author|publisher|year|nil|(?:field|first)\("[A-Za-z0-9_-]{1,48}"\))`

var projection = regexp.MustCompile(`^return\s+` + term + `(?:\s*,\s*` + term + `){3}\s*$`)

func (pkg sourcePackage) prepare() (*lua.FunctionProto, error) {
	// Restrict input before invoking the Lua parser. Four scalar expressions,
	// no loops, assignments, nested calls, concatenation or user-defined code.
	if len(pkg.Lua) > 512 || !projection.MatchString(pkg.Lua) {
		return nil, invalid
	}
	body := map[string]string{"openlibrary": openLibrary, "crossref": crossref, "artic": artic}[pkg.Connector]
	if body == "" {
		return nil, invalid
	}
	const prefix = `
local send = emit
local function emit(title, author, publisher, year, id, image, tags, subjects, work)
 local function field(key) return get(work, key) end
 local function first(key) return get(field(key), 1) end
 local function project()
 `
	const suffix = `
 end
 local t,a,p,y=project()
 send(t,a,p,y,id,image,tags,subjects)
end
`
	return compile(prefix + pkg.Lua + suffix + body)
}

func readFile(root *os.Root, name string, limit int64) ([]byte, error) {
	if !filepath.IsLocal(name) || filepath.Base(name) != name || strings.ContainsAny(name, ":/\\") {
		return nil, invalid
	}
	st, err := root.Lstat(name)
	if err != nil || !st.Mode().IsRegular() || st.Size() > limit {
		return nil, invalid
	}
	f, err := root.Open(name)
	if err != nil {
		return nil, invalid
	}
	defer f.Close()
	opened, err := f.Stat()
	if err != nil || !os.SameFile(st, opened) {
		return nil, invalid
	}
	b, err := io.ReadAll(io.LimitReader(f, limit+1))
	if err != nil || int64(len(b)) > limit {
		return nil, invalid
	}
	return b, nil
}

func readMirror(dir string, grants []string) (map[string]sourcePackage, [32]byte, error) {
	var zero [32]byte
	root, err := extensions.OpenDirectory(dir)
	if err != nil {
		return nil, zero, invalid
	}
	defer root.Close()
	raw, err := readFile(root, "index.json", 256<<10)
	if err != nil {
		return nil, zero, err
	}
	index, err := addons.Parse(raw)
	if err != nil {
		return nil, zero, invalid
	}
	selection, err := readFile(root, "enabled.json", 2048)
	var enabled []string
	if err != nil || json.Unmarshal(selection, &enabled) != nil || enabled == nil || len(enabled) > len(grants) {
		return nil, zero, invalid
	}
	result := map[string]sourcePackage{}
	installed := 0
	for _, e := range index.Entries {
		if e.Type != "source" {
			continue
		}
		if installed >= 16 || !supported(e) {
			return nil, zero, invalid
		}
		data, err := readFile(root, e.Package.URL, 4096)
		var p sourcePackage
		if err != nil || fmt.Sprintf("%x", sha256.Sum256(data)) != e.Package.SHA256 ||
			json.Unmarshal(data, &p, json.RejectUnknownMembers(true)) != nil || p.ID != e.ID || p.Version != e.Version || !slices.Contains(grants, p.Connector) || !projection.MatchString(p.Lua) || len(p.Lua) > 512 {
			return nil, zero, invalid
		}
		installed++
		if slices.Contains(enabled, p.ID) {
			if _, exists := result[p.Connector]; exists {
				return nil, zero, invalid
			}
			result[p.Connector] = p
		}
	}
	if len(result) != len(enabled) {
		return nil, zero, invalid
	}
	return result, sha256.Sum256(append(raw, selection...)), nil
}

func supported(e addons.Entry) bool {
	return e.API == addons.API && e.LightStack == addons.Host &&
		len(e.Capabilities) == 2 && slices.Contains(e.Capabilities, "source.search") &&
		slices.Contains(e.Capabilities, "source.metadata") && slices.Equal(e.Permissions, []string{"network.host-allowlist"})
}

// CheckMirror keeps local control files out of the media namespace.
func CheckMirror(media, dir string, grants []string) error {
	if dir == "" {
		return nil
	}
	if len(grants) == 0 || extensions.CheckDirectory(dir) != nil {
		return invalid
	}
	root, err := filepath.Abs(media)
	if err != nil {
		return invalid
	}
	root, err = filepath.EvalSymlinks(root)
	if err != nil {
		return invalid
	}
	mirror, err := filepath.Abs(dir)
	if err != nil {
		return invalid
	}
	// Compare both roots using the same canonical spelling, including Windows
	// short names. CheckDirectory has already rejected links and junctions.
	mirror, err = filepath.EvalSymlinks(mirror)
	if err != nil {
		return invalid
	}
	if strings.EqualFold(filepath.VolumeName(root), filepath.VolumeName(mirror)) {
		for _, pair := range [][2]string{{root, mirror}, {mirror, root}} {
			rel, err := filepath.Rel(pair[0], pair[1])
			if err != nil || filepath.IsLocal(rel) {
				return invalid
			}
		}
	}
	return nil
}

func (h *Host) reload(dir string, grants []string) error {
	h.load.Lock()
	defer h.load.Unlock()
	pkgs, hash, err := readMirror(dir, grants)
	if err != nil || h.loaded == hash {
		return err
	}
	next := map[string]*lua.FunctionProto{}
	for connector, pkg := range pkgs {
		program, err := pkg.prepare()
		if err != nil {
			return invalid
		}
		next[connector] = program
	}
	// No network wait or VM work under the publication lock.
	h.publish.Lock()
	defer h.publish.Unlock()
	for key, p := range h.providers {
		program := next[key]
		if program == nil {
			program = p.builtin
		}
		p.mu.Lock()
		if p.program != program {
			clear(p.cache)
			p.program = program
		}
		p.mu.Unlock()
	}
	h.loaded = hash
	h.pool.retire()
	return nil
}

// StartMirror installs a complete snapshot before returning. A malformed
// subsequent update leaves the last known good snapshot in service.
func (h *Host) StartMirror(ctx context.Context, dir string, grants []string, report func(error)) error {
	if err := h.reload(dir, grants); err != nil {
		return err
	}
	go func() {
		ticker := time.NewTicker(2 * time.Second)
		defer ticker.Stop()
		rejected := false
		for {
			select {
			case <-ctx.Done():
				return
			case <-h.pool.done:
				return
			case <-ticker.C:
				err := h.reload(dir, grants)
				if err != nil && !rejected && report != nil {
					report(err)
				}
				rejected = err != nil
			}
		}
	}()
	return nil
}
