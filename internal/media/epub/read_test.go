package epub

import (
	"archive/zip"
	"bytes"
	"fmt"
	"strings"
	"testing"
	"unicode/utf8"
)

type part struct{ name, body string }

func sample() []part {
	return []part{
		{"mimetype", "application/epub+zip"},
		{"META-INF/container.xml", `<container xmlns="urn:oasis:names:tc:opendocument:xmlns:container"><rootfiles><rootfile full-path="Book/content.opf" media-type="application/oebps-package+xml"/></rootfiles></container>`},
		{"Book/content.opf", `<package xmlns="http://www.idpf.org/2007/opf"><manifest>
			<item id="two" href="2.xhtml" media-type="application/xhtml+xml"/>
			<item id="one" href="text/one%20a.xhtml" media-type="application/xhtml+xml"/>
			<item id="extra" href="cover.xhtml" media-type="application/xhtml+xml"/>
		</manifest><spine><itemref idref="one"/><itemref idref="extra" linear="no"/><itemref idref="two"/></spine></package>`},
		{"Book/2.xhtml", `<!DOCTYPE html><html xmlns="http://www.w3.org/1999/xhtml"><body><p>第二章 &amp; 结尾</p></body></html>`},
		{"Book/text/one a.xhtml", `<html><head><title>ignored</title></head><body>
			<h1>第一章</h1><p>风<em>吹</em>芦苇<br/>清晨。</p>
			<script>ignored</script><style>ignored</style><span hidden="">ignored</span>
			<p style="DISPLAY: none !important">ignored</p><div aria-hidden="true"><p>ignored</p></div>
			<svg><text>ignored</text></svg><iframe src="https://example.invalid">ignored</iframe>
			<p>Hello   <b>world</b>!</p>
		</body></html>`},
		{"Book/cover.xhtml", `<html><body>ignored</body></html>`},
	}
}

func archive(t *testing.T, parts []part) []byte {
	t.Helper()
	var b bytes.Buffer
	z := zip.NewWriter(&b)
	for _, p := range parts {
		method := uint16(zip.Store)
		if p.name != "mimetype" && len(p.body) < 4<<20 {
			method = zip.Deflate
		}
		w, err := z.CreateHeader(&zip.FileHeader{Name: p.name, Method: method})
		if err != nil {
			t.Fatal(err)
		}
		if _, err := w.Write([]byte(p.body)); err != nil {
			t.Fatal(err)
		}
	}
	if err := z.Close(); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

func TestSpine(t *testing.T) {
	b := archive(t, sample())
	got, err := Read(bytes.NewReader(b), int64(len(b)))
	if err != nil || got != "第一章\n风吹芦苇\n清晨。\nHello world!\n\n第二章 & 结尾" {
		t.Fatalf("got %q, err=%v", got, err)
	}
}

func TestReject(t *testing.T) {
	check := func(parts []part) {
		t.Helper()
		b := archive(t, parts)
		if got, err := Read(bytes.NewReader(b), int64(len(b))); err == nil || got != "" {
			t.Fatal("unsafe or partial book accepted")
		}
	}
	for _, name := range []string{"../secret", "a/../secret", "/root", "file:x", "a\\b", "META-INF/encryption.xml", "META-INF/rights.xml", "Book/2.xhtml"} {
		check(append(sample(), part{name, "ignored"}))
	}
	for _, href := range []string{"../x", "%2e%2e/x", "https://example.invalid/file", "file:///x", "//other", "x%2fy", "a\\b", "a?b", "a#b"} {
		p := sample()
		p[2].body = strings.Replace(p[2].body, "2.xhtml", href, 1)
		check(p)
	}
	for _, body := range []string{"<html><body>broken", `<!DOCTYPE html [<!ENTITY x SYSTEM "file:///x">]><html><body>&x;</body></html>`, "<html><body>" + strings.Repeat("<i>", 150) + "abc" + strings.Repeat("</i>", 150) + "</body></html>", "<html><body>bad\xff</body></html>"} {
		p := sample()
		p[3].body = body
		check(p)
	}
	for _, pair := range [][2]string{{`idref="two"`, `idref="missing"`}, {`id="two"`, `id="one"`}, {`idref="two"`, `idref="one"`}} {
		p := sample()
		p[2].body = strings.Replace(p[2].body, pair[0], pair[1], 1)
		check(p)
	}
	p := sample()
	for i := 0; i < 2048; i++ {
		p = append(p, part{fmt.Sprint("extra", i), ""})
	}
	check(p)
	p = sample()
	p[3].body = "<html><head><title>no body</title></head></html>"
	check(p)
	p = sample()
	p[3].body = "<html><body>" + strings.Repeat("x", 8<<20) + "</body></html>"
	check(p)
}

func TestBudgetsAndCorruptArchives(t *testing.T) {
	b := archive(t, sample())
	for _, n := range []int64{-1, 0, 21, int64(len(b)) - 1, MaxArchiveSize + 1} {
		if _, err := Read(bytes.NewReader(b), n); err == nil {
			t.Errorf("accepted size %d", n)
		}
	}
	b[bytes.Index(b, []byte("application/epub+zip"))] ^= 1
	if _, err := Read(bytes.NewReader(b), int64(len(b))); err == nil {
		t.Fatal("corrupt mime entry accepted")
	}
	p := append(sample(), part{"unused", strings.Repeat("z", 2<<20)})
	b = archive(t, p)
	if _, err := Read(bytes.NewReader(b), int64(len(b))); err == nil {
		t.Fatal("unchecked expansion ratio")
	}
	var text prose
	if err := text.write(bytes.Repeat([]byte("x"), maxText)); err != nil {
		t.Fatal(err)
	}
	if err := text.write([]byte("字")); err == nil {
		t.Fatal("accepted oversized text")
	}
}

func TestChapterOffsetsFollowLinearSpine(t *testing.T) {
	data := archive(t, sample())
	names, offsets, texts := []string{}, []int{}, []string{}
	all, e := ReadChapters(bytes.NewReader(data), int64(len(data)), func(name string, raw []byte, offset int, text string) {
		if len(raw) == 0 {
			t.Fatal("empty chapter")
		}
		names = append(names, name)
		offsets = append(offsets, offset)
		texts = append(texts, text)
	})
	if e != nil || len(names) != 2 || names[0] != "Book/text/one a.xhtml" || names[1] != "Book/2.xhtml" || offsets[0] != 0 || offsets[1] != utf8.RuneCountInString(texts[0])+2 || all != strings.Join(texts, "\n\n") {
		t.Fatal(e, names, offsets, texts)
	}
}
