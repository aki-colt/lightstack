package addons

import (
	"archive/zip"
	"bytes"
	"encoding/json/v2"
	"io"
	"slices"
)

// Read the two named members in memory. No archive path reaches a filesystem.
const ArchiveLimit = 256 << 10

func unpack(data []byte) (Entry, []byte, error) {
	if len(data) > ArchiveLimit {
		return Entry{}, nil, ErrInvalid
	}
	z, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil || len(z.File) != 2 {
		return Entry{}, nil, ErrInvalid
	}
	members := map[string][]byte{}
	for _, file := range z.File {
		limit := map[string]int{"manifest.json": 16 << 10, "theme.json": packageLimit}[file.Name]
		if limit == 0 || members[file.Name] != nil || !file.Mode().IsRegular() || file.Flags&1 != 0 || file.UncompressedSize64 > uint64(limit) {
			return Entry{}, nil, ErrInvalid
		}
		src, err := file.Open()
		if err != nil {
			return Entry{}, nil, ErrInvalid
		}
		b, err := io.ReadAll(io.LimitReader(src, int64(limit+1)))
		src.Close()
		if err != nil || len(b) == 0 || len(b) > limit {
			return Entry{}, nil, ErrInvalid
		}
		members[file.Name] = b
	}
	var e Entry
	if json.Unmarshal(members["manifest.json"], &e, json.RejectUnknownMembers(true)) != nil || e.Package.URL != "theme.json" || !e.valid() || !e.Compatible() {
		return Entry{}, nil, ErrInvalid
	}
	return e, members["theme.json"], nil
}

func (s State) Import(data []byte) (State, error) {
	e, body, err := unpack(data)
	if err != nil {
		return s, err
	}
	return s.Install(e, body)
}

func (e Entry) decodeArchive(data []byte) (Package, error) {
	inner, body, err := unpack(data)
	if err != nil || inner.ID != e.ID || inner.Name != e.Name || inner.Version != e.Version || inner.Repository != e.Repository || inner.Author != e.Author || inner.API != e.API || inner.LightStack != e.LightStack || !slices.Equal(inner.Capabilities, e.Capabilities) {
		return Package{}, ErrInvalid
	}
	return inner.decode(body)
}
