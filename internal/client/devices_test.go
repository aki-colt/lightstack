package client

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"sync/atomic"
	"testing"

	"github.com/aki-colt/lightstack/internal/app"
	"github.com/aki-colt/lightstack/internal/transport"
	"github.com/aki-colt/lightstack/internal/wire"
)

type fakeVault struct{ value string }

func TestDeviceTargetScope(t *testing.T) {
	targets := map[string]bool{}
	for _, address := range []string{"https://media.invalid/", "https://media.invalid/a/", "https://media.invalid/b/", "https://media.invalid:8174/a/", "https://other.invalid/a/"} {
		r, err := Connect(address)
		if err != nil || targets[r.target] {
			t.Fatal("target collision", err)
		}
		targets[r.target] = true
	}
	for _, alias := range []string{"https://MEDIA.invalid:443/a", "https://media.invalid/a/"} {
		r, err := Connect(alias)
		canonical, _ := Connect("https://media.invalid/a/")
		if err != nil || r.target != canonical.target {
			t.Fatal("duplicate device slot for an alias", err)
		}
	}
}

type unavailableVault struct{}

func (unavailableVault) load() (string, error) { return "", errors.New("unavailable") }
func (unavailableVault) save(string) error     { return errors.New("unavailable") }

func TestUnavailableVaultStaysInMemory(t *testing.T) {
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Cookie") != "" {
			t.Error("used prior credential")
		}
		json.NewEncoder(w).Encode(wire.Reply{Account: "second", ViewID: "temporary"})
	}))
	defer s.Close()
	r, err := Connect(s.URL)
	if err != nil {
		t.Fatal(err)
	}
	r.vault = unavailableVault{}
	if err := r.Login(t.Context(), wire.Login{Account: "second", Key: rand.Text()}); err != nil || !r.StorageWarning() || r.ViewID() != "temporary" || r.vault != nil {
		t.Fatal("expected an isolated temporary login", err)
	}
}

func TestBrowserOfflineLogoutCannotClearHttpOnlyState(t *testing.T) {
	s := httptest.NewServer(http.NotFoundHandler())
	s.Close()
	r, err := Connect(s.URL)
	if err != nil {
		t.Fatal(err)
	}
	r.HTTP.Jar = nil
	r.session.Store(&identity{view: "initial"})
	if err := r.Logout(t.Context()); !errors.Is(err, ErrWebLogoutUnconfirmed) || r.ViewID() != "initial" {
		t.Fatal("browser should keep the ability to retry logout", err)
	}
}

func TestRejectMismatchedView(t *testing.T) {
	var calls atomic.Int32
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch calls.Add(1) {
		case 1:
			json.NewEncoder(w).Encode(wire.Reply{Account: "old", ViewID: "first", DeviceID: "old-device"})
		case 2:
			json.NewEncoder(w).Encode(wire.Reply{Account: "other", ViewID: "second"})
		default:
			if r.Header.Get("X-Lightstack-View") != "first" {
				t.Error("dropped stale view guard")
			}
			w.WriteHeader(401)
		}
	}))
	defer s.Close()
	r, err := Connect(s.URL)
	if err != nil {
		t.Fatal(err)
	}
	ctx := t.Context()
	if err := r.Login(ctx, wire.Login{Account: "old", Key: rand.Text()}); err != nil {
		t.Fatal(err)
	}
	if got, err := r.Run(ctx, wire.Command{Op: "library"}); !errors.Is(err, ErrStale) || got.Account != "" {
		t.Fatal("accepted mismatch", err)
	}
	for range 2 {
		if err := r.Logout(ctx); !errors.Is(err, ErrLogin) {
			t.Fatal(err)
		}
	}
}

func (v *fakeVault) load() (string, error) { return v.value, nil }
func (v *fakeVault) save(s string) error   { v.value = s; return nil }

func TestDeviceLifecycle(t *testing.T) {
	ctx := t.Context()
	a, err := app.Open(ctx, t.TempDir(), "sqlite", filepath.Join(t.TempDir(), "state.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer a.Close()
	one, two := rand.Text(), rand.Text()
	h, err := transport.Mount("/media/", a, t.TempDir(), map[string]string{"viewer": one, "second": two})
	if err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(h)
	defer srv.Close()
	connect := func(jar *fakeVault) *Remote {
		r, err := Connect(srv.URL + "/media")
		if err != nil {
			t.Fatal(err)
		}
		r.vault = jar
		return r
	}
	jar := &fakeVault{}
	old := connect(jar)
	login := wire.Login{Account: "viewer", Key: one, Remember: true, DeviceName: "桌面"}
	if err := old.Login(ctx, login); err != nil || jar.value == "" || jar.value == one {
		t.Fatal("login failed", err)
	}
	list, err := old.Devices(ctx)
	if err != nil || len(list.Devices) != 1 || !list.Devices[0].Current || list.Devices[0].Name != "桌面" {
		t.Fatal("device not registered", err)
	}
	active := connect(jar)
	view, err := active.Start(ctx)
	if err != nil || view.Account != "viewer" || view.DeviceID != list.DeviceID || view.ViewID == list.ViewID {
		t.Fatal("restore failed", err)
	}
	renewed, err := active.Refresh(ctx)
	if err != nil || renewed.ViewID == view.ViewID || renewed.ExpiresAt != list.ExpiresAt || list.ExpiresAt == 0 {
		t.Fatal("rotation failed", err)
	}
	latest := jar.value
	if err := old.Logout(ctx); err == nil || jar.value != latest || old.ViewID() != "" || len(old.HTTP.Jar.Cookies(old.endpoint)) != 0 {
		t.Fatal("stale logout retained local state or invalidated newer device", err)
	}
	if err := active.Login(ctx, wire.Login{Account: "second", Key: two}); err != nil || jar.value != "" {
		t.Fatal("account switch retained vault", err)
	}
	if other, err := active.Devices(ctx); err != nil || other.Account != "second" || len(other.Devices) != 0 {
		t.Fatal("wrong account data", err)
	}
	if err := active.Login(ctx, login); err != nil {
		t.Fatal(err)
	}
	if next, err := active.Devices(ctx); err != nil || len(next.Devices) != 1 || next.DeviceID == list.DeviceID {
		t.Fatal("former account still remembered", err)
	}
	srv.Close()
	if err := active.Logout(ctx); !errors.Is(err, ErrLogoutUnconfirmed) || active.ViewID() != "" || jar.value != "" || len(active.HTTP.Jar.Cookies(active.endpoint)) != 0 {
		t.Fatal("offline logout did not remove local access", err)
	}
}

func TestRememberedDevice(t *testing.T) {
	const scope = "/apps/library/"
	first, second, key := rand.Text(), rand.Text(), rand.Text()
	var refreshes atomic.Int32
	jar := &fakeVault{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "POST" || r.Header.Get("X-Lightstack") != "1" {
			t.Error("wrong request")
		}
		reply := wire.Reply{Account: "viewer", ViewID: "new", DeviceID: "here"}
		cookie := func(s string) {
			http.SetCookie(w, &http.Cookie{Name: wire.RefreshCookieName(scope), Path: scope + "api/v1/", Value: s, HttpOnly: true, MaxAge: 3600})
		}
		switch r.URL.Path {
		case scope + "api/v1/login":
			var body wire.Login
			if json.NewDecoder(r.Body).Decode(&body) != nil || body.Key != key || !body.Remember || body.DeviceName != "阅读器" {
				t.Error("bad login request")
			}
			reply.ViewID = "old"
			cookie(first)
		case scope + "api/v1/refresh":
			c, e := r.Cookie(wire.RefreshCookieName(scope))
			if e != nil || c.Value != first {
				t.Error("missing scoped refresh")
			}
			refreshes.Add(1)
			cookie(second)
		case scope + "api/v1/action":
			if r.Header.Get("X-Lightstack-View") == "" {
				w.WriteHeader(401)
				return
			}
		case scope + "api/v1/devices":
			if r.Header.Get("X-Lightstack-View") != "new" {
				t.Error("unbound device listing")
			}
			reply.Devices = []wire.Device{{ID: "here", Current: true}}
		case scope + "api/v1/devices/revoke":
			var body wire.RevokeDevice
			if json.NewDecoder(r.Body).Decode(&body) != nil || body.ID != "here" || r.Header.Get("X-Lightstack-View") != "new" {
				t.Error("invalid revoke")
			}
			reply = wire.Reply{}
		default:
			t.Error("unexpected request")
		}
		json.NewEncoder(w).Encode(reply)
	}))
	defer srv.Close()
	connect := func() *Remote {
		r, e := Connect(srv.URL + scope)
		if e != nil {
			t.Fatal(e)
		}
		r.vault = jar
		return r
	}
	ctx := t.Context()
	a := connect()
	if err := a.Login(ctx, wire.Login{Account: "viewer", Key: key, Remember: true, DeviceName: "阅读器"}); err != nil || jar.value != first {
		t.Fatal("remembered login failed", err)
	}
	b := connect()
	if view, err := b.Start(ctx); err != nil || view.Account != "viewer" || b.ViewID() != "new" || jar.value != second {
		t.Fatal("restore failed", err)
	}
	for range 2 {
		if _, err := a.Refresh(ctx); !errors.Is(err, ErrLogin) || refreshes.Load() != 1 || jar.value != second {
			t.Fatal("stale device refreshed", err)
		}
	}
	if list, err := b.Devices(ctx); err != nil || len(list.Devices) != 1 || !list.Devices[0].Current {
		t.Fatal("bad device list", err)
	}
	if _, err := b.Revoke(ctx, "here"); err != nil || jar.value != "" || b.ViewID() != "" {
		t.Fatal("local revoke retained credentials", err)
	}
}

func TestLateViewCannotRestoreSession(t *testing.T) {
	entered, release := make(chan struct{}), make(chan struct{})
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/v1/logout" {
			json.NewEncoder(w).Encode(wire.Reply{})
			return
		}
		if r.URL.Path == "/api/v1/action" {
			close(entered)
			<-release
		}
		json.NewEncoder(w).Encode(wire.Reply{ViewID: "old", Account: "viewer"})
	}))
	defer s.Close()
	r, err := Connect(s.URL)
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	if err := r.Login(ctx, wire.Login{Account: "viewer", Key: rand.Text()}); err != nil {
		t.Fatal(err)
	}
	done := make(chan error, 1)
	go func() { _, err := r.Run(ctx, wire.Command{Op: "library"}); done <- err }()
	<-entered
	err = r.Logout(ctx)
	close(release)
	if late := <-done; err != nil || late == nil || r.ViewID() != "" {
		t.Fatal("late library response restored logged out view", err, late)
	}
}
