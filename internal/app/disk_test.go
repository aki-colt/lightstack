//go:build darwin || linux

package app

import (
	"bytes"
	"crypto/rand"
	"errors"
	imagepkg "image"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/aki-colt/lightstack/internal/store"
	"github.com/aki-colt/lightstack/internal/wire"
)

func TestDiskWorkflow(t *testing.T) {
	ctx := t.Context()
	home, one, two, other := t.TempDir(), t.TempDir(), t.TempDir(), t.TempDir()
	db := filepath.Join(t.TempDir(), "state.db")
	start := func() *App {
		a, e := Open(ctx, home, "sqlite", db)
		if e != nil {
			t.Fatal(e)
		}
		if e = a.ConfigureImports(nil, []string{"owner"}); e != nil {
			t.Fatal(e)
		}
		e = a.ConfigureManaged(ctx, FolderGrants{Trees: []string{"One=" + one, "Two=" + two}, Managers: []string{"owner"}, WatchStorage: []string{"One", "Two"}, Initial: []wire.ScanRoot{{Path: "One", Storage: true}, {Path: "Two", Storage: true}}, WatchPrefix: "nas-"})
		if e != nil {
			t.Fatal(e)
		}
		return a
	}
	a := start()
	defer func() { a.Close() }()
	run := func(c wire.Command) wire.Reply {
		t.Helper()
		r, e := a.Run(ctx, "owner", "tab", c)
		if e != nil {
			t.Fatal(c.Op, e)
		}
		return r
	}
	lib := func() wire.Reply { return run(wire.Command{Op: "library"}) }
	rev := lib().FolderRevision
	disk := func(op, dir, name, target, stamp string) wire.Reply {
		t.Helper()
		return run(wire.Command{Op: "disk." + op, Revision: rev, FolderPath: dir, Folder: name, To: target, Stamp: stamp})
	}
	mkdir := func(dir, name string) { disk("mkdir", dir, name, "", "") }
	mkdir("One", "音乐")
	mkdir("One/音乐", "第二卷")
	dir := "One/音乐/第二卷"
	m := wire.Upload{FolderRevision: rev, Operation: rand.Text(), Count: 1, Destination: dir, Author: "writer", Tags: "summer,sea", Folders: []string{"A", "B"}}
	body := strings.Repeat("chapter", 3000)
	send := func() (wire.Item, error) { return a.Import(ctx, "owner", m, source("原名.TXT", []byte(body))) }
	item, e := send()
	if e != nil {
		t.Fatal(e)
	}
	file := filepath.Join(one, "音乐", "第二卷", "原名.TXT")
	check := func(f string) {
		t.Helper()
		b, e := os.ReadFile(f)
		if e != nil || string(b) != body {
			t.Fatal("bytes", e)
		}
	}
	check(file)
	if v, e := send(); e != nil || v.ID != item.ID {
		t.Fatal("lost replay", e)
	}
	m.Operation = rand.Text()
	if _, e := send(); !errors.Is(e, store.ErrConflict) {
		t.Fatal("overwritten", e)
	}
	check(file)
	v := lib()
	if len(v.Memberships) != 2 || len(v.Items) != 1 || v.Items[0].Author != "writer" {
		t.Fatal("metadata or duplicate")
	}
	r := run(wire.Command{Op: "claim", Item: item.ID})
	run(wire.Command{Op: "save", Item: item.ID, Epoch: r.Epoch, Seq: 1, Position: 1})
	ls := func(dir string) []wire.DiskEntry { return disk("list", dir, "", "", "").Disk.Entries }
	files := ls(dir)
	if len(files) != 1 || files[0].Item != item.ID || files[0].Name != "原名.TXT" {
		t.Fatal(files)
	}
	disk("move", dir, "原名.TXT", dir+"/新名.TXT", files[0].Stamp)
	disk("move", "One/音乐", "第二卷", "Two/新卷", ls("One/音乐")[0].Stamp)
	check(filepath.Join(two, "新卷", "新名.TXT"))
	a.Close()
	a = start()
	if err := a.refresh(ctx, time.Now(), true); err != nil {
		t.Fatal(err)
	}
	if r := lib(); len(r.Items) != 1 || r.Items[0].ID != item.ID {
		t.Fatal("moved upload did not survive immediate restart")
	}
	for i := 2; i <= 4; i++ {
		if e = a.refresh(ctx, time.Now().Add(time.Duration(i)*time.Minute), true); e != nil {
			t.Fatal(e)
		}
	}
	v = lib()
	if len(v.Items) != 1 || v.Items[0].ID != item.ID || v.Items[0].Tags != "summer,sea" || len(v.Memberships) != 2 || run(wire.Command{Op: "claim", Item: item.ID}).Position != 1 {
		t.Fatal("lost associations", v.Items)
	}
	// A second independent upload at the freed path must not inherit private associations.
	m.Operation = rand.Text()
	mkdir("One/音乐", "第二卷")
	m.Folders = nil
	m.Tags = "sea"
	second, e := send()
	if e != nil || second.ID == item.ID {
		t.Fatal("new file reused the moved identity", e)
	}
	if n := len(lib().Items); n != 2 {
		t.Fatal("second file missing", n)
	}
	list := ls(dir)
	if _, e = a.Run(ctx, "owner", "tab", wire.Command{Op: "disk.move", Revision: rev, FolderPath: dir, Folder: list[0].Name, Stamp: list[0].Stamp, To: "Two/新卷/新名.TXT"}); !errors.Is(e, store.ErrConflict) {
		t.Fatal("move overwrote destination", e)
	}
	check(file)
	check(filepath.Join(two, "新卷", "新名.TXT"))
	m.Operation = rand.Text()
	v = lib()
	if len(v.Memberships) != 2 {
		t.Fatal("duplicate inherited collection")
	}
	run(wire.Command{Op: "metadata.set", Item: item.ID, Revision: item.ID, Upload: wire.Upload{Title: "changed", Tags: "summer"}})
	approve := wire.Command{Op: "preview", Edge: v.Memberships[0].ID, Revision: v.Extension.Revision}
	approve.Preview = run(approve).Preview
	approve.Op = "unlink"
	run(approve)
	if len(lib().Memberships) != 1 {
		t.Fatal("overbroad removal")
	}
	check(filepath.Join(two, "新卷", "新名.TXT"))
	m.Operation = rand.Text()
	m.OutputName = "child.TXT"
	m.Relative = "Album/Part 1"
	if _, e = send(); e != nil {
		t.Fatal(e)
	}
	check(filepath.Join(one, "音乐", "第二卷", "Album", "Part 1", "child.TXT"))
	m.Operation = rand.Text()
	m.Relative = "../escape"
	if _, e = send(); e == nil {
		t.Fatal("untrusted relative path")
	}
	m.Relative = ""
	if e = os.Symlink(other, filepath.Join(one, "escape")); e != nil {
		t.Skip("no link permission")
	}
	for _, p := range []string{"One/escape", "One/../Two", "Unknown", "One/.hidden"} {
		m.Destination = p
		if _, e = send(); e == nil {
			t.Fatal("escaped", p)
		}
	}
	if _, e := a.Run(ctx, "guest", "tab", wire.Command{Op: "disk.list", FolderPath: "One", Revision: rev}); !errors.Is(e, ErrForbidden) {
		t.Fatal("authorization", e)
	}
}

func TestDiskCatalog(t *testing.T) {
	ctx := t.Context()
	a, err := Open(ctx, t.TempDir(), "sqlite", filepath.Join(t.TempDir(), "db"))
	if err != nil {
		t.Fatal(err)
	}
	defer a.Close()
	dir := t.TempDir()
	if err = os.WriteFile(filepath.Join(dir, "IMG_001.txt"), []byte("unknown"), 0600); err != nil {
		t.Fatal(err)
	}
	if err = a.ConfigureImports(nil, []string{"owner"}); err != nil {
		t.Fatal(err)
	}
	if err = a.ConfigureManaged(ctx, FolderGrants{Trees: []string{"One=" + dir}, Managers: []string{"owner"}, WatchStorage: []string{"One"}, Initial: []wire.ScanRoot{{Path: "One", Storage: true}}}); err != nil {
		t.Fatal(err)
	}
	for i := 2; i <= 3; i++ {
		if e := a.RefreshFolders(ctx, time.Now().Add(time.Duration(i)*time.Minute)); e != nil {
			t.Fatal(e)
		}
	}
	call := func(c wire.Command) wire.Reply {
		r, e := a.Run(ctx, "owner", "s", c)
		if e != nil {
			t.Fatal(e)
		}
		return r
	}
	r := call(wire.Command{Op: "library"})
	if !r.Items[0].Unsorted {
		t.Fatal("loose file automatically became a work")
	}
	item := r.Items[0]
	call(wire.Command{Op: "metadata.set", Item: item.ID, Revision: item.MetadataRevision, Upload: wire.Upload{Title: "chapter", Tags: "summer,sea"}})
	if call(wire.Command{Op: "library"}).Items[0].Unsorted {
		t.Fatal("edited item still hidden")
	}
	image := wire.Upload{Physical: true, Operation: rand.Text(), FolderRevision: r.FolderRevision, Destination: "One", Count: 1}
	var buf bytes.Buffer
	if err := png.Encode(&buf, imagepkg.NewRGBA(imagepkg.Rect(0, 0, 20, 20))); err != nil {
		t.Fatal(err)
	}
	v, e := a.Import(ctx, "owner", image, source("cover.png", buf.Bytes()))
	if e != nil {
		t.Fatal(e)
	}
	r = call(wire.Command{Op: "library"})
	if r.Items[0].CoverID != v.ID {
		t.Fatal("missing cover")
	}
	if len(call(wire.Command{Op: "thumbnail", Item: v.ID}).Picture) == 0 {
		t.Fatal("thumbnail missing")
	}
}

// Recreate a pre-visible watch receipt using the original object writer.
func TestHiddenReceiptAlongsideVisibleUpload(t *testing.T) {
	ctx := t.Context()
	home, disk, db := t.TempDir(), t.TempDir(), filepath.Join(t.TempDir(), "state.db")
	start := func() *App {
		a, e := Open(ctx, home, "sqlite", db)
		if e != nil {
			t.Fatal(e)
		}
		if e = a.ConfigureImports(nil, []string{"owner"}); e != nil {
			t.Fatal(e)
		}
		if e = a.ConfigureManaged(ctx, FolderGrants{Trees: []string{"Video=" + disk}, Managers: []string{"owner"}, Initial: []wire.ScanRoot{{Path: "Video", Storage: true}}, WatchStorage: []string{"Video"}, WatchPrefix: "nas-"}); e != nil {
			t.Fatal(e)
		}
		return a
	}
	a := start()
	m := wire.Upload{FolderRevision: a.scan.revision, Operation: rand.Text(), Title: "legacy", Destination: "Video", Count: 1}
	a.scan.watched["Video"] = false
	old, e := a.Import(ctx, "owner", m, source("prior.txt", []byte("original")))
	if e != nil {
		t.Fatal(e)
	}
	a.Close()
	a = start()
	defer a.Close()
	if e = a.RefreshFolders(ctx, time.Now()); e != nil {
		t.Fatal(e)
	}
	if it, ok := a.Media.Lookup(old.ID); !ok || it.Title != "legacy" {
		t.Fatal("old work unreachable")
	}
	m.Operation = rand.Text()
	m.Title = "new"
	if _, e = a.Import(ctx, "owner", m, source("prior.txt", []byte("new"))); e != nil {
		t.Fatal(e)
	}
	if names, e := os.ReadDir(filepath.Join(disk, objects)); e != nil || len(names) != 1 {
		t.Fatal("changed hidden objects")
	}
	if data, e := os.ReadFile(filepath.Join(disk, "prior.txt")); e != nil || string(data) != "new" {
		t.Fatal("wrong visible bytes")
	}
	if len(a.Media.Snapshot()) != 2 {
		t.Fatal("missing or duplicate entry")
	}
}
