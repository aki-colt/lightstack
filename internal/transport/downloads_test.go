package transport

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/aki-colt/lightstack/internal/app"
	"github.com/aki-colt/lightstack/internal/wire"
)

type blockedMuseum struct {
	started chan string
	stopped chan string
}

func (m blockedMuseum) Search(context.Context, string, string, string, int) wire.SourceResult {
	return wire.SourceResult{}
}

func (m blockedMuseum) Artwork(ctx context.Context, _, query string, _, _ int, _ string) (wire.Hit, []byte, error) {
	m.started <- query
	<-ctx.Done()
	m.stopped <- query
	return wire.Hit{}, nil, ctx.Err()
}

func TestDownloadsViewAndLogout(t *testing.T) {
	a, err := app.Open(t.Context(), t.TempDir(), "sqlite", ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer a.Close()
	museum := blockedMuseum{started: make(chan string, 8), stopped: make(chan string, 8)}
	if err = a.ConfigureSources([]string{"artic"}, museum); err != nil {
		t.Fatal(err)
	}
	if err = a.ConfigureImports([]string{"Gallery=."}, []string{"viewer"}); err != nil {
		t.Fatal(err)
	}
	key := rand.Text()
	h, err := Mount("/library/", a, t.TempDir(), map[string]string{"viewer": key})
	if err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(h)
	defer srv.Close()
	client := srv.Client()
	client.Timeout = 3 * time.Second
	type auth struct {
		cookie *http.Cookie
		view   string
	}
	post := func(s auth, path string, payload any, want int) (wire.Reply, []*http.Cookie) {
		t.Helper()
		body, e := json.Marshal(payload)
		if e != nil {
			t.Fatal(e)
		}
		req, e := http.NewRequestWithContext(t.Context(), http.MethodPost, srv.URL+"/library/api/v1/"+path, bytes.NewReader(body))
		if e != nil {
			t.Fatal(e)
		}
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("X-Lightstack", "1")
		if s.cookie != nil {
			req.AddCookie(s.cookie)
		}
		if s.view != "" {
			req.Header.Set("X-Lightstack-View", s.view)
		}
		res, e := client.Do(req)
		if e != nil {
			t.Fatal(e)
		}
		defer res.Body.Close()
		if res.StatusCode != want {
			t.Fatalf("%s: got %d want %d", path, res.StatusCode, want)
		}
		var r wire.Reply
		if want == http.StatusOK {
			if e = json.NewDecoder(res.Body).Decode(&r); e != nil {
				t.Fatal(e)
			}
		}
		return r, res.Cookies()
	}
	login := func() auth {
		t.Helper()
		r, cookies := post(auth{}, "login", wire.Login{Account: "viewer", Key: key}, 200)
		if r.ViewID == "" || len(cookies) != 1 {
			t.Fatal("missing session")
		}
		return auth{cookies[0], r.ViewID}
	}
	wait := func(ch <-chan string, want string) {
		t.Helper()
		select {
		case got := <-ch:
			if got != want {
				t.Fatalf("got %s, expected %s", got, want)
			}
		case <-time.After(3 * time.Second):
			t.Fatalf("no provider signal for %s", want)
		}
	}
	first, other := login(), login()
	post(first, "action", wire.Command{Op: "sources.set", Sources: []string{"artic"}}, 200)
	for _, op := range []string{"downloads.add", "downloads.list", "downloads.cancel", "downloads.retry", "downloads.clear"} {
		for _, view := range []string{"", other.view} {
			post(auth{first.cookie, view}, "action", wire.Command{Op: op}, 401)
		}
	}
	add := func(s auth, query string) string {
		t.Helper()
		r, _ := post(s, "action", wire.Command{
			Op: "downloads.add", Sources: []string{"artic"}, Query: query, ImageID: "approved", Page: 1,
			Destination: "Gallery", Operation: rand.Text(),
		}, 200)
		if r.Job == nil || r.Job.ID == "" {
			t.Fatal("missing job")
		}
		return r.Job.ID
	}
	active := add(first, "Active")
	wait(museum.started, "Active")
	pending := add(first, "Pending")
	independent := add(other, "Independent")
	list := wire.Command{Op: "downloads.list"}
	post(first, "logout", nil, 200)
	post(first, "action", list, 401)
	wait(museum.stopped, "Active")
	wait(museum.started, "Independent")
	r, _ := post(other, "action", list, 200)
	if len(r.Downloads) != 3 {
		t.Fatal("unexpected queue length")
	}
	want := map[string]string{active: "canceled", pending: "canceled", independent: "running"}
	for _, job := range r.Downloads {
		if job.Status != want[job.ID] {
			t.Fatalf("unexpected state %s for %s", job.Status, job.Title)
		}
		delete(want, job.ID)
	}
	post(other, "logout", nil, 200)
	wait(museum.stopped, "Independent")
	if len(a.Media.Snapshot()) != 0 || len(museum.started) != 0 {
		t.Fatal("canceled job continued")
	}
}
