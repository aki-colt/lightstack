package media

import (
	"encoding/json"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"unicode/utf8"
)

type Comment struct {
	MS   int64
	Text string
}
type Cue struct {
	Start, End int64
	Text       string
}
type track struct {
	SHA256   string
	Comments []struct {
		MS   *int64
		Text string
	}
}

func comments(b []byte, digest string) []Comment {
	var t track
	if json.Unmarshal(b, &t) != nil || t.SHA256 != digest {
		return nil
	}
	seen := map[Comment]bool{}
	var out []Comment
	for _, raw := range t.Comments {
		if raw.MS == nil {
			continue
		}
		c := Comment{*raw.MS, strings.Join(strings.Fields(raw.Text), " ")}
		if c.MS < 0 || c.Text == "" || utf8.RuneCountInString(c.Text) > 80 || seen[c] {
			continue
		}
		seen[c] = true
		out = append(out, c)
		if len(out) >= 5000 {
			break
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].MS < out[j].MS })
	return out
}

var stamp = regexp.MustCompile(`^(?:(\d{2,4}):)?([0-5]\d):([0-5]\d)\.(\d{3})$`)

func millis(s string) int64 {
	m := stamp.FindStringSubmatch(s)
	if m == nil {
		return -1
	}
	var total int64
	for i, v := range m[1:] {
		n, _ := strconv.Atoi(v)
		total += int64(n) * [4]int64{3600000, 60000, 1000, 1}[i]
	}
	return total
}

// Parse only plain WebVTT cues. Text is never interpreted as markup.
func captions(b []byte) []Cue {
	if !utf8.Valid(b) {
		return nil
	}
	parts := strings.Split(strings.ReplaceAll(strings.TrimPrefix(string(b), "\ufeff"), "\r\n", "\n"), "\n\n")
	if !strings.HasPrefix(parts[0], "WEBVTT") {
		return nil
	}
	var out []Cue
	for _, p := range parts[1:] {
		lines := strings.SplitN(p, "\n", 3)
		if len(lines) < 2 {
			continue
		}
		if !strings.Contains(lines[0], "-->") {
			lines = lines[1:]
		}
		if len(lines) < 2 {
			continue
		}
		fields := strings.Fields(lines[0])
		if len(fields) < 3 || fields[1] != "-->" {
			continue
		}
		start, end := millis(fields[0]), millis(fields[2])
		text := strings.TrimSpace(strings.Join(lines[1:], " "))
		if start < 0 || end <= start || text == "" || len(text) > 2048 {
			continue
		}
		out = append(out, Cue{start, end, text})
		if len(out) == 5000 {
			break
		}
	}
	return out
}
