package addons

import "testing"

func TestComponentTokens(t *testing.T) {
	e, raw, scene := sample(t, "1.0.0")
	p, _ := e.decode(raw)
	p.Backgrounds[LibraryCanvas] = scene
	p.Layout.Cover = "trailing"
	p.Type = Typography{Display: "Noto Serif CJK SC", TitleSize: 18, TitleWeight: 500, HeadingSize: 26}
	p.Light = Inks{Text: "#372E42", Muted: "#635567", Border: "#DBCBD2", OnAccent: "#FFFFFF"}
	if !p.valid() {
		t.Fatal("valid token set")
	}
	for _, bad := range []string{"https://untrusted", "file:a.ttf", "url(x)", "../font", "Bad\nName"} {
		p.Type.Display = bad
		if p.valid() {
			t.Fatal("untrusted font", bad)
		}
	}
	p.Type.Display = "serif"
	p.Light.Muted = "#FFFFFF"
	if p.valid() {
		t.Fatal("contrast")
	}
	p.Light.Muted = "#635567"
	p.Layout.Cover = "none"
	if p.valid() {
		t.Fatal("hidden cover")
	}
	p.Layout.Cover = "leading"
	p.Type.TitleSize = 3
	if p.valid() {
		t.Fatal("hidden title")
	}
}
