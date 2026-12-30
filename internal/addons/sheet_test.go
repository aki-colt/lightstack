package addons

import "testing"

func TestScopedSheet(t *testing.T) {
	s := &Sheet{Version: 1, Colors: map[string]Swatch{"rose": {"#824760", "#FFE7F1"}},
		Styles: map[string]Rule{"base": {Paint: Paint{BorderColor: "@rose"}}, "child": {BasedOn: "base", Template: "label-icon"}},
		Types:  map[string]Rule{"button": {Paint: Paint{Background: "#202020"}}},
		Roles:  map[string]Rule{"tool": {Paint: Paint{Background: "#303030"}}},
		Pages:  map[string]map[string]Rule{"library": {"tool": {Paint: Paint{Background: "#404040"}}}},
		IDs:    map[string]Rule{"nav.settings": {BasedOn: "child", Paint: Paint{Background: "#505050"}}}}
	if !s.valid(Package{}) {
		t.Fatal("valid sheet")
	}
	check := func(page, id, bg, border string) {
		var got Paint
		for _, r := range s.Layers(page, "tool", id) {
			if r.Background != "" {
				got.Background = r.Background
			}
			if r.BorderColor != "" {
				got.BorderColor = r.BorderColor
			}
		}
		if got.Background != bg || got.BorderColor != border {
			t.Fatalf("%s %s %+v", page, id, got)
		}
	}
	check("library", "nav.settings", "#505050", "@rose")
	check("library", "nav.refresh", "#404040", "")
	check("collections", "nav.refresh", "#303030", "")
	for _, bad := range []Rule{{BasedOn: "absent"}, {BasedOn: "child"}, {Template: "script"}, {Paint: Paint{Foreground: "@bad"}}, {Paint: Paint{Foreground: "#ffffff", Background: "#ffffff"}}, {States: map[string]Paint{"eval": {}}}, {Art: &Texture{Image: "../file"}}} {
		s.Styles["base"] = bad
		if s.valid(Package{}) {
			t.Errorf("accepted %+v", bad)
		}
	}
	s.Styles = nil
	s.IDs = map[string]Rule{"nav.unknown": {}}
	if s.valid(Package{}) {
		t.Fatal("unknown id")
	}
	s.IDs = nil
	s.Version = 99
	if s.valid(Package{}) {
		t.Fatal("future sheet")
	}
}

func TestSheetCompositionGuards(t *testing.T) {
	s := &Sheet{Version: 1, Styles: map[string]Rule{"parent": {Paint: Paint{Foreground: "#000000"}}}}
	for _, bad := range []Rule{
		{BasedOn: "parent", Paint: Paint{Background: "#111111"}},
		{BasedOn: "parent", States: map[string]Paint{"hover": {Background: "#111111"}}},
		{Template: "icon-above"},
	} {
		s.IDs = map[string]Rule{"library.search": bad}
		if s.valid(Package{}) {
			t.Errorf("accepted incompatible search template %+v", bad)
		}
	}
}
