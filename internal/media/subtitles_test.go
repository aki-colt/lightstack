package media

import (
	"os"
	"path/filepath"
	"testing"
)

func TestTrackRanking(t *testing.T) {
	for name, rank := range map[string]int{"Zen.ASS": 0, "Zen.zh-Hant.ass": 1, "ZEN.vtt": 2, "Zen.en.forced.VTT": 3, "Zen.02.ass": 4, "Zenith.ass": 4} {
		if got := rankTrack("Zen", name); got != rank {
			t.Errorf("%s rank %v", name, got)
		}
	}
}

func TestSubtitleReplacement(t *testing.T) {
	dir := t.TempDir()
	movie := filepath.Join(dir, "Zen.mp4")
	track := filepath.Join(dir, "Zen.ass")
	data := []byte("[Events]\nDialogue: 0,0:00:00.00,0:00:03.00,Default,,0,0,0,,Hello")
	if e := os.WriteFile(movie, []byte("movie"), 0600); e != nil {
		t.Fatal(e)
	}
	if e := os.WriteFile(track, data, 0600); e != nil {
		t.Fatal(e)
	}
	lib, e := Open(dir)
	if e != nil {
		t.Fatal(e)
	}
	defer lib.Close()
	id := lib.Items[0].ID
	s, e := lib.Subtitles(t.Context(), id, "auto")
	if e != nil || s.Active == "" {
		t.Fatal(e)
	}
	if e := os.Link(track, filepath.Join(t.TempDir(), "elsewhere.ass")); e != nil {
		t.Skip(e)
	}
	v, e := lib.Subtitles(t.Context(), id, s.Active)
	if e != nil || !v.Unavailable || v.Script != nil {
		t.Fatal("hard link read", e)
	}
	if e := os.Rename(movie, movie+".old"); e != nil {
		t.Fatal(e)
	}
	if e := os.WriteFile(movie, []byte("other"), 0600); e != nil {
		t.Fatal(e)
	}
	if _, e := lib.Subtitles(t.Context(), id, "auto"); e == nil {
		t.Fatal("stale video")
	}
}
