//go:build !js

package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/aki-colt/lightstack/internal/client"
	"github.com/egoist/mygo/audio"
	_ "github.com/egoist/mygo/audio/flac"
	_ "github.com/egoist/mygo/audio/mp3"
	_ "github.com/egoist/mygo/audio/vorbis"
	"github.com/egoist/mygo/ui"
)

type nativeAudio struct{ *audio.Player }

func (nativeAudio) Ready() bool     { return true }
func (nativeAudio) Buffering() bool { return false }
func (p nativeAudio) Err() error {
	if p.Playing() && audio.Err() != nil {
		return audio.Err()
	}
	return p.Player.Err()
}

func (x *screen) audioPlayer(q *progress) {
	ctx, cancel := context.WithCancel(context.Background())
	ui.OnCleanup(cancel)
	remote, api := x.remote, x.api
	loaded := ui.NewSignal(false)
	var p *audio.Player
	var view string
	if remote != nil {
		view = remote.ViewID()
	}
	go func() {
		var source io.ReadSeekCloser
		var err error
		if remote != nil {
			source, err = openRemoteAudio(ctx, remote, view, q.item)
		} else {
			source, err = api.(local).Media.File(q.item)
		}
		var player *audio.Player
		if err == nil {
			player, err = audio.OpenStream(source)
			if err != nil {
				source.Close()
			}
		}
		x.context.Post(func() {
			if q.closed || ctx.Err() != nil {
				if player != nil {
					player.Close()
				}
				return
			}
			p = player
			loaded.Set(true)
		})
	}()
	ui.Dynamic(func() {
		if !loaded.Get() {
			button(tr("common.back"), q.discard)
			note(tr("common.loadingAudio"))
		} else if p == nil {
			button(tr("common.back"), q.discard)
			note(tr("common.audioUnavailableCheckYourConnectionAnd"))
		} else {
			x.playbackControls(q, nativeAudio{p}, cancel)
		}
	})
}

// The decoder owns one seekable stream. Keep only the most recent block,
// never a complete download or a pathname supplied by the server.
type remoteAudio struct {
	ctx            context.Context
	remote         *client.Remote
	url, view, tag string
	size, offset   int64
	block          []byte
}

type audioSection struct{ *io.SectionReader }

func (audioSection) Close() error { return nil }

func openRemoteAudio(ctx context.Context, r *client.Remote, view, id string) (io.ReadSeekCloser, error) {
	s := &remoteAudio{ctx: ctx, remote: r, view: view, url: r.Base + "stream/" + id + "?view=" + view, tag: `"` + id + `"`}
	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	resp, err := s.request(ctx, http.MethodHead, "")
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK || resp.ContentLength <= 0 {
		return nil, errors.New("audio unavailable")
	}
	s.size = resp.ContentLength
	return audioSection{io.NewSectionReader(s, 0, s.size)}, nil
}

func (s *remoteAudio) request(ctx context.Context, method, interval string) (*http.Response, error) {
	if s.view == "" || s.remote.ViewID() != s.view {
		return nil, client.ErrStale
	}
	req, err := http.NewRequestWithContext(ctx, method, s.url, nil)
	if err != nil {
		return nil, err
	}
	if interval != "" {
		req.Header.Set("Range", interval)
	}
	resp, err := s.remote.HTTP.Do(req)
	if err != nil {
		return nil, err
	}
	if resp.Header.Get("ETag") != s.tag || !strings.HasPrefix(resp.Header.Get("Content-Type"), "audio/") {
		resp.Body.Close()
		return nil, errors.New("audio version unavailable")
	}
	return resp, nil
}

func (s *remoteAudio) ReadAt(buf []byte, off int64) (int, error) {
	n := 0
	for len(buf) > 0 {
		if err := s.ctx.Err(); err != nil {
			return n, err
		}
		if s.remote.ViewID() != s.view {
			return n, client.ErrStale
		}
		if off < 0 || off >= s.size {
			return n, io.EOF
		}
		if off < s.offset || off-s.offset >= int64(len(s.block)) {
			if err := s.fill(off); err != nil {
				return n, err
			}
		}
		count := copy(buf, s.block[off-s.offset:])
		buf = buf[count:]
		n += count
		off += int64(count)
	}
	return n, nil
}

func (s *remoteAudio) fill(off int64) error {
	length := min(s.size-off, 512<<10)
	interval := fmt.Sprintf("%d-%d", off, off+length-1)
	ctx, cancel := context.WithTimeout(s.ctx, 15*time.Second)
	defer cancel()
	resp, err := s.request(ctx, http.MethodGet, "bytes="+interval)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusPartialContent || resp.ContentLength != length || resp.Header.Get("Content-Range") != fmt.Sprintf("bytes %s/%d", interval, s.size) {
		return errors.New("invalid audio range")
	}
	block := make([]byte, length)
	if _, err := io.ReadFull(resp.Body, block); err != nil {
		return err
	}
	s.block, s.offset = block, off
	return nil
}
