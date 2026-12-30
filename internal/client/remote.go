// Package client adapts the portable application commands to HTTP.
package client

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/aki-colt/lightstack/internal/locale"
	"io"
	"net"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/aki-colt/lightstack/internal/mount"
	"github.com/aki-colt/lightstack/internal/wire"
)

var ErrLogin = locale.Error("client.signInToYourLibrary")
var ErrStale = locale.Error("client.sessionChangedReconnect")
var ErrConflict = locale.Error("client.progressOrCollectionsChangedElsewhereReopen")

func BookmarkError(conflict bool) error {
	if conflict {
		return locale.Error("client.bookmarkOrFileChangedReopenBookmarks")
	}
	return locale.Error("client.bookmarkUpdateUnconfirmedCheckYourInput")
}

type identity struct{ view, account, device string }

type Remote struct {
	session            atomic.Pointer[identity]
	auth               sync.Mutex
	vault              credentialStore
	warning            atomic.Bool
	target, cookieName string
	endpoint           *url.URL
	Base               string
	HTTP               *http.Client
}

func Connect(address string) (*Remote, error) {
	u, e := url.Parse(address)
	if e != nil || u.User != nil || u.Hostname() == "" || strings.ContainsAny(address, "?#") || u.EscapedPath() != u.Path || u.Scheme != "https" && !(u.Scheme == "http" && (net.ParseIP(u.Hostname()).IsLoopback() || strings.EqualFold(u.Hostname(), "localhost"))) {
		return nil, errors.New("use HTTPS or a loopback server address")
	}
	u.Path, e = mount.Path(u.Path)
	if e != nil {
		return nil, e
	}
	h := &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	if runtime.GOOS != "js" {
		h.Jar, _ = cookiejar.New(nil)
	}
	name := wire.RefreshCookieName(u.Path)
	u.Path += "api/v1/"
	host, port := strings.ToLower(u.Hostname()), u.Port()
	if ip := net.ParseIP(host); ip != nil {
		host = ip.String()
	}
	if port != "" && !(u.Scheme == "https" && port == "443" || u.Scheme == "http" && port == "80") {
		u.Host = net.JoinHostPort(host, port)
	} else if strings.Contains(host, ":") {
		u.Host = "[" + host + "]"
	} else {
		u.Host = host
	}
	base := u.String()
	return &Remote{Base: base, endpoint: u, cookieName: name, target: fmt.Sprintf("Lightstack/device/v1/%x", sha256.Sum256([]byte(base))), HTTP: h}, nil
}
func (r *Remote) ViewID() string {
	if v := r.session.Load(); v != nil {
		return v.view
	}
	return ""
}
func (r *Remote) Run(ctx context.Context, c wire.Command) (wire.Reply, error) {
	current := r.session.Load()
	if current == nil && c.Op != "library" {
		return wire.Reply{}, ErrLogin
	}
	path := "action"
	if c.Op == "addons.import" {
		path = "theme"
	}
	reply, err := r.post(ctx, path, c, current)
	if err != nil {
		return wire.Reply{}, err
	}
	if current == nil {
		if reply.Account == "" || reply.ViewID == "" || !r.session.CompareAndSwap(nil, newIdentity(reply)) {
			return wire.Reply{}, ErrStale
		}
	}
	return reply, nil
}
func (r *Remote) post(ctx context.Context, path string, v any, current *identity) (out wire.Reply, err error) {
	timeout := 20 * time.Second
	if c, ok := v.(wire.Command); ok && (c.Op == "folders.set" || c.Op == "folders.scan") {
		timeout = 30 * time.Minute
	}
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	var body io.Reader
	if v != nil {
		b, e := json.Marshal(v)
		if e != nil {
			return out, e
		}
		body = bytes.NewReader(b)
	}
	req, err := http.NewRequestWithContext(ctx, "POST", r.Base+path, body)
	if err != nil {
		return out, err
	}
	if path != "login" && current != nil {
		req.Header.Set("X-Lightstack-View", current.view)
	}
	req.Header.Set("X-Lightstack", "1")
	req.Header.Set("Content-Type", "application/json")
	if runtime.GOOS == "js" {
		req.Header.Set("js.fetch:redirect", "error")
		req.Header.Set("js.fetch:mode", "same-origin")
	}
	resp, err := r.HTTP.Do(req)
	if errors.Is(err, ErrInstance) {
		return out, ErrInstance
	}
	if err != nil {
		return out, locale.Error("client.connectionInterruptedCheckTheServer")
	}
	defer resp.Body.Close()
	if current != r.session.Load() {
		return wire.Reply{}, ErrStale
	}
	if c, ok := v.(wire.Command); ok && strings.HasPrefix(c.Op, "bookmark.") && resp.StatusCode != 200 && resp.StatusCode != 401 {
		return out, BookmarkError(resp.StatusCode == 409)
	}
	switch resp.StatusCode {
	case 401:
		return out, ErrLogin
	case 409:
		return out, ErrConflict
	case 404:
		if path == "devices/revoke" {
			return out, locale.Error("client.deviceRevokedRefreshTheList")
		}
	case 429:
		return out, locale.Error("client.deviceOrSessionLimitReachedTry")
	case 200:
		err = json.NewDecoder(io.LimitReader(resp.Body, 16<<20)).Decode(&out)
		if err == nil {
			if current != r.session.Load() {
				return wire.Reply{}, ErrStale
			}
			if current != nil && path != "login" && path != "refresh" && (out.ViewID != "" && out.ViewID != current.view || out.Account != "" && out.Account != current.account) {
				return wire.Reply{}, ErrStale
			}
			return out, nil
		}
	}
	return out, locale.Error("client.actionUnconfirmedRefreshAndRetry")
}
