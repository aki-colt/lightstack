package paths

import "strings"

// Temporary identifies entries reserved for staging or unfinished transfers.
func Temporary(name string) bool {
	if strings.HasPrefix(name, ".") || strings.HasPrefix(name, "~") || strings.HasSuffix(name, "~") {
		return true
	}
	for segment := range strings.SplitSeq(strings.ToLower(name), ".") {
		switch segment {
		case "part", "partial", "tmp", "temp", "incomplete", "download", "crdownload", "aria2", "filepart", "opdownload", "!qb", "!ut", "partdownload":
			return true
		}
	}
	return false
}
