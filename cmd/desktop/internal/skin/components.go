package skin

import (
	"runtime"

	"github.com/aki-colt/lightstack/internal/addons"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Live reads the window's current resolver from reactive style attributes.
// It never rebuilds the owning editor, scroller, selection or media decoder.
type Live func() Resolver

func (read Live) Title(heading bool) s.Attr {
	return s.Of(s.Font(func() string { return family(read().Type.Display) }),
		s.FontSize(func() float32 {
			t := read().Type
			if heading {
				return float32(t.HeadingSize)
			}
			return float32(t.TitleSize)
		}),
		s.FontWeight(func() s.Weight { return s.Weight(read().Type.TitleWeight) }))
}
func family(name string) string {
	if name == "serif" {
		if f := serif[runtime.GOOS]; f != "" {
			return f
		}
	}
	return name
}

var serif = map[string]string{"windows": "SimSun", "darwin": "Songti SC", "linux": "Noto Serif CJK SC"}

func (read Live) Card() s.Attr {
	return s.Of(s.Radius(func() float32 { return float32(read().Layout.CardRadius) }),
		s.BorderColor(s.Palette.Border),
		s.BorderWidth(func() float32 { return float32(read().Layout.CardBorder) }))
}
func (read Live) Gap(fallback float32) s.Attr {
	return s.Gap(func() float32 {
		if v := read().Layout.CardGap; v > 0 {
			return float32(v)
		}
		return fallback
	})
}
func (read Live) Cover() s.Attr {
	return s.Of(s.Width(func() float32 { return float32(read().Layout.CoverWidth) }),
		s.Height(func() float32 { return float32(read().Layout.CoverWidth) * 68 / 54 }),
		s.Order(func() int {
			if read().Layout.Cover == "trailing" {
				return 1
			}
			return 0
		}))
}

func (r Resolver) Canvas() {
	if b := r.backgrounds[addons.LibraryCanvas]; b != nil {
		ui.Image(b).Fit(ui.Cover).Style(s.Position(s.Absolute), s.Width(s.Fill), s.Height(s.Fill), s.Opacity(.05)).PassThrough(true)
	}
}

func (r Resolver) Apply(light, dark *ui.Theme) {
	p := r.current
	if p == nil {
		return
	}
	for _, t := range []*ui.Theme{light, dark} {
		colors, inks := p.Palette.Light, p.Light
		if t.Dark {
			colors, inks = p.Palette.Dark, p.Dark
		}
		t.Background, t.Surface, t.Accent = s.Hex(colors.Background), s.Hex(colors.Surface), s.Hex(colors.Accent)
		for dst, token := range map[*s.Color]string{&t.Text: inks.Text, &t.TextMuted: inks.Muted, &t.Border: inks.Border, &t.AccentText: inks.OnAccent} {
			if token != "" {
				*dst = s.Hex(token)
			}
		}
		t.Focus = t.Accent
		t.AccentHover = t.Accent.Mix(t.Text, .10)
		t.AccentPressed = t.Accent.Mix(t.Text, .18)
		t.SurfaceHover = t.Surface.Mix(t.Accent, .055)
		t.SurfacePressed = t.Surface.Mix(t.Accent, .09)
		t.Selection = t.Accent.Alpha(.20)
		t.Font = family(r.Type.Body)
		if r.Type.BodySize != 0 {
			t.FontSize = float32(r.Type.BodySize)
		}
		if r.Layout.Spacing != 0 {
			t.Spacing = float32(r.Layout.Spacing)
		}
		t.Radius = float32(r.Layout.Radius)
	}
}
