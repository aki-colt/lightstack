package main

import (
	"errors"
	"net/url"
	"strings"
)

// Select the stream before creating the video element. The browser can
// instantiate the system audio decoder during preload, even when muted.
func browserVideoOnly(risk, platform, userAgent string) bool {
	return risk == "aac-multichannel" && (strings.HasPrefix(strings.ToLower(platform), "win") || strings.Contains(strings.ToLower(userAgent), "windows"))
}

func browserMovieURL(base, id, view string, videoOnly bool) string {
	stream := base + "stream/" + url.PathEscape(id) + "?view=" + url.QueryEscape(view)
	if videoOnly {
		stream += "&audio=off"
	}
	return stream
}

// MediaError.code values from HTMLMediaElement.error.
type browserMediaError int

const (
	mediaAborted     browserMediaError = 1
	mediaNetwork     browserMediaError = 2
	mediaDecode      browserMediaError = 3
	mediaUnsupported browserMediaError = 4
)

func (browserMediaError) Error() string { return "browser media error" }

func browserDecoderMessage(err error, fallback string) string {
	var code browserMediaError
	if !errors.As(err, &code) {
		// MyGo's detached video element exposes only MediaError.message.
		// Accept explicit error identifiers and never echo the browser text.
		message := strings.TrimPrefix(err.Error(), "video: ")
		id, _, _ := strings.Cut(message, ":")
		switch id {
		case "MEDIA_ERR_ABORTED":
			code = mediaAborted
		case "MEDIA_ERR_NETWORK", "PIPELINE_ERROR_NETWORK":
			code = mediaNetwork
		case "MEDIA_ERR_DECODE", "PIPELINE_ERROR_DECODE":
			code = mediaDecode
		case "MEDIA_ERR_SRC_NOT_SUPPORTED", "DEMUXER_ERROR_NO_SUPPORTED_STREAMS":
			code = mediaUnsupported
		}
	}
	switch code {
	case mediaAborted:
		return tr("player.browserAborted")
	case mediaNetwork:
		return tr("player.browserNetwork")
	case mediaDecode:
		return tr("player.browserDecode")
	case mediaUnsupported:
		return tr("player.browserUnsupported")
	}
	return fallback
}
