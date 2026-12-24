package client

import (
	"context"
	"syscall/js"
)

// Web Locks serialize refresh-cookie rotation across same-origin tabs.
// The lock callback returns a promise that stays pending during the request.
func deviceLock(ctx context.Context, target string) (func(), error) {
	locks := js.Global().Get("navigator").Get("locks")
	if !locks.Truthy() {
		return func() {}, nil
	}
	grant := make(chan js.Value, 1)
	var resolve js.Value
	executor := js.FuncOf(func(_ js.Value, args []js.Value) any { resolve = args[0]; return nil })
	pending := js.Global().Get("Promise").New(executor)
	executor.Release()
	controller := js.Global().Get("AbortController").New()
	acquired := js.FuncOf(func(js.Value, []js.Value) any { grant <- resolve; return pending })
	denied := js.FuncOf(func(js.Value, []js.Value) any { grant <- js.Undefined(); return nil })
	defer acquired.Release()
	defer denied.Release()
	stop := context.AfterFunc(ctx, func() { controller.Call("abort") })
	defer stop()
	locks.Call("request", target, map[string]any{"signal": controller.Get("signal")}, acquired).Call("catch", denied)
	release := <-grant
	if !release.Truthy() {
		return nil, ErrStale
	}
	return func() { release.Invoke() }, nil
}
