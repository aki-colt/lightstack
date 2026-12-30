package skin

import (
	"image/color"
	"testing"

	"github.com/aki-colt/lightstack/internal/addons"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestStateColorsAndFallback(t *testing.T) {
	var disabled, active *ui.Signal[bool]
	r := Resolve(&addons.Package{Controls: map[addons.Role]addons.Control{"button": {Face: "surface", Hover: "tint", Focus: "paper", Pressed: "accent", Disabled: "shade"}}})
	w := ui.NewTester(func() {
		active = ui.NewSignal(true)
		disabled = ui.NewSignal(false)
		Bind(func() Resolver {
			if active.Get() {
				return r
			}
			return Resolver{}
		})
		ui.Box().Focusable().Label("action").OnClick(func() {}).Disabled(disabled).Style(s.Width(100), s.Height(42), s.Background(s.RGB(5, 6, 7)), Control("button"))
	}, 160, 80)
	defer w.Close()
	sample := func() color.RGBA { w.Frame(); return w.Image().RGBAAt(30, 20) }
	seen := map[color.RGBA]string{}
	expect := func(name string) {
		v := sample()
		if old, ok := seen[v]; ok {
			t.Errorf("%s same as %s: %v", name, old, v)
		}
		seen[v] = name
	}
	expect("base")
	p := ui.Point{X: 30, Y: 20}
	w.MoveTo(p)
	expect("hover")
	w.Press(p, 0)
	expect("pressed")
	w.Release(p)
	w.MoveTo(ui.Point{X: 140, Y: 65})
	if err := w.Focus("action"); err != nil {
		t.Fatal(err)
	}
	expect("focus")
	disabled.Set(true)
	expect("disabled")
	disabled.Set(false)
	active.Set(false)
	if got := sample(); got != (color.RGBA{5, 6, 7, 255}) {
		t.Errorf("stale color %v", got)
	}
}
