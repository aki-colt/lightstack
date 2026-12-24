package main

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/aki-colt/lightstack/internal/client"
	"github.com/aki-colt/lightstack/internal/wire"
	"github.com/egoist/mygo/ui"
)

type downloadsAPI struct {
	mu               sync.Mutex
	job              wire.Download
	lists, libraries int
	block            chan context.Context
	fail             bool
	expired          bool
}

func (a *downloadsAPI) Run(ctx context.Context, c wire.Command) (wire.Reply, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	var r wire.Reply
	switch c.Op {
	case "library":
		a.libraries++
		r.DownloadsEnabled = true
		if a.job.Status == "done" {
			r.Items = []wire.Item{{ID: a.job.Item, Kind: "image", Title: "新图像"}}
		}
	case "downloads.list":
		a.lists++
		if a.expired {
			return r, client.ErrLogin
		}
		if block := a.block; block != nil {
			a.block = nil
			block <- ctx
			a.mu.Unlock()
			<-ctx.Done()
			a.mu.Lock()
			return r, ctx.Err()
		}
		if a.fail {
			return r, errors.New("unavailable")
		}
		if a.job.ID != "" {
			r.Downloads = []wire.Download{a.job}
		}
	default:
		if c.Item != a.job.ID || c.Item == "" {
			return r, errors.New("wrong job")
		}
		switch c.Op {
		case "downloads.cancel":
			a.job.Status = "canceled"
		case "downloads.retry":
			a.job.Status = "queued"
			a.job.Message = ""
		case "downloads.clear":
			a.job = wire.Download{}
		default:
			return r, errors.New("unexpected command")
		}
	}
	return r, nil
}

func TestDownloadQueueSharedView(t *testing.T) {
	a := &downloadsAPI{}
	x := &screen{api: a, instance: t.TempDir()}
	win := ui.NewTester(x.view, 375, 810)
	defer win.Close()
	wait := func(label string) {
		t.Helper()
		deadline := time.Now().Add(2 * time.Second)
		for time.Now().Before(deadline) {
			win.Frame()
			if !x.busy && win.HasText(label) {
				return
			}
			time.Sleep(time.Millisecond)
		}
		t.Fatalf("missing %q in %v", label, win.Texts())
	}
	click := func(label string) {
		t.Helper()
		wait(label)
		if e := win.Click(label); e != nil {
			t.Fatalf("%v in %v", e, win.Texts())
		}
	}
	click("下载任务")
	wait("暂无下载任务")
	a.mu.Lock()
	a.job = wire.Download{ID: "first", Title: "测试画作", Destination: "照片", Created: 1700000000, Status: "failed", Message: "请检查来源"}
	a.mu.Unlock()
	click("刷新任务")
	wait("请检查来源")
	click("重试")
	wait("排队中")
	if win.HasExactText("清除记录") {
		t.Fatal("cleanup during transfer")
	}
	click("取消下载")
	wait("已取消")
	click("清除记录")
	wait("暂无下载任务")
	a.mu.Lock()
	a.fail = true
	a.mu.Unlock()
	click("刷新任务")
	wait("无法读取下载任务")
	a.mu.Lock()
	a.fail = false
	a.job = wire.Download{ID: "second", Title: "测试画作", Destination: "图集", Status: "running"}
	a.mu.Unlock()
	click("刷新任务")
	wait("下载中")
	a.mu.Lock()
	a.job.Status, a.job.Item = "done", "imported"
	a.mu.Unlock()
	win.Advance(5 * time.Second)
	wait("已入库")
	if win.HasText("重试") || win.HasText("取消下载") {
		t.Fatal("invalid actions on a completed job")
	}
	click("返回")
	wait("新图像")
	a.mu.Lock()
	if a.libraries < 2 {
		t.Fatal("stale library")
	}
	a.job.Status = "running"
	blocked := make(chan context.Context, 1)
	a.block = blocked
	a.mu.Unlock()
	click("下载任务")
	deadline := time.Now().Add(2 * time.Second)
	for len(blocked) == 0 && time.Now().Before(deadline) {
		win.Frame()
		time.Sleep(time.Millisecond)
	}
	if len(blocked) == 0 {
		t.Fatal("no poll")
	}
	req := <-blocked
	click("返回")
	wait("资源库")
	select {
	case <-req.Done():
	case <-time.After(time.Second):
		t.Fatal("left a list request running")
	}
	a.mu.Lock()
	before := a.lists
	a.mu.Unlock()
	win.Advance(10 * time.Second)
	win.Frame()
	a.mu.Lock()
	after := a.lists
	a.mu.Unlock()
	if before != after || win.HasText("无法读取下载任务") {
		t.Fatal("stale updates after leaving the queue")
	}
	click("下载任务")
	wait("下载中")
	// Only remote profiles can expire. Keep the queue on the fake backend.
	x.remote = &client.Remote{Base: "https://example.invalid/api/v1/"}
	a.mu.Lock()
	a.expired = true
	a.mu.Unlock()
	win.Advance(5 * time.Second)
	wait("连接资料库")
	if win.HasText("测试画作") || x.data.DownloadsEnabled {
		t.Fatal("displayed history after sign out")
	}
	a.mu.Lock()
	before = a.lists
	a.mu.Unlock()
	win.Advance(10 * time.Second)
	win.Frame()
	a.mu.Lock()
	defer a.mu.Unlock()
	if before != a.lists {
		t.Fatal("continued polling after sign out")
	}
}
