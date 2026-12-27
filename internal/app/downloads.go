package app

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"errors"
	"slices"
	"strings"
	"sync"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/aki-colt/lightstack/internal/store"
	"github.com/aki-colt/lightstack/internal/wire"
)

const (
	maxAccountDownloads = 32
	maxDownloads        = 256
)

// Keep only the immutable selection and import fields. The display label is
// independent of both the operation identity and the published metadata.
type artworkRequest struct {
	query, image, destination, revision, folder, collectionID, operation string
	page, index                                                          int
}

func (r artworkRequest) command() wire.Command {
	return wire.Command{Op: "artwork.import", Sources: []string{"artic"}, Query: r.query,
		Page: r.page, HitIndex: r.index, ImageID: r.image, Destination: r.destination,
		FolderRevision: r.revision, Folder: r.folder, CollectionID: r.collectionID, Operation: r.operation}
}

type download struct {
	view          wire.Download
	account, user string
	session       [32]byte
	request       artworkRequest
	order         uint64
	stop          context.CancelFunc
}

type downloadQueue struct {
	mu              sync.Mutex
	jobs            []*download
	sequence        uint64
	running, closed bool
	worker          sync.WaitGroup
}

func (a *App) downloadsVisible(user string, r wire.Reply) bool {
	if len(r.Destinations) > 0 && a.catalog != nil {
		if _, ok := a.catalog.service.(artworkSource); ok && slices.ContainsFunc(r.Providers, func(p wire.Provider) bool { return p.ID == "artic" }) {
			return true
		}
	}
	q := &a.downloads
	q.mu.Lock()
	defer q.mu.Unlock()
	return slices.ContainsFunc(q.jobs, func(j *download) bool { return j.user == user })
}

func (a *App) downloadCommand(ctx context.Context, account, user, session string, c wire.Command) (wire.Reply, error) {
	var r wire.Reply
	if c.Op == "downloads.add" {
		if len(c.Sources) != 1 || c.Sources[0] != "artic" || len(c.FolderRevision) > 128 {
			return r, store.ErrInvalid
		}
		req := artworkRequest{
			query: strings.TrimSpace(c.Query), page: c.Page, index: c.HitIndex, image: c.ImageID,
			destination: c.Destination, revision: c.FolderRevision, folder: strings.TrimSpace(c.Folder), collectionID: c.CollectionID, operation: c.Operation,
		}
		title := strings.TrimSpace(c.JobTitle)
		if title == "" || len(title) > 512 || !utf8.ValidString(title) || strings.IndexFunc(title, unicode.IsControl) >= 0 {
			title = req.query
		}
		return a.enqueue(ctx, account, user, session, req, title, "")
	}
	q := &a.downloads
	q.mu.Lock()
	if c.Op == "downloads.retry" {
		j := q.find(user, c.Item)
		q.mu.Unlock()
		if j == nil {
			return r, store.ErrInvalid
		}
		return a.enqueue(ctx, account, user, session, j.request, "", c.Item)
	}
	defer q.mu.Unlock()
	if c.Op == "downloads.list" {
		for _, j := range slices.Backward(q.jobs) {
			if j.user == user {
				r.Downloads = append(r.Downloads, j.view)
			}
		}
		return r, nil
	}
	j := q.find(user, c.Item)
	if j == nil {
		return r, store.ErrInvalid
	}
	active := j.view.Status == "queued" || j.view.Status == "running"
	switch {
	case c.Op == "downloads.cancel" && active:
		j.cancel()
	case c.Op == "downloads.clear" && !active:
		q.jobs = slices.DeleteFunc(q.jobs, func(x *download) bool { return x == j })
	default:
		return r, store.ErrConflict
	}
	return r, nil
}

func (q *downloadQueue) find(user, id string) *download {
	for _, j := range q.jobs {
		if j.user == user && j.view.ID == id {
			return j
		}
	}
	return nil
}

// Serialize admission with source revocation. No worker holds the queue lock
// during a catalog call or database operation.
func (a *App) enqueue(ctx context.Context, account, user, session string, req artworkRequest, title, retry string) (wire.Reply, error) {
	var r wire.Reply
	if a.catalog == nil || !validSearch(req.query, req.page) {
		return r, store.ErrInvalid
	}
	if _, _, err := a.prepareArtwork(account, req.command()); err != nil {
		return r, err
	}
	a.catalog.mu.Lock()
	defer a.catalog.mu.Unlock()
	var view wire.Reply
	if err := a.providers(ctx, user, &view); err != nil {
		return r, err
	}
	if !slices.ContainsFunc(view.Providers, func(p wire.Provider) bool { return p.ID == "artic" && p.Enabled }) {
		return r, store.ErrInvalid
	}

	q := &a.downloads
	q.mu.Lock()
	defer q.mu.Unlock()
	if q.closed || ctx.Err() != nil {
		return r, store.ErrConflict
	}
	var j *download
	if retry != "" {
		j = q.find(user, retry)
		if j == nil || j.view.Status != "failed" && j.view.Status != "canceled" {
			return r, store.ErrConflict
		}
	} else {
		count := 0
		for _, old := range q.jobs {
			if old.user != user {
				continue
			}
			count++
			if old.request.operation == req.operation {
				if old.request != req {
					return r, store.ErrConflict
				}
				snapshot := old.view
				r.Job = &snapshot
				return r, nil
			}
		}
		if count >= maxAccountDownloads || len(q.jobs) >= maxDownloads {
			return r, ErrBusy
		}
		j = &download{account: account, user: user, request: req, view: wire.Download{ID: rand.Text(), Title: title, Destination: req.destination, Created: time.Now().Unix()}}
		q.jobs = append(q.jobs, j)
	}
	q.sequence++
	j.order = q.sequence
	j.session = sha256.Sum256([]byte(session))
	j.view.Status, j.view.Message = "queued", ""
	snapshot := j.view
	r.Job = &snapshot
	if !q.running {
		q.running = true
		q.worker.Go(a.runDownloads)
	}
	return r, nil
}

func (q *downloadQueue) next() (*download, context.Context) {
	q.mu.Lock()
	defer q.mu.Unlock()
	var first *download
	for _, j := range q.jobs {
		if j.view.Status == "queued" && (first == nil || j.order < first.order) {
			first = j
		}
	}
	if first == nil || q.closed {
		q.running = false
		return nil, nil
	}
	ctx, stop := context.WithTimeout(context.Background(), time.Minute)
	first.stop = stop
	first.view.Status = "running"
	return first, ctx
}

func (a *App) runDownloads() {
	q := &a.downloads
	for {
		j, ctx := q.next()
		if j == nil {
			return
		}
		result, err := a.catalogCommand(ctx, j.account, j.user, j.request.command())
		q.mu.Lock()
		switch {
		case err == nil && result.Imported != nil:
			// A confirmed commit wins a late cancellation.
			j.view.Status, j.view.Item = "done", result.Imported.ID
		case errors.Is(ctx.Err(), context.Canceled):
			j.view.Status = "canceled"
		default:
			j.view.Status = "failed"
			j.view.Message = "下载失败，请检查来源、搜索结果和保存位置。"
			if errors.Is(err, ErrBusy) {
				j.view.Message = "正在入库其他文件，请稍后重试。"
			}
		}
		j.stop()
		j.stop = nil
		q.mu.Unlock()
	}
}

func (j *download) cancel() {
	if j.view.Status == "queued" {
		j.view.Status = "canceled"
	}
	if j.stop != nil {
		j.stop()
	}
}

// CancelDownloads is called when a specific authenticated session retires.
func (a *App) CancelDownloads(account, session string) {
	if account != "" && session != "" {
		a.downloads.cancel(a.principal(account), session)
	}
}

func (q *downloadQueue) cancel(user, session string) {
	peer := sha256.Sum256([]byte(session))
	q.mu.Lock()
	defer q.mu.Unlock()
	for _, j := range q.jobs {
		if j.user == user && (session == "" || j.session == peer) {
			j.cancel()
		}
	}
}

func (q *downloadQueue) close() {
	q.mu.Lock()
	q.closed = true
	for _, j := range q.jobs {
		j.cancel()
	}
	q.mu.Unlock()
	q.worker.Wait()
}
