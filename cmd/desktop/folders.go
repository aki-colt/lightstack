package main

import (
	"context"
	"errors"
	"fmt"
	"path"
	"time"

	"github.com/aki-colt/lightstack/internal/client"
	"github.com/aki-colt/lightstack/internal/wire"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type folderPanel struct {
	*screen
	view     *ui.Signal[*wire.FolderView]
	message  *ui.Signal[string]
	storage  *ui.Signal[bool]
	browsing bool
	original string
}

func (x *screen) folders() {
	p := &folderPanel{screen: x, view: ui.NewSignal[*wire.FolderView](nil), message: ui.NewSignal(""), storage: ui.NewSignal(false)}
	line(func() {
		button(tr("scan.backToSettings"), x.refresh)
		x.heading(tr("scan.scanAndStorage"))
		ui.Box().Style(s.Grow(1))
		button(tr("scan.refreshFolders"), p.load)
	})
	ui.Dynamic(func() {
		if text := p.message.Get(); text != "" {
			note(text)
		}
	})
	ui.Dynamic(func() {
		view := p.view.Get()
		if view == nil {
			return
		}
		if p.browsing {
			p.picker(*view)
		} else {
			p.overview(*view)
		}
	})
	ui.OnCleanup(x.context.After(time.Millisecond, p.load))
}

func (p *folderPanel) load() {
	p.request(wire.Command{Op: "folders.list"}, false)
}

func (p *folderPanel) request(cmd wire.Command, browse bool) {
	if p.busy {
		return
	}
	write := cmd.Op == "folders.set"
	if cmd.Op == "folders.scan" {
		p.message.Set(tr("scan.rescanningLibrary"))
	} else if write {
		p.message.Set(tr("scan.updatingFoldersAndScanningLargeLibraries"))
	} else {
		p.message.Set(tr("disk.loadingFolder"))
	}
	p.withFeedback(func() (wire.Reply, error) {
		r, err := p.api.Run(context.Background(), cmd)
		if err == nil && r.Folders == nil {
			return wire.Reply{}, errors.New("missing folder settings")
		}
		return r, err
	}, func(r wire.Reply) {
		p.message.Set("")
		if browse && p.view.Peek().Revision != r.Folders.Revision {
			browse = false
			p.message.Set(tr("scan.folderChangedElsewhereChooseItAgain"))
		}
		p.browsing = browse
		p.view.Set(r.Folders)
		if write || cmd.Op == "folders.scan" {
			if write {
				p.message.Set(tr("scan.folderSettingsSaved"))
			} else {
				p.message.Set(tr("scan.scanComplete"))
			}
			p.send(wire.Command{Op: "library"}, func(data wire.Reply) {
				if !data.CanManageFolders {
					p.showLibrary(data)
					return
				}
				p.syncLibrary(data)
			})
		}
	}, func(err error) {
		switch {
		case cmd.Op == "folders.scan":
			p.message.Set(tr("scan.canTScanNowCheckThe"))
		case cmd.Op == "folders.mkdir":
			p.message.Set(tr("scan.canTCreateFolderCheckThe"))
		case errors.Is(err, client.ErrConflict):
			p.message.Set(tr("scan.folderSettingsChangedRefreshAndRetry"))
		case write:
			p.message.Set(tr("scan.updateUnconfirmedRefreshAndCheckPermissions"))
		default:
			p.message.Set(tr("scan.canTReadFolderCheckPermissions"))
		}
	})
}

func (p *folderPanel) enter(name string) {
	p.request(wire.Command{Op: "folders.list", FolderPath: name}, true)
}

func (p *folderPanel) choose(root wire.ScanRoot) {
	if p.busy {
		return
	}
	p.original = root.Path
	p.storage.Set(root.Storage)
	p.enter("")
}

func (p *folderPanel) save(v wire.FolderView, edit folderEdit) {
	if p.busy {
		return
	}
	cmd, err := edit.command(v)
	if err != nil {
		p.message.Set(err.Error())
		return
	}
	if p.browsing {
		cmd.FolderPath = edit.after
	}
	p.request(cmd, false)
}

func (p *folderPanel) overview(v wire.FolderView) {
	line(func() {
		if v.Scanning {
			note(tr("scan.scanningRefreshLater"))
		} else {
			button(tr("scan.scanNow"), func() { p.request(wire.Command{Op: "folders.scan"}, false) })
		}
		ui.Box().Style(s.Grow(1))
		primary(tr("scan.addScanFolder"), func() { p.choose(wire.ScanRoot{}) })
	})
	note(tr("scan.allAccountsSeeTheseFoldersPrimary"))
	if v.Watching {
		interval := v.ScanIntervalSeconds
		if interval > 0 {
			label := fmt.Sprintf(tr("scan.dS"), interval)
			if interval%60 == 0 {
				label = fmt.Sprintf(tr("scan.dMin"), interval/60)
			}
			note(tr("scan.checksForChangesAutomaticallyAndEvery") + label + tr("scan.newExternalFilesMustRemainStable"))
		} else {
			note(tr("scan.newFilesAreImportedOnceStable"))
		}
	}
	if len(v.Roots) == 0 {
		note(tr("scan.noAdditionalFolders"))
		return
	}
	pending := ui.NewSignal("")
	for _, root := range v.Roots {
		styled(ui.Column().Style(full, s.Padding(14), s.Gap(8), s.Background(surface)), "form", "").Children(func() {
			name := ui.Text("/"+root.Path).Style(full, s.TextColor(ink), s.FontSize(16)).Selectable()
			label, status := tr("scan.allowUploads"), tr("scan.scanOnly")
			if root.Storage {
				label, status = tr("scan.stopUploads"), tr("scan.scanAndUpload")
			}
			if root.ReadOnly {
				status = tr("scan.readOnlyAutoScan")
			}
			if root.Primary {
				status = tr("scan.primaryScanAndUpload")
			}
			if root.Watching && !root.ReadOnly {
				status += tr("scan.autoScan")
			}
			if !root.Offline {
				status += fmt.Sprintf(tr("scan.itemsD"), root.Count)
				if root.Pending > 0 {
					status += fmt.Sprintf(tr("scan.pendingD"), root.Pending)
				}
				if root.Checked > 0 {
					status += "  ·  " + time.Unix(root.Checked, 0).Format("01-02 15:04")
				}
				if root.Ignored > 0 {
					status += fmt.Sprintf(tr("scan.skippedD"), root.Ignored)
				}
			}
			if root.Errors > 0 {
				status += fmt.Sprintf(tr("scan.readErrorsD"), root.Errors)
			}
			if root.Offline {
				status += tr("scan.offlineReselectWhenAvailableRemoveBefore")
			}
			note(status)
			ui.Dynamic(func() {
				if pending.Get() == root.Path {
					note(tr("scan.stopScanningAndAcceptingUploadsHere"))
					line(func() {
						button(tr("common.cancel"), func() { pending.Set("") })
						primary(tr("scan.stopScanning"), func() { p.save(v, folderEdit{before: root.Path}) })
					})
					return
				}
				line(func() {
					button(tr("scan.changeFolder"), func() { p.choose(root) }).DescribedBy(name)
					if !root.Offline && !root.Primary && !root.ReadOnly {
						button(tr("scan.makePrimary"), func() {
							cmd := wire.Command{Op: "folders.set", Revision: v.Revision}
							for _, r := range v.Roots {
								use := r.Path == root.Path
								cmd.Roots = append(cmd.Roots, wire.ScanRoot{Path: r.Path, Storage: r.Storage || use, Primary: use})
							}
							p.request(cmd, false)
						}).DescribedBy(name)
					}
					if !root.ReadOnly && (!root.Offline || root.Storage) {
						button(label, func() { p.save(v, folderEdit{root.Path, root.Path, !root.Storage}) }).DescribedBy(name)
					}
					button(tr("scan.removeFromScan"), func() { pending.Set(root.Path) }).DescribedBy(name)
				})
			})
		})
	}
}

func (p *folderPanel) picker(v wire.FolderView) {
	if p.original != "" {
		note(tr("scan.changeScanLocationFor") + p.original + tr("scan.filesWillStayInTheirOriginal"))
	}
	pathLine("", func() {
		button(tr("scan.cancelSelection"), p.load)
		if v.Path != "" {
			pathAction("path.up", tr("disk.up"), "↑", func() { p.enter(v.Parent) })
		}
	})
	styled(ui.Text("/"+v.Path).Style(full, s.TextColor(ink), s.FontSize(17)), "current", "").Selectable()
	if v.Path != "" {
		line(func() {
			if v.ReadOnly {
				note(tr("scan.readOnlyLocation"))
			} else {
				checkField(p.storage, tr("scan.alsoAllowUploads"))
			}
			primary(tr("disk.useThisFolder"), func() { p.save(v, folderEdit{p.original, v.Path, !v.ReadOnly && p.storage.Peek()}) })
		})
	}
	if v.CanCreate {
		name := ui.NewSignal("")
		line(func() {
			textField(name).Label(tr("scan.newFolderName")).Placeholder(tr("scan.newFolderName")).Style(s.Grow(1), s.MinWidth(130))
			button(tr("scan.createFolder"), func() {
				p.request(wire.Command{Op: "folders.mkdir", FolderPath: v.Path, Revision: v.Revision, Folder: name.Peek()}, true)
			})
		})
	}
	if len(v.Children) == 0 {
		if v.Path == "" {
			note(tr("scan.noLocationsCheckLibraryMounts"))
		} else {
			note(tr("scan.noBrowsableSubfolders"))
		}
		return
	}
	index := ui.NewSignal(0)
	ui.Dynamic(func() {
		i := index.Get()
		children, pages := folderPage(v.Children, i)
		if pages > 1 {
			line(func() {
				note(fmt.Sprintf(tr("collections.pageDOfD"), i+1, pages))
				if i > 0 {
					button(tr("collections.previous"), func() { index.Set(i - 1) })
				}
				if i+1 < pages {
					button(tr("collections.next"), func() { index.Set(i + 1) })
				}
			})
		}
		styled(ui.Column().Style(full, s.Padding(12), s.Gap(8), s.Background(surface)), "form", "").Children(func() {
			for _, child := range children {
				line(func() {
					name := ui.Text(child).Style(s.Grow(1), s.MaxLines(2), s.FontSize(16), s.TextColor(ink)).TooltipTruncated()
					button(tr("scan.open"), func() { p.enter(path.Join(v.Path, child)) }).DescribedBy(name)
				})
			}
		})
	})
}
