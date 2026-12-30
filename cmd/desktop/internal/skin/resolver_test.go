package skin

import (
	"bytes"
	"image"
	"image/png"
	"testing"

	"github.com/aki-colt/lightstack/internal/addons"
)

func TestThemeIsolation(t *testing.T) {
	var buf bytes.Buffer
	if err := png.Encode(&buf, image.NewNRGBA(image.Rect(0, 0, 20, 20))); err != nil {
		t.Fatal(err)
	}
	r := Resolve(&addons.Package{Icons: map[addons.Slot][]byte{addons.Brand: buf.Bytes()}, Layout: addons.Layout{IconSize: 22}})
	if r.icons[addons.Brand] == nil || r.icons["nav.library"] != nil || r.Layout.IconSize != 22 || r.Layout.Gap != 10 {
		t.Fatal("partial skin not resolved")
	}
	d := Resolve(nil)
	if d.icons[addons.Brand] != nil || d.Layout.IconSize != 24 || d.Layout.FontSize != 16 {
		t.Fatal("default changed")
	}
}
