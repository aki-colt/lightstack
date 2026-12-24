package main

import (
	"context"
	"errors"
	"testing"

	"github.com/aki-colt/lightstack/internal/client"
	"github.com/aki-colt/lightstack/internal/wire"
	"github.com/egoist/mygo/ui"
)

type conflictAPI struct {
	first     bool
	failure   error
	offline   bool
	bookmarks chan struct{}
}

func (a *conflictAPI) Run(ctx context.Context, c wire.Command) (wire.Reply, error) {
	if c.Op == "bookmarks" && a.bookmarks != nil {
		<-a.bookmarks
		return wire.Reply{}, nil
	}
	if c.Op == "save" {
		return wire.Reply{}, a.failure
	}
	if c.Op == "library" && !a.first && a.offline {
		return wire.Reply{}, errors.New("offline")
	}
	r, e := (resumeAPI{}).Run(ctx, c)
	if c.Op == "claim" {
		r.Position = 3
	}
	if c.Op == "library" {
		if a.first {
			r.Items[0].Resume = 3
		}
		a.first = false
	}
	return r, e
}

func TestResumeAfterTakeover(t *testing.T) {
	for _, tc := range []struct {
		name    string
		failure error
		offline bool
		want    string
		notice  string
	}{
		{"rewound", client.ErrConflict, false, "上次读到第 2 页", ""},
		{"refresh-failed", client.ErrConflict, true, "上次读到第 4 页", "当前位置可能已过期"},
		{"save-failed", errors.New("offline"), true, "上次读到第 4 页", "上次确认的进度"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			x := &screen{api: &conflictAPI{first: true, failure: tc.failure, offline: tc.offline}, instance: t.TempDir()}
			win := ui.NewTester(x.view, 415, 950)
			defer win.Close()
			wait, click := viewActions(t, x, win)
			click("阅读")
			click("下一页")
			click("放弃保存并返回")
			wait(tc.want)
			if tc.notice != "" {
				wait(tc.notice)
			}
		})
	}
}

func TestResumeConflictDuringBookmarkRead(t *testing.T) {
	gate := make(chan struct{})
	defer func() {
		if gate != nil {
			close(gate)
		}
	}()
	x := &screen{api: &conflictAPI{first: true, failure: client.ErrConflict, bookmarks: gate}, instance: t.TempDir()}
	win := ui.NewTester(x.view, 415, 950)
	defer win.Close()
	wait, click := viewActions(t, x, win)
	click("阅读")
	click("下一页")
	wait("放弃保存并返回")
	click("书签")
	if !x.busy {
		t.Fatal("missing pending request")
	}
	if err := win.Click("放弃保存并返回"); err != nil {
		t.Fatal(err)
	}
	win.Frame()
	if x.page.Peek() != "reader" {
		t.Fatal("left while bookmark request was pending", x.page.Peek())
	}
	close(gate)
	gate = nil
	click("放弃保存并返回")
	wait("上次读到第 2 页")
}

type resumeAPI struct{}

func (resumeAPI) Run(_ context.Context, c wire.Command) (wire.Reply, error) {
	switch c.Op {
	case "claim":
		return wire.Reply{Position: 1, Detail: wire.Detail{Text: "Second"}}, nil
	case "page":
		return wire.Reply{Position: c.Position, Detail: wire.Detail{Text: "Third"}}, nil
	case "save":
		return wire.Reply{Position: c.Position}, nil
	}
	return wire.Reply{Items: []wire.Item{{ID: "book", Title: "Journal", Kind: "book", Pages: 5, Resume: 1}, {ID: "clip", Title: "Movie", Kind: "video", Resume: 123000, DurationMS: 240000}, {ID: "still", Kind: "image", Title: "Landscape"}, {ID: "intro", Kind: "video", Title: "Intro", Resume: 415, DurationMS: 240000}}, Memberships: []wire.Membership{{ID: "edge", Item: "book", Folder: "Shelf"}}}, nil
}
func TestResumeSharedView(t *testing.T) {
	x := &screen{api: resumeAPI{}, instance: t.TempDir()}
	win := ui.NewTester(x.view, 415, 950)
	defer win.Close()
	wait, click := viewActions(t, x, win)
	wait("上次读到第 2 页")
	wait("上次看到 02:03")
	wait("上次看到不足 1 秒")
	click("筛选和排序")
	click("仅看有进度的作品")
	if win.HasText("Landscape") {
		t.Fatal("unread work shown")
	}
	click("阅读")
	wait("Second")
	click("下一页")
	wait("进度已同步")
	click("返回")
	wait("上次读到第 3 页")
	click("收藏夹")
	wait("上次读到第 3 页")
}
