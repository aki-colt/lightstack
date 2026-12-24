package app

import (
	"bytes"
	"context"
	"crypto/rand"
	"errors"
	"image"
	"image/jpeg"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/aki-colt/lightstack/internal/sources"
	"github.com/aki-colt/lightstack/internal/store"
	"github.com/aki-colt/lightstack/internal/wire"
)

type gatedArt struct {
	blockedSearch
	start  chan string
	finish chan error
	jpeg   []byte
}

func (s *gatedArt) Artwork(ctx context.Context, user, query string, page, index int, id string) (wire.Hit, []byte, error) {
	if query != "Water Lilies" || page != 1 || index != 2 || id != "approved" || user == "" {
		return wire.Hit{}, nil, store.ErrInvalid
	}
	select {
	case s.start <- user:
	case <-ctx.Done():
		return wire.Hit{}, nil, ctx.Err()
	}
	select {
	case <-ctx.Done():
		return wire.Hit{}, nil, ctx.Err()
	case err := <-s.finish:
		return wire.Hit{ImageID: id, Title: "Trusted", Author: "Artist"}, s.jpeg, err
	}
}

type downloadSuite struct {
	t        *testing.T
	app      *App
	src      *gatedArt
	root, db string
}

func newDownloadSuite(t *testing.T) *downloadSuite {
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, image.NewRGBA(image.Rect(0, 0, 4, 3)), nil); err != nil {
		t.Fatal(err)
	}
	s := &downloadSuite{
		t:    t,
		src:  &gatedArt{start: make(chan string, 32), finish: make(chan error, 32), jpeg: buf.Bytes()},
		root: t.TempDir(), db: filepath.Join(t.TempDir(), "state.db"),
	}
	s.open()
	t.Cleanup(func() {
		if s.app != nil {
			s.app.Close()
		}
	})
	return s
}
func (s *downloadSuite) open() {
	a, err := Open(s.t.Context(), s.root, "sqlite", s.db)
	if err != nil {
		s.t.Fatal(err)
	}
	s.app = a
	if err = a.ConfigureSources([]string{"artic"}, s.src); err != nil {
		s.t.Fatal(err)
	}
	if err = a.ConfigureImports([]string{"Home=."}, []string{"writer", "other"}); err != nil {
		s.t.Fatal(err)
	}
}
func (s *downloadSuite) run(user, session string, c wire.Command, want error) wire.Reply {
	s.t.Helper()
	r, e := s.app.Run(s.t.Context(), user, session, c)
	if !errors.Is(e, want) {
		s.t.Fatalf("%s got %v want %v", c.Op, e, want)
	}
	return r
}
func (s *downloadSuite) opt(user string, ids ...string) {
	r := s.run(user, "a", wire.Command{Op: "library"}, nil)
	s.run(user, "a", wire.Command{Op: "sources.set", Revision: r.SourceRevision, Sources: ids}, nil)
}
func (s *downloadSuite) control(op, id string, want error) wire.Reply {
	s.t.Helper()
	return s.run("writer", "a", wire.Command{Op: "downloads." + op, Item: id}, want)
}
func (s *downloadSuite) state(id, status string) wire.Download {
	s.t.Helper()
	var seen string
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		for _, j := range s.control("list", "", nil).Downloads {
			if j.ID == id {
				seen = j.Status
				if j.Status == status {
					return j
				}
			}
		}
		time.Sleep(2 * time.Millisecond)
	}
	s.t.Fatalf("expected %s, saw %s", status, seen)
	return wire.Download{}
}
func (s *downloadSuite) started() {
	s.t.Helper()
	select {
	case u := <-s.src.start:
		if u != s.app.principal("writer") {
			s.t.Fatal("wrong account")
		}
	case <-time.After(3 * time.Second):
		s.t.Fatal("not started")
	}
}
func addPicture() wire.Command {
	return wire.Command{
		Op: "downloads.add", Sources: []string{"artic"}, Page: 1, Query: "Water Lilies",
		ImageID: "approved", HitIndex: 2, Destination: "Home", Operation: rand.Text(),
		Folder: "art", JobTitle: "Display only",
	}
}

func TestDownloadsKeepAuthorizedImport(t *testing.T) {
	s := newDownloadSuite(t)
	if err := s.app.ConfigureSources([]string{"artic", "openlibrary"}, s.src); err != nil {
		t.Fatal(err)
	}
	s.opt("writer", "artic")
	job := s.run("writer", "a", addPicture(), nil).Job
	s.started()
	s.opt("writer", "artic", "openlibrary")
	s.src.finish <- nil
	s.state(job.ID, "done")
}

func TestDownloadsAdmissionAndDurableImport(t *testing.T) {
	s := newDownloadSuite(t)
	cmd := addPicture()
	library := wire.Command{Op: "library"}
	s.run("writer", "a", cmd, store.ErrInvalid)
	s.opt("reader", "artic")
	s.run("reader", "a", cmd, ErrForbidden)
	s.opt("writer", "artic")
	if s.run("reader", "a", library, nil).DownloadsEnabled || !s.run("writer", "a", library, nil).DownloadsEnabled {
		t.Fatal("capability")
	}
	bad := cmd
	bad.Destination = "Bad"
	s.run("writer", "a", bad, store.ErrInvalid)
	ctx, cancel := context.WithCancel(t.Context())
	r, e := s.app.Run(ctx, "writer", "a", cmd)
	cancel()
	if e != nil || r.Job == nil || r.Job.Status != "queued" || r.Job.Created <= 0 || r.Job.Title != "Display only" {
		t.Fatal(e, r.Job)
	}
	id := r.Job.ID
	s.started()
	if dup := s.run("writer", "b", cmd, nil).Job; dup.ID != id {
		t.Fatal("duplicate job")
	}
	bad = cmd
	bad.Folder = "changed"
	s.run("writer", "a", bad, store.ErrConflict)
	if len(s.run("other", "a", wire.Command{Op: "downloads.list"}, nil).Downloads) != 0 {
		t.Fatal("cross-account leak")
	}
	for _, op := range []string{"cancel", "retry", "clear"} {
		s.run("other", "a", wire.Command{Op: "downloads." + op, Item: id}, store.ErrInvalid)
	}
	s.control("clear", id, store.ErrConflict)
	s.src.finish <- nil
	done := s.state(id, "done")
	view := s.run("writer", "a", library, nil)
	if len(view.Items) != 1 || view.Items[0].ID != done.Item || view.Items[0].Title != "Trusted" || len(view.Memberships) != 1 || view.Memberships[0].Folder != "art" {
		t.Fatal("metadata or collection mismatch")
	}
	s.control("retry", id, store.ErrConflict)
	s.control("clear", id, nil)
	if len(s.control("list", "", nil).Downloads) != 0 {
		t.Fatal("not cleared")
	}
	again := s.run("writer", "a", cmd, nil).Job
	s.started()
	s.src.finish <- nil
	if s.state(again.ID, "done").Item != done.Item {
		t.Fatal("receipt lost")
	}
	if e := s.app.Close(); e != nil {
		t.Fatal(e)
	}
	s.open()
	if len(s.control("list", "", nil).Downloads) != 0 || len(s.run("writer", "a", library, nil).Items) != 1 {
		t.Fatal("restart")
	}
}

func TestDownloadsControlsAndRevocation(t *testing.T) {
	s := newDownloadSuite(t)
	s.opt("writer", "artic")
	first := s.run("writer", "a", addPicture(), nil).Job.ID
	s.started()
	second := s.run("writer", "b", addPicture(), nil).Job.ID
	third := s.run("writer", "a", addPicture(), nil).Job.ID
	jobs := s.control("list", "", nil).Downloads
	if len(jobs) != 3 || jobs[0].ID != third || jobs[1].Status != "queued" || jobs[2].Status != "running" {
		t.Fatal(jobs)
	}
	s.control("cancel", third, nil)
	s.state(third, "canceled")
	s.app.CancelDownloads("writer", "a")
	s.state(first, "canceled")
	s.started()
	s.src.finish <- errors.New("private detail")
	if j := s.state(second, "failed"); j.Message == "" || strings.Contains(j.Message, "private") {
		t.Fatal(j)
	}
	if len(s.src.start) > 0 {
		t.Fatal("automatic retry")
	}
	s.control("retry", second, nil)
	s.started()
	s.control("retry", first, nil)
	s.opt("writer")
	s.state(second, "canceled")
	s.state(first, "canceled")
	s.control("retry", first, store.ErrInvalid)
	if v := s.run("writer", "a", wire.Command{Op: "library"}, nil); !v.DownloadsEnabled || len(v.Items) != 0 {
		t.Fatal("revocation")
	}
	s.opt("writer", "artic")
	s.control("retry", first, nil)
	s.started()
	s.control("cancel", first, nil)
	s.state(first, "canceled")
}

func TestDownloadsBackpressureAndShutdown(t *testing.T) {
	s := newDownloadSuite(t)
	s.opt("writer", "artic")
	for range 32 {
		s.run("writer", "a", addPicture(), nil)
	}
	s.started()
	s.run("writer", "a", addPicture(), ErrBusy)
	if len(s.src.start) > 0 {
		t.Fatal("multiple workers")
	}
	done := make(chan error, 1)
	a := s.app
	go func() { done <- a.Close() }()
	select {
	case err := <-done:
		s.app = nil
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(3 * time.Second):
		s.app = nil
		t.Fatal("worker survived shutdown")
	}
	if len(s.src.start) > 0 {
		t.Fatal("started queued work during shutdown")
	}
}

func TestDownloadsRequireFreshCachedHit(t *testing.T) {
	s := newDownloadSuite(t)
	if err := s.app.ConfigureSources([]string{"artic"}, sources.New()); err != nil {
		t.Fatal(err)
	}
	s.opt("writer", "artic")
	c := addPicture()
	c.ImageID = "00000000-0000-0000-0000-000000000001"
	c.JobTitle = "invalid\nlabel"
	j := s.run("writer", "a", c, nil).Job
	if j.Title != c.Query {
		t.Fatal("unsafe display label")
	}
	s.state(j.ID, "failed")
	if len(s.app.Media.Snapshot()) != 0 {
		t.Fatal("uncached import")
	}
}

func TestDownloadsConcurrentSubmission(t *testing.T) {
	s := newDownloadSuite(t)
	s.opt("writer", "artic")
	c := addPicture()
	ids := make(chan string, 16)
	for range cap(ids) {
		go func() {
			r, err := s.app.Run(t.Context(), "writer", "a", c)
			if err != nil || r.Job == nil {
				t.Errorf("submission failed: %v", err)
				ids <- ""
				return
			}
			ids <- r.Job.ID
		}()
	}
	first := <-ids
	for i := 1; i < cap(ids); i++ {
		if id := <-ids; id != first {
			t.Errorf("job %s differs from %s", id, first)
		}
	}
	s.started()
	if len(s.control("list", "", nil).Downloads) != 1 {
		t.Fatal("duplicate queue entries")
	}
	s.app.CancelDownloads("other", "a")
	s.app.CancelDownloads("writer", "b")
	s.src.finish <- nil
	s.state(first, "done")
}
