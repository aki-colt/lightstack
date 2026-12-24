package wire

import (
	"crypto/sha256"
	"fmt"
)

// Device contains public management data only. Times are Unix seconds.
type Device struct {
	ID, Name                         string
	CreatedAt, LastUsedAt, ExpiresAt int64
	Current                          bool
}
type RevokeDevice struct{ ID string }

// RefreshCookieName expects a normalized mount with a trailing slash.
func RefreshCookieName(scope string) string {
	if scope == "/" {
		return "lightstack_refresh"
	}
	return fmt.Sprintf("lightstack_refresh_%.16x", sha256.Sum256([]byte(scope)))
}
