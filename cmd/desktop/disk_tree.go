package main

import (
	"github.com/aki-colt/lightstack/internal/wire"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"path"
	"strings"
)

type diskDrag struct {
	dir   string
	entry wire.DiskEntry
}

func (d diskDrag) destination(target string) string {
	src := path.Join(d.dir, d.entry.Name)
	if target == "" || target == d.dir || target == src || strings.HasPrefix(target, src+"/") {
		return ""
	}
	return path.Join(target, d.entry.Name)
}

var selectedWash = s.RGBA(45, 161, 151, .18)
var dropWash = s.RGBA(45, 161, 151, .34)

func (p *diskPanel) target(el ui.Element, dir string, over *ui.Signal[bool]) {
	if p.pick != nil || !p.data.CanManageFolders {
		return
	}
	el.OnDragOver(func(d diskDrag, in bool) { over.Set(in && d.destination(dir) != "") })
	el.OnDrop(func(d diskDrag, _ ui.Point) {
		if to := d.destination(dir); to != "" {
			p.move(d.dir, d.entry, to)
		} else {
			p.notice.Set(tr("disk.chooseADifferentDestination"))
		}
	})
}

func (p *diskPanel) split(v *wire.DiskView, body func()) {
	ui.Row().Style(full, s.Align(s.Start)).Children(func() {
		ui.Column().Style(s.Width(205), s.Padding(8), s.Background(s.RGBA(100, 132, 144, .06))).Children(func() {
			for _, root := range p.data.DiskRoots {
				p.branch(v.Path, root, root, 0)
			}
		})
		ui.Column().Style(s.Width(0), s.Grow(1)).Children(body)
	})
}

func (p *diskPanel) branch(current, dir, label string, depth int) {
	over := ui.NewSignal(false)
	expanded := ui.NewSignal(p.branches[dir] != nil)
	toggle := func() {
		if expanded.Peek() {
			delete(p.branches, dir)
			expanded.Set(false)
			return
		}
		if p.busy {
			return
		}
		p.request(wire.Command{Op: "disk.list", FolderPath: dir, DirectoriesOnly: true}, func(r wire.Reply) {
			if r.Disk != nil {
				p.branches[dir] = r.Disk
				expanded.Set(true)
			}
		})
	}
	node := styled(ui.Row().Style(full, s.Align(s.Center), s.Gap(4), s.PaddingLeft(min(depth, 5)*12), s.Background(func() s.Color {
		if over.Get() {
			return dropWash
		}
		if current == dir {
			return selectedWash
		}
		return s.Transparent
	})), "row", "")
	p.target(node, dir, over)
	node.Children(func() {
		ui.Dynamic(func() {
			mark := "›"
			if expanded.Get() {
				mark = "⌄"
			}
			tool(mark, toggle).Label(tr("disk.expandOrCollapse")+label).Style(s.FontSize(17), s.Width(26))
		})
		ui.Row().Style(s.Width(0), s.Grow(1), s.Gap(7), s.PaddingY(8), s.Align(s.Center), s.Hover(s.Background(wash))).Focusable().OnClick(func() { p.open(dir) }).Children(func() {
			fileGlyph(true)
			ui.Text(label).Style(s.FontSize(14), s.Width(0), s.Grow(1), s.TextColor(ink), s.MaxLines(1)).TooltipTruncated()
		})
	})
	ui.Dynamic(func() {
		if !expanded.Get() {
			return
		}
		listing := p.branches[dir]
		if listing == nil {
			return
		}
		var children []string
		for _, e := range listing.Entries {
			if e.Directory {
				children = append(children, e.Name)
			}
		}
		if len(children) == 0 {
			ui.Text(tr("disk.noSubfolders")).Style(s.PaddingLeft(34), s.FontSize(12), s.TextColor(quiet))
		}
		collectionPages(len(children), func(i int) {
			name := children[i]
			p.branch(current, path.Join(dir, name), name, depth+1)
		})
	})
}
