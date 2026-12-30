package skin

import (
	"github.com/aki-colt/lightstack/internal/addons"
	"github.com/aki-colt/lightstack/internal/extensions/settings"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"testing"
)

func TestApplyModeTokens(t *testing.T) {
	light, dark := ui.LightTheme(), ui.DarkTheme()
	fg := light.Text
	Resolve(nil).Apply(light, dark)
	if light.Text != fg {
		t.Fatal("empty skin changed host")
	}
	p := addons.Package{Type: addons.Typography{Body: "Example", TitleWeight: 500}, Layout: addons.Layout{Spacing: 5}, Light: addons.Inks{Text: "#372E42"}, Dark: addons.Inks{Muted: "#C2C0D8"}}
	p.Palette.Light = settings.Colors{Background: "#F7EAF1", Surface: "#FFFCFD", Accent: "#32645C"}
	p.Palette.Dark = settings.Colors{Background: "#19192D", Surface: "#292A45", Accent: "#FFB6CE"}
	r := Resolve(&p)
	r.Apply(light, dark)
	if light.Text != s.Hex(p.Light.Text) || dark.TextMuted != s.Hex(p.Dark.Muted) || dark.Focus != dark.Accent || light.Font != "Example" || dark.Spacing != 5 || r.Type.TitleWeight != 500 {
		t.Fatal("incorrect token mapping")
	}
}
