package media

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sync"
	"testing"
)

func scopeFixture(t *testing.T, label, key string) (*Library, string) {
	t.Helper()
	dir := t.TempDir()
	for name, data := range map[string]string{
		"film.mp4":              "same movie",
		"film.vtt":              "WEBVTT\n\n00:00:00.010 --> 00:00:02.000\n" + label + "\n\n",
		"film.mp4.danmaku.json": fmt.Sprintf(`{"sha256":"%x","comments":[{"ms":40,"text":"%s"}]}`, sha256.Sum256([]byte("same movie")), label),
		"story.txt":             "same book",
	} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(data), 0600); err != nil {
			t.Fatal(err)
		}
	}
	var l *Library
	var err error
	if key == "" {
		l, err = Open(dir)
	} else {
		l, err = OpenScoped(t.Context(), dir, key)
	}
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { l.Close() })
	return l, dir
}

func TestScopedLibrary(t *testing.T) {
	l, _ := scopeFixture(t, "one", "")
	a, dir := scopeFixture(t, "two", "a")
	b, _ := scopeFixture(t, "three", "b")
	st, err := os.Stat(dir)
	if err != nil || !a.SameRoot(st) || l.SameRoot(st) || a.SameRoot(nil) {
		t.Fatal("directory identity")
	}
	original := l.Snapshot()
	version := fmt.Sprintf("story.txt\x00%x", sha256.Sum256([]byte("same book")))
	want := fmt.Sprintf("%x", sha256.Sum256([]byte(version)))[:32]
	if len(original) != 2 || original[1].ID != want {
		t.Fatal("primary IDs changed", original)
	}
	if err := l.Attach("a", a); err != nil {
		t.Fatal(err)
	}
	if err := l.Attach("b", b); err != nil {
		t.Fatal(err)
	}
	items := l.Snapshot()
	if len(items) != 6 {
		t.Fatal(items)
	}
	seen := map[string]bool{}
	for i, it := range items {
		got, ok := l.Lookup(it.ID)
		if !ok || got != it || seen[it.ID] {
			t.Fatalf("missing or duplicate %v", it)
		}
		seen[it.ID] = true
		d, err := l.Detail(it.ID, 0)
		if err != nil {
			t.Fatal(err)
		}
		if it.Kind == "book" {
			if d.Text != "same book" || l.CheckPage(it.ID, 0) != nil {
				t.Fatal(d)
			}
			continue
		}
		label := []string{"one", "two", "three"}[i/2]
		if len(d.Captions) != 1 || d.Captions[0].Text != label || len(d.Comments) != 1 || d.Comments[0].Text != label {
			t.Fatal("mixed sidecars", d)
		}
	}
	if err := os.Mkdir(filepath.Join(dir, staging), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, staging, "upload.txt"), []byte("upload"), 0600); err != nil {
		t.Fatal(err)
	}
	in, err := a.PrepareImport(t.Context(), staging+"/upload.txt")
	if err != nil {
		t.Fatal(err)
	}
	a.Register(in)
	if len(l.Snapshot()) != 7 {
		t.Fatal("upload did not propagate")
	}
	if d, err := l.Detail(in.Item.ID, 0); err != nil || d.Text != "upload" {
		t.Fatal(d, err)
	}
	f, err := l.File(items[2].ID)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if l.Detach("a") != a || l.Detach("a") != nil || len(l.Snapshot()) != 4 {
		t.Fatal("detach")
	}
	for _, it := range a.Snapshot() {
		if _, ok := l.Lookup(it.ID); ok {
			t.Error("stale lookup")
		}
		if _, err := l.Detail(it.ID, 0); err == nil || l.CheckPage(it.ID, 0) == nil {
			t.Error("stale detail or cache")
		}
		if g, err := l.File(it.ID); err == nil {
			g.Close()
			t.Error("stale stream")
		}
	}
	if err := a.Close(); err != nil {
		t.Fatal(err)
	}
	if got, err := io.ReadAll(f); err != nil || string(got) != "same movie" {
		t.Fatal("lost pinned descriptor", err)
	}
	again, err := OpenScoped(t.Context(), dir, "a")
	if err != nil {
		t.Fatal(err)
	}
	if err := l.Attach("a", again); err != nil {
		again.Close()
		t.Fatal(err)
	}
	if _, ok := l.Lookup(items[2].ID); !ok {
		t.Fatal("reattach lost identity")
	}
	if err := l.Close(); err != nil {
		t.Fatal(err)
	}
	if _, err := again.root.Stat("."); err == nil {
		t.Fatal("leaked child root")
	}
	if _, err := b.root.Stat("."); err == nil {
		t.Fatal("leaked other root")
	}
}

func TestScopedLifecycle(t *testing.T) {
	l, _ := scopeFixture(t, "one", "")
	a, dir := scopeFixture(t, "two", "a")
	b, _ := scopeFixture(t, "three", "b")
	st, err := os.Stat(filepath.Join(dir, "story.txt"))
	if err != nil {
		t.Fatal(err)
	}
	if hidden, err := OpenScoped(t.Context(), dir, "private", st); err == nil {
		hidden.Close()
		t.Fatal("private file was indexed")
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := OpenScoped(ctx, dir, "a"); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
	for _, key := range []string{"", "a\x00bad"} {
		if bad, err := OpenScoped(t.Context(), dir, key); err == nil {
			bad.Close()
			t.Error("invalid key")
		}
	}
	if l.Attach("a", nil) == nil || l.Attach("a", l) == nil || l.Attach("b", a) == nil || a.Attach("b", b) == nil {
		t.Fatal("invalid attachment")
	}
	if l.Attach("a", a) != nil || l.Attach("a", a) == nil {
		t.Fatal("duplicate key")
	}
	second, _ := scopeFixture(t, "other", "")
	if second.Attach("a", a) == nil || a.Close() == nil {
		t.Fatal("conflicting ownership")
	}
	if err := b.Close(); err != nil || l.Attach("b", b) == nil {
		t.Fatal("attached closed child")
	}
}

func TestConcurrentScopedReads(t *testing.T) {
	l, _ := scopeFixture(t, "one", "")
	a, _ := scopeFixture(t, "two", "a")
	movie, book := a.Items[0].ID, a.Items[1].ID
	if err := l.Attach("a", a); err != nil {
		t.Fatal(err)
	}
	var ready, wg sync.WaitGroup
	ready.Add(4)
	for range 4 {
		wg.Go(func() {
			if d, e := l.Detail(movie, 0); e != nil || len(d.Captions) != 1 || d.Captions[0].Text != "two" {
				t.Error("initial read", e)
			}
			ready.Done()
			for range 50 {
				if n := len(l.Snapshot()); n != 2 && n != 4 {
					t.Error(n)
				}
				if d, err := l.Detail(movie, 0); err == nil && (len(d.Captions) != 1 || d.Captions[0].Text != "two") {
					t.Error("wrong captions")
				}
				if d, err := l.Detail(book, 0); err == nil && d.Text != "same book" {
					t.Error("wrong text")
				}
			}
		})
	}
	ready.Wait()
	for range 50 {
		if l.Detach("a") != a || l.Attach("a", a) != nil {
			t.Fatal("switch")
		}
	}
	wg.Wait()
}
