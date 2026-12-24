package sources

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/aki-colt/lightstack/internal/cataloglink"
	"github.com/aki-colt/lightstack/internal/wire"
)

type roundTrip func(*http.Request) (*http.Response, error)

func (fn roundTrip) RoundTrip(req *http.Request) (*http.Response, error) { return fn(req) }

func reply(code int, body string) *http.Response {
	return &http.Response{StatusCode: code, Header: http.Header{"Content-Type": {"application/json; charset=utf-8"}}, Body: io.NopCloser(strings.NewReader(body))}
}

const bookPage = `{"numFound":21,"docs":[{"key":"/works/OL123W","title":"  自然  之书  ","author_name":["A","B"],"first_publish_year":1992,"publisher":["C"]},{"key":"OL2W","title":"Second"},{"key":"https://other.invalid","title":"No detail"},{"title":{}},null]}`
const paperPage = `{"status":"ok","message":{"total-results":20,"items":[{"DOI":"10.1234/abc.v2/X","URL":"https://other.invalid","title":["Testing"],"author":[{"given":"First","family":"Last"},{"name":"Team"}],"published":{"date-parts":[[2020,2,1]]},"publisher":"Press"},{"DOI":"10.1234/../../x","title":["No link"]}]}}`

func TestOfficialRequestsAndMetadata(t *testing.T) {
	q := "图&x=1 / 书?"
	for _, tc := range []struct {
		id, addr, field, body string
		first                 wire.Hit
		more                  bool
	}{
		{"openlibrary", "https://openlibrary.org/search.json", "q", bookPage, wire.Hit{Title: "自然 之书", Author: "A, B", Publisher: "C", Year: 1992, URL: "https://openlibrary.org/works/OL123W"}, true},
		{"crossref", "https://api.crossref.org/works", "query.title", paperPage, wire.Hit{Title: "Testing", Author: "First Last, Team", Publisher: "Press", Year: 2020, URL: "https://doi.org/10.1234/abc.v2/X"}, false},
	} {
		t.Run(tc.id, func(t *testing.T) {
			h := New()
			var calls int
			h.client.Transport = roundTrip(func(req *http.Request) (*http.Response, error) {
				calls++
				deadline, ok := req.Context().Deadline()
				if !ok || time.Until(deadline) > 8*time.Second || req.Method != "GET" || req.URL.Scheme+"://"+req.URL.Host+req.URL.Path != tc.addr || req.URL.User != nil || req.URL.Fragment != "" {
					t.Fatal("request boundary")
				}
				if req.Header.Get("Authorization") != "" || req.Header.Get("Cookie") != "" || req.Header.Get("User-Agent") == "" || req.Header.Get("Accept") != "application/json" {
					t.Fatal("headers")
				}
				v := req.URL.Query()
				if len(v) != 4 || v.Get(tc.field) != q {
					t.Fatal("query not isolated")
				}
				if tc.id == "openlibrary" && (v.Get("limit") != "10" || v.Get("page") != "2" || v.Get("fields") != "key,title,author_name,first_publish_year,publisher,subject") {
					t.Fatal("Open Library parameters")
				}
				if tc.id == "crossref" && (v.Get("rows") != "10" || v.Get("offset") != "10" || v.Get("select") != "DOI,title,author,published,publisher,subject") {
					t.Fatal("Crossref parameters")
				}
				return reply(200, tc.body), nil
			})
			got := h.Search(t.Context(), "reader", tc.id, " "+q+" ", 2)
			if got.ID != tc.id || got.Status != "ok" || got.Page != 2 || got.More != tc.more || len(got.Hits) < 2 || got.Hits[0] != tc.first || got.Hits[len(got.Hits)-1].URL != "" {
				t.Fatal(got)
			}
			if tc.id == "openlibrary" && (len(got.Hits) != 3 || got.Hits[1].URL != "https://openlibrary.org/works/OL2W") {
				t.Fatal(got)
			}
			if other := h.Search(t.Context(), "other", tc.id, q, 2); other.Status != "busy" {
				t.Fatal("cross-account cache hit")
			}
			got.Hits[0].Title = "modified"
			if again := h.Search(t.Context(), "reader", tc.id, q, 2); again.Hits[0] != tc.first || calls != 1 {
				t.Fatal("cache mutated")
			}
		})
	}
}

func TestRejectBeforeRequest(t *testing.T) {
	h := New()
	h.client.Transport = roundTrip(func(*http.Request) (*http.Response, error) { t.Fatal("unexpected request"); return nil, nil })
	for _, in := range []struct {
		id, q string
		page  int
	}{
		{"other", "title", 1}, {"openlibrary", " ", 1}, {"crossref", "a\nb", 1}, {"openlibrary", "x", 0}, {"crossref", "x", 11}, {"openlibrary", strings.Repeat("墨", 121), 1}, {"crossref", "\xff", 1},
	} {
		if got := h.Search(t.Context(), "reader", in.id, in.q, in.page); got.Status != "invalid" {
			t.Fatal(got)
		}
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if got := h.Search(ctx, "reader", "openlibrary", "x", 1); got.Status != "timeout" {
		t.Fatal(got)
	}
}

func TestSanitizedFailures(t *testing.T) {
	for _, tc := range []struct {
		name, want string
		response   *http.Response
		err        error
	}{
		{"redirect", "unavailable", &http.Response{StatusCode: 302, Header: http.Header{"Location": {"https://else.invalid/"}}, Body: http.NoBody}, nil},
		{"failure", "unavailable", reply(503, "sensitive message"), nil},
		{"rate", "busy", reply(429, "limited"), nil},
		{"http timeout", "timeout", reply(504, "slow"), nil},
		{"network", "unavailable", nil, errors.New("private URL")},
		{"deadline", "timeout", nil, context.DeadlineExceeded},
		{"too large", "unavailable", reply(200, bookPage+strings.Repeat(" ", 1<<20)), nil},
		{"HTML", "unavailable", reply(200, "<html></html>"), nil},
		{"trailing", "unavailable", reply(200, bookPage+" {}"), nil},
		{"wrong envelope", "unavailable", reply(200, paperPage), nil},
		{"wrong rows", "unavailable", reply(200, `{"docs":{},"numFound":0}`), nil},
		{"wrong total", "unavailable", reply(200, `{"docs":[],"numFound":"x"}`), nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			h := New()
			n := 0
			h.client.Transport = roundTrip(func(req *http.Request) (*http.Response, error) {
				n++
				if n > 1 {
					t.Fatal("redirect or retry")
				}
				return tc.response, tc.err
			})
			got := h.Search(t.Context(), "reader", "openlibrary", "test", 1)
			if got.Status != tc.want || len(got.Hits) != 0 || got.More || n != 1 {
				t.Fatal(got, n)
			}
		})
	}
}

func TestProviderConcurrencyAndRate(t *testing.T) {
	h := New()
	entered, unblock := make(chan struct{}), make(chan struct{})
	var calls atomic.Int32
	h.client.Transport = roundTrip(func(r *http.Request) (*http.Response, error) {
		if r.URL.Host == "api.crossref.org" {
			return reply(200, paperPage), nil
		}
		if calls.Add(1) == 1 {
			close(entered)
			<-unblock
		}
		return reply(200, bookPage), nil
	})
	now := time.Now()
	h.now = func() time.Time { return now }
	done := make(chan wire.SourceResult, 1)
	go func() { done <- h.Search(t.Context(), "reader", "openlibrary", "one", 1) }()
	<-entered
	busy := h.Search(t.Context(), "reader", "openlibrary", "two", 1)
	other := h.Search(t.Context(), "reader", "crossref", "one", 1)
	close(unblock)
	first := <-done
	if busy.Status != "busy" || other.Status != "ok" || first.Status != "ok" {
		t.Fatal(busy, other, first)
	}
	now = now.Add(999 * time.Millisecond)
	if got := h.Search(t.Context(), "reader", "openlibrary", "two", 1); got.Status != "busy" {
		t.Fatal(got)
	}
	now = now.Add(time.Millisecond)
	if got := h.Search(t.Context(), "reader", "openlibrary", "two", 1); got.Status != "ok" || calls.Load() != 2 {
		t.Fatal(got)
	}
}

func TestPageAndCacheBounds(t *testing.T) {
	h := New()
	now := time.Now()
	h.now = func() time.Time { return now }
	calls := 0
	h.client.Transport = roundTrip(func(*http.Request) (*http.Response, error) {
		calls++
		return reply(200, `{"num_found":200,"docs":[`+strings.Repeat(`{"title":"Test"},`, 14)+`{"title":"Last"}]}`), nil
	})
	for i := range 33 {
		now = now.Add(time.Second)
		got := h.Search(t.Context(), "reader", "openlibrary", fmt.Sprint(i), 10)
		if got.Status != "ok" || got.More || len(got.Hits) != 10 {
			t.Fatal(got)
		}
	}
	now = now.Add(time.Second)
	h.Search(t.Context(), "reader", "openlibrary", "0", 10)
	if calls != 34 {
		t.Fatal("oldest entry not evicted")
	}
	now = now.Add(6 * time.Minute)
	h.Search(t.Context(), "reader", "openlibrary", "0", 10)
	if calls != 35 {
		t.Fatal("expired entry retained")
	}
}

func TestCrossrefVendorJSON(t *testing.T) {
	h := New()
	h.client.Transport = roundTrip(func(req *http.Request) (*http.Response, error) {
		r := reply(200, paperPage)
		r.Header.Set("Content-Type", "application/vnd.crossref-api-message+json; charset=UTF-8")
		return r, nil
	})
	if got := h.Search(t.Context(), "reader", "crossref", "test", 1); got.Status != "ok" || !got.More || len(got.Hits) != 2 {
		t.Fatal(got)
	}
}

func TestRuntimeCapabilities(t *testing.T) {
	const check = `return not (os or io or require or package or debug or string or table or load or loadfile or dofile or print or coroutine)`
	var out wire.SourceResult
	if err := parse(t.Context(), check, []byte("{}"), &out); err != nil || !out.More {
		t.Fatal("unexpected standard library")
	}
	ctx, cancel := context.WithTimeout(t.Context(), 20*time.Millisecond)
	defer cancel()
	if err := parse(ctx, "while true do end", []byte("{}"), &out); err == nil || ctx.Err() == nil {
		t.Fatal("context ignored")
	}
}

func TestCooldownAndNoFailureCaching(t *testing.T) {
	h := New()
	now := time.Now()
	h.now = func() time.Time { return now }
	calls := 0
	h.client.Transport = roundTrip(func(*http.Request) (*http.Response, error) {
		calls++
		if calls == 1 {
			r := reply(429, "limited")
			r.Header.Set("Retry-After", "30")
			return r, nil
		}
		return reply(200, `{"docs":[],"numFound":0}`), nil
	})
	if got := h.Search(t.Context(), "reader", "openlibrary", "test", 1); got.Status != "busy" {
		t.Fatal(got)
	}
	now = now.Add(29 * time.Second)
	if got := h.Search(t.Context(), "reader", "openlibrary", "test", 1); got.Status != "busy" || calls != 1 {
		t.Fatal(got)
	}
	now = now.Add(time.Second)
	if got := h.Search(t.Context(), "reader", "openlibrary", "test", 1); got.Status != "ok" || len(got.Hits) > 0 || got.More || calls != 2 {
		t.Fatal(got)
	}
}

func TestCanonicalDetails(t *testing.T) {
	for _, id := range []string{"OL0W", "/works/OL1W?url=x", "/works/OL2W/", "OL9A", "//example.invalid/works/OL1W"} {
		if cataloglink.Details("openlibrary", id) != "" {
			t.Fatal("unverified work ID")
		}
	}
	for _, id := range []string{"10.1/abc", "10.1234/", "10.1234//host", "10.1234/../x", "10.1234/%2Fx", "10.1234/ab#x", "10.1234/a?b", "10.1234/a@b", "10.1234/你"} {
		if cataloglink.Details("crossref", id) != "" {
			t.Fatal("unsafe or unsupported DOI")
		}
	}
}
