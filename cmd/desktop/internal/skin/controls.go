package skin

import (
	"sync"

	"github.com/aki-colt/lightstack/internal/addons"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Keep window reads scoped to the lifetime of the root view. Stateless widget
// helpers capture their own window's signal, never a global active theme.
var windows sync.Map

func Bind(live Live) {
	c := ui.Current()
	windows.Store(c, live)
	ui.OnCleanup(func() { windows.Delete(c) })
}
func Current() Live {
	if read, ok := windows.Load(ui.Current()); ok {
		return read.(Live)
	}
	return func() Resolver { return Resolver{} }
}

func Control(role addons.Role) s.Attr {
	read, ctx := Current(), ui.Current()
	return s.Dynamic(func() s.Attr { return read().resolve(role, "", ctx.Theme().Dark).style })
}

func (r Resolver) picture(v visual, key addons.Slot) *ui.Bitmap {
	if v.icon != "" {
		key = v.icon
	}
	return r.icons[key]
}

// FieldIcon reserves space on the selected edge and draws over the editor
// without intercepting text selection or changing its focus target.
func FieldIcon(el ui.Element, role addons.Role, id string) {
	read, ctx := Current(), ui.Current()
	picture := func() (*ui.Bitmap, addons.Control) {
		r := read()
		v := r.resolve(role, id, ctx.Theme().Dark)
		return r.picture(v, "action.search"), v.metrics
	}
	el.Style(s.Dynamic(func() s.Attr {
		b, c := picture()
		if b == nil {
			return s.Attr{}
		}
		return fieldInset(c)
	}))
	ui.Dynamic(func() {
		b, spec := picture()
		if b == nil {
			return
		}
		n := iconSize(spec, 20)
		edge := s.Left(10)
		if spec.IconSide == "trailing" {
			edge = s.Right(10)
		}
		ui.Box().Style(s.Position(s.Absolute), edge, s.Top(0), s.Bottom(0), s.Justify(s.Center)).PassThrough(true).Children(func() {
			ui.Image(b).Style(s.Width(n), s.Height(n)).PassThrough(true)
		})
	})
}

func iconSize(c addons.Control, fallback float32) float32 {
	if c.IconSize > 0 {
		return float32(c.IconSize)
	}
	return fallback
}

func fieldInset(c addons.Control) s.Attr {
	padding := iconSize(c, 20) + 10 + float32(max(c.Gap, 6))
	if c.IconSide == "trailing" {
		return s.PaddingRight(padding)
	}
	return s.PaddingLeft(padding)
}

func pair(bg, fg s.Color) s.Attr { return s.Of(s.Background(bg), s.TextColor(fg)) }

var tones = map[addons.Tone]s.Attr{
	"plain":   pair(s.Transparent, s.Palette.Text),
	"paper":   pair(s.Palette.Background, s.Palette.Text),
	"surface": pair(s.Palette.Surface, s.Palette.Text),
	"muted":   pair(s.Palette.Surface, s.Palette.TextMuted),
	"tint":    pair(s.Palette.SurfaceHover, s.Palette.Text),
	"shade":   pair(s.Palette.SurfacePressed, s.Palette.Text),
	"accent":  pair(s.Palette.Accent, s.Palette.AccentText),
}

// Video chrome has a stable dark surface even in a light window.
func (r Resolver) tone(t addons.Tone) s.Attr {
	if t == "cinema" {
		return pair(r.cinema, r.caption)
	}
	return tones[t]
}

func PlayerText(fallback s.Color, highlight bool) func() s.Color {
	read := Current()
	return func() s.Color {
		r := read()
		if r.current == nil || r.current.Controls["player"].Face != "cinema" {
			return fallback
		}
		if highlight {
			return s.Hex(r.current.Palette.Dark.Accent)
		}
		return r.caption
	}
}

// Compile once at activation. Omitted properties leave widget defaults intact.
func (r Resolver) compile(c addons.Control) s.Attr {
	a := []s.Attr{r.tone(c.Face)}
	if c.Font != "" {
		a = append(a, s.Font(family(c.Font)))
	}
	if c.Weight != 0 {
		a = append(a, s.FontWeight(s.Weight(c.Weight)))
	}
	if c.Border != 0 {
		a = append(a, s.BorderWidth(float32(c.Border)), s.BorderColor(s.Palette.Border))
	}
	for _, p := range []struct {
		n    int
		attr s.Attr
	}{
		{c.Size, s.FontSize(float32(c.Size))}, {c.MinHeight, s.MinHeight(float32(c.MinHeight))},
		{c.PaddingX, s.PaddingX(float32(c.PaddingX))}, {c.PaddingY, s.PaddingY(float32(c.PaddingY))},
		{c.Gap, s.Gap(float32(c.Gap))}, {c.Radius, s.Radius(float32(c.Radius))},
	} {
		if p.n != 0 {
			a = append(a, p.attr)
		}
	}
	for _, st := range []struct {
		tone addons.Tone
		wrap func(...s.Attr) s.Attr
	}{
		// In MyGo, Focused overrides Pressed. Keep the focus outline on
		// top, but let a pointer press override the focused fill.
		{c.Hover, s.Hover}, {c.Focus, s.FocusWithin}, {c.Pressed, s.Pressed}, {c.Disabled, s.Disabled},
	} {
		if st.tone != "" {
			a = append(a, st.wrap(r.tone(st.tone)))
		}
	}
	if c.Focus != "" {
		a = append(a, s.Focused(s.BorderColor(s.Palette.Accent)))
	}
	return s.Of(a...)
}

// Only the decorative child is remounted. Keep the host's label, focus,
// pointer target, text selection and callbacks on their existing elements.
func Icon(role addons.Role, key addons.Slot, size float32, fallback func()) {
	Part(role, "", key, size, fallback)
}

func Part(role addons.Role, id string, key addons.Slot, size float32, fallback func()) {
	read, ctx := Current(), ui.Current()
	ui.Dynamic(func() {
		r := read()
		v := r.resolve(role, id, ctx.Theme().Dark)
		b := r.picture(v, key)
		if b == nil {
			if fallback != nil {
				fallback()
			}
			return
		}
		spec := v.metrics
		n := iconSize(spec, size)
		order := 0
		if spec.IconSide == "trailing" {
			order = 1
		}
		ui.Image(b).Style(s.Width(n), s.Height(n), s.Order(order), s.NoShrink(true)).PassThrough(true)
	})
}
