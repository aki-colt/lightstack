package media

import (
	"context"
	"encoding/binary"
	"errors"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/aki-colt/lightstack/internal/paths"
)

func silentWave() []byte {
	b := make([]byte, 44+16000)
	copy(b, "RIFF")
	le := binary.LittleEndian
	le.PutUint32(b[4:], uint32(len(b)-8))
	copy(b[8:], "WAVEfmt ")
	le.PutUint32(b[16:], 16)
	le.PutUint16(b[20:], 1)
	le.PutUint16(b[22:], 1)
	le.PutUint32(b[24:], 8000)
	le.PutUint32(b[28:], 16000)
	le.PutUint16(b[32:], 2)
	le.PutUint16(b[34:], 16)
	copy(b[36:], "data")
	le.PutUint32(b[40:], 16000)
	return b
}

func TestReadOnlyAudio(t *testing.T) {
	dir := t.TempDir()
	l, err := Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	name := "Silence (2026).WAV"
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, silentWave(), 0600); err != nil {
		t.Fatal(err)
	}
	st, err := os.Lstat(path)
	if err != nil {
		t.Fatal(err)
	}
	inspect := func() (file, error) { return l.inspectAudio(t.Context(), name, ".wav", st) }
	x, err := inspect()
	if err != nil || x.item.ID == "" || x.item.Kind != "audio" || x.item.Year != 2026 || x.item.DurationMS != 1000 {
		t.Fatal(x.item, err)
	}
	again, err := inspect()
	if err != nil || again.item.ID != x.item.ID {
		t.Fatal("unstable audio ID", err)
	}
	l.files[x.item.ID] = x
	if _, err := l.Detail(x.item.ID, 300); err != nil || l.VideoContentType(x.item.ID) != "audio/wav" {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := l.inspectAudio(ctx, name, ".wav", st); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
	l.private = []os.FileInfo{st}
	if _, err := inspect(); !errors.Is(err, paths.ErrPrivate) {
		t.Fatal(err)
	}
	l.private = nil
	if err := os.WriteFile(path, silentWave()[:128], 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := inspect(); !errors.Is(err, fs.ErrInvalid) {
		t.Fatal(err)
	}
	if f, err := l.File(x.item.ID); err == nil {
		f.Close()
		t.Fatal("stale audio file")
	}
	st, err = os.Lstat(path)
	if err != nil {
		t.Fatal(err)
	}
	if y, err := inspect(); err != nil || y.item.ID != "" {
		t.Fatal("truncated wave accepted", err)
	}
}

func TestAudioHeadersAndMIME(t *testing.T) {
	dir := t.TempDir()
	l, err := Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	for ext, want := range map[string]string{
		".mp3": "audio/mpeg", ".m4a": "audio/mp4", ".aac": "audio/aac", ".flac": "audio/flac",
		".wav": "audio/wav", ".ogg": "audio/ogg", ".opus": "audio/ogg", ".oga": "audio/ogg",
	} {
		t.Run(ext, func(t *testing.T) {
			if audioMIME(ext) != want || !supported(ext) {
				t.Fatal("audio filter or upload policy", ext)
			}
			name := "silent" + ext
			path := filepath.Join(dir, name)
			if err := os.WriteFile(path, make([]byte, 4096), 0600); err != nil {
				t.Fatal(err)
			}
			inspect := func() file {
				st, err := os.Lstat(path)
				if err != nil {
					t.Fatal(err)
				}
				x, err := l.inspectAudio(t.Context(), name, ext, st)
				if err != nil {
					t.Fatal(err)
				}
				return x
			}
			if inspect().item.ID != "" {
				t.Fatal("invalid header accepted")
			}
			if os.Getenv("LIGHTSTACK_TEST_AUDIO") != "1" {
				return
			}
			ff, err := exec.LookPath("ffmpeg")
			if err != nil {
				t.Skip("optional silence fixture generator unavailable")
			}
			cmd := exec.CommandContext(t.Context(), ff, "-nostdin", "-v", "error", "-f", "lavfi", "-i", "anullsrc=r=44100:cl=mono", "-t", "1", "-y", path)
			if b, err := cmd.CombinedOutput(); err != nil {
				t.Fatalf("%v %s", err, b)
			}
			x := inspect()
			if x.item.ID == "" || x.item.Kind != "audio" {
				t.Fatal(x.item)
			}
			l.files[x.item.ID] = x
			if l.VideoContentType(x.item.ID) != want {
				t.Fatal("wrong playback MIME")
			}
		})
	}
}
