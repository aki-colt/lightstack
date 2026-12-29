package main

import "testing"

func TestSubtitleCommands(t *testing.T) {
	for _, choice := range []string{"off", "auto", "0123456789abcdef0123456789abcdef"} {
		q, e := parse([]string{"subtitles", "select", "item", choice}, false)
		if e != nil || q.cmd.Item != "item" || q.cmd.SubtitleID != choice || q.cmd.Target != "" {
			t.Fatal(e)
		}
	}
	if _, e := parse([]string{"subtitles", "select", "item", "../test.ass"}, false); e == nil {
		t.Fatal("path accepted")
	}
}
