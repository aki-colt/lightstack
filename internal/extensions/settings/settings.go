// Package settings contains only UI-safe extension projections and preferences.
package settings

import (
	"crypto/sha256"
	"errors"
	"fmt"
)

const ID = "org.example.collection-tools"

// View omits executable code, private settings and library identifiers.
type View struct {
	ID, Version, Title, Label, Revision string
	HasLogic                            bool
}

// Account is the only settings payload accepted for sync across clients.
type Account struct {
	Enabled bool
	Sort    string
}

func (a Account) Validate() error {
	if a.Sort != "recent" && a.Sort != "title" {
		return errors.New("unknown collection order")
	}
	return nil
}

// Device is bound to the current OS profile or browser origin. Neither the
// account identifier nor the server address becomes a filename.
type Device struct{ key string }

const themeLimit = 1200 << 10

func (d Device) Themes() string {
	if d.key == "" {
		return ""
	}
	return readLimited(d.key+"-themes", themeLimit+1)
}

func (d Device) SaveThemes(raw string) error {
	if d.key == "" || len(raw) > themeLimit {
		return errors.New("invalid device themes")
	}
	return write(d.key+"-themes", raw)
}

func NewDevice(instance, account string) Device {
	sum := sha256.Sum256(fmt.Appendf(nil, "%q/%q/%q", ID, instance, account))
	return Device{key: fmt.Sprintf("lightstack-density-%x", sum)}
}

func validDensity(s string) bool { return s == "compact" || s == "comfortable" }

func (d Device) Load() string {
	if d.key != "" {
		if v := read(d.key); validDensity(v) {
			return v
		}
	}
	return "comfortable"
}

func (d Device) Save(value string) error {
	if d.key == "" || !validDensity(value) {
		return errors.New("invalid device preference")
	}
	return write(d.key, value)
}
