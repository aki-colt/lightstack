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
	rule()
	heading("家庭")
	note("加入后，家庭成员可共同整理彼此的收藏夹，并查看和跳转到彼此的书签。观看与阅读进度仅自己可见。")
	pending := ui.NewSignal[*wire.Command](nil)
	send := func(c wire.Command) {
		if !x.busy {
			x.update(c)
		}
	}
	if f.Owner == "" {
		for _, inv := range f.Incoming {
			line(func() {
				note("来自 " + inv.From + " 的家庭邀请")
				primary("接受邀请", func() { send(wire.Command{Op: "family.accept", Invitation: inv.ID}) })
				tool("拒绝", func() { send(wire.Command{Op: "family.decline", Invitation: inv.ID}) })
			})
		}
		button("创建家庭", func() { send(wire.Command{Op: "family.create"}) })
		return
	}
	owner := f.Owner == x.data.Account
	for _, member := range f.Members {
		line(func() {
			ui.Text(member).Style(s.TextColor(ink), s.MaxLines(1)).TooltipTruncated()
			if member == f.Owner {
				note("家庭创建者")
			} else if owner {
				tool("移出家庭", func() { pending.Set(&wire.Command{Op: "family.remove", Target: member}) })
			}
		})
	}
	if owner {
		for _, inv := range f.Outgoing {
			line(func() {
				note("等待接受 · " + inv.To)
				tool("撤回邀请", func() { send(wire.Command{Op: "family.cancel", Invitation: inv.ID}) })
			})
		}
		target := ui.NewSignal("")
		invite := func() {
			name := strings.TrimSpace(target.Peek())
			if name == "" || name == x.data.Account {
				x.notice.Set("请输入另一位成员的服务器账号")
				return
			}
			send(wire.Command{Op: "family.invite", Target: name})
		}
		line(func() {
			ui.TextInput(target).OnSubmit(invite).Label("受邀账号").Placeholder("输入本服务器上的账号").Style(s.Width(204))
			primary("邀请成员", invite)
		})
	}
	ui.Dynamic(func() {
		if c := pending.Get(); c != nil {
			note("将停止共享，保留各自的收藏夹、进度和书签。")
			line(func() {
				if c.Target != "" {
					note(c.Target)
				}
				tool("取消", func() { pending.Set(nil) })
				button("确认", func() { send(*c) })
			})
			return
		}
		if owner {
			tool("解散家庭", func() { pending.Set(&wire.Command{Op: "family.disband"}) })
		} else {
			tool("退出家庭", func() { pending.Set(&wire.Command{Op: "family.leave"}) })
		}
	})
}

func (x *screen) familyShelves() {
	f := x.data.Family
	if f == nil || len(f.Members) < 2 {
		return
	}
	line(func() {
		note("家庭收藏夹")
		for _, member := range f.Members {
			target, label := member, member
			if member == x.data.Account {
				target, label = "", "我的收藏夹"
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
