package main

import (
	"context"
	"crypto/rand"
	"io"
	"os"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/aki-colt/lightstack/internal/app"
	"github.com/aki-colt/lightstack/internal/client"
	"github.com/aki-colt/lightstack/internal/sources"
	"github.com/aki-colt/lightstack/internal/wire"
)

type session struct {
	call   func(context.Context, wire.Command) (wire.Reply, error)
	upload func(context.Context, wire.Upload, func() (string, io.Reader, error)) (wire.Reply, error)
}

func password(in io.Reader) (string, error) {
	if f, ok := in.(*os.File); ok {
		st, err := f.Stat()
		if err != nil || st.Mode()&os.ModeCharDevice != 0 {
			return "", usage
		}
	}
	b, e := io.ReadAll(io.LimitReader(in, 8193))
	s := strings.TrimSuffix(strings.TrimSuffix(string(b), "\n"), "\r")
	if e != nil || len(b) > 8192 || s == "" || !utf8.ValidString(s) || strings.ContainsAny(s, "\x00\r\n") {
		return "", usage
	}
	return s, nil
}
func (o options) execute(ctx context.Context, args []string, in io.Reader) (any, error) {
	q, err := parse(args, o.yes)
	if err != nil {
		return nil, err
	}
	if o.shelf != "" && !strings.HasPrefix(q.name, "collections.") {
		return nil, usage
	}
	if o.server == "" {
		if o.media == "" || o.state == "" || o.state == ":memory:" || o.account != "" || o.instance != "" || o.stdin || o.shelf != "" {
			return nil, usage
		}
		return o.local(ctx, q)
	}
	if o.media != "" || o.state != "" || len(o.trees)+len(o.targets)+len(o.sources) > 0 {
		return nil, usage
	}
	if _, err := client.Connect(o.server); err != nil {
		return nil, usage
	}
	if q.name != "health" && (!o.stdin || o.account == "") {
		return nil, usage
	}
	r, err := client.Inspect(ctx, o.server)
	if err != nil || o.instance != "" && r.InstanceID() != o.instance {
		return nil, offline
	}
	if q.name == "health" {
		return map[string]any{"instance": r.InstanceID(), "protocol": wire.Protocol}, nil
	}
	key, err := password(in)
	if err != nil {
		return nil, err
	}
	if err = r.Login(ctx, wire.Login{Account: o.account, Key: key}); err != nil {
		return nil, err
	}
	defer func() {
		closeCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = r.Logout(closeCtx)
	}()
	switch q.name {
	case "auth.check":
		return map[string]string{"account": o.account, "instance": r.InstanceID()}, nil
	case "devices.list", "devices.revoke":
		var reply wire.Reply
		if q.name == "devices.list" {
			reply, err = r.Devices(ctx)
		} else {
			reply, err = r.Revoke(ctx, q.args[0])
		}
		return reply.Devices, err
	}
	return q.perform(ctx, session{call: r.Run, upload: r.Upload}, o.shelf)
}
func (o options) local(ctx context.Context, q request) (any, error) {
	if strings.HasPrefix(q.name, "devices.") || strings.HasPrefix(q.name, "family.") || strings.HasPrefix(q.name, "downloads.") || q.name == "auth.check" || q.name == "sources.save" {
		return nil, usage
	}
	a, err := app.OpenExclusive(ctx, o.media, "sqlite", o.state)
	if err != nil {
		return nil, offline
	}
	defer a.Close()
	const user = "本机"
	if len(o.targets) == 0 {
		o.targets = []string{"本机资料库=."}
	}
	if a.ConfigureImports(o.targets, []string{user}) != nil || a.ConfigureFolders(ctx, o.trees, []string{user}) != nil {
		return nil, usage
	}
	if len(o.sources) > 0 && a.ConfigureSources(o.sources, sources.New()) != nil {
		return nil, usage
	}
	if q.name == "health" {
		return map[string]string{"profile": "open"}, nil
	}
	id := rand.Text()
	return q.perform(ctx, session{
		call: func(ctx context.Context, c wire.Command) (wire.Reply, error) { return a.Run(ctx, user, id, c) },
		upload: func(ctx context.Context, m wire.Upload, next func() (string, io.Reader, error)) (wire.Reply, error) {
			item, e := a.Import(ctx, user, m, next)
			return wire.Reply{Imported: &item}, e
		},
	}, "")
}
