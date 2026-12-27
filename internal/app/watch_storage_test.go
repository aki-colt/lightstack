package app

import (
	"crypto/rand"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/aki-colt/lightstack/internal/wire"
)

func TestWatchStorage(t *testing.T) {
	ctx := t.Context()
	home, disk, ro := t.TempDir(), t.TempDir(), t.TempDir()
	db := filepath.Join(t.TempDir(), "state.db")
	write := func(name string) {
		if e := os.WriteFile(filepath.Join(disk, name), []byte(strings.Repeat("original text for progress", 1000)), 0600); e != nil {
			t.Fatal(e)
		}
	}
	write("existing.txt")
	write("transfer.partial.txt")
	start := func(writable bool) *App {
		a, e := Open(ctx, home, "sqlite", db)
		if e != nil {
			t.Fatal(e)
		}
		if e = a.ConfigureImports(nil, []string{"owner"}); e != nil {
			t.Fatal(e)
		}
		g := FolderGrants{Trees: []string{"Watch=" + disk, "Locked=" + ro}, Initial: []wire.ScanRoot{{Path: "Watch"}, {Path: "Locked"}}, Managers: []string{"owner"}, ReadOnly: []string{"Locked"}, WatchPrefix: "nas-"}
		if writable {
			g.WatchStorage = []string{"Watch"}
		} else {
			g.ReadOnly = append(g.ReadOnly, "Watch")
		}
		if e = a.ConfigureManaged(ctx, g); e != nil {
			t.Fatal(e)
		}
		return a
	}
	a := start(false)
	defer func() { a.Close() }()
	run := func(c wire.Command) wire.Reply {
		r, e := a.Run(ctx, "owner", "tab", c)
		if e != nil {
			t.Fatal(c.Op, e)
		}
		return r
	}
	view := func() wire.Reply { return run(wire.Command{Op: "library"}) }
	scan := func(step int) {
		if e := a.refresh(ctx, time.Now().Add(time.Duration(step+2)*time.Minute), true); e != nil {
			t.Fatal(e)
		}
	}
	scan(0)
	scan(1)
	if len(view().Items) != 1 {
		t.Fatal("expected one stable item")
	}
	id := view().Items[0].ID
	claim := run(wire.Command{Op: "claim", Item: id})
	run(wire.Command{Op: "save", Item: id, Epoch: claim.Epoch, Seq: 1, Position: 1})
	a.Close()
	a = start(true)
	if len(view().Items) != 0 || len(view().Destinations) != 0 {
		t.Fatal("startup enumerated files or overrode saved selection")
	}
	v := run(wire.Command{Op: "folders.list"}).Folders
	if !v.Roots[0].Watching || v.Roots[0].ReadOnly || !v.Roots[1].ReadOnly {
		t.Fatal(v)
	}
	run(wire.Command{Op: "folders.set", Revision: v.Revision, Roots: []wire.ScanRoot{{Path: "Watch", Storage: true, Primary: true}, {Path: "Locked"}}})
	if names := view().Destinations; len(names) != 1 || names[0] != "Watch" {
		t.Fatal(names)
	}
	u := wire.Upload{FolderRevision: view().FolderRevision, Operation: rand.Text(), Title: "upload", Count: 1, Destination: "Watch"}
	upload := func() {
		if _, e := a.Import(ctx, "owner", u, source("upload.txt", []byte("upload"))); e != nil {
			t.Fatal(e)
		}
	}
	upload()
	scan(0)
	scan(1)
	if len(view().Items) != 2 || run(wire.Command{Op: "claim", Item: id}).Position != 1 {
		t.Fatal("lost ID, position or upload")
	}
	write("incoming.txt")
	scan(2)
	scan(3)
	if len(view().Items) != 3 {
		t.Fatal("background watch missed new file")
	}
	a.Close()
	a = start(true)
	if len(view().Items) != 0 || len(view().Destinations) != 1 {
		t.Fatal("synchronous startup or unavailable destination")
	}
	scan(0)
	if len(view().Items) != 3 {
		t.Fatal("receipt and persisted items must be visible on the first pass")
	}
	scan(1)
	upload()
	if len(view().Items) != 3 {
		t.Fatal("replay or refresh duplicated upload")
	}
	if data, e := os.ReadFile(filepath.Join(disk, "existing.txt")); e != nil || string(data) != strings.Repeat("original text for progress", 1000) {
		t.Fatal("modified original")
	}
}

func TestWatchStorageUploadDuringRefresh(t *testing.T) {
	ctx := t.Context()
	disk := t.TempDir()
	a, e := Open(ctx, t.TempDir(), "sqlite", filepath.Join(t.TempDir(), "state.db"))
	if e != nil {
		t.Fatal(e)
	}
	defer a.Close()
	if e = a.ConfigureImports(nil, []string{"owner"}); e != nil {
		t.Fatal(e)
	}
	if e = a.ConfigureManaged(ctx, FolderGrants{Trees: []string{"Media=" + disk}, Managers: []string{"owner"}, Initial: []wire.ScanRoot{{Path: "Media", Storage: true, Primary: true}}, WatchStorage: []string{"Media"}, WatchPrefix: "nas-"}); e != nil {
		t.Fatal(e)
	}
	u := wire.Upload{FolderRevision: a.scan.revision, Operation: rand.Text(), Title: "one", Destination: "Media", Count: 1}
	started, release := make(chan struct{}), make(chan struct{})
	result := make(chan error, 1)
	go func() {
		next := source("first.txt", []byte("a new work"))
		var once sync.Once
		_, err := a.Import(ctx, "owner", u, func() (string, io.Reader, error) {
			once.Do(func() { close(started); <-release })
			return next()
		})
		result <- err
	}()
	select {
	case <-started:
	case err := <-result:
		t.Fatal(err)
	}
	pass := make(chan error, 1)
	go func() { pass <- a.refresh(ctx, time.Now(), true) }()
	if _, err := a.Import(ctx, "owner", u, source("second.txt", []byte("another work"))); !errors.Is(err, ErrBusy) {
		t.Error("expected busy", err)
	}
	close(release)
	if err := <-result; err != nil {
		t.Error(err)
	}
	if err := <-pass; err != nil {
		t.Error(err)
	}
	if got := a.Media.Snapshot(); len(got) != 1 || got[0].Title != "one" {
		t.Fatal("overlapping refresh", got)
	}
}
