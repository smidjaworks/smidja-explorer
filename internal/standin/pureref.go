package standin

import (
	"context"
	"encoding/binary"
	"io"
	"strings"
	"unicode/utf16"
)

// PureRef reads PureRef's .pur boards (ADR 0056): the thumbnail PureRef 2
// draws of the whole board and keeps in the file's header, a JPEG of 256 by
// 256 pixels. Only the header is read, so a board of any size costs the
// same. After it comes a SQLite database with the pictures and their
// places, which is not read: the board's own size is in there, so About
// leaves it unknown (0).
//
// The header, its numbers big-endian, its strings UTF-16 behind their
// length in bytes: the format's version ("2.1"), 4 bytes that are 0, where
// the database's first bytes were moved to (8 bytes), the version of the
// PureRef that saved it, a checksum, and the thumbnail behind its length.
type PureRef struct{}

func (PureRef) Name() string { return "pureref" }

func (PureRef) Version() int { return 1 }

func (PureRef) Extensions() []string { return []string{"pur"} }

const (
	maxBoardText = 256        // the longest string of the header is the checksum's 64 bytes
	noBytes      = 0xFFFFFFFF // the length Qt writes of bytes that are not there
	boardFormat  = "2."       // the format whose header this reads
)

func (PureRef) Extract(_ context.Context, r io.ReaderAt, size int64) (Picture, error) {
	s := &source{r: r, size: size}
	version, at, ok := boardText(s, 0)
	if !ok || !isVersion(version) {
		return Picture{}, s.broken()
	}
	if !strings.HasPrefix(version, boardFormat) {
		return Picture{}, s.failed() // PureRef 1 keeps no thumbnail
	}
	place := s.small(at, 12)
	if place == nil {
		return Picture{}, s.broken()
	}
	at += 12
	for range 2 { // the version that saved it, the checksum
		if _, at, ok = boardText(s, at); !ok {
			return Picture{}, s.broken()
		}
	}
	return boardThumbnail(s, at, binary.BigEndian.Uint64(place[4:]))
}

// boardThumbnail is the thumbnail whose length is at at. The header ends
// with it, before database, where the database's first bytes are.
func boardThumbnail(s *source, at int64, database uint64) (Picture, error) {
	b := s.small(at, 4)
	if b == nil {
		return Picture{}, s.broken()
	}
	n := binary.BigEndian.Uint32(b)
	if n == 0 || n == noBytes {
		return Picture{}, s.failed()
	}
	at += 4
	if database > uint64(s.size) || uint64(at)+uint64(n) > database {
		return Picture{}, s.broken()
	}
	data := s.read(at, int64(n), MaxPreview)
	if data == nil {
		return Picture{}, s.broken()
	}
	w, h, ok := pictureSize(data)
	if !ok {
		return Picture{}, s.broken()
	}
	return Picture{Data: data, About: About{Source: SourceBoardThumbnail, PreviewWidth: w, PreviewHeight: h}}, nil
}

// boardText reads the string at at, and says where the next field starts.
func boardText(s *source, at int64) (text string, next int64, ok bool) {
	b := s.small(at, 4)
	if b == nil {
		return "", 0, false
	}
	n := int64(binary.BigEndian.Uint32(b))
	if n == noBytes { // a string that is not there
		return "", at + 4, true
	}
	if n > maxBoardText || n%2 != 0 {
		return "", 0, false
	}
	raw := s.small(at+4, n)
	if raw == nil {
		return "", 0, false
	}
	units := make([]uint16, n/2)
	for i := range units {
		units[i] = binary.BigEndian.Uint16(raw[2*i:])
	}
	return string(utf16.Decode(units)), at + 4 + n, true
}

// isVersion says whether text is a version as PureRef writes them, "1.10"
// or "2.1": what tells a board from any other file, as the format has no
// magic bytes.
func isVersion(text string) bool {
	major, minor, ok := strings.Cut(text, ".")
	return ok && major != "" && minor != "" && strings.Trim(major, "0123456789") == "" && strings.Trim(minor, "0123456789.") == ""
}
