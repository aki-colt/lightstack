package addons

import (
	"regexp"

	"github.com/aki-colt/lightstack/internal/extensions/settings"
)

// Font family names select installed fonts. No font files, expressions or URLs.
type Typography struct {
	Body, Display                                 string
	BodySize, TitleSize, TitleWeight, HeadingSize int
}

var family = regexp.MustCompile(`^[\pL][\pL\pN -]{0,47}$`)
var rgb = regexp.MustCompile(`^#[a-fA-F0-9]{6}$`)

func (t Typography) valid() bool {
	return (t.Body == "" || family.MatchString(t.Body)) && (t.Display == "" || family.MatchString(t.Display)) &&
		bounded(t.BodySize, 14, 17) && bounded(t.TitleSize, 15, 21) && bounded(t.HeadingSize, 22, 30) &&
		bounded(t.TitleWeight, 400, 700) && t.TitleWeight%100 == 0
}

// Partial ink sets inherit the validated palette foregrounds.
type Inks struct {
	Text, Muted, OnAccent, Border string
}

func (i Inks) valid(p settings.Colors) bool {
	for _, color := range []string{i.Text, i.Muted} {
		if color != "" && (!settings.ReadablePair(color, p.Background) || !settings.ReadablePair(color, p.Surface)) {
			return false
		}
	}
	return (i.Border == "" || rgb.MatchString(i.Border)) && (i.OnAccent == "" || settings.ReadablePair(i.OnAccent, p.Accent))
}
