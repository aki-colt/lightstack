//go:build !js

package main

import (
	"context"
	"crypto/rand"
	"errors"
	"flag"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/aki-colt/lightstack/internal/app"
	"github.com/aki-colt/lightstack/internal/client"
	"github.com/aki-colt/lightstack/internal/extensions"
	"github.com/aki-colt/lightstack/internal/paths"
	"github.com/aki-colt/lightstack/internal/sources"
	"github.com/aki-colt/lightstack/internal/store"
	"github.com/aki-colt/lightstack/internal/transport"
	"github.com/aki-colt/lightstack/internal/wire"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/video"
)

type local struct {
	*app.App
	session string
}

func (s *screen) watchSessions() {}

func (l local) Run(ctx context.Context, c wire.Command) (wire.Reply, error) {
	r, e := l.App.Run(ctx, "本机", l.session, c)
	if e != nil && (c.Op == "bookmark.put" || c.Op == "bookmark.delete" || c.Op == "bookmark.resolve") {
		return r, client.BookmarkError(errors.Is(e, store.ErrConflict))
	}
	if errors.Is(e, store.ErrConflict) {
		return r, client.ErrConflict
	}
	if e != nil {
		return r, errors.New("无法读取或保存，请检查文件是否已变化")
	}
	return r, nil
}
func setup() *screen {
	if len(os.Args) == 2 && os.Args[1] == "-extension-worker" {
		os.Exit(extensions.Worker(os.Stdin, os.Stdout))
	}
	var targets, trees []string
	flag.Func("scan-tree", "repeatable name=directory available in folder settings", func(v string) error { trees = append(trees, v); return nil })
	var providers []string
	flag.Func("source", "repeatable approved catalog (openlibrary, crossref or artic)", func(id string) error { providers = append(providers, id); return nil })
	flag.Func("upload-to", "repeatable label=existing/relative/directory", func(v string) error { targets = append(targets, v); return nil })
	dir := flag.String("media", "", "local media folder")
	remote := flag.String("server", "", "remote Lightstack address")
	profile := flag.String("state", "", "local SQLite file outside media")
	ext := flag.String("extensions", "", "local extension directory")
	flag.Parse()
	if *remote != "" {
		if len(trees) > 0 || len(providers) > 0 || len(targets) > 0 || *dir != "" || *profile != "" || *ext != "" {
			log.Fatal("choose local or remote mode")
		}
		r, e := client.Connect(*remote)
		if e != nil {
			log.Fatal(e)
		}
		r.EnableDeviceStorage()
		return &screen{api: r, remote: r, instance: r.Base}
	}
	base, e := os.UserConfigDir()
	if e != nil {
		log.Fatal("no application directory")
	}
	base = filepath.Join(base, "Lightstack", "local")
	if *profile == "" {
		if os.MkdirAll(base, 0700) != nil {
			log.Fatal("cannot create profile")
		}
		*profile = filepath.Join(base, "state.db")
	}
	if *dir == "" {
		*dir = filepath.Join(base, "Media")
		if os.MkdirAll(*dir, 0700) != nil {
			log.Fatal("cannot create media directory")
		}
	}
	a, e := app.Open(context.Background(), *dir, "sqlite", *profile)
	if errors.Is(e, paths.ErrPrivate) {
		log.Fatal(paths.ErrPrivate)
	}
	if e != nil {
		log.Fatal("cannot open local library")
	}
	if *profile == ":memory:" && len(targets)+len(trees) > 0 {
		log.Fatal("uploads require persistent state")
	}
	if len(targets) == 0 && *profile != ":memory:" {
		targets = []string{"本机资料库=."}
	}
	if a.ConfigureImports(targets, []string{"本机"}) != nil {
		log.Fatal("invalid -upload-to directory")
	}
	if err := a.ConfigureFolders(context.Background(), trees, []string{"本机"}, *ext); err != nil {
		log.Fatal("check -scan-tree")
	}
	if len(providers) > 0 && a.ConfigureSources(providers, sources.New()) != nil {
		log.Fatal("unknown or duplicate source")
	}
	if *ext != "" {
		go a.Extensions.Watch(context.Background(), *ext, time.Second, func(error) { log.Print("extension update rejected") })
	}
	identity, err := paths.State(*dir, *profile)
	if err != nil {
		log.Fatal("invalid local profile")
	}
	root, err := filepath.Abs(*dir)
	if err != nil {
		log.Fatal("invalid local media directory")
	}
	root, err = filepath.EvalSymlinks(root)
	if err != nil {
		log.Fatal("unavailable local media directory")
	}
	return &screen{api: local{a, rand.Text()}, instance: identity + "\x00" + root, close: func() { a.Close() }}
}

// The platform decoder consumes a short-lived URL for exactly one version.
// No library APIs, paths or account credentials are exposed on this port.
func (s *screen) movie(id string) (*ui.VideoPlayer, func(), error) {
	l, e := net.Listen("tcp4", "127.0.0.1:0")
	if e != nil {
		return nil, nil, e
	}
	address := l.Addr().String()
	path := "/" + rand.Text() + ".mp4"
	view := ""
	if s.remote != nil {
		view = s.remote.ViewID()
	}
	srv := &http.Server{ReadHeaderTimeout: 4 * time.Second, IdleTimeout: 30 * time.Second}
	srv.Handler = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Host != address || r.URL.Path != path || r.Method != "GET" && r.Method != "HEAD" {
			w.WriteHeader(404)
			return
		}
		if s.remote == nil {
			transport.Stream(s.api.(local).App, id, w, r)
			return
		}
		if view == "" || s.remote.ViewID() != view {
			w.WriteHeader(401)
			return
		}
		req, err := http.NewRequestWithContext(r.Context(), r.Method, s.remote.Base+"stream/"+id+"?view="+view, nil)
		if err != nil {
			w.WriteHeader(502)
			return
		}
		if v := r.Header.Get("Range"); v != "" {
			req.Header.Set("Range", v)
		}
		res, err := s.remote.HTTP.Do(req)
		if err != nil {
			w.WriteHeader(502)
			return
		}
		defer res.Body.Close()
		for _, k := range []string{"Content-Type", "Content-Length", "Content-Range", "Accept-Ranges", "ETag"} {
			if v := res.Header.Get(k); v != "" {
				w.Header().Set(k, v)
			}
		}
		w.WriteHeader(res.StatusCode)
		io.Copy(w, res.Body)
	})
	go srv.Serve(l)
	stop := func() { srv.Close() }
	p, e := video.OpenURL(fmt.Sprintf("http://%s%s", address, path))
	if e != nil {
		stop()
	}
	return p, stop, e
}
