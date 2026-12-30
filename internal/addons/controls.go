package addons

import "slices"

// Role names refer to host interaction contracts, never to widget IDs.
type Role string
type Tone string

type Control struct {
	Face, Hover, Focus, Pressed, Disabled                                      Tone
	Font, IconSide                                                             string
	Size, Weight, Radius, Border, PaddingX, PaddingY, Gap, MinHeight, IconSize int
}

var roles = []Role{
	"button", "primary", "tool", "upload", "filter", "toolbar", "form",
	"path", "crumb", "current", "separator", "row", "menu", "dialog",
	"input", "search", "select", "check", "slider", "player", "transport",
}

var iconSlots = []Slot{
	Brand, "nav.folders", "nav.library", "nav.collections", "nav.discovery",
	"action.upload", "action.filter", "action.search", "action.menu",
	"path.back", "path.up", "path.separator", "file.folder", "file.document",
	"player.play", "player.pause", "player.sound", "player.mute", "player.expand", "player.shrink",
}

func (c Control) valid() bool {
	for _, t := range []Tone{c.Face, c.Hover, c.Focus, c.Pressed, c.Disabled} {
		if !slices.Contains([]Tone{"", "plain", "paper", "surface", "tint", "shade", "muted", "accent", "cinema"}, t) {
			return false
		}
	}
	return (c.Font == "" || family.MatchString(c.Font)) &&
		slices.Contains([]string{"", "leading", "trailing"}, c.IconSide) &&
		bounded(c.Size, 13, 18) && bounded(c.Weight, 400, 700) && c.Weight%100 == 0 &&
		bounded(c.Radius, 0, 8) && bounded(c.Border, 0, 2) && bounded(c.Gap, 1, 14) &&
		bounded(c.PaddingX, 1, 18) && bounded(c.PaddingY, 1, 12) && bounded(c.MinHeight, 24, 48) && bounded(c.IconSize, 14, 24)
}
