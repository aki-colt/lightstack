// Command server runs without a window or a desktop runtime.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log"
	"log/slog"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/aki-colt/lightstack/internal/accounts"
	"github.com/aki-colt/lightstack/internal/addons"
	"github.com/aki-colt/lightstack/internal/app"
	"github.com/aki-colt/lightstack/internal/extensions"
	"github.com/aki-colt/lightstack/internal/mount"
	"github.com/aki-colt/lightstack/internal/paths"
	"github.com/aki-colt/lightstack/internal/sources"
	"github.com/aki-colt/lightstack/internal/transport"
	"github.com/aki-colt/lightstack/internal/wire"
)

func main() {
	if len(os.Args) >= 2 && os.Args[1] == "create-account" {
		os.Exit(enroll(os.Args[2:]))
	}
	if len(os.Args) >= 2 && (os.Args[1] == "migrate" || os.Args[1] == "inventory") {
		os.Exit(offline(os.Args[1], os.Args[2:]))
	}
	if len(os.Args) == 2 && os.Args[1] == "-extension-worker" {
		os.Exit(extensions.Worker(os.Stdin, os.Stdout))
	}
	var targets, users, trees, managers []string
	flag.Func("scan-tree", "repeatable name=directory available in folder settings", func(v string) error { trees = append(trees, v); return nil })
	flag.Func("folder-manager", "repeatable account allowed to configure library folders", func(v string) error { managers = append(managers, v); return nil })
	var watched, watchStorage []string
	var initial []wire.ScanRoot
	grantTree := func(readOnly, background bool) func(string) error {
		return func(value string) error {
			name, dir, ok := strings.Cut(value, "=")
			if !ok || name == "" || dir == "" {
				return errors.New("expected alias=directory")
			}
			trees = append(trees, value)
			if readOnly {
				watched = append(watched, name)
			} else if background {
				watchStorage = append(watchStorage, name)
			}
			initial = append(initial, wire.ScanRoot{Path: name, Storage: !readOnly, Primary: !readOnly && len(initial) == len(watched)})
			return nil
		}
	}
	flag.Func("watch-tree", "repeatable read-only alias=directory, watched after initial selection", grantTree(true, true))
	flag.Func("storage-tree", "repeatable writable alias=directory, first is initial primary", grantTree(false, false))
	flag.Func("watch-storage", "repeatable writable alias=directory, indexed in the background", grantTree(false, true))
	var providers []string
	luaPoolSize := flag.Int("lua-vm-pool-size", sources.DefaultServerVMs, "maximum concurrent Lua VMs across all accounts and sources (1-16)")
	flag.Func("source", "repeatable approved catalog (openlibrary, crossref or artic)", func(id string) error { providers = append(providers, id); return nil })
	flag.Func("upload-to", "repeatable label=existing/relative/directory", func(v string) error { targets = append(targets, v); return nil })
	flag.Func("uploader", "repeatable account allowed to upload", func(v string) error { users = append(users, v); return nil })
	dir := flag.String("media", "", "media directory")
	base := flag.String("base-path", "/", "public mount path, preserved by any reverse proxy")
	bind := flag.String("listen", "127.0.0.1:8174", "listen address")
	driver := flag.String("db", "sqlite", "sqlite, postgres or mariadb")
	path := flag.String("state", "lightstack.db", "SQLite file outside media")
	ext := flag.String("extensions", "", "administrator-managed collection package")
	index := flag.String("addons", addons.Official, "on-demand theme index (empty disables online browsing)")
	mirror := flag.String("source-addons", "", "operator-managed local source package directory")
	var check string
	flag.Func("check-extensions", "validate an extension directory offline and exit", func(dir string) error {
		if dir == "" || check != "" {
			return errors.New("provide exactly one extension directory")
		}
		check = dir
		return nil
	})
	cert := flag.String("cert", "", "TLS certificate")
	key := flag.String("key", "", "TLS private key")
	scanInterval := flag.Duration("scan-interval", app.DefaultScanInterval, "fallback reconciliation interval for watched folders (e.g. 10m, 1h)")
	flag.Parse()
	if *luaPoolSize < 1 || *luaPoolSize > sources.MaxVMs {
		fmt.Fprintln(os.Stderr, "-lua-vm-pool-size must be between 1 and 16")
		os.Exit(2)
	}
	if *scanInterval < time.Second || *scanInterval%time.Second != 0 {
		fmt.Fprintln(os.Stderr, "-scan-interval requires a positive whole number of seconds")
		os.Exit(2)
	}
	if flag.NArg() != 0 || check != "" && flag.NFlag() != 1 {
		fmt.Fprintln(os.Stderr, "usage: server [service options] or server -check-extensions <dir>")
		os.Exit(2)
	}
	if check != "" {
		report, err := extensions.ValidateDirectory(check)
		if err != nil {
			fmt.Fprintln(os.Stderr, "Extension validation failed:", err)
			os.Exit(1)
		}
		fmt.Print(report)
		return
	}
	if *ext != "" {
		if err := extensions.CheckDirectory(*ext); err != nil {
			log.Fatal(err)
		}
	}
	if _, err := mount.Path(*base); err != nil {
		log.Fatal(err)
	}
	host, _, err := net.SplitHostPort(*bind)
	if err != nil || (*cert == "") != (*key == "") || *cert == "" && !net.ParseIP(host).IsLoopback() {
		log.Fatal("use TLS on non-loopback addresses")
	}
	raw := []byte(os.Getenv("LIGHTSTACK_ACCOUNTS"))
	os.Unsetenv("LIGHTSTACK_ACCOUNTS")
	if len(raw) == 0 {
		log.Fatal("set LIGHTSTACK_ACCOUNTS")
	}
	usersByName, err := accounts.Parse(raw)
	clear(raw)
	if err != nil {
		log.Fatal(err)
	}
	if *dir == "" {
		log.Fatal("set -media")
	}
	if sources.CheckMirror(*dir, *mirror, providers) != nil {
		log.Fatal("source add-ons need an approved source and a private directory outside media")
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
	for _, u := range users {
		if _, ok := usersByName[u]; !ok {
			log.Fatal("unknown uploader")
		}
	}
	for _, m := range managers {
		if _, ok := usersByName[m]; !ok {
			log.Fatal("unknown folder manager")
		}
	}
	if (len(trees) == 0) != (len(managers) == 0) {
		log.Fatal("pair folder grants with -folder-manager")
	}
	if len(users) == 0 && len(targets) > 0 || len(users) > 0 && len(trees)+len(targets) == 0 || len(trees)+len(targets) > 0 && *driver == "sqlite" && dsn == ":memory:" {
		log.Fatal("uploads require persistent state, a target and an uploader")
	}
	ctx := context.Background()
	a, err := app.OpenExclusive(ctx, *dir, *driver, dsn, private...)
	if errors.Is(err, paths.ErrPrivate) {
		log.Fatal(paths.ErrPrivate)
	}
	if err != nil {
		log.Fatal("cannot open library or configured database")
	}
	defer a.Close()
	if *index != "" {
		a.Addons, err = addons.New(*index)
		if err != nil {
			log.Fatal("invalid add-on catalog URL")
		}
	}
	if a.ConfigureImports(targets, users) != nil {
		log.Fatal("check -uploader and -upload-to")
	}
	if err := a.ConfigureManaged(ctx, app.FolderGrants{ScanLogger: slog.New(slog.NewJSONHandler(os.Stderr, nil)), Trees: trees, Managers: managers, Excluded: []string{*ext, *mirror}, ReadOnly: watched, WatchStorage: watchStorage, Initial: initial, WatchPrefix: "nas-", ScanInterval: *scanInterval}); err != nil {
		log.Fatal("check folder grants and -folder-manager")
	}
	if len(providers) > 0 {
		host, err := sources.NewServer(*luaPoolSize)
		if err != nil || a.ConfigureSources(providers, host) != nil {
			log.Fatal("unknown or duplicate source")
		}
		if *mirror != "" && host.StartMirror(ctx, *mirror, providers, func(error) { log.Print("source package update rejected") }) != nil {
			log.Fatal("invalid source package directory")
		}
	}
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
	handler, err := transport.MountAccounts(*base, a, filepath.Join(filepath.Dir(exe), "web"), usersByName)
	if err != nil {
		log.Fatal(err)
	}
	if len(watched)+len(watchStorage) > 0 {
		go func() {
			if e := a.WatchFolders(ctx, nil); e != nil {
				log.Print("automatic folder refresh stopped")
			}
		}()
	}
	srv := http.Server{Addr: *bind, ReadHeaderTimeout: 5 * time.Second, IdleTimeout: 60 * time.Second, Handler: handler}
	if *cert != "" {
		log.Fatal(srv.ListenAndServeTLS(*cert, *key))
	}
	log.Fatal(srv.ListenAndServe())
}
