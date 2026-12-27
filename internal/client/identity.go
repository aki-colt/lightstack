package client

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"github.com/aki-colt/lightstack/internal/locale"

	"fmt"
	"io"
	"mime"
	"net/http"
	"regexp"
	"strings"
	"time"

	"github.com/aki-colt/lightstack/internal/wire"
)

var ErrInstance = locale.Error("client.checkTheAddressCertificateAndConnection")
var instancePattern = regexp.MustCompile("^[A-Z2-7]{26}$")

// Inspect builds a fresh native connection. Never probe through the session jar.
func Inspect(ctx context.Context, address string) (*Remote, error) {
	r, err := Connect(address)
	if err != nil {
		return nil, locale.Error("client.useHttpsOrALoopbackAddress")
	}
	p := &pinned{transport: http.DefaultTransport, base: r.Base}
	p.id, err = p.check(ctx)
	if err != nil {
		return nil, err
	}
	r.target = fmt.Sprintf("Lightstack/device/v1/%x", sha256.Sum256([]byte(r.Base+"\x00"+p.id)))
	r.HTTP.Transport = p
	return r, nil
}
func (r *Remote) InstanceID() string {
	if p, ok := r.HTTP.Transport.(*pinned); ok {
		return p.id
	}
	return ""
}

type pinned struct {
	transport http.RoundTripper
	base, id  string
}

func (p *pinned) check(ctx context.Context) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, "GET", p.base+"identity", nil)
	if err != nil {
		return "", ErrInstance
	}
	req.Header.Set("Cache-Control", "no-store")
	res, err := p.transport.RoundTrip(req)
	if err != nil {
		return "", ErrInstance
	}
	defer res.Body.Close()
	media, _, _ := mime.ParseMediaType(res.Header.Get("Content-Type"))
	if res.StatusCode != 200 || media != "application/json" {
		return "", ErrInstance
	}
	data, err := io.ReadAll(io.LimitReader(res.Body, 4097))
	var info wire.ServerIdentity
	if err != nil || len(data) > 4096 || json.Unmarshal(data, &info) != nil || info.Product != "Lightstack" || info.Protocol != wire.Protocol || !instancePattern.MatchString(info.ID) {
		return "", ErrInstance
	}
	return info.ID, nil
}
func (p *pinned) RoundTrip(req *http.Request) (*http.Response, error) {
	id, err := p.check(req.Context())
	if err != nil || id != p.id || !strings.HasPrefix(req.URL.String(), p.base) {
		if req.Body != nil {
			req.Body.Close()
		}
		return nil, ErrInstance
	}
	clone := req.Clone(req.Context())
	clone.Header.Set("X-Lightstack-Instance", id)
	res, err := p.transport.RoundTrip(clone)
	if err == nil && (res.StatusCode == 412 || res.StatusCode >= 300 && res.StatusCode < 400) {
		res.Body.Close()
		return nil, ErrInstance
	}
	return res, err
}
