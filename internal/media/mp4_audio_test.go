package media

import (
	"bytes"
	"encoding/binary"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"testing"
)

func aacTrack(config byte) []byte {
	// The sample entry intentionally says stereo. Only the ASC is authoritative.
	desc := make([]byte, 28)
	desc[7], desc[17], desc[19] = 1, 2, 16
	asc := []byte{0x11, config << 3}
	if config == 0 {
		// LC, 48 kHz, front pair + center, two surround pairs and one LFE.
		asc = append(asc, 0x04, 0xc8, 0x09, 0x00, 0x01, 0x09, 0x44, 0, 0)
	}
	decoder := append([]byte{0x40, 0x15, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 5, byte(len(asc))}, asc...)
	es := append([]byte{0, 2, 0, 4, byte(len(decoder))}, decoder...)
	es = append(es, 6, 1, 2)
	entry := box("mp4a", append(desc, box("esds", append([]byte{0, 0, 0, 0, 3, byte(len(es))}, es...))...))
	stsd := box("stsd", append([]byte{0, 0, 0, 0, 0, 0, 0, 1}, entry...))
	hdlr := box("hdlr", append(make([]byte, 8), "soun"...))
	return box("trak", box("mdia", append(hdlr, box("minf", box("stbl", stsd))...)))
}

func TestMP4AudioRisk(t *testing.T) {
	a, b := aacTrack(2), aacTrack(0)
	data := fixtureTables(false, bytes.Join([][]byte{a, b}, nil), nil)
	offset := int64(bytes.Index(data, a) + 4)
	ranges, risk := MP4AudioRisk(bytes.NewReader(data), int64(len(data)))
	if risk != "aac-multichannel" || !slices.Equal(ranges, []AudioRange{{offset, offset + 4}, {offset + int64(len(a)), offset + int64(len(a)) + 4}}) {
		t.Fatal(ranges, risk)
	}
	for _, r := range ranges {
		copy(data[r.Start:r.End], "free")
	}
	malformed := slices.Clone(b)
	malformed[bytes.Index(malformed, []byte("esds"))+9] = 255
	badProfile := slices.Clone(b)
	badProfile[bytes.Index(badProfile, []byte{5, 11, 0x11, 0x00})+2] = 0x09
	good := fixtureTables(false, b, nil)
	for name, d := range map[string][]byte{
		"7.1 standard":         fixtureTables(false, aacTrack(7), nil),
		"7.1 alternate":        fixtureTables(false, aacTrack(12), nil),
		"masked":               data,
		"no audio":             fixtureMovie(),
		"stereo":               fixtureTables(false, a, nil),
		"5.1":                  fixtureTables(false, aacTrack(6), nil),
		"truncated descriptor": fixtureTables(false, malformed, nil),
		"other profile":        fixtureTables(false, badProfile, nil),
		"not MP4":              b,
		"truncated container":  good[:150],
		"broken sibling":       fixtureTables(false, append(slices.Clone(b), 0), nil),
		"protected movie":      fixtureTables(false, append(slices.Clone(b), box("pssh", nil)...), nil),
		"protected video":      bytes.Replace(good, []byte("avc1"), []byte("encv"), 1),
		"non-audio handler":    bytes.Replace(good, []byte("soun"), []byte("subt"), 1),
		"truncated PCE":        bytes.Replace(good, []byte{5, 11, 0x11, 0}, []byte{5, 6, 0x11, 0}, 1),
		"overlong PCE comment": bytes.Replace(good, []byte{0x09, 0x44, 0, 0}, []byte{0x09, 0x44, 0, 255}, 1),
		"box budget":           fixtureTables(false, append(slices.Clone(b), bytes.Repeat(box("free", nil), 1100)...), nil),
	} {
		if ranges, risk := MP4AudioRisk(bytes.NewReader(d), int64(len(d))); ranges != nil || risk != "" {
			t.Errorf("%s: unexpected mask %v %s", name, ranges, risk)
		}
	}
}

func TestMP4AudioRiskExtendedHeader(t *testing.T) {
	track := aacTrack(0)
	large := append([]byte{0, 0, 0, 1}, "trak"...)
	large = binary.BigEndian.AppendUint64(large, uint64(len(track)+8))
	large = append(large, track[8:]...)
	data := fixtureTables(false, large, nil)
	off := int64(bytes.Index(data, large) + 4)
	ranges, risk := MP4AudioRisk(bytes.NewReader(data), int64(len(data)))
	if risk != "aac-multichannel" || !slices.Equal(ranges, []AudioRange{{off, off + 4}}) {
		t.Fatal(ranges, risk)
	}
}

// Insert a virtual multi-gigabyte hole into mdat. Any payload read fails.
type sparseMP4 struct {
	data             []byte
	media, tail, gap int64
	bytesRead        int
}

func (r *sparseMP4) ReadAt(p []byte, off int64) (int, error) {
	r.bytesRead += len(p)
	if off >= r.tail+r.gap {
		off -= r.gap
	} else if off+int64(len(p)) > r.media {
		return 0, io.ErrUnexpectedEOF
	}
	return bytes.NewReader(r.data).ReadAt(p, off)
}

func TestMP4AudioRiskLargeTail(t *testing.T) {
	track := aacTrack(0)
	data := fixtureTables(false, track, nil)
	m := bytes.Index(data, []byte("mdat")) - 4
	r := &sparseMP4{data: data, media: int64(m + 8), tail: int64(m) + int64(binary.BigEndian.Uint32(data[m:])), gap: 3 << 30}
	binary.BigEndian.PutUint32(data[m:], uint32(r.tail-int64(m)+r.gap))
	want := r.gap + int64(bytes.Index(data, track)+4)
	ranges, risk := MP4AudioRisk(r, int64(len(data))+r.gap)
	if risk != "aac-multichannel" || !slices.Equal(ranges, []AudioRange{{want, want + 4}}) || r.bytesRead > 4096 {
		t.Fatal(ranges, risk, r.bytesRead)
	}
}

func TestMP4AudioRiskFFmpeg(t *testing.T) {
	if os.Getenv("LIGHTSTACK_TEST_MOVIES") != "1" {
		t.Skip("set LIGHTSTACK_TEST_MOVIES=1 with ffmpeg available")
	}
	for _, tc := range []struct{ layout, pce string }{{"stereo", "0"}, {"5.1", "0"}, {"7.1", "0"}, {"stereo", "1"}, {"5.1", "1"}, {"7.1", "1"}} {
		layout := tc.layout
		t.Run(layout+"-pce"+tc.pce, func(t *testing.T) {
			name := filepath.Join(t.TempDir(), "silent.mp4")
			cmd := exec.CommandContext(t.Context(), "ffmpeg", "-v", "error", "-nostdin",
				"-f", "lavfi", "-i", "color=c=navy:s=160x96:r=10:d=1",
				"-f", "lavfi", "-i", "anullsrc=r=48000:cl="+layout+":d=1",
				"-c:a", "aac", "-aac_pce", tc.pce, "-c:v", "libx264", "-threads", "1", "-f", "mp4", name)
			if out, e := cmd.CombinedOutput(); e != nil {
				t.Fatalf("%v: %s", e, out)
			}
			data, e := os.ReadFile(name)
			if e != nil {
				t.Fatal(e)
			}
			ranges, risk := MP4AudioRisk(bytes.NewReader(data), int64(len(data)))
			if layout != "7.1" || tc.pce != "1" {
				if risk != "" || ranges != nil {
					t.Fatal(ranges, risk)
				}
				return
			}
			if risk != "aac-multichannel" || len(ranges) != 1 || string(data[ranges[0].Start:ranges[0].End]) != "trak" {
				t.Fatal(ranges, risk)
			}
			copy(data[ranges[0].Start:ranges[0].End], "free")
			if !validMovie(bytes.NewReader(data), int64(len(data))) {
				t.Fatal("masked video invalid")
			}
			cmd = exec.CommandContext(t.Context(), "ffmpeg", "-v", "error", "-xerror", "-i", "pipe:0", "-map", "0:v:0", "-frames:v", "1", "-f", "null", "-")
			cmd.Stdin = bytes.NewReader(data)
			if out, err := cmd.CombinedOutput(); err != nil {
				t.Fatalf("decode masked video: %v %s", err, out)
			}
		})
	}
}

func TestPCEProfileMismatch(t *testing.T) {
	// Some muxers repeat the ASC object type, rather than the zero-based
	// profile, in the program configuration element.
	audio := aacTrack(0)
	i := bytes.Index(audio, []byte{0x11, 0, 0x04, 0xc8})
	if i < 0 {
		t.Fatal("missing test ASC")
	}
	audio[i+2] = 0x08
	data := fixtureTables(false, audio, nil)
	if _, risk := MP4AudioRisk(bytes.NewReader(data), int64(len(data))); risk != "aac-multichannel" {
		t.Fatal("missed inconsistent profile")
	}
}
