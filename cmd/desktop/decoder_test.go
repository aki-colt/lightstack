package main

import (
	"errors"
	"strings"
	"testing"
)

func TestDecoderHints(t *testing.T) {
	for _, v := range []struct{ system, reason, expected string }{
		{"linux", "video: GStreamer has no decoder for video/x-h264", "H.264"},
		{"linux", "video: GStreamer has no decoder for video/x-h265", "H.265"},
		{"linux", "video: Your GStreamer installation is missing a plug-in.", "gstreamer1.0"},
		{"linux", "video: missing decoder for audio/mpeg, mpegversion=(int)4", "AAC"},
		{"linux", "video: GStreamer has no playbin or appsink", "gstreamer1.0-plugins-base"},
		{"linux", "connection refused", "fallback"},
		{"windows", "GStreamer has no decoder for video/x-h264", "fallback"},
		{"js", "missing plugin", "fallback"},
	} {
		got := decoderMessage(v.system, errors.New(v.reason+" private-token"), "fallback")
		if !strings.Contains(got, v.expected) || strings.Contains(got, "private-token") {
			t.Errorf("%q: %s", v.reason, got)
		}
	}
}
