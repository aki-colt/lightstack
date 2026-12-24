package legacy

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"github.com/aki-colt/lightstack/internal/media"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/aki-colt/lightstack/internal/wire"
)

func TestVersionAndAnchors(t *testing.T) {
	f := File{"dir/file.txt", strings.Repeat("a", 64), 321, 77, 5}
	if !(Inventory{1, "@NAS/library", []File{f}}).Valid() {
		t.Fatal("valid inventory rejected")
	}
	for _, p := range []string{"../dir", "C:/dir", "/dir", ".", "a//b", "a\\b"} {
		bad := f
		bad.Path = p
		if (Inventory{1, "", []File{bad}}).Valid() {
			t.Fatalf("invalid path %q", p)
		}
	}
	id, version := f.identity("@NAS/library")
	if id != key("小说", "@NAS/library/dir/file.txt") || version != key("@NAS/library/dir/file.txt/5/321/77") {
		t.Fatal("prefix identity mismatch")
	}
	text := oldText([]byte("<html><head>ignored</head><body><p>First</p><p>" + strings.Repeat("书", 700) + "</p><p>第二章</p></body></html>"))
	if strings.Contains(text, "ignored") {
		t.Fatal("invalid chapter extraction")
	}
	offsets := map[string]int64{}
	addText(offsets, version, "book.xhtml", 720, text)
	for byteIndex, page := range map[int]int64{0: 2, 1800: 3, 2107: 3} {
		anchor := key(version, "book.xhtml", fmt.Sprint(byteIndex))
		if got, ok := offsets[anchor]; !ok || got != page {
			t.Fatal(byteIndex, got, ok)
		}
	}
	if _, ok := milliseconds(wire.Item{Kind: "video", DurationMS: 1800}, 2); ok {
		t.Fatal("out of range")
	}
	if pos, ok := milliseconds(wire.Item{Kind: "video", DurationMS: 1800}, 1.6546); !ok || pos != 1655 {
		t.Fatal(pos, ok)
	}
}

func TestFolderGraph(t *testing.T) {
	p := Plan{Report: Report{Omitted: map[string]int{}}, Works: map[string]*Work{"item": {}}}
	s := snapshot{Folders: map[string]string{"a": "A", "b": "B", "c": "C"}, Edges: map[string]bool{"root/a": true, "root/b": true, "a/c": true, "b/c": true, "c/item": true}}
	if e := p.collections(s); e != nil || strings.Join(p.Works["item"].Folders, ",") != "A/C,B/C" {
		t.Fatal(e, p)
	}
	s.Edges["c/a"] = true
	if p.collections(s) == nil {
		t.Fatal("cycle")
	}
	delete(s.Edges, "c/a")
	s.Folders["b"] = "A"
	if p.collections(s) == nil {
		t.Fatal("ambiguous path")
	}
}

func TestComicCorruptionAndPriorMarks(t *testing.T) {
	dir := t.TempDir()
	var b bytes.Buffer
	z := zip.NewWriter(&b)
	f, e := z.Create("bad.png")
	if e != nil {
		t.Fatal(e)
	}
	f.Write([]byte("not an image"))
	if e = z.Close(); e != nil {
		t.Fatal(e)
	}
	var inv Inventory
	inv.Version = 1
	for name, data := range map[string][]byte{"book.txt": []byte("rain"), "comic.cbz": b.Bytes()} {
		if err := os.WriteFile(filepath.Join(dir, name), data, 0600); err != nil {
			t.Fatal(err)
		}
		inv.Files = append(inv.Files, File{Path: name, SHA256: fmt.Sprintf("%x", sha256.Sum256(data)), Size: int64(len(data)), Inode: 1, ModNS: 22})
	}
	lib, e := media.Open(dir)
	if e != nil {
		t.Fatal(e)
	}
	defer lib.Close()
	s := snapshot{Root: "/media", Marks: map[string]location{}, Bookmarks: map[string][]location{}, PriorMarks: map[string][]location{}}
	for _, f := range inv.Files {
		id, version := f.identity("")
		if f.Path == "book.txt" {
			s.Marks[id] = location{Anchor: "stale"}
			s.PriorMarks[id] = []location{{Anchor: key(version, "", "0")}, {Anchor: "older"}}
		} else {
			m := location{ID: "B", Name: "bad page", Anchor: key(version, "bad.png", "0")}
			s.Marks[id] = m
			s.Bookmarks[id] = []location{m}
		}
	}
	manifest, _ := json.Marshal(inv)
	state, _ := json.Marshal(s)
	plan, e := Build(t.Context(), lib, manifest, state)
	if e != nil || plan.Progress != 1 || plan.Bookmarks != 0 || plan.Skipped != 4 {
		t.Fatal(plan.Report, e)
	}
}
