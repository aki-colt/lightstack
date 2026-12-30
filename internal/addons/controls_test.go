package addons

import "testing"

func TestControlContract(t *testing.T) {
	e, raw, _ := sample(t, "1.0.0")
	p, _ := e.decode(raw)
	p.Controls = map[Role]Control{"upload": {Face: "accent", Hover: "paper", Focus: "surface", Pressed: "tint", Disabled: "muted", IconSide: "trailing", Font: "serif", Size: 15, Weight: 600, MinHeight: 38}}
	if !p.valid() {
		t.Fatal("valid upload style")
	}
	for _, bad := range []Control{{Size: 3}, {PaddingX: -1}, {Gap: 128}, {Weight: 333}, {Border: 4}, {Font: "file:///font"}, {Hover: "url(x)"}, {Focus: "none"}, {IconSide: "hidden"}, {MinHeight: 400}, {Disabled: "hidden"}, {Face: "unknown"}} {
		p.Controls["upload"] = bad
		if p.valid() {
			t.Errorf("accepted %+v", bad)
		}
	}
	p.Controls = map[Role]Control{"path.eval": {}}
	if p.valid() {
		t.Fatal("unknown role")
	}
}
