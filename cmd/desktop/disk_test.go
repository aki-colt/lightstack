package main

import (
	"context"
	"testing"

	"github.com/aki-colt/lightstack/cmd/desktop/internal/mediafilter"
	"github.com/aki-colt/lightstack/internal/wire"

	"github.com/egoist/mygo/ui"
)

type diskUIBackend struct{ collectionViewTest }

func (b *diskUIBackend) Run(ctx context.Context, c wire.Command) (wire.Reply, error) {
	if c.Op == "disk.list" {
		return wire.Reply{Disk: &wire.DiskView{Path: c.FolderPath, Entries: []wire.DiskEntry{{Name: "子目录", Directory: true}, {Name: "原件.txt"}}}}, nil
	}
	return b.snapshot, nil
}
func TestPhysicalControls(t *testing.T) {
	b := &diskUIBackend{}
	b.snapshot = wire.Reply{CanManageFolders: true, Destinations: []string{"Media"}, DiskRoots: []string{"Media"}}
	x := &screen{api: b, instance: t.TempDir()}
	win := ui.NewTester(x.view, 390, 812)
	defer win.Close()
	wait, click := viewActions(t, x, win)
	click("原始目录")
	click("Media")
	wait("子目录")
	wait("原件.txt")
	click("新建文件夹")
	wait("创建并进入")
	click("取消")
	click("上传")
	wait("选择文件")
}
func TestWorkTagsAndUnsorted(t *testing.T) {
	items := []wire.Item{{Directory: "A", Tags: "summer, sea"}, {Directory: "B", Tags: "SEA，summer"}, {Tags: "sea"}, {Unsorted: true}}
	if n := len((mediafilter.Filter{Tag: "sea, summer"}).Select(items).Indexes); n != 2 {
		t.Fatal("combined tags", n)
	}
	if n := len((mediafilter.Filter{}).Select(items).Indexes); n != 3 {
		t.Fatal("unmatched items leaked into catalog", n)
	}
}
