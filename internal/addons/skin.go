package addons

import (
	"bytes"
	"image/png"
	"slices"
)

// Slot names are semantic, never filesystem paths.
type Slot string

const (
	Brand         Slot = "brand"
	LibraryHeader Slot = "library.header"
)

// Layout selects a host template. Zero dimensions inherit product defaults.
type Layout struct {
	Navigation                                               string
	IconSize, HeaderHeight, Gap, Radius, FontSize, Indicator int
}

func (l Layout) valid() bool {
	bounded := func(n, lo, hi int) bool { return n == 0 || n >= lo && n <= hi }
	return slices.Contains([]string{"", "inline", "stacked"}, l.Navigation) &&
		bounded(l.IconSize, 16, 32) && bounded(l.HeaderHeight, 64, 126) && bounded(l.Gap, 4, 16) && bounded(l.Radius, 0, 6) && bounded(l.FontSize, 14, 18) && bounded(l.Indicator, 1, 4)
}

func (p Package) validSkin() bool {
	if !p.Layout.valid() {
		return false
	}
	for slot, data := range p.Backgrounds {
		if slot != LibraryHeader || !validPicture(data, 128<<10) {
			return false
		}
	}
	for slot, data := range p.Icons {
		if !slices.Contains([]Slot{Brand, "nav.folders", "nav.library", "nav.collections"}, slot) || len(data) > 24<<10 {
			return false
		}
		cfg, err := png.DecodeConfig(bytes.NewReader(data))
		if err != nil || cfg.Width > 128 || cfg.Height > 128 || cfg.Width < 1 || cfg.Height < 1 {
			return false
		}
		if _, err = png.Decode(bytes.NewReader(data)); err != nil {
			return false
		}
	}
	return true
}
