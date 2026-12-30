package main

import (
	"strings"

	"github.com/aki-colt/lightstack/cmd/desktop/internal/skin"
	"github.com/aki-colt/lightstack/internal/addons"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func control(role addons.Role) s.Attr { return skin.Control(role) }

func (x *screen) scopedSkin() skin.Resolver {
	page := x.page.Get()
	if page == "folders" {
		page = "scan"
	} else if page == "library" && x.activeTab != nil {
		switch t := x.activeTab.Get(); t {
		case discoveryTab:
			page = "discovery"
		case "":
			page = "library"
		default:
			page = strings.TrimPrefix(t, "nav.")
		}
	}
	return x.currentSkin().Scope(page)
}

func styled(el ui.Element, role addons.Role, id string) ui.Element { return skin.Attach(el, role, id) }

func pathLine(id string, body func()) {
	styled(ui.Row().Style(full, s.Align(s.Center), s.Wrap(true), s.Gap(10)), "path", id).Children(body)
}

func currentPath(label string) {
	styled(ui.Text(label).Style(s.FontSize(14), s.TextColor(quiet)), "current", "")
}

func textField(v *ui.Signal[string]) *ui.TextInputElement {
	el := ui.TextInput(v)
	styled(el.Element, "input", "")
	return el
}
func textArea(v *ui.Signal[string]) *ui.TextAreaElement {
	el := ui.TextArea(v)
	styled(el.Element, "input", "")
	return el
}
func selectField[V ui.ListValue[string]](selected *ui.Signal[string], options V, name func(string) string) ui.Element {
	return styled(ui.SelectNamed(selected, options, name), "select", "")
}
func checkField(v *ui.Signal[bool], label string) ui.Element {
	return styled(ui.Checkbox(v, label), "check", "")
}

func searchInput(id string, q *ui.Signal[string], placeholder, label string, submit func(), attrs ...s.Attr) {
	ui.Row().Style(s.Align(s.Center), s.Gap(7)).Style(attrs...).Children(func() {
		input := ui.TextInput(q)
		input.Placeholder(placeholder).Label(label)
		if submit != nil {
			input.OnSubmit(submit)
		}
		field := styled(input.Style(s.Grow(1), s.Width(0), control("input")), "search", id)
		skin.FieldIcon(field, "search", id)
	})
}

var (
	buttonBase = s.Of(s.Radius(3), s.FontSize(14), s.PaddingX(14), s.PaddingY(9))
	emphasis   = s.Of(s.Background(accent), s.TextColor(s.Palette.AccentText), s.Hover(s.Background(s.Palette.AccentHover)), s.Pressed(s.Background(s.Palette.AccentPressed)))
	quietTool  = s.Of(s.Background(s.Transparent), s.TextColor(ink), s.BorderWidth(0), s.PaddingX(8), s.PaddingY(8), s.Hover(s.Background(wash)))
)

func button(label string, fn func()) ui.Element {
	return command("", "button", "", label, fn, s.Attr{})
}
func primary(label string, fn func()) {
	command("", "primary", "", label, fn, emphasis)
}
func tool(label string, fn func()) ui.Element {
	return command("", "tool", "", label, fn, quietTool)
}

func subTool(role addons.Role, label string, fn func(), attrs ...s.Attr) ui.Element {
	return command("", role, "", label, fn, s.Of(quietTool, control("tool"), s.Of(attrs...)))
}

func action(role addons.Role, key addons.Slot, label string, fn func(), base s.Attr) ui.Element {
	return command("", role, key, label, fn, base)
}
func command(id string, role addons.Role, key addons.Slot, label string, fn func(), base s.Attr) ui.Element {
	el := ui.Button("").Label(label).Style(buttonBase, base, s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(6))
	return styled(el, role, id).OnClick(fn).Children(func() {
		skin.Part(role, id, key, 18, nil)
		ui.Text(label).Style(s.NoWrap(true), s.MaxLines(1))
	})
}
func uploadAction(id, label string, fn func()) {
	command(id, "upload", "action.upload", label, fn, emphasis)
}
func navCommand(id string, fn func(), attrs ...s.Attr) {
	command(id, "tool", "", tr(id), fn, s.Of(quietTool, s.Of(attrs...)))
}
func menuTrigger(label string) ui.Element {
	return styled(ui.Button("").Label(label).Style(s.Background(s.Transparent), s.BorderWidth(0), s.FontSize(17), s.Padding(10), s.Hover(s.Background(wash))), "menu", "").Children(func() {
		skin.Icon("menu", "action.menu", 18, func() { ui.Text("···") })
	})
}
func separator() {
	skin.Icon("separator", "path.separator", 15, func() { styled(ui.Text("›").Style(s.FontSize(14), s.TextColor(quiet)), "separator", "") })
}
func pathAction(key addons.Slot, label, mark string, fn func()) {
	styled(ui.Button("").Label(label).Style(buttonBase, quietTool, s.FontSize(19)), "crumb", "").OnClick(fn).Children(func() {
		skin.Icon("crumb", key, 18, func() { ui.Text(mark) })
	})
}
