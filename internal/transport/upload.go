package transport

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"mime"
	"net/http"
	"time"
	"unicode/utf8"

	"github.com/aki-colt/lightstack/internal/app"
	"github.com/aki-colt/lightstack/internal/store"
	"github.com/aki-colt/lightstack/internal/wire"
)

func (h *api) upload(s session, w http.ResponseWriter, r *http.Request) {
	if !h.a.CanUpload(s.user) {
		w.WriteHeader(403)
		return
	}
	// A revoked session must interrupt slow body reads as well as publication.
	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Minute)
	defer cancel()
	defer context.AfterFunc(s.ctx, cancel)()
	control := http.NewResponseController(w)
	stopped := make(chan struct{})
	stop := context.AfterFunc(ctx, func() { control.SetReadDeadline(time.Now()); close(stopped) })
	defer func() {
		if !stop() {
			<-stopped
		}
		control.SetReadDeadline(time.Time{})
	}()
	r.Body = http.MaxBytesReader(w, r.Body, app.MaxBody)
	form, e := r.MultipartReader()
	if e != nil {
		w.WriteHeader(400)
		return
	}
	field, e := form.NextRawPart()
	if e != nil || field.FormName() != "manifest" || field.FileName() != "" {
		w.WriteHeader(400)
		return
	}
	const maxManifest = 48 << 10
	data, e := io.ReadAll(io.LimitReader(field, maxManifest+1))
	if e != nil || len(data) > maxManifest || !utf8.Valid(data) {
		w.WriteHeader(400)
		return
	}
	d := json.NewDecoder(bytes.NewReader(data))
	d.DisallowUnknownFields()
	var m wire.Upload
	if d.Decode(&m) != nil || d.Decode(&struct{}{}) != io.EOF {
		w.WriteHeader(400)
		return
	}
	next := func() (string, io.Reader, error) {
		part, err := form.NextRawPart()
		if err == io.EOF {
			return "", nil, io.EOF
		}
		if err != nil || part.FormName() != "file" || part.Header.Get("Content-Transfer-Encoding") != "" {
			return "", nil, store.ErrInvalid
		}
		// Part.FileName strips directory components. Inspect the original field.
		_, params, err := mime.ParseMediaType(part.Header.Get("Content-Disposition"))
		if err != nil || params["filename"] == "" {
			return "", nil, store.ErrInvalid
		}
		return params["filename"], part, nil
	}
	if s.ctx.Err() != nil {
		w.WriteHeader(401)
		return
	}
	item, e := h.a.Import(ctx, s.user, m, next)
	var oversized *http.MaxBytesError
	switch {
	case s.ctx.Err() != nil:
		w.WriteHeader(401)
	case e == nil:
		respond(w, wire.Reply{Imported: &item, Account: s.user, ViewID: s.view})
	case errors.Is(e, app.ErrBusy):
		w.WriteHeader(429)
	case errors.Is(e, store.ErrInvalid), errors.Is(e, io.ErrUnexpectedEOF):
		w.WriteHeader(400)
	case errors.As(e, &oversized):
		w.WriteHeader(413)
	case errors.Is(e, store.ErrConflict):
		w.WriteHeader(409)
	default:
		w.WriteHeader(503)
	}
}
