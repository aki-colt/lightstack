package addons

import (
	"regexp"
	"slices"
	"strings"

	"github.com/aki-colt/lightstack/internal/extensions/settings"
)

// Sheet describes visual resources only. IDs are independent of translations,
// item names, coordinates and widget order.
type Sheet struct {
	Version                   int
	Colors                    map[string]Swatch
	Images                    map[Slot][]byte
	Styles, Types, Roles, IDs map[string]Rule
	Pages                     map[string]map[string]Rule
}
type Swatch struct{ Light, Dark string }
type Paint struct{ Foreground, Background, BorderColor string }
type Texture struct {
	Image      Slot
	Fit, Align string
	Opacity    int
	MinWidth   int
}
type Rule struct {
	BasedOn, Template string
	Icon              Slot
	Paint
	Metrics Control          `json:",omitzero"`
	Art     *Texture         `json:",omitempty"`
	States  map[string]Paint `json:",omitempty"`
}

var classes = map[string][]Role{
	"button": {"button", "primary", "tool", "upload", "filter", "crumb", "menu", "transport"},
	"editor": {"input", "search"},
	"panel":  {"toolbar", "form", "path", "row", "dialog", "player"},
	"label":  {"separator", "current"},
	"choice": {"select", "check"}, "range": {"slider"},
}
var components = map[string]Role{
	"nav.refresh": "tool", "nav.settings": "tool", "nav.downloads": "tool", "nav.upload": "upload",
	"library.search": "search", "collections.search": "search", "discovery.search": "search",
	"library.filter": "filter", "upload.choose": "upload", "upload.submit": "upload",
	"disk.path": "path", "collections.path": "path", "upload.path": "path",
	"themes.dialog": "dialog", "player.bar": "player", "player.seek": "slider", "player.volume": "slider",
}
var pages = []string{"library", "collections", "folders", "settings", "discovery", "upload", "movie", "reader", "downloads", "devices", "connections", "login", "scan"}
var namePattern = regexp.MustCompile(`^[a-z][a-zA-Z0-9.-]{0,47}$`)

func class(role Role) string {
	for name, list := range classes {
		if slices.Contains(list, role) {
			return name
		}
	}
	return ""
}

func (s *Sheet) Color(ref string, dark bool) string {
	if name, ok := strings.CutPrefix(ref, "@"); ok {
		sw := s.Colors[name]
		if dark {
			return sw.Dark
		}
		return sw.Light
	}
	return ref
}
func (s *Sheet) paintOK(p Paint) bool {
	for _, dark := range []bool{false, true} {
		for _, v := range []string{p.Foreground, p.Background, p.BorderColor} {
			if v != "" && !rgb.MatchString(s.Color(v, dark)) {
				return false
			}
		}
		if p.Foreground != "" && p.Background != "" && !settings.ReadablePair(s.Color(p.Foreground, dark), s.Color(p.Background, dark)) {
			return false
		}
	}
	return true
}

func (s *Sheet) valid(p Package) bool {
	if s == nil {
		return true
	}
	if s.Version != 1 || len(s.Styles) > 32 || len(s.Colors) > 48 || len(s.Images) > 12 {
		return false
	}
	for k, sw := range s.Colors {
		if !namePattern.MatchString(k) || !rgb.MatchString(sw.Light) || !rgb.MatchString(sw.Dark) {
			return false
		}
	}
	for k, data := range s.Images {
		if !namePattern.MatchString(string(k)) || slices.Contains(iconSlots, k) || k == LibraryCanvas || k == LibraryHeader || !validPNG(data, 256) {
			return false
		}
	}
	textures := map[Texture]bool{}
	validRule := func(r Rule) bool {
		if r.Art != nil {
			textures[*r.Art] = true
		}
		return len(textures) <= 16 && s.ruleOK(p, r)
	}
	for k, r := range s.Styles {
		if !namePattern.MatchString(k) || !validRule(r) {
			return false
		}
	}
	for k, r := range s.Types {
		if classes[k] == nil || !validRule(r) {
			return false
		}
	}
	for k, r := range s.IDs {
		if components[k] == "" || !validRule(r) {
			return false
		}
	}
	checkRoles := func(list map[string]Rule) bool {
		for k, r := range list {
			if !slices.Contains(roles, Role(k)) || !validRule(r) {
				return false
			}
		}
		return true
	}
	for page, list := range s.Pages {
		if !slices.Contains(pages, page) || !checkRoles(list) {
			return false
		}
	}
	if !checkRoles(s.Roles) {
		return false
	}
	for _, page := range append([]string{""}, pages...) {
		if page != "" && s.Pages[page] == nil {
			continue
		}
		for _, role := range roles {
			if !s.composable(page, role, "") {
				return false
			}
		}
		for id := range s.IDs {
			if !s.composable(page, components[id], id) {
				return false
			}
		}
	}
	return true
}

func (p Paint) overlay(other Paint) Paint {
	if other.Foreground != "" {
		p.Foreground = other.Foreground
	}
	if other.Background != "" {
		p.Background = other.Background
	}
	if other.BorderColor != "" {
		p.BorderColor = other.BorderColor
	}
	return p
}

// Check the resulting pairs as well as individual declarations. A state may
// inherit one side of its text/background pair from a different layer.
func (s *Sheet) composable(page string, role Role, id string) bool {
	var base Paint
	var template string
	states := map[string]Paint{}
	for _, rule := range s.Layers(page, role, id) {
		base = base.overlay(rule.Paint)
		if rule.Template != "" {
			template = rule.Template
		}
		for name, p := range rule.States {
			states[name] = states[name].overlay(p)
		}
	}
	if !s.paintOK(base) {
		return false
	}
	for _, state := range states {
		if !s.paintOK(base.overlay(state)) {
			return false
		}
	}
	switch template {
	case "":
		return true
	case "editor-icon", "icon-editor":
		return role == "search"
	default:
		return class(role) == "button"
	}
}
func (s *Sheet) ruleOK(p Package, r Rule) bool {
	if _, ok := s.chain(r); !ok || !s.paintOK(r.Paint) || !r.Metrics.valid() {
		return false
	}
	if !slices.Contains([]string{"", "icon-label", "label-icon", "icon-above", "icon-below", "icon-editor", "editor-icon"}, r.Template) {
		return false
	}
	if r.Icon != "" && p.Icons[r.Icon] == nil && s.Images[r.Icon] == nil {
		return false
	}
	if a := r.Art; a != nil {
		if s.Images[a.Image] == nil && p.Icons[a.Image] == nil {
			return false
		}
		if !slices.Contains([]string{"", "contain", "cover", "stretch"}, a.Fit) || !slices.Contains([]string{"", "left", "center", "right"}, a.Align) || a.Opacity < 1 || a.Opacity > 35 || !bounded(a.MinWidth, 1, 1440) {
			return false
		}
	}
	for key, paint := range r.States {
		if !slices.Contains([]string{"hover", "focus", "pressed", "disabled"}, key) || !s.paintOK(paint) {
			return false
		}
	}
	return true
}

// Bounded single inheritance also rejects cycles without recursive expansion.
func (s *Sheet) chain(r Rule) ([]Rule, bool) {
	list := []Rule{r}
	for r.BasedOn != "" {
		var ok bool
		if r, ok = s.Styles[r.BasedOn]; !ok || len(list) > 8 {
			return nil, false
		}
		list = append(list, r)
	}
	slices.Reverse(list)
	return list, true
}

// Layers returns least specific first. An active state overlays the final base.
func (s *Sheet) Layers(page string, role Role, id string) []Rule {
	if s == nil {
		return nil
	}
	var result []Rule
	add := func(r Rule, ok bool) {
		if ok {
			parents, _ := s.chain(r)
			result = append(result, parents...)
		}
	}
	pick := func(set map[string]Rule, key string) { r, ok := set[key]; add(r, ok) }
	pick(s.Types, class(role))
	pick(s.Roles, string(role))
	pick(s.Pages[page], string(role))
	if role == components[id] {
		pick(s.IDs, id)
	}
	return result
}
