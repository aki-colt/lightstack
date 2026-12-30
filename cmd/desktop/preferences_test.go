package main

import (
	"context"
	"errors"
	"testing"

	"github.com/aki-colt/lightstack/internal/client"
	"github.com/aki-colt/lightstack/internal/extensions/settings"
	"github.com/aki-colt/lightstack/internal/locale"
	"github.com/aki-colt/lightstack/internal/wire"
	"github.com/egoist/mygo/ui"
)

type preferenceServer struct {
	snapshot wire.Reply
	last     wire.Command
	deny     bool
}

func (b *preferenceServer) Run(_ context.Context, c wire.Command) (wire.Reply, error) {
	if c.Op == "library" {
		return b.snapshot, nil
	}
	b.last = c
	if b.deny {
		return wire.Reply{}, errors.New("denied")
	}
	if c.Op == "preferences" {
		b.snapshot.Sort, b.snapshot.Enabled = c.Sort, c.Enabled
	}
	return wire.Reply{}, nil
}

func preferencesView(t *testing.T, width float32) (*screen, *preferenceServer, *ui.Tester) {
	t.Helper()
	dir := t.TempDir()
	for _, key := range []string{"HOME", "XDG_CONFIG_HOME", "AppData"} {
		t.Setenv(key, dir)
	}
	old := locale.Current()
	t.Cleanup(func() { locale.Select(old) })
	locale.Select("zh-CN")
	b := &preferenceServer{snapshot: wire.Reply{Account: "reader", Sort: "recent", Enabled: true, CanManageFolders: true, Providers: []wire.Provider{{ID: "books", Label: "Books"}}, SourceRevision: "r4"}}
	x := &screen{api: b, instance: dir}
	win := ui.NewTester(x.view, width, 1250)
	t.Cleanup(win.Close)
	_, click := viewActions(t, x, win)
	click("设置")
	return x, b, win
}

func TestPreferencePopups(t *testing.T) {
	x, _, win := preferencesView(t, 390)
	wait, click := viewActions(t, x, win)
	for _, key := range []string{"language.label", "theme.appearanceOnThisDevice", "settings.listDensityOnThisDevice", "settings.collectionOrder"} {
		a, ok := win.AccessByRole(ui.RolePopUpButton, tr(key))
		if !ok || a.Value == "" || a.Offscreen || a.Bounds.X+a.Bounds.W > 390 {
			t.Fatalf("missing or clipped choice %s: %+v", key, a)
		}
	}
	if win.HasText("English") {
		t.Fatal("closed language popup exposes other options")
	}
	click("简体中文")
	wait("English")
	win.Key(0, ui.KeyEscape)
	win.Frame()
	if win.HasText("English") || settings.Language() != "" {
		t.Fatal("cancel changed language")
	}
	click("简体中文")
	click("English")
	wait("Settings")
	if settings.Language() != "en" {
		t.Fatal("language not persisted")
	}
	click("System")
	click("Dark")
	click("Spacious")
	click("Compact")
	wait("Compact")
	device := settings.NewDevice(x.instance, "reader")
	if device.Appearance() != "dark" || device.Load() != "compact" {
		t.Fatal("device preferences not persisted")
	}
}

func TestPreferenceAccountUpdates(t *testing.T) {
	x, b, win := preferencesView(t, 960)
	wait, click := viewActions(t, x, win)
	click("最近添加")
	click("标题")
	wait("标题")
	if b.last.Op != "preferences" || !b.last.Enabled || b.last.Sort != "title" {
		t.Fatalf("changed other preferences: %+v", b.last)
	}
	toggle := func(label string) {
		a, ok := win.AccessByRole(ui.RoleSwitch, label)
		if !ok {
			t.Fatalf("missing switch %s", label)
		}
		win.ClickAt(ui.Point{X: a.Bounds.X + 10, Y: a.Bounds.Y + 10})
		win.Frame()
	}
	toggle("收藏整理")
	wait("标题")
	if b.last.Enabled || b.last.Sort != "title" {
		t.Fatalf("lost sort: %+v", b.last)
	}
	b.deny = true
	toggle("Books")
	wait(tr("account.sourceUpdateUnconfirmedRefreshAndCheck"))
	if a, _ := win.AccessByRole(ui.RoleSwitch, "Books"); a.Checked || b.last.Op != "sources.set" || b.last.Revision != "r4" || len(b.last.Sources) != 1 || b.last.Sources[0] != "books" {
		t.Fatalf("failed source update displayed as accepted: %+v", b.last)
	}
}

func TestPreferenceFamilyAndDeviceActions(t *testing.T) {
	x, b, win := preferencesView(t, 960)
	wait, click := viewActions(t, x, win)
	if win.HasText("创建家庭") || win.HasText("管理登录设备") {
		t.Fatal("remote actions exposed locally")
	}
	x.remote = &client.Remote{}
	b.snapshot.Family = &wire.Family{}
	click("刷新")
	wait("管理登录设备")
	if a, ok := win.AccessByRole(ui.RoleButton, "创建家庭"); !ok || a.Bounds.W > 180 || a.Offscreen {
		t.Fatalf("expected compact family action: %+v", a)
	}
	click("创建家庭")
	wait("管理登录设备")
	if b.last.Op != "family.create" {
		t.Fatalf("incorrect command: %+v", b.last)
	}
}
