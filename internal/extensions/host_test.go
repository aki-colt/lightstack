package extensions

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func version(v string) []byte {
	return bytes.Replace(builtin, []byte(`"version": "1.0.0"`), []byte(`"version": "`+v+`"`), 1)
}
func TestPackage(t *testing.T) {
	h := New()
	original := h.View()
	if original.Version != "1.0.0" || original.Label == "" || original.Revision == "" {
		t.Fatal(original)
	}
	for _, change := range [][2]string{
		{`"id": "saved"`, `"id": "unlinkHere"`},
		{"membership.context", "system.login"},
		{"memberships.unlinkSelectedWork", "filesystem.delete"},
		{"oneWorkMembership", "all"},
		{"host.preview", "none"},
		{"host.selection", "file"},
		{`"scope": "device"`, `"scope": "account"`},
		{`"page": "saved"`, `"page": "unknown"`},
		{`"version": "1.1.0"`, `"version": "1.1.0","version":"2.0.0"`},
		{`"version": "1.1.0"`, `"version": "1.1.0","allow":true`},
	} {
		b := bytes.Replace(version("1.1.0"), []byte(change[0]), []byte(change[1]), 1)
		if h.Install(t.Context(), b, nil) == nil || h.View() != original {
			t.Fatalf("invalid manifest accepted: %s", change[1])
		}
	}
	if h.Install(t.Context(), make([]byte, 1<<20), nil) == nil {
		t.Fatal("oversized manifest")
	}
}
func TestActivation(t *testing.T) {
	h := New()
	old := h.View()
	if err := h.Install(t.Context(), version("1.2.0"), nil); err != nil {
		t.Fatal(err)
	}
	if err := h.Install(t.Context(), version("1.1.0"), nil); err == nil {
		t.Fatal("downgrade outside rollback")
	}
	checkStale := func(rev string) {
		if err := h.WithRevision(rev, func() error { t.Fatal("stale authorization"); return nil }); !errors.Is(err, ErrStale) {
			t.Fatal(err)
		}
	}
	checkStale(old.Revision)
	current := h.View()
	if err := h.WithRevision(current.Revision, func() error { return nil }); err != nil {
		t.Fatal(err)
	}
	if err := h.Rollback(); err != nil || h.View().Version != old.Version {
		t.Fatal("rollback failed")
	}
	checkStale(old.Revision)
	checkStale(current.Revision)
	h.Disable()
	if h.View().ID != "" {
		t.Fatal("disabled but visible")
	}
	checkStale("")
}
func TestHotReload(t *testing.T) {
	dir := t.TempDir()
	write := func(data []byte) {
		if e := os.WriteFile(filepath.Join(dir, "manifest.json"), data, 0600); e != nil {
			t.Fatal(e)
		}
	}
	write(version("1.1.0"))
	h := New()
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	done := make(chan error, 1)
	failure := make(chan error, 8)
	go func() { done <- h.Watch(ctx, dir, 10*time.Millisecond, func(e error) { failure <- e }) }()
	wait := func(v string) {
		deadline := time.Now().Add(2 * time.Second)
		for time.Now().Before(deadline) {
			if h.View().Version == v {
				return
			}
			time.Sleep(10 * time.Millisecond)
		}
		t.Fatalf("watch timeout, expected %s, got %s", v, h.View().Version)
	}
	wait("1.1.0")
	write([]byte("{"))
	select {
	case <-failure:
	case <-time.After(2 * time.Second):
		t.Fatal("missing error")
	}
	wait("1.1.0")
	write(version("1.2.0"))
	wait("1.2.0")
	if err := h.Rollback(); err != nil {
		t.Fatal(err)
	}
	time.Sleep(80 * time.Millisecond)
	wait("1.1.0")
	cancel()
	if err := <-done; err != nil && !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
}

func TestIDsAndConcurrentReload(t *testing.T) {
	h := New()
	initial := h.View()
	if err := h.Install(t.Context(), builtin, nil); err != nil || h.View() != initial {
		t.Fatal("identical package should not rotate revision", err)
	}
	data := bytes.ReplaceAll(version("1.0.2"), []byte("saved"), []byte("collectionTab"))
	data = bytes.ReplaceAll(data, []byte("unlinkHere"), []byte("forgetHere"))
	data = bytes.ReplaceAll(data, []byte("removeHere"), []byte("removeMembership"))
	data = bytes.ReplaceAll(data, []byte("收藏整理"), []byte("Weekend"))
	if err := h.Install(t.Context(), data, nil); err != nil || h.View().Title != "Weekend" {
		t.Fatal("valid contribution rejected", err)
	}
	before := h.View()
	writes := make(chan error, 1)
	entered, release := make(chan struct{}), make(chan struct{})
	go func() {
		writes <- h.WithRevision(before.Revision, func() error { close(entered); <-release; return nil })
	}()
	<-entered
	update := make(chan error, 1)
	go func() { update <- h.Install(t.Context(), version("1.0.10"), nil) }()
	select {
	case <-update:
		t.Fatal("updated while confirmation was in progress")
	case <-time.After(20 * time.Millisecond):
	}
	close(release)
	if err := <-writes; err != nil {
		t.Fatal(err)
	}
	if err := <-update; err != nil || h.View().Version != "1.0.10" {
		t.Fatal(err)
	}
	h.Disable()
	if !errors.Is(h.WithRevision(before.Revision, func() error { return nil }), ErrStale) {
		t.Fatal("stale revision accepted")
	}
	h.Enable()
	if h.View().ID == "" || h.View().Revision == before.Revision {
		t.Fatal("bad enable")
	}
}

func TestLogicHotLoadingDoesNotRetryFaults(t *testing.T) {
	dir := t.TempDir()
	h := New()
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	bad := module(0)
	for k, b := range map[string][]byte{"manifest.json": logicManifest(bad), "logic.wasm": bad} {
		if err := os.WriteFile(filepath.Join(dir, k), b, 0600); err != nil {
			t.Fatal(err)
		}
	}
	failure := make(chan error, 8)
	done := make(chan error, 1)
	go func() { done <- h.Watch(ctx, dir, 25*time.Millisecond, func(e error) { failure <- e }) }()
	select {
	case <-failure:
	case <-time.After(4 * time.Second):
		t.Fatal("invalid module was not observed")
	}
	select {
	case <-failure:
		t.Fatal("same fault reported repeatedly")
	case <-time.After(100 * time.Millisecond):
	}
	cancel()
	<-done
	if h.View().Version != "1.0.0" {
		t.Fatal("bad release activated")
	}
}

func TestOperatorRollbackSurvivesRestart(t *testing.T) {
	dir := t.TempDir()
	manifest := filepath.Join(dir, "manifest.json")
	marker := filepath.Join(dir, "rollback")
	write := func(path string, data []byte) {
		if err := os.WriteFile(path, data, 0600); err != nil {
			t.Fatal(err)
		}
	}
	start := func(h *Host) func() {
		ctx, cancel := context.WithCancel(t.Context())
		done := make(chan error, 1)
		go func() { done <- h.Watch(ctx, dir, 10*time.Millisecond, nil) }()
		return func() { cancel(); <-done }
	}
	wait := func(h *Host, v string) {
		t.Helper()
		deadline := time.Now().Add(2 * time.Second)
		for time.Now().Before(deadline) {
			if h.View().Version == v {
				return
			}
			time.Sleep(10 * time.Millisecond)
		}
		t.Fatalf("expected %s, got %s", v, h.View().Version)
	}
	write(manifest, version("1.2.0"))
	h := New()
	stop := start(h)
	wait(h, "1.2.0")
	old := h.View()
	write(marker, []byte("builtin\n"))
	wait(h, "1.0.0")
	if h.WithRevision(old.Revision, func() error { return nil }) == nil {
		t.Fatal("old preview survived rollback")
	}
	if h.Rollback() == nil {
		t.Fatal("unsafe version can be restored while pinned")
	}
	stop()
	h = New()
	stop = start(h)
	defer stop()
	time.Sleep(80 * time.Millisecond)
	if h.View().Version != "1.0.0" {
		t.Fatal("bad package reactivated after restart")
	}
	write(manifest, version("1.3.0"))
	time.Sleep(80 * time.Millisecond)
	if h.View().Version != "1.0.0" {
		t.Fatal("upgrade bypassed rollback marker")
	}
	if err := os.Remove(marker); err != nil {
		t.Fatal(err)
	}
	wait(h, "1.3.0")
}
