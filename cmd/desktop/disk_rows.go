package main

import (
	"fmt"
	"github.com/aki-colt/lightstack/cmd/desktop/internal/skin"
	"github.com/aki-colt/lightstack/internal/addons"
	"github.com/aki-colt/lightstack/internal/wire"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"path"
	"strings"
	"time"
)

var folderMark = ui.MustParseSVG([]byte(`<svg width="24" height="24" viewBox="0 0 24 24"><path fill="#357e80" d="M2 4H9L12 7H22V20H2Z"/><path fill="#66b6b0" d="M2 9H22V20H2Z"/></svg>`))
var fileMark = ui.MustParseSVG([]byte(`<svg width="24" height="24" viewBox="0 0 24 24"><path fill="none" stroke="#799499" stroke-width="1.5" d="M5 2H14L19 7V22H5ZM14 2V7H19M8 12H16M8 16H14"/></svg>`))

func fileGlyph(folder bool) {
	mark, key := fileMark, addons.Slot("file.document")
	if folder {
		mark, key = folderMark, "file.folder"
	}
	color := quiet
	if folder {
		color = accent
	}
	skin.Icon("row", key, 22, func() { ui.Icon(mark).Style(s.TextColor(color), s.Width(22), s.Height(22)) })
}

func diskSize(n int64) string {
	if n < 1024 {
		return fmt.Sprintf("%d B", n)
	}
	v := float64(n)
	for _, unit := range []string{"KB", "MB", "GB", "TB", "PB", "EB"} {
		v /= 1024
		if v < 1024 {
			return fmt.Sprintf("%.1f %s", v, unit)
		}
	}
	return "—"
}

func diskType(e wire.DiskEntry) string {
	if e.Directory {
		return tr("disk.folder")
	}
	ext := strings.TrimPrefix(path.Ext(e.Name), ".")
	if ext == "" {
		return tr("disk.file")
	}
	return strings.ToUpper(ext)
}

func cells(kind, size, modified string) {
	for i, v := range []string{kind, size, modified} {
		ui.Text(v).Style(s.Width([]int{92, 100, 158}[i]), s.TextColor(quiet), s.FontSize(13), s.MaxLines(1))
	}
}

func columns() {
	ui.Row().Style(full, s.PaddingX(14), s.PaddingY(10), s.Background(wash), s.Gap(10)).Children(func() {
		ui.Text(tr("disk.name")).Style(s.Grow(1), s.FontSize(13), s.TextColor(quiet))
		cells(tr("disk.type"), tr("disk.size"), tr("disk.modified"))
	})
}

func (p *diskPanel) entry(dir string, e wire.DiskEntry, small bool) {
	selected := func() bool { return p.selected.Get() == e.Name }
	selectRow := func() {
		if !selected() {
			p.mode.Set("")
			p.notice.Set("")
			p.selected.Set(e.Name)
		}
	}
	activate := func() { p.activate(dir, e) }
	menu := func(m *ui.Menu) {
		selectRow()
		p.actions(dir, e, func(label string, fn func()) { m.Item(label).OnClick(fn) })
	}
	ui.Dynamic(func() {
		if p.mode.Get() == "rename/"+e.Name {
			p.nameForm(e.Name, tr("disk.rename"), e.Directory, func(name string) { p.move(dir, e, dir+"/"+name) })
			return
		}
		var clicks int
		var touch bool
		over := ui.NewSignal(false)
		row := ui.Row().Style(full, s.PaddingX(14), s.PaddingY(9), s.Align(s.Center), s.Gap(10), control("row"),
			s.Background(func() s.Color {
				if over.Get() {
					return dropWash
				}
				if selected() {
					return s.RGBA(45, 161, 151, .21)
				}
				return s.Transparent
			}))
		row.Focusable().Label(e.Name).OnPointer(func(ev ui.PointerEvent) {
			if ev.Kind == ui.PointerPress {
				clicks = ev.Clicks
				touch = ev.Pointer == ui.PointerTouch
			}
		}).OnClick(func() {
			if p.pick != nil || small || touch || (clicks >= 2 && selected()) {
				activate()
				return
			}
			row.Focus()
			selectRow()
		}).OnKey(func(k ui.KeyEvent) bool {
			switch k.Key {
			case ui.KeyEscape:
				p.clear()
			case ui.KeyEnter:
				activate()
			case ui.KeyF2:
				if p.pick != nil || !p.data.CanManageFolders {
					return false
				}
				selectRow()
				p.mode.Set("rename/" + e.Name)
			default:
				return false
			}
			return true
		})
		if p.pick == nil {
			row.PopoverMenu(menu)
			if p.data.CanManageFolders && !small {
				row.Drag(diskDrag{dir: dir, entry: e})
				if e.Directory {
					p.target(row, path.Join(dir, e.Name), over)
				}
			}
		}
		row.Children(func() {
			fileGlyph(e.Directory)
			kind, size, modified := diskType(e), "—", "—"
			if !e.Directory {
				size = diskSize(e.Size)
			}
			if e.Modified > 0 {
				modified = time.Unix(e.Modified, 0).Format("2006-01-02  15:04")
			}
			ui.Column().Style(s.Grow(1), s.Width(0), s.Gap(4)).Children(func() {
				ui.Text(e.Name).Style(full, s.TextColor(ink), s.FontSize(15), s.MaxLines(1)).TooltipTruncated()
				if small && p.pick == nil {
					sub := kind + "   ·   " + modified
					if !e.Directory {
						sub = size + "   ·   " + modified
					}
					ui.Text(sub).Style(s.TextColor(quiet), s.FontSize(12), s.MaxLines(1))
				}
			})
			if p.pick != nil {
				note("›")
			} else if small {
				menuTrigger(tr("disk.more")).PopoverMenuButton(menu)
			} else {
				cells(kind, size, modified)
			}
		})
		p.details(dir, e)
	})
	rule()
}
