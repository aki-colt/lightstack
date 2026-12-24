package sources

import (
	"bytes"
	"context"
	"image"
	"image/jpeg"
	"image/png"
	"net/http"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/aki-colt/lightstack/internal/picture"
	"github.com/aki-colt/lightstack/internal/wire"
)

const sampleImageID = "abcdef01-2345-6789-0123-456789abcdef"
const sampleRecord = `{"id":123,"title":"Pond","is_public_domain":true,"image_id":"` + sampleImageID + `","artist_title":"Painter","date_start":1899}`
const museumPage = `{"pagination":{"total":21,"current_page":2},"data":[` + sampleRecord + `]}`

func TestMuseumMetadata(t *testing.T) {
	h := New()
	query := "pond &lake?q=1"
	calls := 0
	h.client.Transport = roundTrip(func(req *http.Request) (*http.Response, error) {
		calls++
		v := req.URL.Query()
		if req.Method != "GET" || req.URL.Scheme+"://"+req.URL.Host+req.URL.Path != "https://api.artic.edu/api/v1/artworks/search" ||
			v.Get("q") != query || v.Get("query[term][is_public_domain]") != "true" || v.Get("fields") != "id,title,artist_title,date_start,image_id,is_public_domain,classification_titles,subject_titles" ||
			v.Get("limit") != "10" || v.Get("page") != "2" || len(v) != 5 || req.Header.Get("AIC-User-Agent") == "" {
			t.Fatal("unexpected search request", req.URL)
		}
		data := []string{sampleRecord}
		for _, bad := range []string{"false", "1", `"true"`, "null"} {
			data = append(data, strings.Replace(sampleRecord, "true", bad, 1))
		}
		for _, bad := range []string{"", "../123", sampleImageID + "?q=1", "https://example.invalid"} {
			data = append(data, strings.Replace(sampleRecord, sampleImageID, bad, 1))
		}
		data = append(data, strings.Replace(sampleRecord, "123,", "123.4,", 1))
		return reply(200, strings.Replace(museumPage, sampleRecord, strings.Join(data, ","), 1)), nil
	})
	got := h.Search(t.Context(), "a", "artic", query, 2)
	if calls != 1 || got.Status != "ok" || !got.More || len(got.Hits) != 1 {
		t.Fatal(calls, got)
	}
	want := wire.Hit{Title: "Pond", Author: "Painter", Year: 1899, Publisher: "Art Institute of Chicago", URL: "https://www.artic.edu/artworks/123", ImageID: sampleImageID}
	if got.Hits[0] != want {
		t.Fatal(got.Hits)
	}
}

func museumHost(t *testing.T) (*Host, *time.Time) {
	t.Helper()
	h := New()
	now := time.Now()
	h.now = func() time.Time { return now }
	h.client.Transport = roundTrip(func(*http.Request) (*http.Response, error) { return reply(200, museumPage), nil })
	got := h.Search(t.Context(), "a", "artic", "Pond", 2)
	if len(got.Hits) != 1 {
		t.Fatal(got)
	}
	got.Hits[0].ImageID = "../not-the-same"
	now = now.Add(time.Second)
	return h, &now
}

func sampleJPEG(t *testing.T) string {
	var b bytes.Buffer
	if err := jpeg.Encode(&b, image.NewGray(image.Rect(0, 0, 20, 10)), nil); err != nil {
		t.Fatal(err)
	}
	return b.String()
}

func TestArtworkScopeAndLimits(t *testing.T) {
	h, now := museumHost(t)
	want := sampleJPEG(t)
	calls := 0
	h.client.Transport = roundTrip(func(req *http.Request) (*http.Response, error) {
		calls++
		end, ok := req.Context().Deadline()
		if !ok || time.Until(end) > 8*time.Second || req.URL.String() != "https://www.artic.edu/iiif/2/"+sampleImageID+"/full/843,/0/default.jpg" ||
			req.Header.Get("Accept") != "image/jpeg" || req.Header.Get("Authorization") != "" || req.Header.Get("Cookie") != "" {
			t.Fatal("unexpected image request", req.URL)
		}
		res := reply(200, want)
		res.Header.Set("Content-Type", "image/jpeg")
		return res, nil
	})
	ctx := t.Context()
	for _, x := range []struct {
		user, q     string
		page, index int
	}{
		{"b", "Pond", 2, 0}, {"a", "Lake", 2, 0}, {"a", "Pond", 1, 0}, {"a", "Pond", 2, 1}, {"a", "Pond", 2, -1},
	} {
		if _, data, err := h.Artwork(ctx, x.user, x.q, x.page, x.index, sampleImageID); err != invalid || len(data) != 0 || calls != 0 {
			t.Fatal("unauthorized image request", x, err)
		}
	}
	if _, _, err := h.Artwork(ctx, "a", "Pond", 2, 0, "obsolete"); err != invalid || calls != 0 {
		t.Fatal("stale artwork fetched", err, calls)
	}
	hit, data, err := h.Artwork(ctx, "a", " Pond ", 2, 0, sampleImageID)
	if err != nil || hit.ImageID != sampleImageID || string(data) != want || calls != 1 {
		t.Fatal(hit, len(data), calls, err)
	}
	if h.Search(ctx, "a", "artic", "other", 1).Status != "busy" {
		t.Fatal("image and metadata must share rate limits")
	}
	short, cancel := context.WithTimeout(ctx, 10*time.Millisecond)
	defer cancel()
	if _, _, err := h.Artwork(short, "a", "Pond", 2, 0, sampleImageID); err != timeout || calls != 1 {
		t.Fatal("cooldown must be cancellable", err, calls)
	}
	*now = now.Add(cacheTTL)
	if _, _, err := h.Artwork(ctx, "a", "Pond", 2, 0, sampleImageID); err != invalid || calls != 1 {
		t.Fatal("expired hit", err, calls)
	}
}

func TestMuseumRejectsWrongPage(t *testing.T) {
	h := New()
	h.client.Transport = roundTrip(func(*http.Request) (*http.Response, error) {
		return reply(200, museumPage), nil
	})
	got := h.Search(t.Context(), "a", "artic", "Pond", 1)
	if got.Status != "unavailable" || len(got.Hits) != 0 {
		t.Fatal(got)
	}
	if _, _, err := h.Artwork(t.Context(), "a", "Pond", 1, 0, sampleImageID); err != invalid {
		t.Fatal("wrong page cached", err)
	}
}

func TestArtworkCancellationAndConcurrency(t *testing.T) {
	h, now := museumHost(t)
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	started := make(chan struct{})
	h.client.Transport = roundTrip(func(req *http.Request) (*http.Response, error) {
		close(started)
		<-req.Context().Done()
		return nil, req.Context().Err()
	})
	done := make(chan error, 1)
	go func() {
		_, _, err := h.Artwork(ctx, "a", "Pond", 2, 0, sampleImageID)
		done <- err
	}()
	select {
	case <-started:
	case err := <-done:
		t.Fatal("fetch did not begin", err)
	}
	if _, _, err := h.Artwork(ctx, "a", "Pond", 2, 0, sampleImageID); err != busy {
		t.Fatal("parallel request", err)
	}
	cancel()
	if err := <-done; err != timeout {
		t.Fatal("cancelled image fetch", err)
	}
	*now = now.Add(time.Second)
	h.client.Transport = roundTrip(func(*http.Request) (*http.Response, error) {
		return reply(200, museumPage), nil
	})
	if got := h.Search(t.Context(), "a", "artic", "Landscape", 2); got.Status != "ok" {
		t.Fatal("stale request lock", got.Status)
	}
}

func TestArtworkFailure(t *testing.T) {
	jpg := sampleJPEG(t)
	var other bytes.Buffer
	if err := png.Encode(&other, image.NewGray(image.Rect(0, 0, 2, 2))); err != nil {
		t.Fatal(err)
	}
	wide := strings.Replace(jpg, "\x00\x0a\x00\x14", "\x00\x0a\x20\x01", 1)
	dense := strings.Replace(jpg, "\x00\x0a\x00\x14", "\x10\x00\x10\x00", 1)
	for _, tc := range []struct {
		name      string
		code      int
		typ, body string
		want      failure
	}{
		{"redirect", 302, "image/jpeg", jpg, unavailable},
		{"rate limit", 429, "image/jpeg", jpg, busy},
		{"mime", 200, "text/plain", jpg, unavailable},
		{"wrong format", 200, "image/jpeg", other.String(), unavailable},
		{"damaged", 200, "image/jpeg", jpg[:len(jpg)-5], unavailable},
		{"wide", 200, "image/jpeg", wide, unavailable},
		{"too many pixels", 200, "image/jpeg", dense, unavailable},
		{"large", 200, "image/jpeg", jpg + strings.Repeat("x", picture.MaxBytes), unavailable},
	} {
		t.Run(tc.name, func(t *testing.T) {
			h, _ := museumHost(t)
			calls := 0
			h.client.Transport = roundTrip(func(req *http.Request) (*http.Response, error) {
				calls++
				if calls > 1 {
					t.Fatal("retried or redirected")
				}
				r := reply(tc.code, tc.body)
				r.Header.Set("Content-Type", tc.typ)
				r.Header.Set("Location", "https://example.invalid/")
				r.Header.Set("Retry-After", "30")
				return r, nil
			})
			if hit, data, err := h.Artwork(t.Context(), "a", "Pond", 2, 0, sampleImageID); err != tc.want || hit != (wire.Hit{}) || data != nil || calls != 1 {
				t.Fatal(err, len(data), calls)
			}
			if tc.code == 429 {
				if _, _, err := h.Artwork(t.Context(), "a", "Pond", 2, 0, sampleImageID); err != busy || calls != 1 {
					t.Fatal(err, calls)
				}
			}
		})
	}
}

// This opt-in check holds the public domain JPEG in memory for the decode only.
func TestLiveWaterLilies(t *testing.T) {
	if os.Getenv("LIGHTSTACK_TEST_ARTIC") != "1" {
		t.Skip("set LIGHTSTACK_TEST_ARTIC=1 to contact the museum")
	}
	h := New()
	const query = "Water Lilies Claude Monet"
	got := h.Search(t.Context(), "reader", "artic", query, 1)
	if got.Status != "ok" {
		t.Fatal(got.Status)
	}
	for i, hit := range got.Hits {
		if hit.Title != "Water Lilies" || hit.Author != "Claude Monet" {
			continue
		}
		t.Logf("%d results, %s, %s, %s", len(got.Hits), hit.Title, hit.Author, hit.URL)
		selected, data, err := h.Artwork(t.Context(), "reader", query, 1, i, hit.ImageID)
		if err != nil || selected != hit {
			t.Fatal(err)
		}
		dims, err := jpeg.DecodeConfig(bytes.NewReader(data))
		if err != nil {
			t.Fatal(err)
		}
		t.Logf("decoded JPEG %dx%d, %d bytes", dims.Width, dims.Height, len(data))
		return
	}
	t.Fatalf("no matching work in %d hits", len(got.Hits))
}
