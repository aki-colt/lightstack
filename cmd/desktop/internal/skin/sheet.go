package skin

import (
	"github.com/aki-colt/lightstack/internal/addons"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type selector struct {
	page, id string
	role     addons.Role
	dark     bool
}
type visual struct {
	style   s.Attr
	metrics addons.Control
	icon    addons.Slot
	texture *texture
}
type sheetCache struct {
	rules    map[selector]visual
	textures map[addons.Texture]*texture
}

func (r Resolver) Scope(page string) Resolver { r.page = page; return r }

func (r Resolver) resolve(role addons.Role, id string, dark bool) visual {
	if r.current == nil {
		return visual{}
	}
	c := r.current.Controls[role]
	v := visual{style: r.controls[role], metrics: c}
	if r.cache == nil {
		return v
	}
	key := selector{r.page, id, role, dark}
	if hit, ok := r.cache.rules[key]; ok {
		return hit
	}
	sheet := r.current.Sheet
	attrs := []s.Attr{v.style}
	var art *addons.Texture
	for _, rule := range sheet.Layers(r.page, role, id) {
		m := rule.Metrics
		if m != (addons.Control{}) {
			attrs = append(attrs, r.compile(m))
			if m.IconSize != 0 {
				v.metrics.IconSize = m.IconSize
			}
			if m.IconSide != "" {
				v.metrics.IconSide = m.IconSide
			}
			if m.Gap != 0 {
				v.metrics.Gap = m.Gap
			}
			if m.Radius != 0 {
				v.metrics.Radius = m.Radius
			}
		}
		if rule.Icon != "" {
			v.icon = rule.Icon
		}
		if rule.Art != nil {
			art = rule.Art
		}
		if t, ok := templates[rule.Template]; ok {
			v.metrics.IconSide = t.side
			attrs = append(attrs, t.layout)
		}
		attrs = append(attrs, paint(sheet, rule.Paint, dark))
		for _, state := range states {
			if p, ok := rule.States[state.key]; ok {
				attrs = append(attrs, state.wrap(paint(sheet, p, dark)))
			}
		}
	}
	if art != nil {
		v.texture = r.texture(*art)
	}
	v.style = s.Of(attrs...)
	r.cache.rules[key] = v
	return v
}

type template struct {
	side   string
	layout s.Attr
}

var templates = map[string]template{
	"icon-label":  {"leading", s.Direction(s.Horizontal)},
	"label-icon":  {"trailing", s.Direction(s.Horizontal)},
	"icon-above":  {"leading", s.Direction(s.Vertical)},
	"icon-below":  {"trailing", s.Direction(s.Vertical)},
	"icon-editor": {side: "leading"}, "editor-icon": {side: "trailing"},
}
var states = []struct {
	key  string
	wrap func(...s.Attr) s.Attr
}{
	{"hover", s.Hover}, {"focus", s.FocusWithin}, {"pressed", s.Pressed}, {"disabled", s.Disabled},
}

func paint(sheet *addons.Sheet, p addons.Paint, dark bool) s.Attr {
	var list []s.Attr
	if p.Foreground != "" {
		list = append(list, s.TextColor(s.Hex(sheet.Color(p.Foreground, dark))))
	}
	if p.Background != "" {
		list = append(list, s.Background(s.Hex(sheet.Color(p.Background, dark))))
	}
	if p.BorderColor != "" {
		list = append(list, s.BorderColor(s.Hex(sheet.Color(p.BorderColor, dark))))
	}
	return s.Of(list...)
}

// Attach keeps the original node and its handler chain.
func Attach(el ui.Element, role addons.Role, id string) ui.Element {
	read, ctx := Current(), ui.Current()
	resolve := func() visual { return read().resolve(role, id, ctx.Theme().Dark) }
	el.Style(s.Dynamic(func() s.Attr { return resolve().style }))
	// MyGo uses Draw for editor glyphs, composition, caret and selection.
	// Never replace it, including when a texture is removed.
	decorate := el.Draw
	switch role {
	case "input", "search", "slider", "select", "check":
		decorate = el.DrawOver
	}
	var prev *texture
	ui.Effect(func() {
		v := resolve()
		if prev == nil && v.texture == nil {
			return
		}
		prev = v.texture
		if prev == nil {
			decorate(nil)
			return
		}
		decorate(func(p *ui.Painter, box ui.Rect) { v.texture.draw(p, box, float32(v.metrics.Radius)) })
	})
	return el
}
