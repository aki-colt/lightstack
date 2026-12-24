package epub

import (
	"bytes"
	"encoding/xml"
	"io"
	"path"
	"strings"
	"unicode"
	"unicode/utf8"
)

// Bound attribute allocation before Decoder.Token constructs a start tag.
func boundedTag(data []byte) bool {
	if len(data) < 2 || data[0] != '<' || data[1] == '!' || data[1] == '?' {
		return true
	}
	var quote byte
	for _, b := range data[:min(len(data), 64<<10)] {
		switch {
		case quote != 0:
			if b == quote {
				quote = 0
			}
		case b == '"' || b == '\'':
			quote = b
		case b == '>':
			return true
		}
	}
	return false
}

// Keep a small XML stack and visit each token once. Entity declarations,
// external DTDs and arbitrary processing instructions are unsupported.
func scan(data []byte, root string, visit func([]string, xml.Token) error) error {
	data = bytes.TrimPrefix(data, []byte("\xef\xbb\xbf"))
	d := xml.NewDecoder(bytes.NewReader(data))
	d.Entity = xml.HTMLEntity
	var stack []string
	started := false
	for n := 0; n < 250000; n++ {
		if !boundedTag(data[d.InputOffset():]) {
			return errBook
		}
		t, err := d.Token()
		if err == io.EOF && started && len(stack) == 0 {
			return nil
		}
		if err != nil {
			return errBook
		}
		switch v := t.(type) {
		case xml.StartElement:
			if len(stack) >= 96 || len(v.Attr) > 128 {
				return errBook
			}
			if len(stack) == 0 {
				if started || v.Name.Local != root {
					return errBook
				}
				started = true
			}
			stack = append(stack, v.Name.Local)
		case xml.CharData:
			if len(stack) == 0 && len(bytes.TrimSpace(v)) != 0 {
				return errBook
			}
		case xml.Directive:
			if started || root != "html" || !strings.EqualFold(strings.TrimSpace(string(v)), "DOCTYPE html") {
				return errBook
			}
		case xml.ProcInst:
			if started || v.Target != "xml" {
				return errBook
			}
		}
		if err := visit(stack, t); err != nil {
			return err
		}
		if _, ok := t.(xml.EndElement); ok {
			stack = stack[:len(stack)-1]
		}
	}
	return errBook
}

func attr(tag xml.StartElement, name string) string {
	for _, a := range tag.Attr {
		if a.Name.Space == "" && a.Name.Local == name {
			return a.Value
		}
	}
	return ""
}

func rootfile(data []byte) (string, error) {
	var file string
	err := scan(data, "container", func(stack []string, t xml.Token) error {
		tag, ok := t.(xml.StartElement)
		if ok && len(stack) == 3 && stack[1] == "rootfiles" && stack[2] == "rootfile" && file == "" {
			kind := attr(tag, "media-type")
			if kind != "" && kind != "application/oebps-package+xml" {
				return nil
			}
			var err error
			file, err = localRef(attr(tag, "full-path"))
			return err
		}
		return nil
	})
	if err != nil || file == "" {
		return "", errBook
	}
	return file, nil
}

func spine(data []byte, dir string) ([]string, error) {
	files := map[string]string{}
	var ids []string
	err := scan(data, "package", func(stack []string, t xml.Token) error {
		tag, ok := t.(xml.StartElement)
		if !ok || len(stack) != 3 {
			return nil
		}
		switch {
		case stack[1] == "manifest" && stack[2] == "item":
			id := attr(tag, "id")
			if _, dup := files[id]; dup || id == "" || len(files) >= maxFiles {
				return errBook
			}
			name, err := localRef(attr(tag, "href"))
			if err != nil {
				return err
			}
			files[id] = ""
			if attr(tag, "media-type") == "application/xhtml+xml" {
				files[id] = path.Join(dir, name)
			}
		case stack[1] == "spine" && stack[2] == "itemref" && attr(tag, "linear") != "no":
			if len(ids) >= maxFiles {
				return errBook
			}
			ids = append(ids, attr(tag, "idref"))
		}
		return nil
	})
	if err != nil || len(ids) == 0 {
		return nil, errBook
	}
	seen := map[string]bool{}
	for i, id := range ids {
		name := files[id]
		if name == "" || seen[name] {
			return nil, errBook
		}
		seen[name] = true
		ids[i] = name
	}
	return ids, nil
}

type prose struct {
	text      strings.Builder
	separator string
}

func (p *prose) chapter(data []byte) error {
	skip := 0
	body := false
	p.separator = "\n\n"
	err := scan(data, "html", func(stack []string, t xml.Token) error {
		if len(stack) < 2 || stack[1] != "body" {
			return nil
		}
		if skip != 0 {
			if _, end := t.(xml.EndElement); end && len(stack) == skip {
				skip = 0
			}
			return nil
		}
		switch v := t.(type) {
		case xml.StartElement:
			if len(stack) == 2 {
				if body {
					return errBook
				}
				body = true
			}
			if hidden(v) {
				skip = len(stack)
				return nil
			}
		case xml.EndElement:
		case xml.CharData:
			return p.write(v)
		default:
			return nil
		}
		switch stack[len(stack)-1] {
		case "p", "br", "hr", "div", "section", "article", "blockquote", "pre", "li", "tr", "h1", "h2", "h3", "h4", "h5", "h6":
			if p.separator != "\n\n" {
				p.separator = "\n"
			}
		}
		return nil
	})
	if err != nil || !body {
		return errBook
	}
	return nil
}

func hidden(tag xml.StartElement) bool {
	switch strings.ToLower(tag.Name.Local) {
	case "script", "style", "noscript", "template", "iframe", "embed", "object", "canvas", "svg", "audio", "video", "form", "input", "button", "rt", "rp", "nav":
		return true
	}
	for _, a := range tag.Attr {
		switch strings.ToLower(a.Name.Local) {
		case "hidden":
			return true
		case "aria-hidden":
			if strings.EqualFold(strings.TrimSpace(a.Value), "true") {
				return true
			}
		case "style":
			style := strings.ToLower(strings.Join(strings.Fields(a.Value), ""))
			if strings.Contains(style, "display:none") || strings.Contains(style, "visibility:hidden") {
				return true
			}
		}
	}
	return false
}

func (p *prose) write(data []byte) error {
	for len(data) > 0 {
		r, n := utf8.DecodeRune(data)
		data = data[n:]
		if unicode.IsSpace(r) {
			if p.separator == "" {
				p.separator = " "
			}
			continue
		}
		if p.text.Len() == 0 {
			p.separator = ""
		}
		if p.text.Len()+len(p.separator)+n > maxText {
			return errBook
		}
		p.text.WriteString(p.separator)
		p.separator = ""
		p.text.WriteRune(r)
	}
	return nil
}
