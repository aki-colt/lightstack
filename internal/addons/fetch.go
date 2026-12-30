//go:build !js

package addons

import (
	"context"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const Official = "https://raw.githubusercontent.com/aki-colt/lightstack-addons/main/index.json"

// The host supplies the only network authority. Clients can request an
// indexed ID and digest, never an address. Each operation rechecks the index.
type Catalog struct {
	base  string
	slots chan struct{}
}

func New(raw string) (*Catalog, error) {
	u, err := url.Parse(raw)
	if err != nil || u.Hostname() == "" || u.User != nil || u.RawQuery != "" || u.ForceQuery || u.Fragment != "" || u.RawPath != "" || !strings.HasSuffix(u.Path, "/index.json") ||
		(u.Scheme != "https" && !(u.Scheme == "http" && (u.Hostname() == "127.0.0.1" || u.Hostname() == "::1"))) {
		return nil, ErrInvalid
	}
	return &Catalog{strings.TrimSuffix(u.String(), "index.json"), make(chan struct{}, 2)}, nil
}

var client = &http.Client{Timeout: 10 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}

func (c *Catalog) get(ctx context.Context, name string, max int) ([]byte, error) {
	address := c.base + name
	if pinned.MatchString(name) {
		address = name
	} else if !filename.MatchString(name) {
		return nil, ErrInvalid
	}
	req, err := http.NewRequestWithContext(ctx, "GET", address, nil)
	if err != nil {
		return nil, ErrInvalid
	}
	res, err := client.Do(req)
	if err != nil {
		return nil, ErrInvalid
	}
	defer res.Body.Close()
	if res.StatusCode != 200 || res.ContentLength > int64(max) {
		return nil, ErrInvalid
	}
	data, err := io.ReadAll(io.LimitReader(res.Body, int64(max+1)))
	if err != nil || len(data) > max {
		return nil, ErrInvalid
	}
	return data, nil
}
func (c *Catalog) Fetch(ctx context.Context, op, id, hash string) ([]byte, error) {
	return c.fetch(ctx, op, id, hash, nil)
}

// Install binds a reviewed digest to the exact entry fetched for this request.
func (c *Catalog) Install(ctx context.Context, s State, id, hash string) (State, error) {
	var selected Entry
	data, err := c.fetch(ctx, "package", id, hash, &selected)
	if err != nil {
		return s, err
	}
	return s.Install(selected, data)
}

func (c *Catalog) fetch(ctx context.Context, op, id, hash string, selected *Entry) ([]byte, error) {
	if c == nil || (op != "list" && op != "preview" && op != "package") {
		return nil, ErrInvalid
	}
	select {
	case c.slots <- struct{}{}:
		defer func() { <-c.slots }()
	default:
		return nil, ErrInvalid
	}
	ctx, cancel := context.WithTimeout(ctx, 12*time.Second)
	defer cancel()
	raw, err := c.get(ctx, "index.json", indexLimit)
	if err != nil {
		return nil, ErrInvalid
	}
	index, err := Parse(raw)
	if err != nil {
		return nil, err
	}
	if op == "list" {
		return raw, nil
	}
	for _, e := range index.Entries {
		if e.ID != id || !e.Compatible() {
			continue
		}
		if op == "preview" && hash == e.Preview.SHA256 {
			b, err := c.get(ctx, e.Preview.URL, previewLimit)
			if err == nil && e.CheckPreview(b) {
				return b, nil
			}
		}
		if op == "package" && hash == e.Package.SHA256 {
			b, err := c.get(ctx, e.Package.URL, ArchiveLimit)
			if err == nil {
				if selected != nil {
					*selected = e
					return b, nil
				}
				if _, err = e.decode(b); err == nil {
					return b, nil
				}
			}
		}
	}
	return nil, ErrInvalid
}
