package metadata

import (
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

type Query struct {
	Title, Source string
	Year          int
}

var year = regexp.MustCompile(`(?:^|[ ._(\[])(19[0-9]{2}|20[0-9]{2})(?:\b|$)`)
var serial = regexp.MustCompile(`(?i)\bS[0-9]{1,2}E[0-9]{1,3}\b|第[0-9]+集`)
var extras = regexp.MustCompile(`(?i)\[[^\]]*\]|\b(480p|720p|1080p|2160p|4k|bluray|web-dl|x264|x265)\b`)
var anime = regexp.MustCompile(`(?i)动漫|动画|番剧|anime`)

func Parse(path string) Query {
	base := strings.TrimSuffix(filepath.Base(path), filepath.Ext(path))
	q := Query{Source: "TMDB"}
	if serial.MatchString(base) || strings.Contains(path, "剧集") || strings.Contains(path, "日剧") {
		q.Source = "TMDB-TV"
	}
	if anime.MatchString(path) {
		q.Source = "Bangumi"
	}
	if y := year.FindStringSubmatch(base); len(y) > 1 {
		q.Year, _ = strconv.Atoi(y[1])
		base = strings.Replace(base, y[1], "", 1)
	}
	base = extras.ReplaceAllString(serial.ReplaceAllString(base, " "), " ")
	q.Title = strings.Join(strings.Fields(strings.NewReplacer(".", " ", "_", " ", "()", " ").Replace(base)), " ")
	return q
}
