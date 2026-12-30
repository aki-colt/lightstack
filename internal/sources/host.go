// Package sources hosts bounded metadata adapters. Providers cannot
// choose an endpoint, access the library, or issue follow-up requests.
package sources

import (
	"context"
	"crypto/sha256"
	_ "embed"
	"errors"
	"io"
	"mime"
	"net"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/aki-colt/lightstack/internal/picture"
	"github.com/aki-colt/lightstack/internal/wire"
	lua "github.com/yuin/gopher-lua"
)

const (
	pageSize      = 10
	pageLimit     = 10
	responseLimit = 1 << 20
	cacheSize     = 32
	cacheTTL      = 5 * time.Minute
)

//go:embed openlibrary.lua
var openLibrary string

//go:embed crossref.lua
var crossref string

//go:embed artic.lua
var artic string

type failure string

func (f failure) Error() string { return string(f) }

const (
	busy        failure = "busy"
	timeout     failure = "timeout"
	unavailable failure = "unavailable"
	invalid     failure = "invalid"
)

type Host struct {
	load      sync.Mutex
	publish   sync.RWMutex
	loaded    [32]byte
	pool      *pool
	client    *http.Client
	providers map[string]*provider
	now       func() time.Time
}

type provider struct {
	program, builtin *lua.FunctionProto
	mu               sync.Mutex
	active           bool
	next             time.Time
	cache            map[cacheKey]entry
}
type cacheKey struct {
	query [32]byte
	page  int
}
type entry struct {
	expires time.Time
	result  wire.SourceResult
}

func New() *Host { return newHost(newPool(1, 0)) }
func NewServer(size int) (*Host, error) {
	if size < 1 || size > MaxVMs {
		return nil, invalid
	}
	return newHost(newPool(size, time.Minute)), nil
}
func (h *Host) Close() { h.pool.close() }
func embedded(code string) *provider {
	program, err := compile(code)
	if err != nil {
		panic(err)
	}
	return &provider{program: program, builtin: program, cache: make(map[cacheKey]entry)}
}
func newHost(pool *pool) *Host {
	// A dedicated transport avoids the default proxy environment and reuse
	// of stale connections that could cause an implicit retry.
	return &Host{pool: pool,
		client: &http.Client{
			Transport:     &http.Transport{DisableKeepAlives: true, MaxResponseHeaderBytes: 32 << 10, TLSHandshakeTimeout: 5 * time.Second},
			CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
		},
		providers: map[string]*provider{
			"openlibrary": embedded(openLibrary),
			"crossref":    embedded(crossref),
			"artic":       embedded(artic),
		},
		now: time.Now,
	}
}

func lookupKey(user, query string, page int) (cacheKey, bool) {
	if user == "" || page < 1 || page > pageLimit || query == "" || !utf8.ValidString(query) || utf8.RuneCountInString(query) > 120 || strings.IndexFunc(query, unicode.IsControl) >= 0 {
		return cacheKey{}, false
	}
	return cacheKey{sha256.Sum256([]byte(user + "\x00" + query)), page}, true
}

func (h *Host) Search(ctx context.Context, user, id, query string, page int) wire.SourceResult {
	out := wire.SourceResult{ID: id, Page: page, Status: string(invalid)}
	p := h.providers[id]
	query = strings.TrimSpace(query)
	key, valid := lookupKey(user, query, page)
	if p == nil || !valid {
		return out
	}
	ctx, cancel := context.WithTimeout(ctx, 8*time.Second)
	defer cancel()
	if ctx.Err() != nil {
		out.Status = string(timeout)
		return out
	}

	h.publish.RLock()
	result, program := p.begin(key, h.now())
	h.publish.RUnlock()
	if program == nil {
		if result.Status == "ok" {
			return result
		}
		out.Status = string(busy)
		return out
	}
	data, retry, err := h.fetch(ctx, id, endpoint(id, query, page), "application/json")
	if err == nil {
		err = h.pool.run(ctx, program, data, &out)
	}
	if ctx.Err() != nil {
		err = timeout
	}
	if err == nil {
		out.Status = "ok"
	} else {
		out.More, out.Hits = false, nil
		out.Status = string(unavailable)
		var code failure
		if errors.As(err, &code) {
			out.Status = string(code)
		}
	}
	p.finish(key, out, h.now(), retry, program)
	return out
}

// A cache hit never consumes the provider's request allowance. Callers own
// their hit slices; only immutable copies are retained by the cache.
func (p *provider) begin(key cacheKey, now time.Time) (wire.SourceResult, *lua.FunctionProto) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if saved, ok := p.cache[key]; ok && now.Before(saved.expires) {
		result := saved.result
		result.Hits = slices.Clone(result.Hits)
		return result, nil
	}
	if p.active || now.Before(p.next) {
		return wire.SourceResult{}, nil
	}
	p.active = true
	p.next = now.Add(time.Second)
	return wire.SourceResult{}, p.program
}

func (p *provider) finish(key cacheKey, out wire.SourceResult, now, retry time.Time, program *lua.FunctionProto) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.active = false
	if retry.After(p.next) {
		p.next = retry
	}
	if out.Status != "ok" || p.program != program {
		return
	}
	var victim cacheKey
	var earliest time.Time
	for k, v := range p.cache {
		if !now.Before(v.expires) {
			delete(p.cache, k)
			continue
		}
		if earliest.IsZero() || v.expires.Before(earliest) {
			victim, earliest = k, v.expires
		}
	}
	if len(p.cache) >= cacheSize {
		delete(p.cache, victim)
	}
	out.Hits = slices.Clone(out.Hits)
	p.cache[key] = entry{now.Add(cacheTTL), out}
}

func endpoint(id, query string, page int) string {
	switch id {
	case "artic":
		params := url.Values{
			"q": {query}, "query[term][is_public_domain]": {"true"},
			"limit": {strconv.Itoa(pageSize)}, "page": {strconv.Itoa(page)},
			"fields": {"id,title,artist_title,date_start,image_id,is_public_domain,classification_titles,subject_titles"},
		}
		return "https://api.artic.edu/api/v1/artworks/search?" + params.Encode()
	case "openlibrary":
		params := url.Values{"q": {query}, "fields": {"key,title,author_name,first_publish_year,publisher,subject"}, "limit": {strconv.Itoa(pageSize)}, "page": {strconv.Itoa(page)}}
		return "https://openlibrary.org/search.json?" + params.Encode()
	case "crossref":
		params := url.Values{"query.title": {query}, "select": {"DOI,title,author,published,publisher,subject"}, "rows": {strconv.Itoa(pageSize)}, "offset": {strconv.Itoa((page - 1) * pageSize)}}
		return "https://api.crossref.org/works?" + params.Encode()
	}
	return ""
}

func (h *Host) fetch(ctx context.Context, id, address, accept string) ([]byte, time.Time, error) {
	var retry time.Time
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, address, nil)
	if err != nil {
		return nil, retry, unavailable
	}
	req.Header.Set("Accept", accept)
	req.Header.Set("User-Agent", "Lightstack/1.0 (interactive catalog)")
	if id == "artic" {
		req.Header.Set("AIC-User-Agent", "Lightstack/1.0")
	}
	res, err := h.client.Do(req)
	if err != nil {
		var network net.Error
		if errors.Is(err, context.DeadlineExceeded) || errors.As(err, &network) && network.Timeout() {
			return nil, retry, timeout
		}
		return nil, retry, unavailable
	}
	defer res.Body.Close()
	switch res.StatusCode {
	case http.StatusTooManyRequests, http.StatusServiceUnavailable:
		after := res.Header.Get("Retry-After")
		if n, err := strconv.ParseUint(after, 10, 32); err == nil {
			retry = h.now().Add(time.Duration(n) * time.Second)
		} else if date, err := http.ParseTime(after); err == nil {
			retry = date
		}
		if res.StatusCode == http.StatusTooManyRequests {
			return nil, retry, busy
		}
		return nil, retry, unavailable
	case http.StatusGatewayTimeout, http.StatusRequestTimeout:
		return nil, retry, timeout
	case http.StatusOK:
	default:
		return nil, retry, unavailable
	}
	typ, _, err := mime.ParseMediaType(res.Header.Get("Content-Type"))
	limit := responseLimit
	if accept == "image/jpeg" {
		limit = picture.MaxBytes
	}
	if id == "crossref" && typ == "application/vnd.crossref-api-message+json" {
		typ = "application/json"
	}
	if err != nil || typ != accept || res.ContentLength > int64(limit) {
		return nil, retry, unavailable
	}
	b, err := io.ReadAll(io.LimitReader(res.Body, int64(limit)+1))
	if err != nil || len(b) > limit || accept == "application/json" && !utf8.Valid(b) {
		return nil, retry, unavailable
	}
	return b, retry, nil
}
