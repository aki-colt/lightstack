// Command lightstack controls a local media profile or authenticated HTTP library.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"slices"
	"time"

	"github.com/aki-colt/lightstack/internal/client"
	"github.com/aki-colt/lightstack/internal/store"
	"github.com/aki-colt/lightstack/internal/wire"
)

var version = "dev"
var usage = errors.New("invalid arguments or missing confirmation")
var denied = errors.New("authentication failed")
var offline = errors.New("connection or profile unavailable")

type options struct {
	server, account, instance, media, state, shelf string
	json, yes, stdin                               bool
	trees, targets, sources                        []string
}
type response struct {
	Schema int    `json:"schema"`
	OK     bool   `json:"ok"`
	Code   int    `json:"code"`
	Data   any    `json:"data,omitempty"`
	Error  string `json:"error,omitempty"`
}

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	code := run(ctx, os.Args[1:], os.Stdin, os.Stdout, os.Stderr)
	stop()
	os.Exit(code)
}
func run(ctx context.Context, args []string, in io.Reader, out, errout io.Writer) int {
	o := options{server: os.Getenv("LIGHTSTACK_SERVER"), account: os.Getenv("LIGHTSTACK_ACCOUNT"), instance: os.Getenv("LIGHTSTACK_INSTANCE")}
	f := flag.NewFlagSet("lightstack", flag.ContinueOnError)
	f.SetOutput(io.Discard)
	f.StringVar(&o.server, "server", o.server, "HTTPS server or loopback URL")
	f.StringVar(&o.account, "account", o.account, "remote account")
	f.StringVar(&o.instance, "instance", o.instance, "expected instance ID")
	f.StringVar(&o.media, "media", "", "offline media directory")
	f.StringVar(&o.state, "state", "", "offline SQLite profile")
	f.StringVar(&o.shelf, "shelf", "", "family member's collections")
	f.BoolVar(&o.stdin, "password-stdin", false, "read password from pipe")
	f.BoolVar(&o.json, "json", false, "JSON v1")
	f.BoolVar(&o.yes, "yes", false, "confirm sensitive operation")
	var showVersion bool
	f.BoolVar(&showVersion, "version", false, "version")
	repeat := func(dst *[]string) func(string) error {
		return func(s string) error { *dst = append(*dst, s); return nil }
	}
	f.Func("scan-tree", "offline mount", repeat(&o.trees))
	f.Func("upload-to", "offline target", repeat(&o.targets))
	f.Func("source", "offline catalog", repeat(&o.sources))
	err := f.Parse(args)
	var data any
	switch {
	case errors.Is(err, flag.ErrHelp) || err == nil && !showVersion && (f.NArg() == 0 || f.Arg(0) == "help" || slices.Contains(f.Args(), "--help")):
		if !o.json {
			fmt.Fprint(out, help())
			return 0
		}
		data = help()
		err = nil
	case err != nil || showVersion && f.NArg() > 0:
		err = usage
	case showVersion || slices.Equal(f.Args(), []string{"version"}):
		data = map[string]any{"version": version, "protocol": wire.Protocol}
	default:
		ctx, cancel := context.WithTimeout(ctx, 30*time.Minute)
		defer cancel()
		data, err = o.execute(ctx, f.Args(), in)
	}
	r := response{Schema: 1, OK: err == nil, Data: data}
	if err != nil {
		r.Data = nil
		switch {
		case errors.Is(err, usage):
			r.Code = 2
			r.Error = "Invalid arguments or missing --yes. Run lightstack --help."
		case errors.Is(err, denied) || errors.Is(err, client.ErrLogin):
			r.Code = 3
			r.Error = "Authentication failed."
		case errors.Is(err, client.ErrConflict) || errors.Is(err, store.ErrConflict) || errors.Is(err, client.ErrStale):
			r.Code = 4
			r.Error = "Conflict. Refresh before retrying."
		case errors.Is(err, offline) || errors.Is(err, client.ErrInstance):
			r.Code = 5
			r.Error = "Check instance, address, or local profile ownership."
		default:
			r.Code = 1
			r.Error = "Action failed or not permitted. Check state before retrying."
		}
		if !o.json {
			fmt.Fprintln(errout, r.Error)
			return r.Code
		}
	}
	enc := json.NewEncoder(out)
	if !o.json {
		enc.SetIndent("", "  ")
	}
	if enc.Encode(r) != nil {
		return 1
	}
	return r.Code
}
