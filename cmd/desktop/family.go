package main

import (
	"strings"

	"github.com/aki-colt/lightstack/internal/wire"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func (x *screen) familySettings() {
	f := x.data.Family
	if f == nil || x.remote == nil {
		return
	}
	pending := ui.NewSignal[*wire.Command](nil)
	send := func(c wire.Command) {
		if !x.busy {
			x.update(c)
		}
	}
	if f.Owner == "" {
		line(func() {
			ui.Text(tr("family.info")).Style(s.FontSize(14), s.TextColor(quiet), s.MinWidth(210), s.Grow(1), s.Width(0))
			primary(tr("family.create"), func() { send(wire.Command{Op: "family.create"}) })
		})
		for _, inv := range f.Incoming {
			line(func() {
				note(tr("family.inviter") + inv.From + tr("family.inviteSuffix"))
				primary(tr("family.accept"), func() { send(wire.Command{Op: "family.accept", Invitation: inv.ID}) })
				tool(tr("family.decline"), func() { send(wire.Command{Op: "family.decline", Invitation: inv.ID}) })
			})
		}

		return
	}
	note(tr("family.info"))
	owner := f.Owner == x.data.Account
	for _, member := range f.Members {
		line(func() {
			ui.Text(member).Style(s.TextColor(ink), s.MaxWidth(s.Percent(80)), s.MaxLines(1)).TooltipTruncated()
			if member == f.Owner {
				note(tr("family.owner"))
			} else if owner {
				tool(tr("family.remove"), func() { pending.Set(&wire.Command{Op: "family.remove", Target: member}) })
			}
		})
	}
	if owner {
		for _, inv := range f.Outgoing {
			line(func() {
				note(tr("family.pending") + inv.To)
				tool(tr("family.cancel"), func() { send(wire.Command{Op: "family.cancel", Invitation: inv.ID}) })
			})
		}
		target := ui.NewSignal("")
		invite := func() {
			name := strings.TrimSpace(target.Peek())
			if name == "" || name == x.data.Account {
				x.notice.Set(tr("family.invalid"))
				return
			}
			send(wire.Command{Op: "family.invite", Target: name})
		}
		line(func() {
			textField(target).OnSubmit(invite).Label(tr("family.target")).Placeholder(tr("family.account")).Style(s.Width(204), s.MaxWidth(s.Percent(100)))
			primary(tr("family.invite"), invite)
		})
	}
	ui.Dynamic(func() {
		if c := pending.Get(); c != nil {
			note(tr("family.confirmStop"))
			line(func() {
				if c.Target != "" {
					note(c.Target)
				}
				tool(tr("common.cancel"), func() { pending.Set(nil) })
				button(tr("common.confirm"), func() { send(*c) })
			})
			return
		}
		if owner {
			line(func() { tool(tr("family.disband"), func() { pending.Set(&wire.Command{Op: "family.disband"}) }) })
		} else {
			line(func() { tool(tr("family.leave"), func() { pending.Set(&wire.Command{Op: "family.leave"}) }) })
		}
	})
}

func (x *screen) familyShelves() {
	f := x.data.Family
	if f == nil || len(f.Members) < 2 {
		return
	}
	line(func() {
		note(tr("family.shelves"))
		for _, member := range f.Members {
			target, label := member, member
			if member == x.data.Account {
				target, label = "", tr("family.mine")
			}
			if target == x.data.Shelf {
				ui.Text(label).Style(s.TextColor(ink), s.MaxLines(1)).TooltipTruncated()
				continue
			}
			tool(label, func() {
				if !x.busy {
					x.send(wire.Command{Op: "library", Shelf: target}, x.showLibrary)
				}
			}).Style(s.TextColor(accent))
		}
	})
}
