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

	"github.com/aki-colt/lightstack/internal/addons"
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
		return r, errors.New(tr("editor.canTLoadOrSaveCheck"))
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
	remote := flag.String("server", "", "remote LightStack address")
	profile := flag.String("state", "", "local SQLite file outside media")
	ext := flag.String("extensions", "", "local extension directory")
	index := flag.String("addons", addons.Official, "theme index for a local library (empty disables online browsing)")
	mirror := flag.String("source-addons", "", "local source package directory outside media")
	flag.Parse()
	if *remote != "" {
		if len(trees) > 0 || len(providers) > 0 || len(targets) > 0 || *dir != "" || *profile != "" || *ext != "" || *index != addons.Official || *mirror != "" {
			log.Fatal("choose local or remote mode")
		}
		return desktop(nil, *remote)
	}
	lib, err := openLocalWithMirror(*dir, *profile, *ext, targets, trees, providers, *mirror)
	if err != nil {
		log.Fatal(err)
	}
	if *index != "" {
		catalog, err := addons.New(*index)
		if err != nil {
			lib.close()
			log.Fatal("invalid add-on catalog URL")
		}
		lib.api.(local).App.Addons = catalog
	}
	return desktop(lib, "")
}
func openLocal(dir, profile, ext string, targets, trees, providers []string) (*screen, error) {
	return openLocalWithMirror(dir, profile, ext, targets, trees, providers, "")
}
func openLocalWithMirror(dir, profile, ext string, targets, trees, providers []string, mirror string) (*screen, error) {
	if ext != "" {
		if err := extensions.CheckDirectory(ext); err != nil {
			return nil, err
		}
	}
	base, e := os.UserConfigDir()
	if e != nil {
		return nil, errors.New("no application directory")
	}
	base = filepath.Join(base, "Lightstack", "local")
	if profile == "" {
		if os.MkdirAll(base, 0700) != nil {
			return nil, errors.New("cannot create profile")
		}
		profile = filepath.Join(base, "state.db")
	}
	if dir == "" {
		dir = filepath.Join(base, "Media")
		if os.MkdirAll(dir, 0700) != nil {
			return nil, errors.New("cannot create media directory")
		}
	}
	if sources.CheckMirror(dir, mirror, providers) != nil {
		return nil, errors.New("source add-ons need an approved source and a private directory outside media")
	}
	a, e := app.OpenExclusive(context.Background(), dir, "sqlite", profile)
	if errors.Is(e, paths.ErrPrivate) {
		return nil, paths.ErrPrivate
	}
	if e != nil {
		return nil, errors.New("cannot open local library")
	}
	success := false
	defer func() {
		if !success {
			a.Close()
		}
	}()
	if profile == ":memory:" && len(targets)+len(trees) > 0 {
		return nil, errors.New("uploads require persistent state")
	}
	if len(targets) == 0 && profile != ":memory:" {
		targets = []string{"本机资料库=."}
	}
	if a.ConfigureImports(targets, []string{"本机"}) != nil {
		return nil, errors.New("invalid -upload-to directory")
	}
	if err := a.ConfigureFolders(context.Background(), trees, []string{"本机"}, ext, mirror); err != nil {
		return nil, errors.New("check -scan-tree")
	}
	watch, stop := context.WithCancel(context.Background())
	defer func() {
		if !success {
			stop()
		}
	}()
	if len(providers) > 0 {
		host := sources.New()
		if a.ConfigureSources(providers, host) != nil {
			host.Close()
			return nil, errors.New("unknown or duplicate source")
		}
		if mirror != "" && host.StartMirror(watch, mirror, providers, func(error) { log.Print("source package update rejected") }) != nil {
			return nil, errors.New("invalid source package directory")
		}
	}
	if ext != "" {
		go a.Extensions.Watch(watch, ext, time.Second, func(error) { log.Print("extension update rejected") })
	}
	identity, err := paths.State(dir, profile)
	if err != nil {
		return nil, errors.New("invalid local profile")
	}
	root, err := filepath.Abs(dir)
	if err != nil {
		return nil, errors.New("invalid local media directory")
	}
	root, err = filepath.EvalSymlinks(root)
	if err != nil {
		return nil, errors.New("unavailable local media directory")
	}
	success = true
	return &screen{api: local{a, rand.Text()}, instance: identity + "\x00" + root, close: func() { stop(); a.Close() }}, nil
}

// The platform decoder consumes a short-lived URL for exactly one version.
// No library APIs, paths or account credentials are exposed on this port.
func (s *screen) movie(id string) (*ui.VideoPlayer, func(), error) {
	l, e := net.Listen("tcp4", "127.0.0.1:0")
	if e != nil {
		return nil, nil, e
	}
	address := l.Addr().String()
	remote, api := s.remote, s.api
	path := "/" + rand.Text()
	view := ""
	if remote != nil {
		view = remote.ViewID()
	}
	srv := &http.Server{ReadHeaderTimeout: 4 * time.Second, IdleTimeout: 30 * time.Second}
	srv.Handler = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Host != address || r.URL.Path != path || r.Method != "GET" && r.Method != "HEAD" {
			w.WriteHeader(404)
			return
		}
		if remote == nil {
			transport.Stream(api.(local).App, id, w, r)
			return
		}
		if view == "" || remote.ViewID() != view {
			w.WriteHeader(401)
			return
		}
		req, err := http.NewRequestWithContext(r.Context(), r.Method, remote.Base+"stream/"+id+"?view="+view, nil)
		if err != nil {
			w.WriteHeader(502)
			return
		}
		if v := r.Header.Get("Range"); v != "" {
			req.Header.Set("Range", v)
		}
		res, err := remote.HTTP.Do(req)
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

func (*screen) videoOnly() bool { return false }

func syncDocumentLanguage(string) {}
