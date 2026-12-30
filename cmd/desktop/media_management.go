package main

import (
	"github.com/aki-colt/lightstack/internal/locale"
	"github.com/aki-colt/lightstack/internal/wire"
	"github.com/egoist/mygo/ui"
	"path"
	"slices"
	"strconv"
	"strings"
)

func (x *screen) byDirectory(at *ui.Signal[string]) {
	current := at.Get()
	parts := map[string]bool{}
	var rows []wire.Item
	for _, item := range x.data.Items {
		if item.Directory == current {
			rows = append(rows, item)
			continue
		}
		sub := item.Directory
		if current != "" {
			var ok bool
			sub, ok = strings.CutPrefix(sub, current+"/")
			if !ok {
				continue
			}
		}
		child, _, _ := strings.Cut(sub, "/")
		if child != "" {
			parts[child] = true
		}
	}
	pathLine("disk.path", func() {
		if current != "" {
			pathAction("path.up", tr("disk.up"), "↑", func() {
				parent := path.Dir(current)
				if parent == "." {
					parent = ""
				}
				at.Set(parent)
			})
		}
		currentPath("/" + displayDirectory(current))
	})
	var folders []string
	for k := range parts {
		folders = append(folders, k)
	}
	slices.Sort(folders)
	if len(rows)+len(folders) == 0 {
		note(tr("editor.noIndexedWorksHere"))
		return
	}
	collectionPages(len(rows)+len(folders), func(i int) {
		if i < len(folders) {
			name := folders[i]
			label := name
			if current == "" {
				label = locale.Builtin(name, "library.main")
			}
			action("crumb", "file.folder", label, func() { at.Set(path.Join(current, name)) }, control("button"))
			return
		}
		x.row(rows[i-len(folders)], nil)
	})
}

func (x *screen) editPanel(it wire.Item, cancel func()) {
	val := func(label, old string) *ui.Signal[string] {
		v := ui.NewSignal(old)
		textField(v).Label(label).Placeholder(label).Style(full)
		return v
	}
	note(tr("editor.allAccountsSeeTheseChangesOriginal"))
	title := val(tr("settings.title"), it.Title)
	author := val(tr("metadata.author"), it.Author)
	alias := val(tr("metadata.alias"), it.Alias)
	y := ""
	if it.Year != 0 {
		y = strconv.Itoa(it.Year)
	}
	year := val(tr("editor.year"), y)
	tags := val(tr("editor.tagsCommaSeparated"), it.Tags)
	summary := val(tr("metadata.summary"), it.Summary)
	problem := ui.NewSignal("")
	ui.Dynamic(func() {
		if msg := problem.Get(); msg != "" {
			note(msg)
		}
	})
	line(func() {
		primary(tr("editor.saveDetails"), func() {
			n, ok := parseYear(year.Peek())
			if !ok || strings.TrimSpace(title.Peek()) == "" {
				problem.Set(tr("editor.enterATitleLeaveYearBlank"))
				return
			}
			x.update(wire.Command{Op: "metadata.set", Item: it.ID, Revision: it.MetadataRevision, Upload: wire.Upload{Title: title.Peek(), Author: author.Peek(), Alias: alias.Peek(), Year: n, Tags: tags.Peek(), Summary: summary.Peek()}})
		})
		button(tr("common.cancel"), cancel)
	})
}

func displayDirectory(dir string) string {
	head, tail, ok := strings.Cut(dir, "/")
	label := locale.Builtin(head, "library.main")
	if ok {
		return label + "/" + tail
	}
	return label
}
