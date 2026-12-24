package extensions

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestDiscoveryManifest(t *testing.T) {
	h := New()
	original := h.Discovery()
	if original != "发现" {
		t.Fatal(original)
	}
	for _, bad := range [][]byte{
		bytes.Replace(discovery, []byte("catalog.searchSelected"), []byte("filesystem.open"), 1),
		bytes.Replace(discovery, []byte("catalog.results"), []byte("custom.script"), 1),
		bytes.Replace(discovery, []byte("发现"), []byte("设置"), 1),
		bytes.Replace(bytes.Replace(discovery, []byte("1.0.0"), []byte("1.2.0"), 1), []byte("发现"), []byte("下载任务"), 1),
	} {
		if h.installDiscovery(bad) == nil {
			t.Fatal("unreviewed authority")
		}
	}
	upgraded := bytes.Replace(bytes.Replace(discovery, []byte("1.0.0"), []byte("1.2.0"), 1), []byte("发现"), []byte("书目检索"), 1)
	if e := h.installDiscovery(upgraded); e != nil || h.Discovery() != "书目检索" {
		t.Fatal(e)
	}
	if e := h.installDiscovery(discovery); e == nil {
		t.Fatal("downgrade")
	}
	h.pinBuiltin(true)
	if h.Discovery() != original || h.installDiscovery(upgraded) == nil {
		t.Fatal("pin ignored")
	}
	dir := t.TempDir()
	if e := os.WriteFile(filepath.Join(dir, "discovery.json"), upgraded, 0600); e != nil {
		t.Fatal(e)
	}
	ctx, cancel := context.WithCancel(t.Context())
	done := make(chan error, 1)
	go func() { done <- h.Watch(ctx, dir, time.Millisecond*10, nil) }()
	defer func() { cancel(); <-done }()
	wait := func(want string) {
		deadline := time.Now().Add(2 * time.Second)
		for h.Discovery() != want {
			if time.Now().After(deadline) {
				t.Fatal(want, h.Discovery())
			}
			time.Sleep(time.Millisecond * 10)
		}
	}
	wait("书目检索")
	if e := os.WriteFile(filepath.Join(dir, "rollback"), nil, 0600); e != nil {
		t.Fatal(e)
	}
	wait(original)
}
