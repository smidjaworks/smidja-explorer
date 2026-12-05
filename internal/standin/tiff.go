package standin

import (
	"bytes"
	"encoding/binary"
)

// The TIFF walker of the raw formats built on TIFF (CR2, NEF, ARW, DNG,
// ORF, RW2, PEF and the others): IFD chains, SubIFDs, the EXIF and interop
// IFDs, the GPS IFD and Nikon's maker note with its preview IFD,
// gathering every JPEG they point to, what the file says of its size,
// orientation and colour, and its own EXIF for the viewer's panel
// (exif.go).

// tiffFacts is what a walk found.
type tiffFacts struct {
	orientation int  // the first IFD's, 0 when none says
	adobe       bool // EXIF ColorSpace "uncalibrated" or InteropIndex R03: Adobe RGB
	// exifW and exifH are EXIF's PixelXDimension and PixelYDimension.
	exifW, exifH int
	// cropW and cropH are DNG's DefaultCropSize: the image's size.
	cropW, cropH int
	// mainW and mainH are the largest full-size image IFD's.
	mainW, mainH int
	previews     []preview
	// meta is the file's own EXIF in the probe's form (exif.go); ifd0
	// says the first IFD of the file's chain was read for it.
	meta map[string]string
	ifd0 bool
}

// maxSide is the longest side a file may name; a larger one is a broken
// or crafted file, and leaving it out keeps the areas compared in range.
const maxSide = 1 << 18

// sane says whether w by h is a size a picture may have.
func sane(w, h int64) bool { return w > 0 && h > 0 && w <= maxSide && h <= maxSide }

// original is the camera's image size as stored, unturned; 0 when the file
// does not say.
func (f *tiffFacts) original() (w, h int) {
	switch {
	case f.cropW > 0 && f.cropH > 0:
		return f.cropW, f.cropH
	case f.exifW > 0 && f.exifH > 0:
		return f.exifW, f.exifH
	}
	return f.mainW, f.mainH
}

// The walk's bounds: a crafted file loops or nests to stop here.
const (
	maxIFDs    = 64   // IFDs read in one file
	maxEntries = 1024 // entries in one IFD
	maxDepth   = 4    // IFDs below IFDs
	maxChain   = 16   // IFDs in one chain
	maxValues  = 64   // values read of one entry
)

// The kinds of IFD a walk reads.
type ifdKind int

const (
	ifdMain ifdKind = iota // the file's own chain
	ifdSub                 // a SubIFD
	ifdExif
	ifdInterop
	ifdMaker   // Nikon's maker note
	ifdPreview // the maker note's preview IFD
	ifdGPS
)

// TIFF tags the walk reads.
const (
	tagNewSubFileType    = 0x00FE
	tagWidth             = 0x0100
	tagHeight            = 0x0101
	tagCompression       = 0x0103
	tagStripOffsets      = 0x0111
	tagOrientation       = 0x0112
	tagStripByteCounts   = 0x0117
	tagSubIFDs           = 0x014A
	tagJPEGOffset        = 0x0201
	tagJPEGLength        = 0x0202
	tagExifIFD           = 0x8769
	tagGPSIFD            = 0x8825
	tagMakerNote         = 0x927C
	tagColorSpace        = 0xA001
	tagPixelX            = 0xA002
	tagPixelY            = 0xA003
	tagInteropIFD        = 0xA005
	tagDefaultCropSize   = 0xC620
	tagPreviewColorSpace = 0xC71A
	tagInteropIndex      = 0x0001 // in the interop IFD
	tagNikonPreviewIFD   = 0x0011 // in Nikon's maker note
	tagJpgFromRaw        = 0x002E // Panasonic's RW2, in IFD0
)

// entry is one IFD entry.
type entry struct {
	typ   uint16
	count uint32
	raw   [4]byte // the value, or its offset when it does not fit
}

// tiffWalk is one TIFF structure being read: a file, or a TIFF inside one
// (CR3's CMT boxes, Nikon's maker note, a JPEG's EXIF).
type tiffWalk struct {
	s     *source
	base  int64 // where the TIFF header is; offsets are from it
	bo    binary.ByteOrder
	seen  map[int64]bool // IFDs read, by their place in the file
	read  *int           // IFDs read in this file, shared with the TIFFs inside it
	facts *tiffFacts
}

// openTIFF reads the TIFF header at base: its byte order and the offset of
// IFD0. ok is false when there is none. Olympus (IIRO, IIRS, MMOR) and
// Panasonic (IIU) write their own magic number in place of 42.
func openTIFF(s *source, base int64) (w tiffWalk, first int64, ok bool) {
	h := s.small(base, 8)
	if h == nil {
		return w, 0, false
	}
	switch string(h[:2]) {
	case "II":
		w.bo = binary.LittleEndian
	case "MM":
		w.bo = binary.BigEndian
	default:
		return w, 0, false
	}
	switch w.bo.Uint16(h[2:]) {
	case 42, 0x4F52, 0x5352, 0x55:
	default:
		return w, 0, false
	}
	w.s, w.base = s, base
	return w, int64(w.bo.Uint32(h[4:])), true
}

// readTIFF walks the TIFF at base into facts; it finds nothing, and
// returns false, when base holds no TIFF.
func readTIFF(s *source, base int64, facts *tiffFacts) bool {
	w, first, ok := newWalk(s, base, facts)
	if !ok {
		return false
	}
	w.chain(first, 0, ifdMain)
	return true
}

// newWalk is a walk of the TIFF at base into facts, with its own count of
// entries read and IFDs seen, and its first IFD's offset; ok is false when
// base holds no TIFF.
func newWalk(s *source, base int64, facts *tiffFacts) (tiffWalk, int64, bool) {
	w, first, ok := openTIFF(s, base)
	if !ok {
		return w, 0, false
	}
	read := 0
	w.seen, w.read, w.facts = map[int64]bool{}, &read, facts
	return w, first, true
}

// chain reads an IFD and the ones its next offsets name.
func (w *tiffWalk) chain(off int64, depth int, kind ifdKind) {
	for i := 0; off != 0 && i < maxChain; i++ {
		off = w.ifd(off, depth, kind)
	}
}

// ifd reads one IFD and returns the next one's offset, 0 at the end or
// when it is refused.
func (w *tiffWalk) ifd(off int64, depth int, kind ifdKind) int64 {
	at := w.base + off
	if off <= 0 || depth > maxDepth || *w.read >= maxIFDs || w.seen[at] {
		return 0
	}
	w.seen[at] = true
	*w.read++
	nb := w.s.small(at, 2)
	if nb == nil {
		return 0
	}
	n := int64(w.bo.Uint16(nb))
	if n == 0 || n > maxEntries {
		return 0
	}
	buf := w.s.small(at+2, n*12+4)
	if buf == nil {
		return 0
	}
	es := make(map[uint16]entry, n)
	for i := range n {
		b := buf[i*12:]
		tag := w.bo.Uint16(b)
		if _, dup := es[tag]; !dup {
			e := entry{typ: w.bo.Uint16(b[2:]), count: w.bo.Uint32(b[4:])}
			copy(e.raw[:], b[8:12])
			es[tag] = e
		}
	}
	w.collect(es, depth, kind)
	return int64(w.bo.Uint32(buf[n*12:]))
}

// typeSize is the size of one value of a TIFF type; 0 for a type the walk
// does not read as numbers.
func typeSize(typ uint16) int64 {
	switch typ {
	case 1, 2, 6, 7: // BYTE, ASCII, SBYTE, UNDEFINED
		return 1
	case 3, 8: // SHORT, SSHORT
		return 2
	case 4, 9, 13: // LONG, SLONG, IFD
		return 4
	case 5, 10: // RATIONAL, SRATIONAL: read as text (exif.go), never as numbers
		return 8
	}
	return 0
}

// data is an entry's bytes: in the entry, or where its offset says. Text
// may be up to maxText bytes, other values up to maxValues.
func (w *tiffWalk) data(e entry) []byte {
	size := typeSize(e.typ) * int64(e.count)
	if size == 0 || (e.typ != 2 && e.count > maxValues) || e.count > maxText {
		return nil
	}
	if size <= 4 {
		return e.raw[:size]
	}
	return w.s.small(w.base+int64(w.bo.Uint32(e.raw[:])), size)
}

// values are an entry's values as numbers: BYTE, SHORT, LONG or IFD.
func (w *tiffWalk) values(e entry) []int64 {
	d := w.data(e)
	size := typeSize(e.typ)
	if d == nil || e.typ == 2 || e.typ == 7 {
		return nil
	}
	out := make([]int64, 0, e.count)
	for i := int64(0); i+size <= int64(len(d)); i += size {
		switch size {
		case 1:
			out = append(out, int64(d[i]))
		case 2:
			out = append(out, int64(w.bo.Uint16(d[i:])))
		case 4:
			out = append(out, int64(w.bo.Uint32(d[i:])))
		}
	}
	return out
}

// value is an entry's first value; ok is false when it has none.
func (w *tiffWalk) value(es map[uint16]entry, tag uint16) (int64, bool) {
	e, ok := es[tag]
	if !ok {
		return 0, false
	}
	v := w.values(e)
	if len(v) == 0 {
		return 0, false
	}
	return v[0], true
}

// text is an ASCII entry's text without its trailing NULs.
func (w *tiffWalk) text(e entry) string {
	if e.typ != 2 {
		return ""
	}
	return string(bytes.TrimRight(w.data(e), "\x00"))
}

// collect takes what an IFD says, then reads the IFDs it points to.
func (w *tiffWalk) collect(es map[uint16]entry, depth int, kind ifdKind) {
	switch kind {
	case ifdExif:
		w.exif(es)
		w.fields(es, exifFields)
	case ifdGPS:
		w.fields(es, gpsFields)
		w.altitudeRef(es)
		return
	case ifdInterop:
		if e, ok := es[tagInteropIndex]; ok && w.text(e) == "R03" {
			w.facts.adobe = true
		}
		return
	default:
		if kind == ifdMain && !w.facts.ifd0 {
			w.facts.ifd0 = true
			w.fields(es, ifd0Fields)
		}
		w.image(es, kind)
	}
	w.follow(es, depth, kind)
}

// exif takes the EXIF IFD's colour space and image size.
func (w *tiffWalk) exif(es map[uint16]entry) {
	if cs, ok := w.value(es, tagColorSpace); ok && cs == 0xFFFF {
		w.facts.adobe = true
	}
	x, okX := w.value(es, tagPixelX)
	y, okY := w.value(es, tagPixelY)
	if okX && okY && sane(x, y) {
		w.facts.exifW, w.facts.exifH = int(x), int(y)
	}
}

// image takes an image IFD's orientation, size and JPEG.
func (w *tiffWalk) image(es map[uint16]entry, kind ifdKind) {
	f := w.facts
	if o, ok := w.value(es, tagOrientation); ok && f.orientation == 0 && kind == ifdMain {
		f.orientation = int(o)
	}
	if e, ok := es[tagDefaultCropSize]; ok {
		if v := w.values(e); len(v) == 2 && sane(v[0], v[1]) {
			f.cropW, f.cropH = int(v[0]), int(v[1])
		}
	}
	sub, _ := w.value(es, tagNewSubFileType) // 0 when absent: the full-size image
	if sub == 0 && (kind == ifdMain || kind == ifdSub) {
		wd, _ := w.value(es, tagWidth)
		ht, _ := w.value(es, tagHeight)
		if sane(wd, ht) && wd*ht > int64(f.mainW)*int64(f.mainH) {
			f.mainW, f.mainH = int(wd), int(ht)
		}
	}
	w.previewsOf(es)
}

// previewsOf adds the IFD's JPEG to the candidates: named by
// JPEGInterchangeFormat, as one JPEG-compressed strip, or as Panasonic's
// JpgFromRaw.
func (w *tiffWalk) previewsOf(es map[uint16]entry) {
	cs, _ := w.value(es, tagPreviewColorSpace)
	add := func(off, n int64) {
		if len(w.facts.previews) < maxPreviews {
			w.facts.previews = append(w.facts.previews, preview{off: w.base + off, n: n, adobe: cs == 3})
		}
	}
	if off, ok := w.value(es, tagJPEGOffset); ok {
		n, _ := w.value(es, tagJPEGLength)
		add(off, n)
	} else if comp, _ := w.value(es, tagCompression); comp == 6 || comp == 7 {
		offs, lens := w.values(es[tagStripOffsets]), w.values(es[tagStripByteCounts])
		if len(offs) == 1 && len(lens) == 1 {
			add(offs[0], lens[0])
		}
	}
	if e, ok := es[tagJpgFromRaw]; ok && e.typ == 7 {
		add(int64(w.bo.Uint32(e.raw[:])), int64(e.count))
	}
}

// follow reads the IFDs an IFD points to: SubIFDs, EXIF, interop, the
// maker note, the maker note's preview.
func (w *tiffWalk) follow(es map[uint16]entry, depth int, kind ifdKind) {
	if e, ok := es[tagSubIFDs]; ok {
		for _, off := range w.values(e) {
			w.chain(off, depth+1, ifdSub)
		}
	}
	if off, ok := w.value(es, tagExifIFD); ok {
		w.ifd(off, depth+1, ifdExif)
	}
	if off, ok := w.value(es, tagGPSIFD); ok && kind == ifdMain {
		w.ifd(off, depth+1, ifdGPS)
	}
	if off, ok := w.value(es, tagInteropIFD); ok && kind == ifdExif {
		w.ifd(off, depth+1, ifdInterop)
	}
	if e, ok := es[tagMakerNote]; ok && kind == ifdExif {
		w.makerNote(e, depth+1)
	}
	if off, ok := w.value(es, tagNikonPreviewIFD); ok && kind == ifdMaker {
		w.ifd(off, depth+1, ifdPreview)
	}
}

// makerNote reads Nikon's maker note: "Nikon\0", a version, and a TIFF of
// its own whose offsets start at its header. Other makers' notes are not
// read.
func (w *tiffWalk) makerNote(e entry, depth int) {
	if e.typ != 7 || e.count < 18 {
		return
	}
	at := w.base + int64(w.bo.Uint32(e.raw[:]))
	head := w.s.small(at, 10)
	if head == nil || !bytes.Equal(head[:6], []byte("Nikon\x00")) {
		return
	}
	mt, first, ok := openTIFF(w.s, at+10)
	if !ok {
		return
	}
	mt.seen, mt.read, mt.facts = w.seen, w.read, w.facts
	mt.chain(first, depth, ifdMaker)
}
