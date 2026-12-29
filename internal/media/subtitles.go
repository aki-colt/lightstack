package media

import (
	"context"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/aki-colt/lightstack/internal/subtitle"
	"github.com/aki-colt/lightstack/internal/wire"
)

// Resolve names relative to the pinned media directory, never a caller's path.
func subtitleRoot(owner *Library, x file) (*os.Root, error) {
	root, e := owner.root.OpenRoot(".")
	if e != nil {
		return nil, e
	}
	for part := range strings.SplitSeq(filepath.ToSlash(filepath.Dir(x.name)), "/") {
		if part == "." {
			continue
		}
		st, err := root.Lstat(part)
		if err != nil || !st.IsDir() || st.Mode()&os.ModeSymlink != 0 {
			root.Close()
			return nil, fs.ErrInvalid
		}
		next, err := root.OpenRoot(part)
		root.Close()
		if err != nil {
			return nil, err
		}
		root = next
		check, err := root.Stat(".")
		if err != nil || !os.SameFile(st, check) {
			root.Close()
			return nil, fs.ErrInvalid
		}
	}
	st, err := root.Lstat(filepath.Base(x.name))
	if err != nil || !st.Mode().IsRegular() || !os.SameFile(st, x.info) {
		root.Close()
		return nil, fs.ErrInvalid
	}
	return root, nil
}

type candidate struct {
	wire.SubtitleTrack
	rank int
}

var languageSuffix = regexp.MustCompile(`^(?:[a-z]{2,3}|english|chinese|japanese|简体|繁体|简中|繁中|中字|简日|繁日|forced|default)(?:[._-][a-z0-9]{1,8}){0,4}$`)

func rankTrack(stem, name string) int {
	ext := filepath.Ext(name)
	base := strings.TrimSuffix(name, ext)
	score := 0
	if strings.EqualFold(ext, ".vtt") {
		score = 2
	}
	if strings.EqualFold(base, stem) {
		return score
	}
	suffix, ok := strings.CutPrefix(strings.ToLower(base), strings.ToLower(stem)+".")
	if ok && languageSuffix.MatchString(suffix) {
		return score + 1
	}
	return 4
}
func (l *Library) Subtitles(ctx context.Context, id, choice string) (*wire.Subtitles, error) {
	owner, x, ok := l.lookup(id)
	if !ok || x.item.Kind != "video" {
		return nil, fs.ErrInvalid
	}
	root, err := subtitleRoot(owner, x)
	if err != nil {
		return nil, err
	}
	defer root.Close()
	dir, err := root.Open(".")
	if err != nil {
		return nil, err
	}
	defer dir.Close()
	file := filepath.Base(x.name)
	stem := strings.TrimSuffix(file, filepath.Ext(file))
	s := &wire.Subtitles{Choice: choice}
	var all []candidate
	for {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		batch, err := dir.ReadDir(128)
		for _, entry := range batch {
			name := entry.Name()
			ext := strings.ToLower(filepath.Ext(name))
			if (ext != ".ass" && ext != ".vtt") || Temporary(name) || !entry.Type().IsRegular() || !utf8.ValidString(name) || strings.IndexFunc(name, unicode.IsControl) >= 0 || len(name) > 512 {
				continue
			}
			st, e := root.Lstat(name)
			if e != nil || !st.Mode().IsRegular() || st.Size() > 2<<20 || owner.isPrivate(st) {
				continue
			}
			rank := rankTrack(stem, name)
			tr := wire.SubtitleTrack{ID: versionID(id + "\x00" + name), Name: name, Matched: rank < 4}
			all = append(all, candidate{tr, rank})
			if len(all) >= 4096 {
				s.Truncated = true
				break
			}
		}
		if err == io.EOF || s.Truncated {
			break
		}
		if err != nil {
			return nil, err
		}
	}
	sort.Slice(all, func(i, j int) bool {
		if all[i].rank == all[j].rank {
			return all[i].Name < all[j].Name
		}
		return all[i].rank < all[j].rank
	})
	var selected string
	for _, c := range all {
		if len(s.Tracks) >= 128 && c.ID != choice {
			s.Truncated = true
			continue
		}
		s.Tracks = append(s.Tracks, c.SubtitleTrack)
		if c.ID == choice || choice == "auto" && selected == "" && c.Matched {
			selected = c.ID
		}
	}
	if choice == "off" {
		return s, nil
	}
	if selected == "" {
		s.Unavailable = choice != "auto"
		return s, nil
	}
	// Limit fallback attempts even if a directory contains many broken files.
	attempts := 0
	for _, tr := range s.Tracks {
		if tr.ID != selected && !(choice == "auto" && tr.Matched) {
			continue
		}
		if attempts >= 3 {
			break
		}
		attempts++
		bytes := owner.auxAt(root, tr.Name)
		if strings.EqualFold(filepath.Ext(tr.Name), ".ass") {
			s.Script = subtitle.Parse(bytes)
		} else {
			s.Cues = captions(bytes)
		}
		if s.Script != nil || len(s.Cues) > 0 {
			s.Active = tr.ID
			return s, nil
		}
	}
	s.Unavailable = true
	return s, nil
}
