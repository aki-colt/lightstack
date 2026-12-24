//go:build !windows && !js

package client

import "context"

// The native HTTP cookie jar lasts for this process only.
func (r *Remote) EnableDeviceStorage()                   {}
func deviceLock(context.Context, string) (func(), error) { return func() {}, nil }
