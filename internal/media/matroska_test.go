package media

import (
	"bytes"
	"encoding/binary"
	"math"
	"os"
	"path/filepath"
	"testing"
)

// A compact finite EBML fixture. Only the container is under test.
func element(id string, parts ...[]byte) []byte {
	data := bytes.Join(parts, nil)
	if len(data) > 126 {
		panic("oversized fixture element")
	}
	return append(append([]byte(id), byte(128+len(data))), data...)
}

func sampleEBML(doc string, ticks float64, trackExtra, segmentExtra []byte) []byte {
	header := element("\x1a\x45\xdf\xa3", element("\x42\x82", []byte(doc)))
	info := element("\x15\x49\xa9\x66", element("\x2a\xd7\xb1", []byte{0x07, 0xa1, 0x20}), element("\x44\x89", binary.BigEndian.AppendUint64(nil, math.Float64bits(ticks))))
	video := element("\xe0", element("\xb0", []byte{16}), element("\xba", []byte{8}))
	tracks := element("\x16\x54\xae\x6b", element("\xae", element("\xd7", []byte{1}), element("\x73\xc5", []byte{1}), element("\x83", []byte{1}), element("\x86", []byte("V_VP9")), video, trackExtra))
	cluster := element("\x1f\x43\xb6\x75", element("\xe7", []byte{0}), element("\xa3", []byte{0x81, 0, 0, 0x80, 1}))
	return append(header, element("\x18\x53\x80\x67", info, tracks, cluster, segmentExtra)...)
}

func TestMovieProfiles(t *testing.T) {
	dir := t.TempDir()
	if err := os.Mkdir(filepath.Join(dir, staging), 0700); err != nil {
		t.Fatal(err)
	}
	lib, err := Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer lib.Close()
	test := func(label, ext string, data []byte, want int64) {
		t.Helper()
		name := "test" + ext
		if err := os.WriteFile(filepath.Join(dir, staging, name), data, 0600); err != nil {
			t.Fatal(err)
		}
		in, e := lib.PrepareImport(t.Context(), staging+"/"+name)
		if want == 0 && e == nil || want > 0 && (e != nil || in.Item.DurationMS != want || in.Item.Kind != "video") {
			t.Errorf("%s: %+v %v", label, in.Item, e)
		}
	}
	webm := sampleEBML("webm", 2500, nil, nil)
	mkv := sampleEBML("matroska", 2500, nil, nil)
	test("webm", ".WEBM", webm, 1250)
	test("matroska", ".mkv", mkv, 1250)
	test("wrong doc type", ".webm", mkv, 0)
	test("wrong extension", ".mkv", webm, 0)
	for _, n := range []float64{math.NaN(), math.Inf(1), 0, -1, 2e10} {
		test("bad duration", ".webm", sampleEBML("webm", n, nil, nil), 0)
	}
	for _, id := range []string{"\x6d\x80", "\x3a\x96\x97", "\xe2"} {
		test("encoded or linked", ".mkv", sampleEBML("matroska", 2500, element(id), nil), 0)
	}
	for _, id := range []string{"\x10\x43\xa7\x70", "\x18\x53\x80\x67"} {
		test("chapter or second segment", ".mkv", sampleEBML("matroska", 2500, nil, element(id)), 0)
	}
	for _, replace := range [][2]string{{"\xa3\x85\x81", "\xa3\x85\x82"}, {"\xa3\x85\x81", "\xaf\x85\x81"}, {"\x83\x81\x01", "\x83\x81\x02"}, {"V_VP9", "V_BAD"}, {"\xb0\x81\x10", "\xb0\x81\x00"}, {"\x44\x89", "\x3c\x83"}, {"\x15\x49\xa9\x66", "\x15\x49\xa9\x67"}} {
		test("invalid track or block", ".webm", bytes.Replace(webm, []byte(replace[0]), []byte(replace[1]), 1), 0)
	}
	for i := range webm {
		test("truncated", ".webm", webm[:i], 0)
	}
	mp4 := fixtureMovie()
	mov := bytes.ReplaceAll(mp4, []byte("isom"), []byte("qt  "))
	test("mov", ".mov", mov, 1000)
	test("m4v", ".M4V", mp4, 1000)
	test("wrong brand", ".mov", mp4, 0)
	test("wrong brand", ".m4v", mov, 0)
	test("external reference", ".mov", bytes.Replace(mov, []byte("url "), []byte("urn "), 1), 0)
	test("protected", ".mov", bytes.Replace(mov, []byte("avc1"), []byte("encv"), 1), 0)
	test("linked", ".mov", append(mov, box("rmra", nil)...), 0)
	test("protected", ".m4v", append(mp4, box("pssh", nil)...), 0)
}

func TestAdditionalTrackProtection(t *testing.T) {
	movie := fixtureMovie()
	start := bytes.Index(movie, []byte("moov")) - 4
	for _, tc := range []struct {
		code    string
		version uint16
		size    int
		extra   []byte
		valid   bool
	}{
		{"mp4a", 0, 28, nil, true},
		{"mp4a", 1, 44, box("esds", nil), true},
		{"lpcm", 2, 64, nil, true},
		{"lpcm", 2, 64, box("sinf", nil), false},
		{"lpcm", 2, 44, nil, false},
		{"mp4a", 0, 28, box("sinf", nil), false},
		{"mp4a", 1, 44, box("wave", box("sinf", nil)), false},
		{"mp4a", 1, 28, nil, false},
		{"mp4a", 3, 28, nil, false},
		{"unkn", 0, 28, nil, false},
		{"enca", 0, 28, nil, false},
		{"drms", 0, 28, nil, false},
	} {
		desc := make([]byte, tc.size)
		desc[7] = 1
		binary.BigEndian.PutUint16(desc[8:], tc.version)
		if tc.version == 2 {
			binary.BigEndian.PutUint32(desc[28:], 72)
		}
		stsd := box("stsd", append([]byte{0, 0, 0, 0, 0, 0, 0, 1}, box(tc.code, append(desc, tc.extra...))...))
		ref := box("dinf", box("dref", []byte{0, 0, 0, 0, 0, 0, 0, 1, 0, 0, 0, 12, 'u', 'r', 'l', ' ', 0, 0, 0, 1}))
		hdlr := box("hdlr", append(make([]byte, 8), []byte("soun")...))
		addTrack := func(ref []byte) []byte {
			minf := box("minf", append(ref, box("stbl", stsd)...))
			track := box("trak", box("mdia", append(hdlr, minf...)))
			return append(bytes.Clone(movie[:start]), box("moov", append(bytes.Clone(movie[start+8:]), track...))...)
		}
		sample := addTrack(ref)
		if validMovie(bytes.NewReader(sample), int64(len(sample))) != tc.valid {
			t.Errorf("unexpected track result for %+v", tc)
		}
		duplicate := addTrack(append(ref, ref...))
		if validMovie(bytes.NewReader(duplicate), int64(len(duplicate))) {
			t.Error("accepted competing data references")
		}
	}
}
