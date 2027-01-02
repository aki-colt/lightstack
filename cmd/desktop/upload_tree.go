package main

import (
	"fmt"
	"slices"

	"github.com/aki-colt/lightstack/cmd/desktop/internal/shelf"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// A shortcut and its original share one check, but expand independently.
type uploadTree struct {
	index    shelf.Index
	selected *ui.Signal[[]string]
	checks   map[string]*ui.Signal[bool]
}

func (x *screen) uploadCollections(selected *ui.Signal[[]string]) {
	g := x.shelfIndex()
	if len(g.IDs()) == 0 {
		return
	}
	tree := uploadTree{index: g, selected: selected, checks: make(map[string]*ui.Signal[bool], len(g.IDs()))}
	roots := slices.Clone(g.Children(""))
	for _, id := range g.IDs() {
		tree.checks[id] = ui.NewSignal(slices.Contains(selected.Peek(), id))
		// Older snapshots did not include root links.
		if len(g.Folder(id).Parents) == 0 {
			roots = append(roots, id)
		}
	}
	ui.Column().Style(full, s.Gap(6)).Children(func() {
		ui.Text(func() string {
			n := len(selected.Get())
			if n == 0 {
				return tr("collections.chooseACollection")
			}
			return fmt.Sprintf(tr("upload.collectionsSelected"), n)
		}).Style(s.FontSize(14), s.TextColor(quiet))
		ui.ScrollView().Style(full, s.MaxHeight(230), s.NoShrink(true)).Children(func() {
			for _, id := range roots {
				tree.branch(id, nil)
			}
		})
	})
}

func (t *uploadTree) branch(id string, ancestors []string) {
	if slices.Contains(ancestors, id) {
		return
	}
	name := t.index.CardName(id)
	checked := t.checks[id]
	children := t.index.Children(id)
	open := ui.NewSignal(false)
	styled(ui.Row().Style(full, s.Align(s.Center), s.PaddingLeft(min(len(ancestors), 6)*16), s.Gap(4), s.Hover(s.Background(wash))), "row", "").Children(func() {
		if len(children) > 0 {
			uploadBranchToggle(open, name)
		} else {
			ui.Box().Style(s.Width(32))
		}
		checkField(checked, "").Label(name).Style(s.Grow(1), s.Width(0), s.MinHeight(36), s.PaddingY(6)).OnChange(func() {
			ids := slices.Clone(t.selected.Peek())
			if checked.Peek() {
				ids = append(ids, id)
			} else {
				ids = slices.DeleteFunc(ids, func(v string) bool { return v == id })
			}
			t.selected.Set(ids)
		}).Children(func() {
			ui.Text(name).Style(s.Width(0), s.Grow(1), s.MaxLines(2), s.FontSize(14), s.TextColor(ink)).TooltipTruncated()
		})
	})
	if len(children) > 0 {
		ui.Dynamic(func() {
			if open.Get() {
				trail := append(slices.Clone(ancestors), id)
				for _, child := range children {
					t.branch(child, trail)
				}
			}
		})
	}
}

func uploadBranchToggle(open *ui.Signal[bool], name string) {
	toggle := ui.Button("").Label(tr("disk.expandOrCollapse") + name).Expanded(open)
	toggle.Style(quietTool, s.Width(32), s.Height(36), s.Align(s.Center), s.Justify(s.Center))
	styled(toggle, "tool", "").OnClick(func() { open.Set(!open.Peek()) }).Children(func() {
		ui.Text(func() string {
			if open.Get() {
				return "⌄"
			}
			return "›"
		}).Style(s.FontSize(18), s.TextColor(accent))
	})
}
