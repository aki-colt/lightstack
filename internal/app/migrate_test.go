package app

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/aki-colt/lightstack/internal/wire"
)

func TestOfflineMigration(t *testing.T) {
	ctx := t.Context()
	dir := t.TempDir()
	file := func(n string) string { return filepath.Join(dir, n) }
	if e := os.Mkdir(file("copy"), 0700); e != nil {
		t.Fatal(e)
	}
	write := func(name string, v any) {
		b, e := json.Marshal(v)
		if e != nil {
			t.Fatal(e)
		}
		if e = os.WriteFile(file(name), b, 0600); e != nil {
			t.Fatal(e)
		}
	}
	text := strings.Repeat("墨", 720) + "第三页"
	save := func(v string) {
		if e := os.WriteFile(file("copy/Home.txt"), []byte(v), 0600); e != nil {
			t.Fatal(e)
		}
	}
	save(text)
	hash := func(s string) string { return fmt.Sprintf("%x", sha256.Sum256([]byte(s))) }
	edition := hash(fmt.Sprintf("Home.txt/42/%d/77", len(text)))[:24]
	id := hash("小说\x00Home.txt")[:24]
	anchor := hash(edition + "\x00\x001800")[:24]
	type obj = map[string]any
	inv := obj{"Path": "Home.txt", "Inode": 42, "Size": len(text), "ModNS": 77, "SHA256": hash(text)}
	write("inventory.json", obj{"Version": 1, "Files": []obj{inv}})
	record := obj{"Root": "/media", "Folders": obj{"a": "Outer", "b": "Inner"}, "Edges": obj{"root/a": true, "a/b": true, "b/" + id: true, "a/" + id: true}, "Records": obj{id: obj{"Title": "Homecoming", "Author": "Writer"}}, "Marks": obj{id: obj{"Anchor": anchor}}, "Bookmarks": obj{id: []obj{{"ID": "B", "Name": "Bookmark", "Description": "Note", "Anchor": anchor, "Page": 17}}}}
	write("record.json", record)
	m := Migration{Media: file("copy"), Legacy: file("record.json"), Inventory: file("inventory.json"), State: file("next.db"), Account: "reader"}
	p, e := Migrate(ctx, m)
	if e != nil || p.Applied || p.Progress != 1 || p.Bookmarks != 1 || p.Folders != 2 || p.Metadata != 1 || p.Skipped != 0 || p.Fingerprint == "" {
		t.Fatal(p, e)
	}
	absent := func() {
		if _, err := os.Stat(m.State); !os.IsNotExist(err) {
			t.Fatal("unexpected output")
		}
	}
	absent()
	m.Apply = p.Fingerprint
	save(strings.Repeat("a", len(text)))
	if _, e = Migrate(ctx, m); e == nil {
		t.Fatal("accepted changed file")
	}
	absent()
	save(text)
	cancelCtx, cancel := context.WithCancel(ctx)
	cancel()
	if _, e = Migrate(cancelCtx, m); e == nil {
		t.Fatal("accepted canceled apply")
	}
	absent()
	if got, e := Migrate(ctx, m); e != nil || !got.Applied {
		t.Fatal(got, e)
	}
	if _, e = Migrate(ctx, m); e == nil {
		t.Fatal("overwrote previous output")
	}
	a, e := Open(ctx, m.Media, "sqlite", m.State)
	if e != nil {
		t.Fatal(e)
	}
	defer a.Close()
	run := func(user, op, id string) wire.Reply {
		r, e := a.Run(ctx, user, "session", wire.Command{Op: op, Item: id})
		if e != nil {
			t.Fatal(e)
		}
		return r
	}
	lib := run("reader", "library", "")
	if len(lib.Items) != 1 || len(lib.Memberships) != 2 || lib.Items[0].Author != "Writer" || lib.Items[0].Title != "Homecoming" {
		t.Fatal(lib)
	}
	it := lib.Items[0].ID
	if len(run("other", "library", "").Memberships) != 0 || run("other", "claim", it).Position != 0 {
		t.Fatal("cross-account migration")
	}
	if run("reader", "claim", it).Position != 1 {
		t.Fatal("wrong byte to page mapping")
	}
	marks := run("reader", "bookmarks", it).Bookmarks
	if len(marks) != 1 || marks[0].Description != "Note" || marks[0].Position != 1 {
		t.Fatal(marks)
	}
	m.State = file("partial.db")
	m.Apply = ""
	record["Marks"] = obj{id: obj{"Anchor": "missing"}}
	write("record.json", record)
	p, e = Migrate(ctx, m)
	if e != nil || p.Skipped == 0 {
		t.Fatal(p, e)
	}
	m.Apply = p.Fingerprint
	if _, e = Migrate(ctx, m); e == nil {
		t.Fatal("published incomplete profile without permission")
	}
	absent()
	m.AllowPartial = true
	if p, e = Migrate(ctx, m); e != nil || !p.Applied {
		t.Fatal(p, e)
	}
}
