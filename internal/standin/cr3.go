package standin

import (
	"bytes"
	"encoding/binary"
)

// Canon's CR3 is an ISO base media file (phase4e-spike.md §5): in moov,
// Canon's uuid box holds CMT1 (IFD0, with the orientation), CMT2 (the EXIF
// IFD), CMT4 (the GPS IFD) and THMB (160 pixels); a top-level uuid box holds PRVW (about 1600
// pixels); the first track's one sample is the full-size JPEG.

var (
	uuidCanon = []byte{0x85, 0xc0, 0xb6, 0x87, 0x82, 0x0f, 0x11, 0xe0, 0x81, 0x11, 0xf4, 0xce, 0x46, 0x2b, 0x6a, 0x48}
	uuidPRVW  = []byte{0xea, 0xf4, 0x2b, 0x5e, 0x1c, 0x98, 0x4b, 0x88, 0xb9, 0xfb, 0xb7, 0xdc, 0x40, 0x6e, 0x4d, 0x16}
)

// boxUUID is the type of a box named by the uuid after its header.
const boxUUID = "uuid"

// box is one box's content, after its header (and its uuid).
type box struct {
	typ        string
	uuid       []byte
	start, end int64
}

// maxBoxes bounds the boxes read in one container.
const maxBoxes = 256

// boxes lists the boxes between start and end.
func boxes(s *source, start, end int64) []box {
	var out []box
	for p := start; p+8 <= end && len(out) < maxBoxes; {
		b, next, ok := boxAt(s, p, end)
		if !ok {
			break
		}
		out = append(out, b)
		p = next
	}
	return out
}

// boxAt reads the box at p, which must end by end; next is where the one
// after it starts.
func boxAt(s *source, p, end int64) (b box, next int64, ok bool) {
	h := s.small(p, 8)
	if h == nil {
		return b, 0, false
	}
	size, head := int64(binary.BigEndian.Uint32(h)), int64(8)
	switch size {
	case 0:
		size = end - p
	case 1:
		large := s.small(p+8, 8)
		if large == nil || binary.BigEndian.Uint64(large) > uint64(end-p) {
			return b, 0, false
		}
		size, head = int64(binary.BigEndian.Uint64(large)), 16
	}
	if size < head || size > end-p {
		return b, 0, false
	}
	b = box{typ: string(h[4:8]), start: p + head, end: p + size}
	if b.typ == boxUUID {
		b.uuid = s.small(b.start, 16)
		if b.uuid == nil {
			return b, 0, false
		}
		b.start += 16
	}
	return b, p + size, b.start <= b.end
}

// find is the first box of a type.
func find(bs []box, typ string) (box, bool) {
	for _, b := range bs {
		if b.typ == typ {
			return b, true
		}
	}
	return box{}, false
}

// readCR3 gathers CR3's JPEGs and what CMT1 and CMT2 say.
func readCR3(s *source, facts *tiffFacts) {
	top := boxes(s, 0, s.size)
	for _, b := range top {
		if b.typ == boxUUID && bytes.Equal(b.uuid, uuidPRVW) {
			jpegIn(s, b, facts)
		}
	}
	moov, ok := find(top, "moov")
	if !ok {
		return
	}
	inMoov := boxes(s, moov.start, moov.end)
	for _, b := range inMoov {
		if b.typ == boxUUID && bytes.Equal(b.uuid, uuidCanon) {
			canonBoxes(s, b, facts)
		}
	}
	if trak, ok := find(inMoov, "trak"); ok {
		firstSample(s, trak, facts)
	}
}

// canonBoxes reads Canon's boxes: the TIFFs of CMT1, CMT2 and CMT4, and
// THMB.
func canonBoxes(s *source, canon box, facts *tiffFacts) {
	for _, b := range boxes(s, canon.start, canon.end) {
		switch b.typ {
		case "CMT1":
			readTIFF(s, b.start, facts)
		case "CMT2":
			cmtIFD(s, b.start, facts, ifdExif)
		case "CMT4":
			cmtIFD(s, b.start, facts, ifdGPS)
		case "THMB":
			jpegIn(s, b, facts)
		}
	}
}

// cmtIFD reads CMT2 or CMT4, a TIFF whose IFD0 is the EXIF IFD or the GPS
// IFD, as kind says.
func cmtIFD(s *source, base int64, facts *tiffFacts, kind ifdKind) {
	w, first, ok := newWalk(s, base, facts)
	if !ok {
		return
	}
	w.ifd(first, 0, kind)
}

// jpegLead is how far into a box its JPEG may start: PRVW and THMB put a
// short header of their own before it.
const jpegLead = 256

// jpegIn adds the JPEG inside a box, from its start to the box's end.
func jpegIn(s *source, b box, facts *tiffFacts) {
	lead := s.small(b.start, min(jpegLead, b.end-b.start))
	i := bytes.Index(lead, []byte{0xFF, 0xD8, 0xFF})
	if i >= 0 && len(facts.previews) < maxPreviews {
		facts.previews = append(facts.previews, preview{off: b.start + int64(i), n: b.end - b.start - int64(i)})
	}
}

// firstSample adds the first track's one sample, the full-size JPEG: its
// size from stsz and its place from co64 or stco.
func firstSample(s *source, trak box, facts *tiffFacts) {
	b := trak
	for _, name := range []string{"mdia", "minf", "stbl"} {
		next, ok := find(boxes(s, b.start, b.end), name)
		if !ok {
			return
		}
		b = next
	}
	in := boxes(s, b.start, b.end)
	stsz, ok := find(in, "stsz")
	if !ok {
		return
	}
	n, ok := firstSize(s, stsz)
	if !ok {
		return
	}
	off, ok := chunkOffset(s, in)
	if ok && len(facts.previews) < maxPreviews {
		facts.previews = append(facts.previews, preview{off: off, n: n})
	}
}

// firstSize is the first sample's size from stsz: its one size for every
// sample, or, when that is 0, the first entry of the table of sizes that
// follows (ISO BMFF).
func firstSize(s *source, stsz box) (int64, bool) {
	sz := s.small(stsz.start, 12)
	if sz == nil {
		return 0, false
	}
	if n := binary.BigEndian.Uint32(sz[4:]); n != 0 {
		return int64(n), true
	}
	if binary.BigEndian.Uint32(sz[8:]) == 0 {
		return 0, false
	}
	first := s.small(stsz.start+12, 4)
	if first == nil {
		return 0, false
	}
	return int64(binary.BigEndian.Uint32(first)), true
}

// chunkOffset is the first chunk's offset, from co64 or stco.
func chunkOffset(s *source, stbl []box) (int64, bool) {
	if co64, ok := find(stbl, "co64"); ok {
		if d := s.small(co64.start, 16); d != nil && binary.BigEndian.Uint32(d[4:]) > 0 {
			return int64(binary.BigEndian.Uint64(d[8:]) & (1<<62 - 1)), true
		}
	}
	if stco, ok := find(stbl, "stco"); ok {
		if d := s.small(stco.start, 12); d != nil && binary.BigEndian.Uint32(d[4:]) > 0 {
			return int64(binary.BigEndian.Uint32(d[8:])), true
		}
	}
	return 0, false
}
