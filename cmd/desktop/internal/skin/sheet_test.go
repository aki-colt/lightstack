package skin

import (
	"github.com/aki-colt/lightstack/internal/addons"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"image/color"
	"testing"
)

func TestScopedPaintAtRuntime(t *testing.T) {
	pkg := &addons.Package{Sheet: &addons.Sheet{Version: 1,
		Colors: map[string]addons.Swatch{"berry": {Light: "#803050", Dark: "#fedcee"}},
		IDs:    map[string]addons.Rule{"nav.settings": {Paint: addons.Paint{Background: "@berry"}}},
		Pages:  map[string]map[string]addons.Rule{"collections": {"tool": {Paint: addons.Paint{Background: "#204060"}}}}}}
	r := Resolve(pkg)
	var page *ui.Signal[string]
	w := ui.NewTester(func() {
		page = ui.NewSignal("library")
		Bind(func() Resolver { return r.Scope(page.Get()) })
		ui.Row().Children(func() {
			for _, id := range []string{"nav.settings", "nav.refresh"} {
				Attach(ui.Box().Style(s.Width(100), s.Height(40), s.Background(s.RGB(4, 5, 6))), "tool", id)
			}
		})
	}, 220, 100)
	defer w.Close()
	sample := func(first, second color.RGBA) {
		w.Frame()
		im := w.Image()
		if a, b := im.RGBAAt(30, 20), im.RGBAAt(130, 20); a != first || b != second {
			t.Fatalf("%v %v", a, b)
		}
	}
	light := color.RGBA{128, 48, 80, 255}
	sample(light, color.RGBA{4, 5, 6, 255})
	page.Set("collections")
	sample(light, color.RGBA{32, 64, 96, 255})
	w.SetDark(true)
	sample(color.RGBA{254, 220, 238, 255}, color.RGBA{32, 64, 96, 255})
}

func TestTextureVisibility(t *testing.T) {
	tex := texture{spec: addons.Texture{MinWidth: 320}}
	if tex.visible(ui.Rect{W: 319, H: 40}) || !tex.visible(ui.Rect{W: 320, H: 40}) {
		t.Fatal("texture ignored available width")
	}
}
