package main

import (
	"fmt"
	"strings"
)

// Decoder diagnostics may include private paths and authenticated URLs.
// Only translate known capabilities. Never display the underlying message.
func decoderMessage(system string, err error, fallback string) string {
	if system == "js" && err != nil {
		return browserDecoderMessage(err, fallback)
	}
	if system != "linux" || err == nil {
		return fallback
	}
	msg := strings.ToLower(err.Error())
	if strings.Contains(msg, "no playbin") || strings.Contains(msg, "libgst") {
		return tr("player.gstRuntime")
	}
	if !strings.Contains(msg, "no decoder") && !strings.Contains(msg, "missing decoder") && !strings.Contains(msg, "missing a plug-in") && !strings.Contains(msg, "missing plugin") && !strings.Contains(msg, "missing plug-in") {
		return fallback
	}
	for _, v := range []struct{ caps, codec string }{
		{"video/x-h264", "H.264"}, {"video/x-h265", "H.265"}, {"video/x-av1", "AV1"}, {"video/x-vp9", "VP9"}, {"video/x-vp8", "VP8"}, {"audio/x-aac", "AAC"}, {"audio/mpeg, mpegversion=(int)4", "AAC"},
	} {
		if strings.Contains(msg, v.caps) {
			return fmt.Sprintf(tr("player.gstMissing"), v.codec)
		}
	}
	return tr("player.gstPlugins")
}
