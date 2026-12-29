// Package subtitle parses a bounded subset of ASS for the shared player.
// Documents never carry executable markup, file paths or embedded fonts.
package subtitle

import (
	"math"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"unicode/utf8"
)

type Script struct {
	Width, Height int
	Partial       bool
	Lines         []Line
}

type Style struct {
	Font                         string
	Size, Align, Outline, Shadow int
	Color, Border                int
	Bold, Italic                 bool
	Left, Right, Vertical        int
}

type Line struct {
	Style
	Layer           int
	Start, End      int64
	Text            string
	Positioned      bool
	X, Y            int
	Move            *Motion `json:",omitempty"`
	FadeIn, FadeOut int64
}

type Motion struct {
	X, Y        int
	From, Until int64
}

func (s *Script) At(ms int64) []Line {
	var active []Line
	for i := range s.Lines {
		l := &s.Lines[i]
		if l.Start > ms {
			break
		}
		if l.End <= ms {
			continue
		}
		a := *l
		if m := a.Move; m != nil && m.Until > m.From {
			elapsed := min(max(ms-a.Start-m.From, 0), m.Until-m.From)
			a.X += int(int64(m.X-a.X) * elapsed / (m.Until - m.From))
			a.Y += int(int64(m.Y-a.Y) * elapsed / (m.Until - m.From))
		}
		active = append(active, a)
		if len(active) >= 12 {
			break
		}
	}
	sort.SliceStable(active, func(i, j int) bool { return active[i].Layer < active[j].Layer })
	return active
}

var assTime = regexp.MustCompile(`^(\d{1,3}):([0-5]\d):([0-5]\d)\.(\d\d)$`)

func millis(v string) int64 {
	m := assTime.FindStringSubmatch(strings.TrimSpace(v))
	if m == nil {
		return -1
	}
	var ms int64
	for i, n := range m[1:] {
		v, _ := strconv.ParseInt(n, 10, 64)
		ms += v * []int64{3600000, 60000, 1000, 10}[i]
	}
	return ms
}

func num(s string, fallback int) int {
	f, e := strconv.ParseFloat(strings.TrimSpace(s), 64)
	if e != nil || math.IsNaN(f) || math.Abs(f) > 10000000 {
		return fallback
	}
	return int(math.Round(f))
}

func rgb(v string, def int) int {
	v = strings.TrimSuffix(strings.TrimSpace(v), "&")
	base := 10
	if strings.HasPrefix(strings.ToUpper(v), "&H") {
		base = 16
		v = v[2:]
	}
	n, e := strconv.ParseInt(v, base, 64)
	if e != nil {
		return def
	}
	return int((n&255)<<16 | n&0xff00 | (n>>16)&255)
}

var standard = Style{Size: 22, Align: 2, Outline: 1, Color: 0xffffff, Left: 10, Right: 10, Vertical: 10}

const styleFields = "Name, Fontname, Fontsize, PrimaryColour, SecondaryColour, OutlineColour, BackColour, Bold, Italic, Underline, StrikeOut, ScaleX, ScaleY, Spacing, Angle, BorderStyle, Outline, Shadow, Alignment, MarginL, MarginR, MarginV, Encoding"
const eventFields = "Layer, Start, End, Style, Name, MarginL, MarginR, MarginV, Effect, Text"

func fields(format, raw string) map[string]string {
	names := strings.Split(format, ",")
	values := strings.SplitN(raw, ",", len(names))
	if len(values) != len(names) {
		return nil
	}
	out := map[string]string{}
	for i, f := range names {
		out[strings.ToLower(strings.TrimSpace(f))] = strings.TrimSpace(values[i])
	}
	return out
}

func (s *Script) style(v map[string]string) Style {
	a := standard
	a.Font = v["fontname"]
	if len(a.Font) > 128 {
		a.Font = ""
		s.Partial = true
	}
	a.Size = num(v["fontsize"], 22)
	a.Align = num(v["alignment"], 2)
	a.Color = rgb(v["primarycolour"], a.Color)
	a.Border = rgb(v["outlinecolour"], 0)
	a.Outline = num(v["outline"], 1)
	a.Shadow = num(v["shadow"], 0)
	a.Bold = num(v["bold"], 0) != 0
	a.Italic = num(v["italic"], 0) != 0
	a.Left = num(v["marginl"], 10)
	a.Right = num(v["marginr"], 10)
	a.Vertical = num(v["marginv"], 10)
	if num(v["angle"], 0) != 0 || num(v["borderstyle"], 1) != 1 || num(v["spacing"], 0) != 0 || num(v["scalex"], 100) != 100 || num(v["scaley"], 100) != 100 || num(v["underline"], 0) != 0 || num(v["strikeout"], 0) != 0 {
		s.Partial = true
	}
	return a
}

func Parse(b []byte) *Script {
	if len(b) > 2<<20 || !utf8.Valid(b) || strings.IndexByte(string(b), 0) >= 0 {
		return nil
	}
	s := &Script{}
	styles := map[string]Style{}
	section, sf, ef := "", styleFields, eventFields
	for raw := range strings.SplitSeq(strings.TrimPrefix(string(b), "\ufeff"), "\n") {
		raw = strings.TrimSpace(raw)
		if strings.HasPrefix(raw, "[") {
			section = strings.ToLower(raw)
			if section == "[fonts]" || section == "[graphics]" {
				s.Partial = true
			}
			continue
		}
		key, val, ok := strings.Cut(raw, ":")
		if !ok {
			continue
		}
		key = strings.ToLower(strings.TrimSpace(key))
		val = strings.TrimSpace(val)
		switch section {
		case "[script info]":
			switch key {
			case "playresx":
				s.Width = num(val, 0)
			case "playresy":
				s.Height = num(val, 0)
			}
		case "[v4+ styles]", "[events]":
			if key == "format" {
				if len(val) > 1024 || strings.Count(val, ",") > 40 || !utf8.ValidString(val) {
					return nil
				}
				if section == "[events]" {
					ef = val
				} else {
					sf = val
				}
				continue
			}
			if section == "[v4+ styles]" && key == "style" {
				v := fields(sf, val)
				if v == nil || len(styles) >= 512 || len(v["name"]) > 256 {
					s.Partial = true
					continue
				}
				styles[v["name"]] = s.style(v)
			}
			if section != "[events]" || key != "dialogue" {
				continue
			}
			if len(s.Lines) >= 10000 || len(val) > 8192 {
				s.Partial = true
				continue
			}
			v := fields(ef, val)
			a, ok := styles[v["style"]]
			if !ok {
				a = standard
				if v["style"] != "Default" {
					s.Partial = true
				}
			}
			l := Line{Style: a, Layer: num(v["layer"], 0), Start: millis(v["start"]), End: millis(v["end"])}
			if l.Start < 0 || l.End <= l.Start || v["text"] == "" {
				s.Partial = true
				continue
			}
			for k, p := range map[string]*int{"marginl": &l.Left, "marginr": &l.Right, "marginv": &l.Vertical} {
				if n := num(v[k], 0); n > 0 {
					*p = n
				}
			}
			if v["effect"] != "" {
				s.Partial = true
			}
			s.content(&l, v["text"])
			if l.Text != "" {
				s.Lines = append(s.Lines, l)
			}
		}
	}
	if len(s.Lines) == 0 {
		return nil
	}
	if s.Width <= 0 && s.Height <= 0 {
		s.Height = 288
	}
	if s.Width <= 0 {
		s.Width = s.Height * 4 / 3
	}
	if s.Height <= 0 {
		s.Height = s.Width * 3 / 4
	}
	if s.Width < 32 || s.Height < 32 || s.Width > 16384 || s.Height > 16384 {
		return nil
	}
	sort.SliceStable(s.Lines, func(i, j int) bool { return s.Lines[i].Start < s.Lines[j].Start })
	return s
}

var breaks = strings.NewReplacer(`\N`, "\n", `\n`, "\n", `\h`, "\u00a0")

func (s *Script) content(l *Line, raw string) {
	var out strings.Builder
	for raw != "" {
		text, rest, found := strings.Cut(raw, "{")
		out.WriteString(text)
		if !found {
			break
		}
		body, tail, ok := strings.Cut(rest, "}")
		if !ok {
			s.Partial = true
			out.WriteString("{" + rest)
			break
		}
		raw = tail
		for tag := range strings.SplitSeq(body, "\\") {
			if tag == "" {
				continue
			}
			if out.Len() != 0 {
				s.Partial = true
				continue
			}
			name, args, fn := strings.Cut(tag, "(")
			if fn {
				p := strings.Split(strings.TrimSuffix(args, ")"), ",")
				if name == "fad" && len(p) == 2 {
					l.FadeIn = int64(num(p[0], 0))
					l.FadeOut = int64(num(p[1], 0))
					continue
				}
				if name == "pos" && len(p) == 2 || name == "move" && (len(p) == 4 || len(p) == 6) {
					l.Positioned = true
					l.X = num(p[0], 0)
					l.Y = num(p[1], 0)
					if name == "move" {
						m := &Motion{X: num(p[2], 0), Y: num(p[3], 0), Until: l.End - l.Start}
						if len(p) == 6 {
							m.From = int64(num(p[4], 0))
							m.Until = int64(num(p[5], 0))
						}
						l.Move = m
					}
					continue
				}
				s.Partial = true
				continue
			}
			switch {
			case strings.HasPrefix(tag, "an"):
				l.Align = num(tag[2:], l.Align)
			case strings.HasPrefix(tag, "bord"):
				l.Outline = num(tag[4:], l.Outline)
			case strings.HasPrefix(tag, "shad"):
				l.Shadow = num(tag[4:], l.Shadow)
			case strings.HasPrefix(tag, "fs"):
				l.Size = num(tag[2:], l.Size)
			case strings.HasPrefix(tag, "fn") && len(tag) <= 130:
				l.Font = tag[2:]
			case strings.HasPrefix(tag, "1c"), strings.HasPrefix(tag, "c&H"):
				l.Color = rgb(strings.TrimPrefix(strings.TrimPrefix(tag, "1"), "c"), l.Color)
			case strings.HasPrefix(tag, "3c"):
				l.Border = rgb(tag[2:], l.Border)
			case tag == "b1", tag == "b0":
				l.Bold = tag == "b1"
			case tag == "i1", tag == "i0":
				l.Italic = tag == "i1"
			case strings.HasPrefix(tag, "p") && num(tag[1:], 0) > 0:
				s.Partial = true
				return
			default:
				s.Partial = true
			}
		}
	}
	l.Text = breaks.Replace(out.String())
	l.Align = min(9, max(1, l.Align))
}
