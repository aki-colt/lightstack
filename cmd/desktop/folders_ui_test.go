package main

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/aki-colt/lightstack/internal/client"
	"github.com/aki-colt/lightstack/internal/wire"
	"github.com/egoist/mygo/ui"
)

type folderTestAPI struct {
	allowed bool
	current wire.FolderView
	updates int
}

func (f *folderTestAPI) Run(_ context.Context, c wire.Command) (wire.Reply, error) {
	view := f.current
	switch c.Op {
	case "library":
		return wire.Reply{CanManageFolders: f.allowed}, nil
	case "folders.list":
		view.Path = c.FolderPath
		switch view.Path {
		case "":
			view.Children = []string{"A", "B", "C", "D", "E", "F", "G", "磁盘"}
		case "磁盘":
			view.Children = []string{"图书"}
		case "磁盘/图书":
			view.Parent = "磁盘"
		default:
			return wire.Reply{}, fmt.Errorf("unknown path %q", view.Path)
		}
	case "folders.set":
		if c.Revision != view.Revision {
			return wire.Reply{}, client.ErrConflict
		}
		f.updates++
		view = wire.FolderView{Roots: c.Roots, Revision: fmt.Sprint(f.updates)}
		f.current = view
	default:
		return wire.Reply{}, fmt.Errorf("unknown command %q", c.Op)
	}
	return wire.Reply{Folders: &view}, nil
}

func TestFolderPickerInteraction(t *testing.T) {
	api := &folderTestAPI{}
	x := &screen{api: api, instance: t.TempDir()}
	win := ui.NewTester(x.view, 375, 810)
	defer win.Close()
	wait := func(label string) {
		t.Helper()
		deadline := time.Now().Add(3 * time.Second)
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
	click("设置")
	wait("界面与外观")
	wait("收藏偏好")
	if win.HasText("扫描与存储") {
		t.Fatal("reader has folder controls")
	}
	api.allowed = true
	click("刷新")
	click("扫描与存储")
	wait("立即扫描")
	click("添加扫描目录")
	click("下一页")
	click("进入")
	click("进入")
	wait("/磁盘/图书")
	click("上一级")
	click("进入")
	click("同时用作上传位置")
	click("选择当前目录")
	wait("停止接收上传")
	if api.updates != 1 || len(api.current.Roots) != 1 || api.current.Roots[0] != (wire.ScanRoot{Path: "磁盘/图书", Storage: true}) {
		t.Fatal(api)
	}
	click("停止接收上传")
	wait("仅扫描")
	click("更换目录")
	click("下一页")
	click("进入")
	click("选择当前目录")
	wait("仅扫描")
	if api.updates != 3 || api.current.Roots[0] != (wire.ScanRoot{Path: "磁盘"}) {
		t.Fatal(api)
	}
	click("移出扫描")
	wait("确认移出扫描")
	click("取消")
	wait("仅扫描")
	if api.updates != 3 {
		t.Fatal("cancel sent a write")
	}
	click("移出扫描")
	click("确认移出扫描")
	wait("尚未添加其他扫描目录")
	if api.updates != 4 || len(api.current.Roots) != 0 {
		t.Fatal(api)
	}
	win.Resize(960, 740)
	click("添加扫描目录")
	click("下一页")
	api.current.Revision = "other"
	click("进入")
	wait("目录已在别处更新")
	click("添加扫描目录")
	click("下一页")
	click("进入")
	wait("选择当前目录")
	api.current.Revision = "changed"
	click("选择当前目录")
	wait("目录设置已变化")
	if api.updates != 4 {
		t.Fatal("stale edit applied")
	}
	click("刷新目录")
	wait("尚未添加其他扫描目录")
	click("返回设置")
	wait("界面与外观")
	wait("收藏偏好")
}
