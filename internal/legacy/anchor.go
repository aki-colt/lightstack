package legacy

import (
	"bytes"
	"encoding/xml"
	"io"
	"regexp"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/aki-colt/lightstack/internal/media"
	"github.com/aki-colt/lightstack/internal/media/epub"
	"github.com/aki-colt/lightstack/internal/wire"
)

var heading = regexp.MustCompile(`(?m)^(?:第[零〇一二三四五六七八九十百千万0-9]+[章回卷节]|#{1,3} |Chapter )[^\n]{0,90}`)

func resolveAnchors(lib *media.Library, it wire.Item, file File, version string) (map[string]int64, error) {
	anchors := map[string]int64{}
	switch it.Kind {
	case "comic":
		names, err := lib.ComicNames(it.ID)
		if err != nil {
			return nil, err
		}
		for i, name := range names {
			anchors[key(version, name, "0")] = int64(i)
		}
	case "book":
		f, e := lib.File(it.ID)
		if e != nil {
			return nil, e
		}
		defer f.Close()
		if strings.HasSuffix(strings.ToLower(file.Path), ".epub") {
			_, err := epub.ReadChapters(f, file.Size, func(name string, raw []byte, offset int, text string) {
				if len(raw) > 2<<20 {
					return
				}
				old := oldText(raw)
				if old == text {
					addText(anchors, version, name, offset, text)
				} else if old != "" && strings.Join(strings.Fields(old), " ") == strings.Join(strings.Fields(text), " ") {
					// Only the chapter's start is unambiguous if whitespace normalization changed.
					anchors[key(version, name, "0")] = media.PageAt(offset)
				}
			})
			if err != nil {
				return nil, err
			}
		} else {
			raw, err := io.ReadAll(io.LimitReader(f, 8<<20))
			if err != nil {
				return nil, err
			}
			addText(anchors, version, "", 0, string(raw))
		}
	}
	return anchors, nil
}

func addText(anchors map[string]int64, version, name string, base int, text string) {
	// Legacy offsets count bytes within a chapter. Portable pages count runes.
	boundaries := heading.FindAllStringIndex(text, 5000)
	pos := 0
	for i := 0; i <= len(boundaries); i++ {
		stop := len(text)
		if i < len(boundaries) {
			stop = boundaries[i][0]
		}
		for pos < stop {
			end := min(pos+1800, stop)
			for end < len(text) && !utf8.RuneStart(text[end]) {
				end--
			}
			if len(strings.TrimSpace(text[pos:end])) > 0 {
				anchors[key(version, name, strconv.Itoa(pos))] = media.PageAt(base)
			}
			base += utf8.RuneCountInString(text[pos:end])
			pos = end
		}
	}
}

func oldText(data []byte) string {
	d := xml.NewDecoder(bytes.NewReader(data))
	var text strings.Builder
	for {
		tok, err := d.Token()
		if err == io.EOF {
			return strings.TrimSpace(text.String())
		}
		if err != nil {
			return ""
		}
		switch v := tok.(type) {
		case xml.StartElement:
			switch strings.ToLower(v.Name.Local) {
			case "script", "style", "head", "iframe", "object", "svg", "noscript":
				if d.Skip() != nil {
					return ""
				}
			case "p", "br", "div", "h1", "h2":
				text.WriteByte('\n')
			}
		case xml.CharData:
			text.Write(v)
		}
	}
}
