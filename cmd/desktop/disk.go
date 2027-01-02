package main

import (
	"context"
	"fmt"
	"path"
	"slices"
	"strings"

	"github.com/aki-colt/lightstack/internal/wire"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type diskPanel struct {
	*screen
	branches     map[string]*wire.DiskView
	view         *ui.Signal[*wire.DiskView]
	notice, mode *ui.Signal[string]
	selected     *ui.Signal[string]
	history      []string
	pick         func(string)
}

func (x *screen) diskPanel(pick func(string)) *diskPanel {
	return &diskPanel{screen: x, branches: map[string]*wire.DiskView{}, view: ui.NewSignal(&wire.DiskView{}), notice: ui.NewSignal(""), mode: ui.NewSignal(""), pick: pick, selected: ui.NewSignal("")}
}
func (p *diskPanel) request(c wire.Command, done func(wire.Reply)) {
	c.Revision = p.data.FolderRevision
	p.notice.Set(tr("disk.loadingFolder"))
	p.withFeedback(func() (wire.Reply, error) { return p.api.Run(context.Background(), c) }, func(r wire.Reply) {
		p.notice.Set("")
		p.mode.Set("")
		done(r)
	}, func(e error) {
		p.notice.Set(tr("disk.checkPermissionsAndNameConflictsOr") + e.Error())
	})
}
func diskParent(roots []string, dir string) string {
	up := path.Dir(dir)
	if slices.ContainsFunc(roots, func(r string) bool { return up == r || strings.HasPrefix(up, r+"/") }) {
		return up
	}
	return ""
}

func (p *diskPanel) clear() {
	p.selected.Set("")
	p.mode.Set("")
}

func (p *diskPanel) open(dir string) { p.navigate(dir, false) }

func (p *diskPanel) navigate(dir string, back bool) {
	if p.busy {
		return
	}
	old := p.view.Peek().Path
	show := func(v *wire.DiskView) {
		if back {
			p.history = p.history[:len(p.history)-1]
		} else if old != dir {
			p.history = append(p.history, old)
		}
		p.clear()
		p.notice.Set("")
		if v.Path != "" {
			p.branches[v.Path] = v
		}
		p.view.Set(v)
	}
	if dir == "" {
		show(&wire.DiskView{})
		return
	}
	p.request(wire.Command{Op: "disk.list", DirectoriesOnly: p.pick != nil, FolderPath: dir}, func(r wire.Reply) {
		if r.Disk != nil {
			show(r.Disk)
		}
	})
}

func (p *diskPanel) pathBar(dir string) {
	styled(ui.Row().Style(full, s.Align(s.Center), s.Wrap(true), s.Padding(6), s.Gap(3)), "path", "disk.path").Children(func() {
		if len(p.history) > 0 {
			pathAction("path.back", tr("common.back"), "←", func() { p.navigate(p.history[len(p.history)-1], true) })
		}
		if dir != "" {
			pathAction("path.up", tr("disk.up"), "↑", func() { p.open(diskParent(p.data.DiskRoots, dir)) })
		}
		var trail []string
		for d := dir; d != ""; d = diskParent(p.data.DiskRoots, d) {
			trail = append(trail, d)
		}
		slices.Reverse(trail)
		if dir == "" {
			styled(ui.Text(tr("disk.storage")).Style(s.FontSize(14), s.TextColor(quiet)), "current", "")
			return
		}
		subTool("crumb", tr("disk.storage"), func() { p.open("") }, s.TextColor(quiet))
		for _, target := range trail {
			separator()
			label := path.Base(target)
			if slices.Contains(p.data.DiskRoots, target) {
				label = target
			}
			if target == dir {
				styled(ui.Text(label).Style(s.TextColor(ink), s.FontSize(15), s.MaxLines(2)), "current", "")
				continue
			}
			subTool("crumb", label, func() { p.open(target) })
		}
	})
}

func (p *diskPanel) render() {
	if p.pick != nil {
		note(tr("disk.chooseDestination"))
	}
	p.renderContents(true)
}

func (p *diskPanel) renderContents(showRoot bool) {
	panel := ui.Column().Style(full, s.Background(surface))
	size := panel.Size()
	wide := ui.NewMemo(func() bool { return size.Get().Width >= 875 })
	compact := ui.NewMemo(func() bool { return size.Get().Width < 650 })
	panel.Children(func() {
		ui.Dynamic(func() {
			if msg := p.notice.Get(); msg != "" {
				note(msg)
			}
		})
		ui.Dynamic(func() {
			v := p.view.Get()
			if showRoot || v.Path != "" {
				p.pathBar(v.Path)
				rule()
			}
			if v.Path == "" {
				for _, root := range p.data.DiskRoots {
					styled(ui.Row().Style(full, s.PaddingX(14), s.PaddingY(4), s.Align(s.Center), s.Gap(8), s.Hover(s.Background(wash))), "row", "").OnClick(func() { p.open(root) }).Children(func() {
						fileGlyph(true)
						tool(root, func() { p.open(root) }).Style(s.FontSize(16))
						ui.Box().Style(s.Grow(1))
						separator()
					})
				}
				return
			}
			items := v.Entries
			if p.pick != nil {
				items = slices.DeleteFunc(slices.Clone(items), func(e wire.DiskEntry) bool { return !e.Directory })
			}
			body := func() {
				p.commands(v.Path, items)
				ui.Dynamic(func() {
					small := compact.Get()
					if !small && p.pick == nil {
						columns()
					}
					if len(items) == 0 {
						if p.pick != nil {
							note(tr("disk.noSubfoldersYouCanSelectThis"))
						} else {
							note(tr("disk.emptyFolder"))
						}
					}
					collectionPages(len(items), func(i int) { p.entry(v.Path, items[i], small) })
					if p.pick == nil {
						ui.Box().Style(full, s.Height(52)).OnClick(p.clear)
						rule()
						ui.Row().Style(full, s.Padding(12), s.Gap(14)).OnClick(p.clear).Children(func() {
							note(fmt.Sprintf(tr("disk.itemsD"), len(items)))
							if !small {
								if p.data.CanManageFolders {
									note(tr("disk.doubleClickToOpenDragTo"))
								} else {
									note(tr("disk.doubleClickToOpenRightClick"))
								}
							}
						})
					}
				})
			}
			ui.Dynamic(func() {
				if wide.Get() && p.pick == nil {
					p.split(v, body)
				} else {
					body()
				}
			})
		})
	})
}
