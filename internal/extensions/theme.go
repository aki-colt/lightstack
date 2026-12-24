package extensions

import (
	"encoding/json/v2"
	"errors"
	"os"
	"slices"
	"strconv"
	"strings"

	"github.com/aki-colt/lightstack/internal/extensions/settings"
)

type paletteRelease struct {
	view   settings.Palette
	number [3]int
}

func (h *Host) Theme() *settings.Palette {
	h.mu.RLock()
	defer h.mu.RUnlock()
	if h.pinned || h.disabled || h.palette.view.Version == "" {
		return nil
	}
	copy := h.palette.view
	return &copy
}

func (h *Host) pollTheme(root *os.Root) error {
	if _, err := root.Lstat("theme.json"); errors.Is(err, os.ErrNotExist) {
		return nil
	}
	data, err := readFile(root, "theme.json", maxManifest)
	if err != nil {
		return err
	}
	p, err := parseTheme(data)
	if err != nil {
		return err
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.pinned {
		return ErrStale
	}
	if h.palette == p {
		return nil
	}
	if h.palette.view.Version != "" && slices.Compare(p.number[:], h.palette.number[:]) <= 0 {
		return ErrVersion
	}
	h.palette = p
	return nil
}

func parseTheme(data []byte) (paletteRelease, error) {
	var m struct {
		Schema      int      `json:"schemaVersion"`
		ID          string   `json:"id"`
		Version     string   `json:"version"`
		API         string   `json:"hostApi"`
		Required    []string `json:"required"`
		Permissions []string `json:"permissions"`
		Colors      struct {
			Light settings.Colors `json:"light"`
			Dark  settings.Colors `json:"dark"`
		} `json:"contributes"`
	}
	if len(data) > maxManifest || json.Unmarshal(data, &m, json.RejectUnknownMembers(true)) != nil || m.Schema != 1 || m.ID != "org.lightstack.palette" || m.API != ">=1.0.0 <2.0.0" || !slices.Equal(m.Required, []string{"theme.palette"}) || m.Permissions == nil || len(m.Permissions) > 0 {
		return paletteRelease{}, ErrManifest
	}
	p := paletteRelease{view: settings.Palette{Version: m.Version, Light: m.Colors.Light, Dark: m.Colors.Dark}}
	if !p.view.Valid() {
		return paletteRelease{}, ErrManifest
	}
	for i, s := range strings.Split(m.Version, ".") {
		p.number[i], _ = strconv.Atoi(s)
	}
	return p, nil
}
