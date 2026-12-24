//go:build !js

package main

import (
	"context"
	"crypto/rand"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/aki-colt/lightstack/internal/app"
	"github.com/aki-colt/lightstack/internal/transport"
	"github.com/egoist/mygo/ui"
)

func TestUnsafeStartupAddress(t *testing.T) {
	for _, input := range []string{"https://test@localhost/", "https://localhost/?example", "http://example.test/"} {
		x := desktop(nil, input)
		if x.switcher.address != "" {
			t.Fatal("unsafe address retained")
		}
	}
}

func TestSwitchMountedLibrary(t *testing.T) {
	for _, key := range []string{"APPDATA", "XDG_CONFIG_HOME", "HOME"} {
		t.Setenv(key, t.TempDir())
	}
	newDir := func(title string) string {
		dir := t.TempDir()
		if err := os.WriteFile(filepath.Join(dir, title+".txt"), []byte("sample"), 0600); err != nil {
			t.Fatal(err)
		}
		return dir
	}
	a, err := app.Open(context.Background(), newDir("RemoteBook"), "sqlite", ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer a.Close()
	key := rand.Text()
	h, err := transport.Mount("/gallery/", a, t.TempDir(), map[string]string{"viewer": key})
	if err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(h)
	defer srv.Close()
	lib, err := openLocal(newDir("LocalBook"), ":memory:", "", nil, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	x := desktop(lib, "")
	defer x.close()
	win := ui.NewTester(x.view, 960, 740)
	defer win.Close()
	wait := func(label string) {
		t.Helper()
		until := time.Now().Add(4 * time.Second)
		for time.Now().Before(until) {
			win.Frame()
			if !x.busy && win.HasText(label) {
				return
			}
			time.Sleep(time.Millisecond)
		}
		t.Fatalf("missing %q on page %q / %s", label, x.page.Peek(), x.notice.Peek())
	}
	click := func(label string) {
		t.Helper()
		wait(label)
		if err := win.Click(label); err != nil {
			t.Fatal(err)
		}
		win.Frame()
	}
	input := func(label, text string) {
		t.Helper()
		if err := win.Focus(label); err != nil {
			t.Fatal(err)
		}
		win.Type(text)
		win.Frame()
	}
	wait("LocalBook")
	click("设置")
	click("切换资料库")
	input("服务器地址", srv.URL+"/gallery/")
	click("检查连接")
	click("连接此服务器")
	wait("连接资料库")
	input("账号", "viewer")
	input("访问密钥", key)
	click("登录")
	wait("RemoteBook")
	if win.HasText("LocalBook") || x.data.Account != "viewer" || x.remote == nil {
		t.Fatal("mixed libraries")
	}
	click("设置")
	click("切换资料库")
	click("返回本机库")
	wait("LocalBook")
	if win.HasText("RemoteBook") || x.remote != nil || x.current.ID != "" || x.data.Account != "本机" {
		t.Fatal("remote state retained")
	}
}
