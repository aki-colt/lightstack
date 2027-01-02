package main

import (
	"errors"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestBrowserMovieAudioPolicy(t *testing.T) {
	const risk = "aac-multichannel"
	for _, tc := range []struct {
		risk, platform, userAgent string
		off                       bool
	}{
		{risk, "Win32", "", true},
		{risk, "Win64", "", true},
		{risk, "", "Mozilla/5.0 (Windows NT 10.0; Win64; x64)", true},
		{risk, "MacIntel", "Mozilla/5.0 (Macintosh; Intel Mac OS X)", false},
		{risk, "Linux x86_64", "", false},
		{risk, "Darwin", "", false},
		{"", "Win32", "", false},
		{"aac-stereo", "Win32", "", false},
	} {
		got := browserVideoOnly(tc.risk, tc.platform, tc.userAgent)
		if got != tc.off {
			t.Fatalf("%+v: off=%t", tc, got)
		}
		stream := browserMovieURL("https://example.test/prefix/api/v1/", "item", "test&view", got)
		want := "https://example.test/prefix/api/v1/stream/item?view=test%26view"
		if tc.off {
			want += "&audio=off"
		}
		if stream != want {
			t.Fatal(stream)
		}
	}
}

func TestBrowserMediaErrorHints(t *testing.T) {
	for _, tc := range []struct {
		err  error
		want string
	}{
		{browserMediaError(1), tr("player.browserAborted")},
		{browserMediaError(2), tr("player.browserNetwork")},
		{browserMediaError(3), tr("player.browserDecode")},
		{browserMediaError(4), tr("player.browserUnsupported")},
		{browserMediaError(0), "fallback"},
		{errors.New("video: PIPELINE_ERROR_DECODE: decoder failed private-token"), tr("player.browserDecode")},
		{errors.New("video: MEDIA_ERR_NETWORK: private-token"), tr("player.browserNetwork")},
		{errors.New("video: MEDIA_ERR_SRC_NOT_SUPPORTED: private-token"), tr("player.browserUnsupported")},
		{errors.New("video: unknown private-token"), "fallback"},
	} {
		if got := decoderMessage("js", tc.err, "fallback"); got != tc.want {
			t.Errorf("got %q want %q", got, tc.want)
		}
		if got := decoderMessage("windows", tc.err, "fallback"); got != "fallback" {
			t.Errorf("native detail leaked: %s", got)
		}
	}
}

func TestVideoOnlyNoticeSurvivesControls(t *testing.T) {
	var bar *transportBar
	var toggled bool
	var seek int64
	warning := tr("player.aacVideoOnly")
	win := ui.NewTester(func() {
		bar = newTransportBar(func() { toggled = true }, func(ms int64) bool { seek = ms; return true })
		bar.movie = &ui.VideoPlayer{}
		bar.videoOnly = true
		bar.sync(0, 60000, false)
		bar.render()
	}, 390, 256)
	defer win.Close()
	win.Frame()
	if _, ok := win.AccessByRole(ui.RoleSlider, tr("player.volume")); ok {
		t.Fatal("volume controls on a video-only stream")
	}
	win.Key(0, ui.KeySpace)
	win.Key(0, ui.Key5)
	bar.sync(30000, 60000, true)
	win.Frame()
	if !toggled || seek != 30000 || !win.HasText(warning) {
		t.Fatal(toggled, seek, win.Texts())
	}
}
