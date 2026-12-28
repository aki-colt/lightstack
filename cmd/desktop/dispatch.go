package main

import (
	"context"
	"errors"
	"strings"

	"github.com/aki-colt/lightstack/internal/client"
	"github.com/aki-colt/lightstack/internal/wire"
)

// Keep all view transitions on the UI thread, including error handling.
func (x *screen) async(work func() (wire.Reply, error), done func(wire.Reply)) {
	x.withFeedback(work, done, nil)
}
func (x *screen) withFeedback(work func() (wire.Reply, error), done func(wire.Reply), failed func(error)) {
	if x.busy {
		return
	}
	x.busy = true
	generation := x.generation
	go func() {
		r, e := work()
		x.context.Post(func() {
			if x.generation != generation {
				return
			}
			x.busy = false
			if e != nil {
				if errors.Is(e, client.ErrLogin) || errors.Is(e, client.ErrStale) || errors.Is(e, client.ErrLogoutUnconfirmed) {
					x.signedOut()
					if errors.Is(e, client.ErrLogoutUnconfirmed) && x.remote.StorageWarning() {
						x.notice.Set(tr("account.signedOutLocallyCredentialDeletionAnd"))
						return
					}
				} else if failed != nil {
					failed(e)
					return
				} else if x.page.Peek() == "loading" {
					x.page.Set("error")
				}
				x.notice.Set(e.Error())
				return
			}
			x.notice.Set("")
			done(r)
		})
	}()
}
func (x *screen) send(c wire.Command, done func(wire.Reply)) {
	x.async(x.command(c), done)
}

// Capture session state on the UI thread before dispatching work.
func (x *screen) command(c wire.Command) func() (wire.Reply, error) {
	api := x.api
	switch c.Op {
	case "add", "preview", "unlink", "collections.edit":
		c.Shelf = x.data.Shelf
	}
	return func() (wire.Reply, error) {
		result, err := api.Run(context.Background(), c)
		if err != nil && c.Op == "library" && c.Shelf != "" && !errors.Is(err, client.ErrLogin) && !errors.Is(err, client.ErrStale) {
			return api.Run(context.Background(), wire.Command{Op: "library"})
		}
		if err != nil && strings.HasPrefix(c.Op, "family.") && !errors.Is(err, client.ErrLogin) && !errors.Is(err, client.ErrStale) {
			return result, errors.New(tr("family.failed"))
		}
		if c.Op == "sources.search" && err != nil && !errors.Is(err, client.ErrLogin) && !errors.Is(err, client.ErrStale) {
			return wire.Reply{}, errors.New(tr("account.searchFailedRefreshAndCheckYour"))
		}
		if c.Op == "sources.set" && err != nil && !errors.Is(err, client.ErrLogin) && !errors.Is(err, client.ErrStale) {
			return wire.Reply{}, errors.New(tr("account.sourceUpdateUnconfirmedRefreshAndCheck"))
		}
		return result, err
	}
}
