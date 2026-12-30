package addons

import (
	"encoding/json/v2"
	"slices"
	"strconv"
	"strings"

	"github.com/aki-colt/lightstack/internal/extensions/settings"
)

// A package carries no code, URLs, archive entries or destination paths.
type Package struct {
	ID, Name, Version  string
	Palette            settings.Palette
	Backgrounds, Icons map[Slot][]byte
	Layout             Layout
	Type               Typography
	Controls           map[Role]Control
	Sheet              *Sheet `json:",omitempty"`
	Light, Dark        Inks
}
type State struct {
	Themes   []Package
	Active   string
	Previous *Package
}

func (p Package) valid() bool {
	return len(p.ID) <= 96 && idPattern.MatchString(p.ID) && label(p.Name, 100) && p.Version == p.Palette.Version && p.Palette.Valid() &&
		p.validSkin()
}
func (e Entry) decode(data []byte) (Package, error) {
	var p Package
	if !e.Compatible() || !e.valid() || len(data) > ArchiveLimit || digest(data) != e.Package.SHA256 {
		return Package{}, ErrInvalid
	}
	if strings.HasSuffix(e.Package.URL, ".zip") {
		return e.decodeArchive(data)
	}
	if len(data) > packageLimit || json.Unmarshal(data, &p, json.RejectUnknownMembers(true)) != nil || p.ID != e.ID || p.Name != e.Name || p.Version != e.Version || !p.valid() {
		return Package{}, ErrInvalid
	}
	for name, used := range map[string]bool{
		"theme.header": len(p.Backgrounds) > 0,
		"theme.icons":  len(p.Icons) > 0 || p.Sheet != nil && len(p.Sheet.Images) > 0,
		"theme.layout": p.Sheet != nil || p.Layout != (Layout{}) || p.Type != (Typography{}) || len(p.Controls) > 0,
	} {
		if used && !slices.Contains(e.Capabilities, name) {
			return Package{}, ErrInvalid
		}
	}
	return p, nil
}
func (s State) Find(id string) *Package {
	for i := range s.Themes {
		if s.Themes[i].ID == id {
			return &s.Themes[i]
		}
	}
	return nil
}
func (s State) Current() *Package { return s.Find(s.Active) }
func Newer(a, b string) bool {
	if !versionPattern.MatchString(a) || !versionPattern.MatchString(b) {
		return false
	}
	x, y := strings.Split(a, "."), strings.Split(b, ".")
	for i := range x {
		l, _ := strconv.Atoi(x[i])
		r, _ := strconv.Atoi(y[i])
		if l != r {
			return l > r
		}
	}
	return false
}
func (s State) Install(e Entry, data []byte) (State, error) {
	p, err := e.decode(data)
	if err != nil {
		return s, err
	}
	s.Themes = slices.Clone(s.Themes)
	if old := s.Find(p.ID); old != nil {
		if !Newer(p.Version, old.Version) {
			return s, ErrInvalid
		}
		prev := *old
		s.Previous = &prev
		*old = p
	} else {
		if len(s.Themes) >= 5 {
			return s, ErrInvalid
		}
		s.Themes = append(s.Themes, p)
	}
	return s, nil
}
func (s State) Remove(id string) State {
	s.Themes = slices.DeleteFunc(slices.Clone(s.Themes), func(p Package) bool { return p.ID == id })
	if s.Previous != nil && s.Previous.ID == id {
		s.Previous = nil
	}
	if s.Active == id {
		s.Active = ""
	}
	return s
}
func (s State) Rollback(id string) State {
	s.Themes = slices.Clone(s.Themes)
	if p := s.Find(id); p != nil && s.Previous != nil && s.Previous.ID == id {
		*p = *s.Previous
		s.Previous = nil
	}
	return s
}
func (s State) valid() bool {
	if len(s.Themes) > 5 || s.Active != "" && s.Current() == nil {
		return false
	}
	seen := map[string]bool{}
	for _, p := range s.Themes {
		if seen[p.ID] || !p.valid() {
			return false
		}
		seen[p.ID] = true
	}
	return s.Previous == nil || seen[s.Previous.ID] && s.Previous.valid() && Newer(s.Find(s.Previous.ID).Version, s.Previous.Version)
}
func (s State) Encode() (string, error) {
	if !s.valid() {
		return "", ErrInvalid
	}
	b, err := json.Marshal(s)
	if len(b) > 1200<<10 {
		return "", ErrInvalid
	}
	return string(b), err
}
func Load(raw string) State {
	s, _ := ParseState(raw)
	return s
}
func ParseState(raw string) (State, error) {
	var s State
	if len(raw) > 1200<<10 || json.Unmarshal([]byte(raw), &s, json.RejectUnknownMembers(true)) != nil || !s.valid() {
		return State{}, ErrInvalid
	}
	return s, nil
}
