package app

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/aki-colt/lightstack/internal/wire"
)

func TestSubtitleAccounts(t *testing.T) {
	ctx := context.Background()
	dir, db := t.TempDir(), filepath.Join(t.TempDir(), "state.db")
	write := func(name, data string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(dir, name), []byte(data), 0600); err != nil {
			t.Fatal(err)
		}
	}
	write("Moon.mp4", "sample")
	const ass = "[Script Info]\nPlayResX: 640\nPlayResY: 360\n[Events]\nDialogue: 0,0:00:00.00,0:00:02.25,Default,,0,0,0,,Hello"
	write("Moon.zh-CN.ass", ass)
	write("Moon.vtt", "WEBVTT\n\n00:00:00.000 --> 00:00:01.000\nVTT")
	write("Manual.ass", ass)
	write(".private.ass", ass)
	write("Moon.partial.ass", ass)
	write("Bad.ass", "not subtitles")
	if e := os.Symlink(filepath.Join(dir, "Manual.ass"), filepath.Join(dir, "linked.ass")); e != nil {
		t.Log("Symlink fixture unavailable", e)
	}
	write("Huge.ass", string(make([]byte, (2<<20)+1)))
	open := func() *App {
		a, e := Open(ctx, dir, "sqlite", db)
		if e != nil {
			t.Fatal(e)
		}
		return a
	}
	a := open()
	defer func() { a.Close() }()
	id := a.Media.Items[0].ID
	run := func(user, choice string, fail bool) *wire.Subtitles {
		t.Helper()
		c := wire.Command{Op: "subtitles.list", Item: id}
		if choice != "" {
			c.Op = "subtitles.select"
			c.SubtitleID = choice
		}
		r, e := a.Run(ctx, user, "session", c)
		if (e != nil) != fail {
			t.Fatalf("%s %v", choice, e)
		}
		return r.Subtitles
	}
	s := run("alice", "", false)
	if s == nil || len(s.Tracks) != 4 || s.Tracks[0].Name != "Moon.zh-CN.ass" || s.Active != s.Tracks[0].ID || len(s.Script.Lines) != 1 {
		t.Fatalf("%+v", s)
	}
	for _, tr := range s.Tracks {
		switch tr.Name {
		case "Manual.ass":
			run("bob", tr.ID, false)
		case "Bad.ass":
			run("bob", tr.ID, true)
		case "Moon.vtt":
			if len(run("alice", tr.ID, false).Cues) != 1 {
				t.Fatal("vtt")
			}
		}
	}
	run("bob", "../Manual.ass", true)
	run("alice", "off", false)
	a.Close()
	a = open()
	if v := run("alice", "", false); v.Active != "" || v.Choice != "off" {
		t.Fatal(v)
	}
	if v := run("bob", "", false); v.Choice == "auto" || v.Active != v.Choice {
		t.Fatal(v)
	}
	if err := os.Remove(filepath.Join(dir, "Manual.ass")); err != nil {
		t.Fatal(err)
	}
	if v := run("bob", "", false); v.Active != "" || !v.Unavailable {
		t.Fatal(v)
	}
	if v := run("alice", "auto", false); v.Active == "" {
		t.Fatal(v)
	}
}
