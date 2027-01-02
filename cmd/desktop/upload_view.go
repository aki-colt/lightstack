package main

import (
	"fmt"
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var mediaStack = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="144" height="82" viewBox="0 0 144 82">
<path d="M7 29L52 17L64 62L19 74Z" fill="#b0dbd5"/>
<path d="M20 63L26 48L34 54L40 42L52 54Z" fill="#357e80"/><path d="M21 38a4 4 0 1 0 8 0a4 4 0 1 0 -8 0" fill="#fff"/>
<path d="M92 17L137 29L125 74L80 62Z" fill="#95c4ce"/>
<path d="M108 52L112 35L126 36L122 53M112 40L125 41" fill="none" stroke="#245567" stroke-width="3"/>
<path d="M99 51a5 4 0 1 0 10 0a5 4 0 1 0 -10 0M113 53a5 4 0 1 0 10 0a5 4 0 1 0 -10 0" fill="#245567"/>
<path d="M44 6H100V65H44Z" fill="#126665"/>
<path d="M66 24L84 35L66 46Z" fill="#fff"/>
<path d="M48 11H53M56 11H61M64 11H69M72 11H77M80 11H85M88 11H93M48 60H53M56 60H61M64 60H69M72 60H77M80 60H85M88 60H93" stroke="#8dcac2" stroke-width="3"/>
</svg>`))

func (x *screen) uploadSource(choose func(bool)) {
	heading := tr("upload.fromDevice")
	if canDropMedia {
		heading = tr("upload.dragHere")
	}
	ui.Column().Style(full, s.Align(s.Center), s.PaddingY(32), s.Gap(14)).Children(func() {
		ui.Image(mediaStack).Fit(ui.Contain).Style(s.Width(144), s.Height(82))
		ui.Text(heading).Role(ui.RoleHeading).Level(2).Style(x.styles().Title(false), s.FontSize(21), s.TextColor(ink))
		ui.Text(tr("upload.chooseVideoAudioImagesTxtEpub")).Style(s.FontSize(14), s.TextColor(quiet), s.TextAlign(s.Center))
		ui.Row().Style(full, s.Wrap(true), s.Justify(s.Center), s.PaddingY(10), s.Gap(12)).Children(func() {
			uploadAction("upload.choose", tr("upload.chooseFiles"), func() { choose(false) })
			if x.batchAllowed() {
				action("button", "file.folder", tr("upload.batchUpload"), func() { choose(true) }, s.Attr{})
			}
		})
		if x.batchAllowed() {
			ui.Text(tr("upload.batchHint")).Style(s.FontSize(14), s.TextColor(quiet), s.TextAlign(s.Center))
		}
		ui.Text(tr("upload.nextStep")).Style(s.FontSize(14), s.TextColor(quiet), s.TextAlign(s.Center))
	})
}

func uploadLabel(label string) {
	ui.Text(label).Role(ui.RoleHeading).Level(2).Style(s.TextColor(ink), s.FontSize(16), s.FontWeight(s.Weight(600)), s.Grow(1), s.Shrink(1))
}

func uploadSummary(files []chosenFile, change func()) {
	label := tr("upload.selected")
	if len(files) > 1 {
		label = fmt.Sprintf(tr("upload.count"), len(files))
	}
	ui.Row().Style(full, s.Align(s.Center), s.Gap(8)).Children(func() {
		uploadLabel(label)
		subTool("tool", tr("upload.changeFiles"), change, s.TextColor(accent))
	})
	expanded := ui.NewSignal(false)
	ui.Column().Style(full, s.Gap(6)).Children(func() {
		ui.Dynamic(func() {
			row := func(i int) {
				f := files[i]
				name := f.name
				if f.relative != "" {
					name = f.relative + "/" + name
				}
				ui.Row().Style(full, s.Align(s.Center), s.Gap(9)).Children(func() {
					fileGlyph(false)
					ui.Text(name).Style(s.Width(0), s.Grow(1), s.MaxLines(2), s.FontSize(15), s.TextColor(ink)).TooltipTruncated()
				})
			}
			if len(files) <= 3 {
				for i := range files {
					row(i)
				}
				return
			}
			if expanded.Get() {
				line(func() { tool(tr("upload.collapse"), func() { expanded.Set(false) }) })
				collectionPages(len(files), row)
			} else {
				for i := range 3 {
					row(i)
				}
				line(func() { tool(tr("upload.viewAll"), func() { expanded.Set(true) }) })
			}
		})
	})
}

func (x *screen) uploadDestination(directory bool, pick func(string)) {
	label := tr("upload.localTarget")
	if x.remote != nil {
		label = tr("upload.serverTarget")
	}
	uploadLabel(label)
	if len(x.data.DiskRoots) > 0 {
		x.diskPanel(pick).renderContents(false)
	}
	if !directory {
		for _, dir := range x.data.Destinations {
			if !slices.Contains(x.data.DiskRoots, dir) {
				line(func() { action("crumb", "file.folder", dir, func() { pick(dir) }, control("button")) })
			}
		}
	}
}

func uploadLocation(dir string, change func()) {
	pathLine("upload.path", func() {
		fileGlyph(true)
		ui.Column().Style(s.Width(0), s.Grow(1), s.Gap(4)).Children(func() {
			currentPath(tr("upload.location"))
			ui.Text("/"+dir).Style(full, s.TextColor(ink), s.FontSize(16), s.MaxLines(3)).TooltipTruncated()
		})
		subTool("tool", tr("scan.changeFolder"), change, s.TextColor(accent))
	})
}

func uploadField(label string, body func()) {
	ui.Column().Style(full, s.Gap(6)).Children(func() { note(label); body() })
}

func disclosure(label string, expanded bool, toggle func()) {
	mark := "›"
	if expanded {
		mark = "⌄"
	}
	styled(ui.Button("").Label(label).Style(quietTool, s.PaddingX(0), s.Direction(s.Horizontal), s.Gap(10), s.Align(s.Center), s.AlignSelf(s.Start)), "tool", "").OnClick(toggle).Children(func() {
		ui.Text(mark).Style(s.TextColor(accent), s.FontSize(18))
		ui.Text(label).Style(s.FontSize(15), s.Shrink(1))
	})
}
