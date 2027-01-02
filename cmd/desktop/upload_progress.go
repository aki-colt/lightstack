package main

import (
	"fmt"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type uploadProgress struct {
	sent, total  int64
	index, count int
	name         string
	verifying    bool
}

func (p uploadProgress) percent() int {
	if p.total <= 0 {
		return 0
	}
	return int(p.sent * 100 / p.total)
}

// Browser events include multipart framing. Scale the observed fraction of
// this request by its media bytes before adding previous completed files.
func (p uploadProgress) advance(loaded, length, offset, size int64) uploadProgress {
	if loaded <= 0 || length <= 0 {
		return p
	}
	delta := size
	switch {
	case loaded >= length:
		p.verifying = true
	case length == size:
		// Native reads already count exact media bytes.
		delta = loaded
	default:
		delta = int64(float64(loaded) / float64(length) * float64(size))
	}
	p.sent = max(p.sent, min(p.total, offset+delta))
	return p
}

func uploadBytes(files []chosenFile) int64 {
	var size int64
	for _, f := range files {
		size += f.bytes()
	}
	return size
}

type reportUpload func(loaded, length int64)

// A request owns its reporter until uploadFiles returns. Coalesce frequent
// reader callbacks before posting immutable snapshots to the UI thread.
func (p uploadProgress) reporter(size int64, post func(uploadProgress)) reportUpload {
	offset := p.sent
	var last time.Time
	post(p)
	return func(loaded, length int64) {
		if loaded < length && time.Since(last) < 80*time.Millisecond {
			return
		}
		next := p.advance(loaded, length, offset, size)
		if next != p {
			p = next
			last = time.Now()
			post(p)
		}
	}
}

func uploadIndicator(state *ui.Signal[uploadProgress], cancel func()) {
	ui.Row().Style(full, s.Align(s.Center), s.Gap(12)).Children(func() {
		ui.Text(func() string {
			p := state.Get()
			return fmt.Sprintf(tr("upload.uploadingItem"), p.index, p.count)
		}).Style(s.TextColor(ink), s.Grow(1), s.Shrink(1), s.FontSize(16))
		ui.Text(func() string { return fmt.Sprintf("%d%%", state.Get().percent()) }).Style(s.TextColor(accent), s.FontSize(20), s.FontWeight(s.Weight(600)))
	})
	ui.Text(func() string { return state.Get().name }).Style(full, s.TextColor(ink), s.MaxLines(2)).TooltipTruncated()
	ui.ProgressBar(func() float64 {
		p := state.Get()
		if p.total == 0 {
			return -1
		}
		return float64(p.sent) / float64(p.total)
	}).Label(tr("upload.progress")).Style(full, s.Height(8), s.Radius(2), s.TextColor(accent))
	ui.Row().Style(full, s.Align(s.Center), s.Gap(8)).Children(func() {
		ui.Column().Style(s.Width(0), s.Grow(1), s.Gap(5)).Children(func() {
			ui.Text(func() string {
				p := state.Get()
				return diskSize(p.sent) + " / " + diskSize(p.total)
			}).Style(s.TextColor(quiet), s.FontSize(14))
			ui.Dynamic(func() {
				p := state.Get()
				if p.verifying {
					note(tr("upload.verifying"))
				}
			})
		})
		button(tr("upload.cancelUpload"), cancel)
	})
}
