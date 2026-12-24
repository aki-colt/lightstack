package app

import (
	"context"

	"github.com/aki-colt/lightstack/internal/store"
)

// DeviceRegistry scopes all device operations to this library and HTTP mount.
type DeviceRegistry struct {
	app   *App
	scope string
}

func (a *App) DeviceRegistry(mount string) DeviceRegistry {
	return DeviceRegistry{app: a, scope: a.principal("devices\x00" + mount)}
}
func (r DeviceRegistry) Instance(ctx context.Context) (string, error) {
	return r.app.db.InstanceID(ctx, r.scope)
}
func (r DeviceRegistry) Account(user string) string { return r.app.principal(user) }
func (r DeviceRegistry) Issue(ctx context.Context, d store.Device) error {
	return r.app.db.IssueDevice(ctx, r.scope, d)
}
func (r DeviceRegistry) Swap(ctx context.Context, next *store.Device, prior ...store.Device) error {
	return r.app.db.SwapDevices(ctx, r.scope, next, prior...)
}
func (r DeviceRegistry) Get(ctx context.Context, id string) (store.Device, error) {
	return r.app.db.Device(ctx, r.scope, id)
}
func (r DeviceRegistry) List(ctx context.Context, user string, now int64) ([]store.Device, error) {
	return r.app.db.Devices(ctx, r.scope, r.Account(user), now)
}
func (r DeviceRegistry) Rotate(ctx context.Context, d store.Device, next, view string, now int64) error {
	return r.app.db.RotateDevice(ctx, r.scope, d.ID, d.Digest, next, view, now)
}
func (r DeviceRegistry) Revoke(ctx context.Context, user, id string) error {
	return r.app.db.RevokeDevice(ctx, r.scope, r.Account(user), id)
}

func (r DeviceRegistry) Forget(ctx context.Context, d store.Device) error {
	return r.app.db.RevokeDevice(ctx, r.scope, d.User, d.ID)
}
