package transport

import (
	"bytes"
	"context"
	"crypto/rand"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"github.com/aki-colt/lightstack/internal/media"
	"github.com/aki-colt/lightstack/internal/wire"
)

func TestMaskedStreamAcrossRangeBoundaries(t *testing.T) {
	raw := []byte("..trak..trak..")
	expected := "..free..free.."
	src := audioMask{bytes.NewReader(raw), []media.AudioRange{{Start: 2, End: 6}, {Start: 8, End: 12}}}
	for start := range raw {
		for end := start + 1; end <= len(raw); end++ {
			b := make([]byte, end-start)
			if n, e := src.ReadAt(b, int64(start)); e != nil || n != len(b) || string(b) != expected[start:end] {
				t.Fatal(start, end, n, e, string(b))
			}
		}
	}
	if string(raw) != "..trak..trak.." {
		t.Fatal("source modified")
	}
	c, stop := context.WithCancel(context.Background())
	guard := guardedFile{io.NewSectionReader(src, 0, int64(len(raw))), c}
	req := httptest.NewRequest("GET", "/stream/example?audio=off", nil)
	req.Header.Set("Range", "bytes=3-9")
	rec := httptest.NewRecorder()
	http.ServeContent(rec, req, "video", time.Time{}, guard)
	if rec.Code != 206 || rec.Body.String() != expected[3:10] || rec.Header().Get("Content-Range") != "bytes 3-9/14" {
		t.Fatal(rec.Code, rec.Body.String(), rec.Header())
	}
	stop()
	if _, err := guard.Read(make([]byte, 1)); err != context.Canceled {
		t.Fatal("revocation", err)
	}
}

func TestVideoOnlyRejectsUnknownAudio(t *testing.T) {
	if r, ok := videoOnly(bytes.NewReader([]byte("unknown")), 7); ok || r != nil {
		t.Fatal("unexpected audio fallback")
	}
}

func TestVideoOnlyBrowserSession(t *testing.T) {
	if os.Getenv("LIGHTSTACK_TEST_MOVIES") != "1" {
		t.Skip("set LIGHTSTACK_TEST_MOVIES=1 with ffmpeg available")
	}
	dir := t.TempDir()
	name := filepath.Join(dir, "test.mp4")
	cmd := exec.CommandContext(t.Context(), "ffmpeg", "-v", "error", "-nostdin", "-f", "lavfi", "-i", "color=c=navy:s=160x96:r=10:d=1", "-f", "lavfi", "-i", "anullsrc=r=48000:cl=7.1:d=1", "-c:a", "aac", "-aac_pce", "1", "-c:v", "libx264", "-threads", "1", name)
	if err := cmd.Run(); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(name)
	if err != nil {
		t.Fatal(err)
	}
	tracks, _ := media.MP4AudioRisk(bytes.NewReader(data), int64(len(data)))
	if len(tracks) != 1 {
		t.Fatal(tracks)
	}
	key := rand.Text()
	h, a := deviceTestHost(t, dir, ":memory:", map[string]string{"test": key})
	id := a.Media.Items[0].ID
	session := browserSession{}.request(t, h, "login", wire.Login{Account: "test", Key: key}, 200)
	claim := session.request(t, h, "action", wire.Command{Op: "claim", Item: id}, 200)
	if claim.reply.AudioRisk != "aac-multichannel" {
		t.Fatal(claim.reply.AudioRisk)
	}
	get := func(query string, want int) *httptest.ResponseRecorder {
		t.Helper()
		r := httptest.NewRequest("GET", "https://library.invalid/books/api/v1/stream/"+id+"?"+query, nil)
		r.AddCookie(session.access)
		r.Header.Set("Sec-Fetch-Site", "same-origin")
		r.Header.Set("Range", fmt.Sprintf("bytes=%d-%d", tracks[0].Start, tracks[0].End-1))
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != want {
			t.Fatal(w.Code)
		}
		return w
	}
	get("audio=off", 401)
	query := "view=" + session.reply.ViewID
	masked := get(query+"&audio=off", 206)
	original := get(query, 206)
	if masked.Body.String() != "free" || original.Body.String() != "trak" || masked.Header().Get("ETag") == original.Header().Get("ETag") {
		t.Fatal("wrong range or validator")
	}
}
