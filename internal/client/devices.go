package client

import (
	"context"
	"errors"
	"github.com/aki-colt/lightstack/internal/locale"
	"net/http"
	"strings"
	"time"

	"github.com/aki-colt/lightstack/internal/wire"
)

var ErrLogoutUnconfirmed = locale.Error("client.signedOutLocallyCheckRevocationFrom")
var ErrWebLogoutUnconfirmed = locale.Error("client.signOutUnconfirmedReconnectOrClear")

// Only the opaque refresh value may cross this interface. The browser has
// no credential store here: the user agent exclusively owns HttpOnly cookies.
type credentialStore interface {
	load() (string, error)
	save(string) error
}

func newIdentity(r wire.Reply) *identity {
	return &identity{view: r.ViewID, account: r.Account, device: r.DeviceID}
}

func (r *Remote) StorageWarning() bool { return r.warning.Load() }

// Start is only for a newly opened window. Never replay a mutation or silently
// change the account of an existing view in response to a 401.
func (r *Remote) Start(ctx context.Context) (wire.Reply, error) {
	if r.session.Load() != nil {
		return wire.Reply{}, ErrStale
	}
	return r.transition(ctx, "start", nil)
}

func (r *Remote) Login(ctx context.Context, v wire.Login) error {
	if !v.Remember {
		v.DeviceName = ""
	}
	_, err := r.transition(ctx, "login", v)
	return err
}

func (r *Remote) Refresh(ctx context.Context) (wire.Reply, error) {
	return r.transition(ctx, "refresh", nil)
}

func (r *Remote) Logout(ctx context.Context) error {
	_, err := r.transition(ctx, "logout", nil)
	return err
}

func (r *Remote) Devices(ctx context.Context) (wire.Reply, error) {
	current := r.session.Load()
	if current == nil {
		return wire.Reply{}, ErrLogin
	}
	return r.post(ctx, "devices", nil, current)
}

func (r *Remote) Revoke(ctx context.Context, id string) (wire.Reply, error) {
	if id == "" {
		return wire.Reply{}, locale.Error("client.chooseADevice")
	}
	return r.transition(ctx, "devices/revoke", wire.RevokeDevice{ID: id})
}

func (r *Remote) cookie() string {
	if r.HTTP.Jar != nil {
		for _, c := range r.HTTP.Jar.Cookies(r.endpoint) {
			if c.Name == r.cookieName {
				return c.Value
			}
		}
	}
	return ""
}

func (r *Remote) setCookie(token string) {
	if r.HTTP.Jar == nil || r.cookie() == token {
		return
	}
	c := &http.Cookie{Name: r.cookieName, Value: token, Path: r.endpoint.Path, Secure: r.endpoint.Scheme == "https", HttpOnly: true, SameSite: http.SameSiteStrictMode}
	if token == "" {
		c.MaxAge = -1
	}
	r.HTTP.Jar.SetCookies(r.endpoint, []*http.Cookie{c})
}

func (r *Remote) persist(token string) {
	if r.vault != nil && r.vault.save(token) != nil {
		r.warning.Store(true)
		r.vault = nil
	}
}

func (r *Remote) clearLocal() {
	r.session.Store(nil)
	if jar := r.HTTP.Jar; jar != nil {
		for _, c := range jar.Cookies(r.endpoint) {
			for _, path := range []string{r.endpoint.Path, strings.TrimSuffix(r.endpoint.Path, "api/v1/")} {
				jar.SetCookies(r.endpoint, []*http.Cookie{{Name: c.Name, Path: path, MaxAge: -1}})
			}
		}
	}
}

// Hold the platform lock from the cookie check through the committed rotation.
// An old process must never replay a credential that a peer already replaced.
func (r *Remote) transition(ctx context.Context, path string, payload any) (wire.Reply, error) {
	current := r.session.Load()
	if !r.auth.TryLock() {
		return wire.Reply{}, ErrStale
	}
	defer r.auth.Unlock()
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	release, err := deviceLock(ctx, r.target)
	if err != nil {
		return wire.Reply{}, err
	}
	defer release()
	if current != r.session.Load() {
		return wire.Reply{}, ErrStale
	}
	starting := path == "start"
	if starting {
		view, err := r.Run(ctx, wire.Command{Op: "library"})
		if !errors.Is(err, ErrLogin) {
			return view, err
		}
		path = "refresh"
	}
	if current == nil && (path == "logout" || path == "devices/revoke") {
		return wire.Reply{}, ErrLogin
	}
	if r.vault != nil {
		saved, e := r.vault.load()
		if e != nil {
			// Never resume a previous account from a vault that comes back
			// online in the middle of a temporary login.
			r.vault = nil
			r.warning.Store(true)
			if current == nil {
				r.clearLocal()
			}
			if path == "refresh" && r.cookie() == "" {
				return wire.Reply{}, ErrLogin
			}
		} else if current == nil {
			r.setCookie(saved)
		} else if saved != r.cookie() {
			if path == "logout" {
				r.clearLocal()
				return wire.Reply{}, ErrLogoutUnconfirmed
			}
			// A repeated refresh in an obsolete window must stay bound to
			// its prior view. Only an explicit password login may start over.
			if path == "login" {
				r.clearLocal()
			}
			return wire.Reply{}, ErrLogin
		}
	}
	if path == "refresh" && r.HTTP.Jar != nil && r.cookie() == "" {
		return wire.Reply{}, ErrLogin
	}
	reply, err := r.post(ctx, path, payload, current)
	if err != nil {
		if path == "logout" {
			if r.HTTP.Jar == nil {
				if !errors.Is(err, ErrLogin) {
					return wire.Reply{}, ErrWebLogoutUnconfirmed
				}
			} else {
				r.clearLocal()
				r.persist("")
				if !errors.Is(err, ErrLogin) {
					return wire.Reply{}, ErrLogoutUnconfirmed
				}
			}
		}
		if errors.Is(err, ErrLogin) && path == "refresh" {
			// Preserve the old view constraint: removing it would turn the
			// next stale tab refresh into a new account's bootstrap request.
			r.setCookie("")
			r.persist("")
		}
		return wire.Reply{}, err
	}
	if path == "devices/revoke" && payload.(wire.RevokeDevice).ID != current.device {
		return reply, nil
	}
	if path == "logout" || path == "devices/revoke" {
		r.clearLocal()
		r.persist("")
		return wire.Reply{}, nil
	}
	if reply.Account == "" || reply.ViewID == "" || path == "login" && reply.Account != payload.(wire.Login).Account ||
		path == "refresh" && (reply.DeviceID == "" || current != nil && (reply.Account != current.account || current.device != reply.DeviceID)) {
		return wire.Reply{}, ErrStale
	}
	r.session.Store(newIdentity(reply))
	if reply.DeviceID == "" || path == "login" && !payload.(wire.Login).Remember {
		r.setCookie("")
		r.persist("")
	} else if r.vault != nil {
		token := r.cookie()
		r.persist(token)
		if token == "" {
			r.warning.Store(true)
		}
	}
	if starting {
		return r.Run(ctx, wire.Command{Op: "library"})
	}
	return reply, nil
}
