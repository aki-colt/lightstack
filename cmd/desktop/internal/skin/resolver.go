// Package skin projects validated theme data onto desktop and browser widgets.
package skin

import (
	"bytes"
	"image"
	"image/color"
	"image/jpeg"

	"github.com/aki-colt/lightstack/internal/addons"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Resolver owns decoded assets for just the active theme.
type Resolver struct {
	page               string
	cache              *sheetCache
	Layout             addons.Layout
	Type               addons.Typography
	current            *addons.Package
	controls           map[addons.Role]s.Attr
	cinema, caption    s.Color
	icons, backgrounds map[addons.Slot]*ui.Bitmap
}

func Resolve(p *addons.Package) Resolver {
	var r Resolver
	if p != nil {
		r.current = p
		dark := ui.DarkTheme()
		r.cinema, r.caption = dark.Surface, dark.Text
		if p.Palette.Dark.Surface != "" {
			r.cinema = s.Hex(p.Palette.Dark.Surface)
		}
		if p.Dark.Text != "" {
			r.caption = s.Hex(p.Dark.Text)
		}
		r.controls = make(map[addons.Role]s.Attr, len(p.Controls))
		for role, c := range p.Controls {
			r.controls[role] = r.compile(c)
		}
		r.Type = p.Type
		r.Layout = p.Layout
		r.icons = map[addons.Slot]*ui.Bitmap{}
		if p.Sheet != nil {
			r.cache = &sheetCache{rules: make(map[selector]visual), textures: make(map[addons.Texture]*texture)}
			for k, data := range p.Sheet.Images {
				if b, err := ui.DecodeBitmap(data); err == nil {
					r.icons[k] = b
				}
			}
		}
		for k, data := range p.Icons {
			if b, err := ui.DecodeBitmap(data); err == nil {
				r.icons[k] = b
			}
		}
		r.backgrounds = map[addons.Slot]*ui.Bitmap{}
		for k, data := range p.Backgrounds {
			r.backgrounds[k] = feather(data)
		}
	}
	l := &r.Layout
	for field, def := range map[*int]int{
		&l.Gap: 10, &l.FontSize: 16, &l.Indicator: 3, &l.IconSize: 24, &l.HeaderHeight: 106, &l.Radius: 3,
		&l.CoverWidth: 54, &l.ContentWidth: 1040, &r.Type.TitleSize: 17, &r.Type.HeadingSize: 25, &r.Type.TitleWeight: 400,
	} {
		if *field == 0 {
			*field = def
		}
	}
	return r
}

func (r Resolver) Mark(fallback *ui.SVG) *ui.ImageElement {
	if b := r.icons[addons.Brand]; b != nil {
		return ui.Image(b)
	}
	return ui.Image(fallback)
}

func (r Resolver) Background(key addons.Slot, label string) {
	b := r.backgrounds[key]
	if b == nil {
		ui.Box().Style(s.Grow(1))
		return
	}
	height := float32(r.Layout.HeaderHeight)
	ui.Box().Style(s.Width(0), s.Grow(1), s.Height(height), s.Align(s.Center), s.Justify(s.Center), s.Overflow(s.Clip)).Children(func() {
		ui.Image(b).Fit(ui.Contain).Style(s.Width(s.Fill), s.MaxWidth(height*4.52), s.Height(height), s.Overflow(s.Clip)).Label(label)
	})
}

func (r Resolver) Tab(key addons.Slot, label string, click func(), body func()) {
	b := r.icons[key]
	if b == nil {
		body()
		return
	}
	group := ui.Row
	if r.Layout.Navigation == "stacked" {
		group = ui.Column
	}
	n := float32(r.Layout.IconSize)
	group().Style(s.Align(s.Center)).Children(func() {
		ui.Image(b).Style(s.Width(n), s.Height(n)).Label(label).OnClick(click)
		body()
	})
}

// Alpha edges blend into either mode without baking a surface color into art.
func feather(data []byte) *ui.Bitmap {
	src, err := jpeg.Decode(bytes.NewReader(data))
	if err != nil {
		return nil
	}
	b := src.Bounds()
	dst := image.NewNRGBA(b)
	for y := 0; y < b.Dy(); y++ {
		for i := 0; i < b.Dx(); i++ {
			c := color.NRGBAModel.Convert(src.At(i, y)).(color.NRGBA)
			edge := min(i, b.Dx()-i-1)
			c.A = uint8(min(255, 255*edge/max(1, b.Dx()/7)))
			dst.SetNRGBA(i, y, c)
		}
	}
	return ui.NewBitmap(dst)
}
