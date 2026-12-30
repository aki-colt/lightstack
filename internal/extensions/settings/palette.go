package settings

import (
	"encoding/hex"
	"errors"
	"math"
	"regexp"
)

type Colors struct {
	Background string `json:"background"`
	Surface    string `json:"surface"`
	Accent     string `json:"accent"`
}
type Palette struct {
	Version     string
	Light, Dark Colors
}

func luminance(s string) float64 {
	if len(s) != 7 || s[0] != '#' {
		return -1
	}
	c, e := hex.DecodeString(s[1:])
	if e != nil {
		return -1
	}
	linear := func(n byte) float64 {
		x := float64(n) / 255
		if x <= 0.04045 {
			return x / 12.92
		}
		return math.Pow((x+0.055)/1.055, 2.4)
	}
	return .2126*linear(c[0]) + .7152*linear(c[1]) + .0722*linear(c[2])
}

// ReadablePair checks opaque sRGB contrast, including the input format.
func ReadablePair(a, b string) bool {
	x, y := luminance(a), luminance(b)
	return min(x, y) >= 0 && (max(x, y)+.05)/(min(x, y)+.05) >= 4.5
}

// Body text, muted notes, links and primary controls must remain readable.
// The host fixes all foreground colors except links, which use the accent.
func (c Colors) valid(dark bool) bool {
	background, surface, accent := luminance(c.Background), luminance(c.Surface), luminance(c.Accent)
	if min(background, surface, accent) < 0 {
		return false
	}
	contrast := func(x, y float64) bool { return (x+.05)/(y+.05) >= 4.5 }
	if dark {
		pane := max(background, surface)
		return contrast(luminance("#ABBCC6"), pane) && contrast(accent, pane) && contrast(accent, luminance("#092424"))
	}
	pane := min(background, surface)
	return contrast(pane, luminance("#516774")) && contrast(pane, accent) && contrast(1, accent)
}

var paletteVersion = regexp.MustCompile(`^(0|[1-9][0-9]{0,5})\.(0|[1-9][0-9]{0,5})\.(0|[1-9][0-9]{0,5})$`)

func (p *Palette) Valid() bool {
	return p != nil && paletteVersion.MatchString(p.Version) && p.Light.valid(false) && p.Dark.valid(true)
}

func (d Device) UsePalette() bool { return d.key != "" && read(d.key+"-palette") == "enabled" }
func (d Device) SetPalette(enabled bool) error {
	if d.key == "" {
		return errors.New("invalid preference key")
	}
	value := "disabled"
	if enabled {
		value = "enabled"
	}
	return write(d.key+"-palette", value)
}
