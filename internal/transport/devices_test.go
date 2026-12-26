package transport

import (
	"bytes"
	"crypto/rand"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/aki-colt/lightstack/internal/accounts"
	"github.com/aki-colt/lightstack/internal/app"
	"github.com/aki-colt/lightstack/internal/wire"
)

type browserSession struct {
	access, refresh *http.Cookie
	reply           wire.Reply
}

func (b browserSession) request(t *testing.T, h http.Handler, op string, body any, code int) browserSession {
	t.Helper()
	data, _ := json.Marshal(body)
	req := httptest.NewRequest("POST", "https://library.invalid/books/api/v1/"+op, bytes.NewReader(data))
	req.Header.Set("X-Lightstack", "1")
	req.Header.Set("X-Lightstack-View", b.reply.ViewID)
	req.Header.Set("Sec-Fetch-Site", "same-origin")
	if b.access != nil {
		req.AddCookie(b.access)
	}
	if b.refresh != nil {
		req.AddCookie(b.refresh)
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, req)
	if w.Code != code {
		t.Fatalf("%s: got %d want %d", op, w.Code, code)
	}
	b.reply = wire.Reply{}
	if code == 200 && json.Unmarshal(w.Body.Bytes(), &b.reply) != nil {
		t.Fatal("missing reply")
	}
	for _, c := range w.Result().Cookies() {
		if !c.HttpOnly || !c.Secure || c.SameSite != http.SameSiteStrictMode || c.Domain != "" {
			t.Fatal("cookie protection")
		}
		if c.Value != "" && strings.Contains(w.Body.String(), c.Value) {
			t.Fatal("cookie in JSON")
		}
		if c.MaxAge < 0 {
			if c.Name == wire.RefreshCookieName("/books/") {
				b.refresh = nil
			} else {
				b.access = nil
			}
			continue
		}
		if c.Name == wire.RefreshCookieName("/books/") {
			if c.Path != "/books/api/v1/" || c.MaxAge <= 0 || c.MaxAge > 30*86400 {
				t.Fatal("cookie scope or lifetime")
			}
			b.refresh = c
		} else {
			if c.Path != "/books/" || c.MaxAge <= 0 || c.MaxAge > 43200 {
				t.Fatal("session lifetime")
			}
			b.access = c
		}
	}
	return b
}

func deviceTestHost(t *testing.T, dir, dsn string, accounts map[string]string) (http.Handler, *app.App) {
	t.Helper()
	a, err := app.Open(t.Context(), dir, "sqlite", dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { a.Close() })
	h, err := Mount("/books/", a, t.TempDir(), accounts)
	if err != nil {
		t.Fatal(err)
	}
	return h, a
}

func TestProtectedLoginAndRestart(t *testing.T) {
	dir, dsn := t.TempDir(), filepath.Join(t.TempDir(), "state.db")
	start := func(raw []byte) (http.Handler, *app.App) {
		t.Helper()
		entries, err := accounts.Parse(raw)
		if err != nil {
			t.Fatal(err)
		}
		a, err := app.Open(t.Context(), dir, "sqlite", dsn)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { a.Close() })
		h, err := MountAccounts("/books/", a, t.TempDir(), entries)
		if err != nil {
			t.Fatal(err)
		}
		return h, a
	}
	raw, err := accounts.Create("alice", []byte("短"))
	if err != nil {
		t.Fatal(err)
	}
	h, a := start(raw)
	b := browserSession{}
	for _, wrong := range []string{"", "短 ", "bad"} {
		b.request(t, h, "login", wire.Login{Account: "alice", Key: wrong, Remember: true}, 401)
	}
	login := wire.Login{Account: "alice", Key: "短", Remember: true}
	first := b.request(t, h, "login", login, 200)
	if err := a.Close(); err != nil {
		t.Fatal(err)
	}
	h, a = start(raw)
	resumed := first.request(t, h, "refresh", nil, 200)
	if resumed.refresh == nil || resumed.refresh.Value == first.refresh.Value || resumed.reply.DeviceID != first.reply.DeviceID {
		t.Fatal("device not rotated")
	}
	resumed.request(t, h, "action", wire.Command{Op: "library"}, 200)
	if err := a.Close(); err != nil {
		t.Fatal(err)
	}
	replacement, err := accounts.Create("alice", []byte("y"))
	if err != nil {
		t.Fatal(err)
	}
	h, _ = start(replacement)
	resumed.request(t, h, "refresh", nil, 401)
	b.request(t, h, "login", login, 401)
}

func TestNonemptyPasswords(t *testing.T) {
	dir, dsn := t.TempDir(), filepath.Join(t.TempDir(), "state.db")
	users := map[string]string{"a": "x", "b": "短", "c": " a ", "empty": ""}
	h, a := deviceTestHost(t, dir, dsn, users)
	b := browserSession{}
	for _, user := range []string{"a", "b", "c", "empty", "missing"} {
		b.request(t, h, "login", wire.Login{Account: user}, 401)
	}
	b.request(t, h, "login", wire.Login{Account: "c", Key: "a"}, 401)
	for _, user := range []string{"b", "c"} {
		b.request(t, h, "login", wire.Login{Account: user, Key: users[user]}, 200)
	}
	first := b.request(t, h, "login", wire.Login{Account: "a", Key: "x", Remember: true}, 200)
	if err := a.Close(); err != nil {
		t.Fatal(err)
	}
	h, _ = deviceTestHost(t, dir, dsn, users)
	next := first.request(t, h, "refresh", nil, 200)
	if next.refresh == nil || next.refresh.Value == first.refresh.Value {
		t.Fatal("missing rotation")
	}
	next.request(t, h, "devices", nil, 200)
	h, _ = deviceTestHost(t, dir, dsn, map[string]string{"a": "y"})
	next.request(t, h, "refresh", nil, 401)
}

func TestRememberedSessions(t *testing.T) {
	dir, dsn := t.TempDir(), filepath.Join(t.TempDir(), "state.db")
	key := rand.Text()
	accounts := map[string]string{"alice": key, "bob": key}
	h, a := deviceTestHost(t, dir, dsn, accounts)
	empty := browserSession{}
	short := empty.request(t, h, "login", wire.Login{Account: "alice", Key: key}, 200)
	if short.refresh != nil || short.access == nil || short.reply.DeviceID != "" || short.access.MaxAge != 43200 {
		t.Fatal("default login changed")
	}
	login := wire.Login{Account: "alice", Key: key, Remember: true, DeviceName: " 笔记本 "}
	d := empty.request(t, h, "login", login, 200)
	if d.refresh == nil || d.reply.DeviceID == "" || d.reply.ExpiresAt < time.Now().Unix()+30*86400-3 {
		t.Fatal("no trusted device")
	}
	list := d.request(t, h, "devices", nil, 200)
	if len(list.reply.Devices) != 1 || !list.reply.Devices[0].Current || list.reply.Devices[0].Name != "笔记本" {
		t.Fatal("wrong list")
	}
	lib := d.request(t, h, "action", wire.Command{Op: "library"}, 200)
	if lib.reply.DeviceID != d.reply.DeviceID || lib.reply.ExpiresAt != d.reply.ExpiresAt {
		t.Fatal("missing library device")
	}
	if err := a.Close(); err != nil {
		t.Fatal(err)
	}
	h, _ = deviceTestHost(t, dir, dsn, accounts)
	d.request(t, h, "devices", nil, 401)
	resumed := d.request(t, h, "refresh", nil, 200)
	if resumed.refresh.Value == d.refresh.Value || resumed.reply.ViewID == d.reply.ViewID || resumed.reply.ExpiresAt != d.reply.ExpiresAt || resumed.reply.DeviceID != d.reply.DeviceID {
		t.Fatal("rotation changed deadline or identity")
	}
	stale := resumed
	stale.reply.ViewID = d.reply.ViewID
	stale.request(t, h, "refresh", nil, 401)
	forged := *resumed.refresh
	forged.Value += "x"
	browserSession{refresh: &forged}.request(t, h, "refresh", nil, 401)
	resumed.request(t, h, "devices", nil, 200)
	d.request(t, h, "refresh", nil, 401)
	resumed.request(t, h, "devices", nil, 401)
	resumed.request(t, h, "refresh", nil, 401)
}

func TestRememberedSwitchAndLogout(t *testing.T) {
	dir, dsn := t.TempDir(), filepath.Join(t.TempDir(), "state.db")
	key := rand.Text()
	accounts := map[string]string{"alice": key, "bob": key}
	h, _ := deviceTestHost(t, dir, dsn, accounts)
	login := wire.Login{Account: "alice", Key: key, Remember: true}
	d := browserSession{}.request(t, h, "login", login, 200)
	other := d.request(t, h, "login", wire.Login{Account: "bob", Key: key}, 200)
	if other.refresh != nil {
		t.Fatal("prior account persisted")
	}
	d.request(t, h, "refresh", nil, 401)
	d.request(t, h, "devices", nil, 401)
	fresh := other.request(t, h, "login", login, 200)
	old := fresh
	old.reply.ViewID = other.reply.ViewID
	old.request(t, h, "logout", nil, 401)
	fresh.request(t, h, "devices", nil, 200)
	signedOut := fresh.request(t, h, "logout", nil, 200)
	if signedOut.access != nil || signedOut.refresh != nil {
		t.Fatal("logout kept cookies")
	}
	fresh.request(t, h, "refresh", nil, 401)
	d = browserSession{}.request(t, h, "login", login, 200)
	h, _ = deviceTestHost(t, dir, dsn, map[string]string{"alice": rand.Text()})
	d.request(t, h, "refresh", nil, 401)
}

func TestRevokeRememberedStream(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "video.mp4"), bytes.Repeat([]byte{1}, 256<<10), 0600); err != nil {
		t.Fatal(err)
	}
	key := rand.Text()
	h, a := deviceTestHost(t, dir, filepath.Join(t.TempDir(), "state.db"), map[string]string{"a": key, "b": key})
	login := wire.Login{Account: "a", Key: key, Remember: true}
	one := browserSession{}.request(t, h, "login", login, 200)
	two := browserSession{}.request(t, h, "login", login, 200)
	stranger := browserSession{}.request(t, h, "login", wire.Login{Account: "b", Key: key}, 200)
	revoke := wire.RevokeDevice{ID: two.reply.DeviceID}
	stranger.request(t, h, "devices/revoke", revoke, 404)
	stream := httptest.NewRequest("GET", "https://library.invalid/books/api/v1/stream/"+a.Media.Items[0].ID+"?view="+two.reply.ViewID, nil)
	stream.AddCookie(two.access)
	stream.Header.Set("Range", "bytes=0-196607")
	stream.Header.Set("Sec-Fetch-Site", "same-origin")
	withoutView := stream.Clone(t.Context())
	withoutView.URL.RawQuery = ""
	denied := httptest.NewRecorder()
	h.ServeHTTP(denied, withoutView)
	if denied.Code != 401 {
		t.Fatalf("unbound browser stream: %d", denied.Code)
	}
	target := &logoutWriter{httptest.NewRecorder(), func() { one.request(t, h, "devices/revoke", revoke, 200) }}
	h.ServeHTTP(target, stream)
	if target.Code != 206 || target.Body.Len() >= 196608 {
		t.Fatal("continued stream")
	}
	two.request(t, h, "devices", nil, 401)
	two.request(t, h, "refresh", nil, 401)
	self := one.request(t, h, "devices/revoke", wire.RevokeDevice{ID: one.reply.DeviceID}, 200)
	if self.access != nil || self.refresh != nil {
		t.Fatal("self-revoke kept cookies")
	}
	one.request(t, h, "refresh", nil, 401)
}

func TestRefuseInsecureRemember(t *testing.T) {
	key := rand.Text()
	h, _ := deviceTestHost(t, t.TempDir(), ":memory:", map[string]string{"a": key})
	body, _ := json.Marshal(wire.Login{Account: "a", Key: key, Remember: true})
	r := httptest.NewRequest("POST", "http://library.invalid/books/api/v1/login", bytes.NewReader(body))
	r.Header.Set("X-Lightstack", "1")
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if w.Code != 403 || len(w.Result().Cookies()) != 0 {
		t.Fatal("unprotected device credential")
	}
}

func TestDeviceScopeAndOfflineLogout(t *testing.T) {
	dir, dsn := t.TempDir(), filepath.Join(t.TempDir(), "state.db")
	key := rand.Text()
	accounts := map[string]string{"a": key}
	h, a := deviceTestHost(t, dir, dsn, accounts)
	login := wire.Login{Account: "a", Key: key, Remember: true}
	b := browserSession{}.request(t, h, "login", login, 200)
	// A cookie deliberately sent across mount boundaries must not resume.
	other, err := Mount("/shelf/", a, t.TempDir(), accounts)
	if err != nil {
		t.Fatal(err)
	}
	r := httptest.NewRequest("POST", "https://library.invalid/shelf/api/v1/refresh", nil)
	r.Header.Set("X-Lightstack", "1")
	r.AddCookie(&http.Cookie{Name: wire.RefreshCookieName("/shelf/"), Value: b.refresh.Value})
	w := httptest.NewRecorder()
	other.ServeHTTP(w, r)
	if w.Code != 401 {
		t.Fatalf("resumed on another mount: %d", w.Code)
	}
	otherRoot, _ := deviceTestHost(t, t.TempDir(), dsn, accounts)
	b.request(t, otherRoot, "refresh", nil, 401)
	h, _ = deviceTestHost(t, dir, dsn, accounts)
	stale := b
	stale.reply.ViewID = "stale"
	stale.request(t, h, "logout", nil, 401)
	b.request(t, h, "logout", nil, 200)
	b.request(t, h, "refresh", nil, 401)
}

func TestRememberedAbsoluteExpiry(t *testing.T) {
	key := rand.Text()
	h, a := deviceTestHost(t, t.TempDir(), ":memory:", map[string]string{"a": key})
	login := wire.Login{Account: "a", Key: key, Remember: true}
	b := browserSession{}.request(t, h, "login", login, 200)
	registry := a.DeviceRegistry("/books/")
	d, err := registry.Get(t.Context(), b.reply.DeviceID)
	if err != nil {
		t.Fatal(err)
	}
	if err := registry.Forget(t.Context(), d); err != nil {
		t.Fatal(err)
	}
	d.ExpiresAt = time.Now().Unix()
	d.CreatedAt = d.ExpiresAt - deviceSeconds
	d.LastUsedAt = d.CreatedAt
	if err := registry.Issue(t.Context(), d); err != nil {
		t.Fatal(err)
	}
	b.request(t, h, "refresh", nil, 401)
	b.request(t, h, "devices", nil, 401)
}

func TestRememberedLimitDoesNotSignOutOtherAccount(t *testing.T) {
	key := rand.Text()
	h, _ := deviceTestHost(t, t.TempDir(), ":memory:", map[string]string{"a": key, "b": key})
	login := wire.Login{Account: "a", Key: key, Remember: true}
	var full browserSession
	for range 64 {
		full = browserSession{}.request(t, h, "login", login, 200)
	}
	first := browserSession{}.request(t, h, "login", wire.Login{Account: "b", Key: key, Remember: true}, 200)
	first.request(t, h, "login", login, 429)
	first.request(t, h, "devices", nil, 200)
	first.request(t, h, "refresh", nil, 200)
	full.access = nil
	swapped := full.request(t, h, "login", login, 200)
	if len(swapped.request(t, h, "devices", nil, 200).reply.Devices) != 64 {
		t.Fatal("failed to replace own device at limit")
	}
	full.request(t, h, "refresh", nil, 401)
}
