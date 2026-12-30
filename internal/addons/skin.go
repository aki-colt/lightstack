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
	LibraryCanvas Slot = "library.canvas"
)

// Layout selects a host template. Zero dimensions inherit product defaults.
type Layout struct {
	Navigation                                                         string
	Cover                                                              string
	CardRadius, CardBorder, CardGap, CoverWidth, ContentWidth, Spacing int
	IconSize, HeaderHeight, Gap, Radius, FontSize, Indicator           int
}

func bounded(n, lo, hi int) bool { return n == 0 || n >= lo && n <= hi }
func (l Layout) valid() bool {
	return slices.Contains([]string{"", "inline", "stacked"}, l.Navigation) &&
		slices.Contains([]string{"", "leading", "trailing"}, l.Cover) &&
		bounded(l.IconSize, 16, 32) && bounded(l.HeaderHeight, 64, 126) &&
		bounded(l.Gap, 4, 16) && bounded(l.Radius, 0, 6) &&
		bounded(l.FontSize, 14, 18) && bounded(l.Indicator, 1, 4) &&
		bounded(l.CardRadius, 0, 8) && bounded(l.CardBorder, 0, 2) && bounded(l.CardGap, 6, 16) &&
		bounded(l.CoverWidth, 44, 74) && bounded(l.ContentWidth, 840, 1440) && bounded(l.Spacing, 3, 5)
}

func (p Package) validSkin() bool {
	for role, c := range p.Controls {
		if !slices.Contains(roles, role) || !c.valid() {
			return false
		}
	}
	if !p.Sheet.valid(p) || !p.Layout.valid() || !p.Type.valid() || !p.Light.valid(p.Palette.Light) || !p.Dark.valid(p.Palette.Dark) {
		return false
	}
	for slot, data := range p.Backgrounds {
		if !slices.Contains([]Slot{LibraryHeader, LibraryCanvas}, slot) || !validPicture(data, 128<<10) {
			return false
		}
	}
	for slot, data := range p.Icons {
		if !slices.Contains(iconSlots, slot) || !validPNG(data, 128) {
			return false
		}
	}
	return true
}

func validPNG(data []byte, limit int) bool {
	if len(data) > 24<<10 {
		return false
	}
	cfg, err := png.DecodeConfig(bytes.NewReader(data))
	if err != nil || cfg.Width > limit || cfg.Height > limit || cfg.Width < 1 || cfg.Height < 1 {
		return false
	}
	if _, err = png.Decode(bytes.NewReader(data)); err != nil {
		return false
	}
	return true
}
