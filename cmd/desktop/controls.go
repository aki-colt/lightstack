package main

import (
	"github.com/aki-colt/lightstack/cmd/desktop/internal/skin"
	"github.com/aki-colt/lightstack/internal/addons"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func control(role addons.Role) s.Attr { return skin.Control(role) }

func pathLine(body func()) {
	ui.Row().Style(full, s.Align(s.Center), s.Wrap(true), s.Gap(10), control("path")).Children(body)
}

func currentPath(label string) {
	ui.Text(label).Style(s.FontSize(14), s.TextColor(quiet), control("current"))
}

func textField(v *ui.Signal[string]) *ui.TextInputElement {
	el := ui.TextInput(v)
	el.Style(control("input"))
	return el
}
func textArea(v *ui.Signal[string]) *ui.TextAreaElement {
	el := ui.TextArea(v)
	el.Style(control("input"))
	return el
}
func selectField[V ui.ListValue[string]](selected *ui.Signal[string], options V, name func(string) string) ui.Element {
	return ui.SelectNamed(selected, options, name).Style(control("select"))
}
func checkField(v *ui.Signal[bool], label string) ui.Element {
	return ui.Checkbox(v, label).Style(control("check"))
}

func searchInput(q *ui.Signal[string], placeholder, label string, submit func(), attrs ...s.Attr) {
	ui.Row().Style(s.Align(s.Center), s.Gap(7)).Style(attrs...).Children(func() {
		input := ui.TextInput(q)
		input.Placeholder(placeholder).Label(label)
		if submit != nil {
			input.OnSubmit(submit)
		}
		field := input.Style(s.Grow(1), s.Width(0), control("input"), control("search"))
		skin.FieldIcon(field, "search")
	})
}

var (
	buttonBase = s.Of(s.Radius(3), s.FontSize(14), s.PaddingX(14), s.PaddingY(9))
	emphasis   = s.Of(s.Background(accent), s.TextColor(s.Palette.AccentText), s.Hover(s.Background(s.Palette.AccentHover)), s.Pressed(s.Background(s.Palette.AccentPressed)))
	quietTool  = s.Of(s.Background(s.Transparent), s.TextColor(ink), s.BorderWidth(0), s.PaddingX(8), s.PaddingY(8), s.Hover(s.Background(wash)))
)

func button(label string, fn func()) ui.Element {
	return ui.Button(label).Style(buttonBase, control("button")).OnClick(fn)
}
func primary(label string, fn func()) {
	ui.Button(label).Style(buttonBase, emphasis, control("primary")).OnClick(fn)
}
func tool(label string, fn func()) ui.Element {
	return ui.Button(label).Style(buttonBase, quietTool, control("tool")).OnClick(fn)
}

func action(role addons.Role, key addons.Slot, label string, fn func(), base s.Attr) ui.Element {
	return ui.Button("").Label(label).Style(buttonBase, base, s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(6), control(role)).OnClick(fn).Children(func() {
		skin.Icon(role, key, 18, nil)
		ui.Text(label).Style(s.NoWrap(true), s.MaxLines(1))
	})
}
func uploadAction(label string, fn func()) { action("upload", "action.upload", label, fn, emphasis) }
func menuTrigger(label string) ui.Element {
	return ui.Button("").Label(label).Style(s.Background(s.Transparent), s.BorderWidth(0), s.FontSize(17), s.Padding(10), s.Hover(s.Background(wash)), control("menu")).Children(func() {
		skin.Icon("menu", "action.menu", 18, func() { ui.Text("···") })
	})
}
func separator() {
	skin.Icon("separator", "path.separator", 15, func() { ui.Text("›").Style(s.FontSize(14), s.TextColor(quiet), control("separator")) })
}
func pathAction(key addons.Slot, label, mark string, fn func()) {
	ui.Button("").Label(label).Style(buttonBase, quietTool, s.FontSize(19), control("crumb")).OnClick(fn).Children(func() {
		skin.Icon("crumb", key, 18, func() { ui.Text(mark) })
	})
}
