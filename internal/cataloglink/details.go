// Package cataloglink validates external links on both sides of the HTTP API.
package cataloglink

import (
	"regexp"
	"strings"
)

func Valid(address string) bool {
	if id, ok := strings.CutPrefix(address, museumBase); ok {
		return Details("artic", id) == address
	}
	if id, ok := strings.CutPrefix(address, "https://openlibrary.org/works/"); ok {
		return Details("openlibrary", id) == address
	}
	if id, ok := strings.CutPrefix(address, "https://doi.org/"); ok {
		return Details("crossref", id) == address
	}
	return false
}

const museumBase = "https://www.artic.edu/artworks/"

var museumKey = regexp.MustCompile(`^[1-9][0-9]{0,11}$`)
var workKey = regexp.MustCompile(`^OL[1-9][0-9]{0,15}W$`)
var doi = regexp.MustCompile(`^10\.[0-9]{4,9}/[A-Za-z0-9._;()/:\-]+$`)

// Treat identifiers as untrusted. Never use a URL supplied by a provider.
// Deliberately omit unusual DOI suffixes rather than guessing their escaping.
func Details(id, key string) string {
	if len(key) > 256 {
		return ""
	}
	switch id {
	case "artic":
		if museumKey.MatchString(key) {
			return museumBase + key
		}
	case "openlibrary":
		key = strings.TrimPrefix(key, "/works/")
		if workKey.MatchString(key) {
			return "https://openlibrary.org/works/" + key
		}
	case "crossref":
		if !doi.MatchString(key) {
			return ""
		}
		for part := range strings.SplitSeq(key, "/") {
			if part == "" || part == "." || part == ".." {
				return ""
			}
		}
		return "https://doi.org/" + key
	}
	return ""
}
