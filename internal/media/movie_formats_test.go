//go:build !js

package media_test

import (
	"bytes"
	"crypto/rand"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/aki-colt/lightstack/internal/app"
	"github.com/aki-colt/lightstack/internal/client"
	"github.com/aki-colt/lightstack/internal/transport"
	"github.com/aki-colt/lightstack/internal/wire"
)

// Generate original, silent samples in the test directory. No media or
// decoder is bundled with the application.
func TestGeneratedMovieFormats(t *testing.T) {
	if os.Getenv("LIGHTSTACK_TEST_MOVIES") != "1" {
		t.Skip("set LIGHTSTACK_TEST_MOVIES=1 with ffmpeg available")
	}
	for _, tc := range []struct{ ext, codec, mux, mime string }{
		{"webm", "libvpx-vp9", "webm", "video/webm"},
		{"mkv", "libx264", "matroska", "video/matroska"},
		{"mov", "libx264", "mov", "video/quicktime"},
		{"m4v", "libx264", "ipod", "video/mp4"},
		{"mp4", "libx264", "mp4", "video/mp4"},
	} {
		t.Run(tc.ext, func(t *testing.T) {
			ctx := t.Context()
			dir := t.TempDir()
			name := "sample." + tc.ext
			filename := filepath.Join(dir, name)
			args := []string{"-v", "error", "-nostdin", "-f", "lavfi", "-i", "color=c=navy:s=160x96:r=10:d=2"}
			if tc.ext == "mp4" || tc.ext == "mov" || tc.ext == "m4v" {
				// Exercise ordinary audio sample entries with digital silence.
				args = append(args, "-f", "lavfi", "-i", "anullsrc=r=48000:cl=stereo:d=2", "-c:a", "aac")
			} else {
				args = append(args, "-an")
			}
			args = append(args, "-c:v", tc.codec, "-threads", "1", "-f", tc.mux, filename)
			cmd := exec.CommandContext(ctx, "ffmpeg", args...)
			if msg, e := cmd.CombinedOutput(); e != nil {
				t.Fatalf("generate: %v %s", e, msg)
			}
			b, e := os.ReadFile(filename)
			if e != nil {
				t.Fatal(e)
			}
			if tc.ext != "mp4" {
				if err := os.WriteFile(filepath.Join(dir, "incomplete."+tc.ext), b[:len(b)/2], 0600); err != nil {
					t.Fatal(err)
				}
			}
			state := filepath.Join(t.TempDir(), "state.db")
			start := func() (*client.Remote, func()) {
				a, err := app.Open(ctx, dir, "sqlite", state)
				if err != nil {
					t.Fatal(err)
				}
				if err = a.ConfigureImports([]string{"Home=."}, []string{"writer"}); err != nil {
					a.Close()
					t.Fatal(err)
				}
				key := rand.Text()
				srv := httptest.NewServer(transport.Handler(a, t.TempDir(), map[string]string{"writer": key}))
				closeHost := func() { srv.Close(); a.Close() }
				r, err := client.Connect(srv.URL)
				if err == nil {
					err = r.Login(ctx, wire.Login{Account: "writer", Key: key})
				}
				if err != nil {
					closeHost()
					t.Fatal(err)
				}
				return r, closeHost
			}
			r, stop := start()
			defer func() {
				if stop != nil {
					stop()
				}
			}()
			if got, err := r.Run(ctx, wire.Command{Op: "library"}); err != nil || len(got.Items) != 1 || got.Items[0].DurationMS != 2000 || got.Items[0].Kind != "video" {
				t.Fatalf("scan: %+v %v", got.Items, err)
			}
			upload := func(data []byte) (wire.Reply, error) {
				used := false
				return r.Upload(ctx, wire.Upload{Operation: rand.Text(), Destination: "Home", Count: 1}, func() (string, io.Reader, error) {
					if used {
						return "", nil, io.EOF
					}
					used = true
					return name, bytes.NewReader(data), nil
				})
			}
			if _, err := upload(b[:len(b)/2]); err == nil {
				t.Fatal("truncated import")
			}
			reply, err := upload(b)
			it := reply.Imported
			if err != nil || it == nil || it.DurationMS != 2000 || it.Kind != "video" {
				t.Fatal(it, err)
			}
			if _, err := r.Run(ctx, wire.Command{Op: "bookmark.put", Item: it.ID, Operation: rand.Text(), Bookmark: wire.Bookmark{Name: "middle", Position: 1000}}); err != nil {
				t.Fatal(err)
			}
			stop()
			stop = nil
			r, stop = start()
			if got, err := r.Run(ctx, wire.Command{Op: "library"}); err != nil || len(got.Items) != 2 {
				t.Fatal(got.Items, err)
			}
			if got, err := r.Run(ctx, wire.Command{Op: "bookmarks", Item: it.ID}); err != nil || len(got.Bookmarks) != 1 || got.Bookmarks[0].Position != 1000 {
				t.Fatal(got.Bookmarks, err)
			}
			req, err := http.NewRequestWithContext(ctx, http.MethodGet, r.Base+"stream/"+it.ID+"?view="+r.ViewID(), nil)
			if err != nil {
				t.Fatal(err)
			}
			req.Header.Set("Range", "bytes=5-22")
			resp, err := r.HTTP.Do(req)
			if err != nil {
				t.Fatal(err)
			}
			defer resp.Body.Close()
			data, err := io.ReadAll(resp.Body)
			if err != nil || resp.StatusCode != 206 || resp.Header.Get("Content-Type") != tc.mime || !bytes.Equal(data, b[5:23]) {
				t.Fatal(resp.StatusCode, resp.Header, err)
			}
			t.Logf("%s, %d bytes, %d ms, range %s", tc.mime, len(b), it.DurationMS, resp.Header.Get("Content-Range"))
		})
	}
}
