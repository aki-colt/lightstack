// Command server runs without a window or a desktop runtime.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"log"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/aki-colt/lightstack/internal/app"
	"github.com/aki-colt/lightstack/internal/extensions"
	"github.com/aki-colt/lightstack/internal/mount"
	"github.com/aki-colt/lightstack/internal/paths"
	"github.com/aki-colt/lightstack/internal/transport"
)

func main() {
	if len(os.Args) == 2 && os.Args[1] == "-extension-worker" {
		os.Exit(extensions.Worker(os.Stdin, os.Stdout))
	}
	dir := flag.String("media", "", "read-only media directory")
	base := flag.String("base-path", "/", "public mount path, preserved by any reverse proxy")
	bind := flag.String("listen", "127.0.0.1:8174", "listen address")
	driver := flag.String("db", "sqlite", "sqlite, postgres or mariadb")
	path := flag.String("state", "lightstack.db", "SQLite file outside media")
	ext := flag.String("extensions", "", "administrator-managed collection package")
	cert := flag.String("cert", "", "TLS certificate")
	key := flag.String("key", "", "TLS private key")
	flag.Parse()
	if _, err := mount.Path(*base); err != nil {
		log.Fatal(err)
	}
	host, _, err := net.SplitHostPort(*bind)
	if err != nil || (*cert == "") != (*key == "") || *cert == "" && !net.ParseIP(host).IsLoopback() {
		log.Fatal("use TLS on non-loopback addresses")
	}
	var accounts map[string]string
	if json.Unmarshal([]byte(os.Getenv("LIGHTSTACK_ACCOUNTS")), &accounts) != nil || len(accounts) == 0 {
		log.Fatal("set LIGHTSTACK_ACCOUNTS")
	}
	for id, secret := range accounts {
		if len(id) == 0 || len(id) > 64 || len(secret) < 16 {
			log.Fatal("invalid account configuration")
		}
	}
	os.Unsetenv("LIGHTSTACK_ACCOUNTS")
	if *dir == "" {
		log.Fatal("set -media")
	}
	dsn := *path
	if *driver != "sqlite" {
		dsn = os.Getenv("LIGHTSTACK_DSN")
		os.Unsetenv("LIGHTSTACK_DSN")
	}
	var private []string
	if *cert != "" {
		for _, name := range []*string{cert, key} {
			*name, err = paths.Private(*dir, *name)
			if err != nil {
				log.Fatal(paths.ErrPrivate)
			}
			private = append(private, *name)
		}
	}
	ctx := context.Background()
	a, err := app.Open(ctx, *dir, *driver, dsn, private...)
	if errors.Is(err, paths.ErrPrivate) {
		log.Fatal(paths.ErrPrivate)
	}
	if err != nil {
		log.Fatal("cannot open library or configured database")
	}
	defer a.Close()
	if *ext != "" {
		go func() {
			if a.Extensions.Watch(ctx, *ext, time.Second, func(error) { log.Print("extension update rejected") }) != nil {
				log.Print("extension watcher stopped")
			}
		}()
	}
	exe, err := os.Executable()
	if err != nil {
		log.Fatal("missing executable path")
	}
	handler, err := transport.Mount(*base, a, filepath.Join(filepath.Dir(exe), "web"), accounts)
	if err != nil {
		log.Fatal(err)
	}
	srv := http.Server{Addr: *bind, ReadHeaderTimeout: 5 * time.Second, IdleTimeout: 60 * time.Second, Handler: handler}
	if *cert != "" {
		log.Fatal(srv.ListenAndServeTLS(*cert, *key))
	}
	log.Fatal(srv.ListenAndServe())
}
