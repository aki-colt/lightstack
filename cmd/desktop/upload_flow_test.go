package main

import (
	"testing"

	"github.com/aki-colt/lightstack/internal/wire"
	"github.com/egoist/mygo/ui"
)

func TestUploadLocalChoices(t *testing.T) {
	for _, tc := range []struct{ manager, disk bool }{{true, true}, {true, false}, {false, true}} {
		b := &diskUIBackend{}
		b.snapshot = wire.Reply{CanManageFolders: tc.manager, Destinations: []string{"Media"}}
		if tc.disk {
			b.snapshot.DiskRoots = []string{"Media"}
		}
		x := &screen{api: b, instance: t.TempDir()}
		win := ui.NewTester(x.view, 390, 812)
		wait, click := viewActions(t, x, win)
		click("上传")
		wait("选择文件")
		if win.HasText("批量上传") != (tc.manager && tc.disk) || win.HasText("选择文件夹") || win.HasText("上传并入库") || win.HasText("Media") {
			t.Fatal(win.Texts())
		}
		win.Close()
	}
}

func TestUploadBatchReview(t *testing.T) {
	b := &diskUIBackend{}
	x := &screen{api: b, instance: t.TempDir()}
	x.data = wire.Reply{CanManageFolders: true, Destinations: []string{"Media", "Legacy"}, DiskRoots: []string{"Media"}}
	var calls int
	win := ui.NewTester(func() {
		x.context = ui.Current()
		x.notice = ui.NewSignal("")
		x.page = ui.NewSignal("upload")
		x.uploadForm(func(folder bool, done func([]chosenFile, error)) {
			calls++
			if !folder {
				done(nil, nil)
				return
			}
			done([]chosenFile{{name: "01.mp4", relative: "Album"}, {name: "02.mp4", relative: "Album/Part"}}, nil)
		})
	}, 390, 844)
	defer win.Close()
	wait, click := viewActions(t, x, win)
	click("批量上传")
	wait("Album/Part/02.mp4")
	if win.HasText("Legacy") || win.HasText("上传并入库") {
		t.Fatal(win.Texts())
	}
	click("Media")
	click("选择当前目录")
	wait("上传并入库")
	click("重新选择")
	click("选择文件")
	if calls != 2 {
		t.Fatal(calls)
	}
	click("取消")
	wait("Album/01.mp4")
	click("作品资料和收藏夹（可选）")
	wait("作品资料和收藏夹（可选）")
	click("作品资料和收藏夹（可选）")
	click("更换目录")
	wait("Media")
}
