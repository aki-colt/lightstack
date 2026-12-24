// Package mount shares the accepted HTTP base path between server and clients.
package mount

import (
	"errors"
	"regexp"
	"strings"
)

var segment = regexp.MustCompile(`^[A-Za-z0-9_-][A-Za-z0-9._-]*$`)

// Path returns a canonical absolute path with one trailing slash.
func Path(raw string) (string, error) {
	if raw == "" || raw == "/" {
		return "/", nil
	}
	invalid := errors.New("use an absolute mount path with simple ASCII segments")
	if len(strings.TrimSuffix(raw, "/")) >= 512 || !strings.HasPrefix(raw, "/") {
		return "", invalid
	}
	value := strings.TrimSuffix(raw, "/")
	for _, part := range strings.Split(value[1:], "/") {
		if !segment.MatchString(part) {
			return "", invalid
		}
	}
	return value + "/", nil
}
