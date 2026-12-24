// Package client adapts the portable application commands to HTTP.
package client

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"runtime"
	"strings"
	"sync/atomic"
	"time"

	"github.com/aki-colt/lightstack/internal/mount"
	"github.com/aki-colt/lightstack/internal/wire"
)

var ErrLogin = errors.New("请登录资料库")
var ErrConflict = errors.New("位置或收藏已在别处更新，请返回后重新打开")

func BookmarkError(conflict bool) error {
	if conflict {
		return errors.New("书签或文件已变化，请重新打开书签列表")
	}
	return errors.New("书签操作未确认，请核对列表和输入，最多 200 条")
}

type Remote struct {
	view atomic.Pointer[string]
	Base string
	HTTP *http.Client
}

func Connect(address string) (*Remote, error) {
	u, e := url.Parse(address)
	if e != nil || u.User != nil || u.Hostname() == "" || strings.ContainsAny(address, "?#") || u.EscapedPath() != u.Path || u.Scheme != "https" && !(u.Scheme == "http" && (net.ParseIP(u.Hostname()).IsLoopback() || u.Hostname() == "localhost")) {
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
	return &Remote{Base: u.String() + "api/v1/", HTTP: h}, nil
}
func (r *Remote) ViewID() string {
	if v := r.view.Load(); v != nil {
		return *v
	}
	return ""
}
func (r *Remote) Login(ctx context.Context, v wire.Login) error {
	_, e := r.post(ctx, "login", v)
	return e
}
func (r *Remote) Logout(ctx context.Context) error { _, e := r.post(ctx, "logout", nil); return e }
func (r *Remote) Run(ctx context.Context, c wire.Command) (wire.Reply, error) {
	return r.post(ctx, "action", c)
}
func (r *Remote) post(ctx context.Context, path string, v any) (out wire.Reply, err error) {
	ctx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	b, err := json.Marshal(v)
	if err != nil {
		return out, err
	}
	req, err := http.NewRequestWithContext(ctx, "POST", r.Base+path, bytes.NewReader(b))
	if err != nil {
		return out, err
	}
	if path != "login" {
		req.Header.Set("X-Lightstack-View", r.ViewID())
	}
	req.Header.Set("X-Lightstack", "1")
	req.Header.Set("Content-Type", "application/json")
	if runtime.GOOS == "js" {
		req.Header.Set("js.fetch:redirect", "error")
	}
	resp, err := r.HTTP.Do(req)
	if err != nil {
		return out, errors.New("连接中断，请检查服务器")
	}
	defer resp.Body.Close()
	if c, ok := v.(wire.Command); ok && strings.HasPrefix(c.Op, "bookmark.") && resp.StatusCode != 200 && resp.StatusCode != 401 {
		return out, BookmarkError(resp.StatusCode == 409)
	}
	switch resp.StatusCode {
	case 401:
		return out, ErrLogin
	case 409:
		return out, ErrConflict
	case 200:
		err = json.NewDecoder(io.LimitReader(resp.Body, 16<<20)).Decode(&out)
		if err == nil {
			if path == "logout" {
				r.view.Store(nil)
			} else if out.ViewID != "" {
				view := out.ViewID
				r.view.Store(&view)
			}
			return out, nil
		}
	}
	return out, errors.New("操作未确认，请刷新后重试")
}
