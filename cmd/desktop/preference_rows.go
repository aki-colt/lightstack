package main

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func preferenceIcon(path string) *ui.SVG {
	return ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7" stroke-linecap="round" stroke-linejoin="round"><path d="` + path + `"/></svg>`))
}

var (
	collectionIcon = preferenceIcon("M5 4Q5 3 6 3H18Q19 3 19 4V21L12 16L5 21Z")
	displayIcon    = preferenceIcon("M3 5H21V17H3Z M12 17V21 M8 21H16")
	libraryIcon    = preferenceIcon("M3 5H10L12 8H21V19H3Z M3 10H21")
	familyIcon     = preferenceIcon("M5 8a3.5 3.5 0 1 0 7 0a3.5 3.5 0 1 0 -7 0 M2 20v-1a6.5 5 0 0 1 13 0v1 M16 5a3.5 3.5 0 0 1 0 7 M17 15q5 1 5 5")
	sourceIcon     = preferenceIcon("M3 10a7 7 0 1 0 14 0a7 7 0 1 0 -14 0 M15 15L21 21")
	nextIcon       = preferenceIcon("M9 5L16 12L9 19")
)

// The label rail stacks above its controls on narrow windows. Only styles
// depend on window size, so resizing keeps focus and unsent invitations.
func (x *screen) preferenceSection(icon *ui.SVG, title string, body func()) {
	size := x.context.Size()
	wide := func() bool { return size.Get().Width >= 740 }
	ui.Row().Style(full, s.Align(s.Start), s.PaddingY(12), s.Dynamic(func() s.Attr {
		if wide() {
			return s.Of(s.Direction(s.Horizontal), s.Gap(22))
		}
		return s.Of(s.Direction(s.Vertical), s.Gap(8))
	})).Children(func() {
		ui.Row().Style(s.Align(s.Center), s.Gap(10), s.PaddingY(9), s.Dynamic(func() s.Attr {
			if wide() {
				return s.Width(210)
			}
			return full
		})).Children(func() {
			ui.Icon(icon).Style(s.Width(20), s.Height(20), s.TextColor(accent))
			ui.Text(title).Role(ui.RoleHeading).Level(2).Style(x.styles().Title(false), s.FontSize(16), s.FontWeight(s.Weight(600)), s.TextColor(ink), s.Shrink(1))
		})
		ui.Column().Style(s.Gap(5), s.Dynamic(func() s.Attr {
			if wide() {
				return s.Of(s.Width(0), s.Grow(1))
			}
			return full
		})).Children(body)
	})
}

func preferenceRow(label string, control func()) {
	ui.Row().Style(full, s.Align(s.Center), s.MinHeight(39), s.Gap(10)).Children(func() {
		ui.Text(label).Style(s.Grow(1), s.Width(0), s.TextColor(ink), s.FontSize(14))
		control()
	})
}

// Keep destination rows a single keyboard and pointer target.
func preferenceLink(label string, value func() string, goTo func()) {
	styled(ui.Button("").Label(label).Style(full, quietTool, s.PaddingX(0), s.MinHeight(39), s.Direction(s.Horizontal), s.Gap(7), s.Align(s.Center), s.Radius(3)), "tool", "").OnClick(goTo).Children(func() {
		ui.Text(label).Style(s.Grow(1), s.Width(0), s.FontSize(14))
		if value != nil {
			ui.Text(value).Style(s.MaxWidth(s.Percent(48)), s.MaxLines(1), s.TextColor(quiet), s.FontSize(14)).TooltipTruncated()
		}
		ui.Icon(nextIcon).Style(s.Width(17), s.Height(17), s.TextColor(accent))
	})
}

// Local writes complete in the handler. Account writes restore the last
// confirmed value on failure and rebuild from the server on success.
type savePreference[T comparable] func(next T, restore func())

func bindPreference[T comparable](x *screen, field ui.Element, state *ui.Signal[T], save savePreference[T]) {
	current := state.Peek()
	field.OnChange(func() {
		next := state.Peek()
		if next == current {
			return
		}
		old := current
		restore := func() { current = old; state.Set(old) }
		if x.busy {
			restore()
			return
		}
		current = next
		save(next, restore)
	})
}

func (x *screen) preferenceChoice(label, current string, values []string, name func(string) string, save savePreference[string]) {
	preferenceRow(label, func() {
		v := ui.NewSignal(current)
		field := selectField(v, values, name).Label(label).Style(s.Width(158), s.Radius(3), s.FontSize(14), s.MinHeight(34))
		bindPreference(x, field, v, save)
	})
}

func (x *screen) preferenceSwitch(label string, enabled bool, save savePreference[bool]) ui.Element {
	var field ui.Element
	preferenceRow(label, func() {
		v := ui.NewSignal(enabled)
		field = styled(ui.Switch(v, "").Label(label).Style(s.PaddingY(8)), "check", "")
		bindPreference(x, field, v, save)
	})
	return field
}
