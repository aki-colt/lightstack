//go:build !js

package client

import (
	"context"
	"encoding/json"
	"io"
	"mime/multipart"
	"net/http"

	"github.com/aki-colt/lightstack/internal/wire"
)

// Upload streams the file parts without buffering an entire movie in memory.
func (r *Remote) Upload(ctx context.Context, m wire.Upload, next func() (string, io.Reader, error)) (wire.Reply, error) {
	view := r.ViewID()
	if view == "" {
		return wire.Reply{}, ErrLogin
	}
	reader, writer := io.Pipe()
	body := multipart.NewWriter(writer)
	req, e := http.NewRequestWithContext(ctx, "POST", r.Base+"upload", reader)
	if e != nil {
		return UploadReply(0, nil)
	}
	req.Header.Set("X-Lightstack", "1")
	req.Header.Set("X-Lightstack-View", view)
	req.Header.Set("Content-Type", body.FormDataContentType())
	done := make(chan struct{})
	go func() {
		defer close(done)
		writer.CloseWithError(writeUpload(body, m, next))
	}()
	defer func() { reader.Close(); <-done }()
	res, e := r.HTTP.Do(req)
	if e != nil {
		return UploadReply(0, nil)
	}
	defer res.Body.Close()
	data, _ := io.ReadAll(io.LimitReader(res.Body, 64<<10))
	if r.ViewID() != view {
		return wire.Reply{}, ErrStale
	}
	return UploadReply(res.StatusCode, data)
}
func writeUpload(w *multipart.Writer, m wire.Upload, next func() (string, io.Reader, error)) error {
	meta, e := json.Marshal(m)
	if e != nil {
		return e
	}
	if e = w.WriteField("manifest", string(meta)); e != nil {
		return e
	}
	for range m.Count {
		name, r, e := next()
		if e != nil {
			return e
		}
		part, e := w.CreateFormFile("file", name)
		if e != nil {
			return e
		}
		if _, e = io.Copy(part, r); e != nil {
			return e
		}
	}
	return w.Close()
}
