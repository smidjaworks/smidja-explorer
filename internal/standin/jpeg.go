package standin

import (
	"bytes"
	"context"
	_ "embed"
	"encoding/binary"
	"image/jpeg"
)

// preview is a JPEG a container holds.
type preview struct {
	off, n int64
	// adobe says the container names its colours Adobe RGB (DNG's
	// PreviewColorSpace 3).
	adobe bool
	w, h  int // of its frame, once measured
}

// maxPreviews is the most candidates one file may offer; the rest are not
// looked at.
const maxPreviews = 32

// measure reads a candidate's frame header. Only a baseline or progressive
// JPEG is taken: a raw file's lossless JPEG (SOF3) holds sensor data, not a
// picture, and image/jpeg refuses it. Its size must be sane, as a .clip's
// preview's (pictureSize).
func (s *source) measure(p *preview) bool {
	if p.n > MaxPreview {
		return false
	}
	sec, ok := s.section(p.off, p.n)
	if !ok {
		return false
	}
	cfg, err := jpeg.DecodeConfig(sec)
	if err != nil || !sane(int64(cfg.Width), int64(cfg.Height)) {
		return false
	}
	p.w, p.h = cfg.Width, cfg.Height
	return true
}

// largest is the largest JPEG among the candidates, by area; ok is false
// when none reads as one.
func (s *source) largest(ctx context.Context, cands []preview) (best preview, ok bool) {
	for i, p := range cands {
		if i >= maxPreviews || ctx.Err() != nil {
			break
		}
		if s.measure(&p) && (!ok || p.w*p.h > best.w*best.h) {
			best, ok = p, true
		}
	}
	return best, ok
}

// segment is one marker segment of a JPEG's header, from its 0xFF to its
// end.
type segment struct {
	marker     byte
	start, end int
}

// maxSegments bounds the walk of a JPEG's header.
const maxSegments = 512

// header walks a JPEG's segments up to its scan; scan is where the scan's
// marker starts. ok is false when the header does not read.
func header(d []byte) (segs []segment, scan int, ok bool) {
	if len(d) < 4 || d[0] != 0xFF || d[1] != 0xD8 {
		return nil, 0, false
	}
	for i := 2; len(segs) < maxSegments; {
		g, ok := segmentAt(d, i)
		switch {
		case !ok:
			return nil, 0, false
		case g.marker == 0xDA:
			return segs, g.start, true
		}
		segs = append(segs, g)
		i = g.end
	}
	return nil, 0, false
}

// segmentAt is the segment at i, after any fill bytes; ok is false when
// it does not read.
func segmentAt(d []byte, i int) (segment, bool) {
	for i+1 < len(d) && d[i] == 0xFF && d[i+1] == 0xFF {
		i++ // fill bytes
	}
	if i+1 >= len(d) || d[i] != 0xFF {
		return segment{}, false
	}
	m := d[i+1]
	if m == 0xDA || m == 0x01 || (m >= 0xD0 && m <= 0xD7) { // no length
		return segment{m, i, i + 2}, true
	}
	if i+4 > len(d) {
		return segment{}, false
	}
	end := i + 2 + int(binary.BigEndian.Uint16(d[i+2:]))
	if end < i+4 || end > len(d) {
		return segment{}, false
	}
	return segment{m, i, end}, true
}

// payload is a segment's content after its marker and length.
func (g segment) payload(d []byte) []byte {
	if g.end-g.start < 4 {
		return nil
	}
	return d[g.start+4 : g.end]
}

var (
	exifTag = []byte("Exif\x00\x00")
	iccTag  = []byte("ICC_PROFILE\x00")
)

// isExif says whether a segment is an EXIF APP1.
func (g segment) isExif(d []byte) bool {
	return g.marker == 0xE1 && bytes.HasPrefix(g.payload(d), exifTag)
}

// ownFacts are what a JPEG's own EXIF says: its orientation and colour.
func ownFacts(d []byte) tiffFacts {
	var f tiffFacts
	segs, _, ok := header(d)
	if !ok {
		return f
	}
	for _, g := range segs {
		if g.isExif(d) {
			exif := g.payload(d)[len(exifTag):]
			readTIFF(&source{r: bytes.NewReader(exif), size: int64(len(exif))}, 0, &f)
			return f
		}
	}
	return f
}

// finish puts what the stand-in must carry into its header: the original's
// orientation as an EXIF APP1 in place of the JPEG's own, when orient is
// 1 to 8, and profile as APP2 segments when it is not empty and the JPEG
// has no profile. A header that does not read is left as it is. d is the
// caller's no more: its header may be written over.
func finish(d []byte, orient int, profile []byte) []byte {
	return finishIn(d, 0, orient, profile)
}

// finishIn is finish of the JPEG at buf[at:], where the bytes before at
// are free: the new header is written over the old one and into them when
// it fits, so the scan is not copied, and into a new slice when it does
// not. The bytes are the same either way.
func finishIn(buf []byte, at, orient int, profile []byte) []byte {
	d := buf[at:]
	segs, scan, ok := header(d)
	if !ok {
		return d
	}
	turn := orient >= 1 && orient <= 8
	addProfile := len(profile) > 0 && len(profile) <= maxProfile && !hasProfile(d, segs)
	if !turn && !addProfile {
		return d
	}
	head := newHeader(d, segs, scan, orient, turn, addProfile, profile)
	if start := at + scan - len(head); start >= 0 {
		copy(buf[start:], head)
		return buf[start:]
	}
	out := make([]byte, 0, len(head)+len(d)-scan)
	out = append(out, head...)
	return append(out, d[scan:]...)
}

// newHeader is the JPEG's header up to its scan as finish makes it: the
// JFIF first, the orientation, the profile, then the other segments less
// the JPEG's own EXIF when the orientation is written.
func newHeader(d []byte, segs []segment, scan, orient int, turn, addProfile bool, profile []byte) []byte {
	out := make([]byte, 0, scan+len(profile)+64)
	out = append(out, 0xFF, 0xD8)
	i := 0
	for ; i < len(segs) && segs[i].marker == 0xE0; i++ { // JFIF stays first
		out = append(out, d[segs[i].start:segs[i].end]...)
	}
	if turn {
		out = append(out, exifSegment(uint16(orient))...)
	}
	if addProfile {
		out = appendICC(out, profile)
	}
	for _, g := range segs[i:] {
		if !turn || !g.isExif(d) {
			out = append(out, d[g.start:g.end]...)
		}
	}
	return out
}

// hasProfile says whether a JPEG embeds an ICC profile.
func hasProfile(d []byte, segs []segment) bool {
	for _, g := range segs {
		if g.marker == 0xE2 && bytes.HasPrefix(g.payload(d), iccTag) {
			return true
		}
	}
	return false
}

// exifSegment is a minimal EXIF APP1 holding only the orientation.
func exifSegment(orient uint16) []byte {
	seg := []byte{0xFF, 0xE1, 0, 0}
	seg = append(seg, exifTag...)
	seg = append(seg, 'M', 'M', 0, 42, 0, 0, 0, 8)  // TIFF header, IFD0 at 8
	seg = append(seg, 0, 1)                         // one entry
	seg = append(seg, 0x01, 0x12, 0, 3, 0, 0, 0, 1) // Orientation, SHORT, one value
	seg = binary.BigEndian.AppendUint16(seg, orient)
	seg = append(seg, 0, 0, 0, 0, 0, 0) // the value's padding; no next IFD
	binary.BigEndian.PutUint16(seg[2:], uint16(len(seg)-2))
	return seg
}

// iccPart is the most of a profile one APP2 holds: a segment's 65,533
// bytes less its tag and its two numbers.
const iccPart = 0xFFFF - 2 - 12 - 2

// maxProfile is the largest profile put into a stand-in: 255 parts.
const maxProfile = 255 * iccPart

// appendICC appends a profile of at most maxProfile bytes as APP2
// segments, numbered from 1.
func appendICC(out, profile []byte) []byte {
	count := (len(profile) + iccPart - 1) / iccPart
	for n := 1; len(profile) > 0; n++ {
		part := profile[:min(len(profile), iccPart)]
		profile = profile[len(part):]
		start := len(out)
		out = append(out, 0xFF, 0xE2, 0, 0)
		out = append(out, iccTag...)
		out = append(out, byte(n), byte(count))
		out = append(out, part...)
		binary.BigEndian.PutUint16(out[start+2:], uint16(len(out)-start-2))
	}
	return out
}

// adobeRGB is a profile compatible with Adobe RGB (1998):
// AdobeCompat-v2.icc of saucecontrol's Compact ICC Profiles, CC0-1.0
// (profiles/CC0.txt).
//
//go:embed profiles/AdobeCompat-v2.icc
var adobeRGB []byte
