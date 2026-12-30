package addons

import (
	"bytes"
	"encoding/json/v2"
	"image"
	"image/png"
	"testing"
)

func TestSemanticSlots(t *testing.T) {
	e, body, _ := sample(t, "1.0.0")
	p, _ := e.decode(body)
	picture := func(n int) []byte {
		var buf bytes.Buffer
		png.Encode(&buf, image.NewGray(image.Rect(0, 0, n, n)))
		return buf.Bytes()
	}
	p.Icons = map[Slot][]byte{Brand: picture(64)}
	p.Layout = Layout{Navigation: "inline", IconSize: 24}
	check := func(want bool) {
		t.Helper()
		b, _ := json.Marshal(p)
		e.Package.SHA256 = digest(b)
		_, err := e.decode(b)
		if (err == nil) != want {
			t.Fatalf("validation %v", err)
		}
	}
	check(false)
	e.Capabilities = append(e.Capabilities, "theme.icons", "theme.layout")
	check(true)
	p.Layout.IconSize = 100
	check(false)
	p.Layout.IconSize = 24
	p.Icons["../brand"] = picture(10)
	check(false)
	delete(p.Icons, "../brand")
	p.Icons[Brand] = picture(129)
	check(false)
	p.Icons[Brand] = []byte("<svg/>")
	check(false)
	p.Icons = nil
	p.Backgrounds = map[Slot][]byte{"user.path": picture(12)}
	check(false)
}
