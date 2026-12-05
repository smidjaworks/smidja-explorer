package standin

import (
	"bytes"
	"encoding/binary"
	"image"
	"image/color"
	"image/jpeg"
	"slices"
	"strings"
	"testing"
)

// Generated raw-like files for the tests and the fuzzers' seeds: small
// TIFFs, CR3 boxes and RAF headers around JPEGs made here. No third-party
// sample is in the repository (phase4e-spike.md §8).

// tinyJPEG is a baseline JPEG of w by h pixels.
func tinyJPEG(t testing.TB, w, h int) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := range h {
		for x := range w {
			img.Set(x, y, color.RGBA{uint8(x * 7), uint8(y * 5), 90, 255})
		}
	}
	var b bytes.Buffer
	if err := jpeg.Encode(&b, img, nil); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

// losslessJPEG is the start of a lossless JPEG (SOF3), as a raw file
// stores its sensor data: image/jpeg refuses it.
var losslessJPEG = []byte{0xFF, 0xD8, 0xFF, 0xC3, 0, 11, 12, 0x0F, 0xA0, 0x0B, 0xB8, 1, 1, 0x11, 0, 0xFF, 0xD9}

// ent is one IFD entry to write: a SHORT or LONG value, or the offset of
// data written before.
type ent struct {
	tag, typ uint16
	count    uint32
	val      uint32
}

func short(tag uint16, v uint32) ent { return ent{tag, 3, 1, v} }
func long(tag uint16, v uint32) ent  { return ent{tag, 4, 1, v} }

// byteOf is a BYTE entry of one value, which sits first in the entry's
// four bytes of value.
func (f *tiffFile) byteOf(tag uint16, v byte) ent {
	if f.bo == binary.ByteOrder(binary.BigEndian) {
		return ent{tag, 1, 1, uint32(v) << 24}
	}
	return ent{tag, 1, 1, uint32(v)}
}

// tiffFile builds a TIFF bottom up: data first, then the IFDs that name
// it, then the header's first offset.
type tiffFile struct {
	bo binary.ByteOrder
	b  []byte
}

func newTIFF(bo binary.ByteOrder, magic uint16) *tiffFile {
	f := &tiffFile{bo: bo, b: make([]byte, 8)}
	if bo == binary.LittleEndian {
		copy(f.b, "II")
	} else {
		copy(f.b, "MM")
	}
	bo.PutUint16(f.b[2:], magic)
	return f
}

// blob appends data and returns its offset.
func (f *tiffFile) blob(data []byte) uint32 {
	if len(f.b)%2 == 1 {
		f.b = append(f.b, 0)
	}
	off := uint32(len(f.b))
	f.b = append(f.b, data...)
	return off
}

// longs appends LONG values and returns their offset.
func (f *tiffFile) longs(vs ...uint32) uint32 {
	d := make([]byte, 4*len(vs))
	for i, v := range vs {
		f.bo.PutUint32(d[4*i:], v)
	}
	return f.blob(d)
}

// text is an ASCII entry of s and its NUL: in the entry when it fits,
// else appended.
func (f *tiffFile) text(tag uint16, s string) ent {
	d := append([]byte(s), 0)
	if len(d) <= 4 {
		return ent{tag, 2, uint32(len(d)), f.bo.Uint32(append(d, make([]byte, 4-len(d))...))}
	}
	return ent{tag, 2, uint32(len(d)), f.blob(d)}
}

// rationals is a RATIONAL (typ 5) or SRATIONAL (typ 10) entry of the
// numerator and denominator pairs, appended.
func (f *tiffFile) rationals(tag, typ uint16, pairs ...uint32) ent {
	return ent{tag, typ, uint32(len(pairs) / 2), f.longs(pairs...)}
}

// ifd appends an IFD and returns its offset.
func (f *tiffFile) ifd(next uint32, es ...ent) uint32 {
	d := make([]byte, 2+12*len(es)+4)
	f.bo.PutUint16(d, uint16(len(es)))
	for i, e := range es {
		p := d[2+12*i:]
		f.bo.PutUint16(p, e.tag)
		f.bo.PutUint16(p[2:], e.typ)
		f.bo.PutUint32(p[4:], e.count)
		if e.typ == 3 && e.count == 1 {
			f.bo.PutUint16(p[8:], uint16(e.val))
		} else {
			f.bo.PutUint32(p[8:], e.val)
		}
	}
	f.bo.PutUint32(d[len(d)-4:], next)
	return f.blob(d)
}

// first sets IFD0's offset and returns the file.
func (f *tiffFile) first(off uint32) []byte {
	f.bo.PutUint32(f.b[4:], off)
	return f.b
}

// cr2Like is a CR2-like file: IFD0 is the full-size image's IFD, holding a
// 64x48 JPEG preview as one strip, turned by orient; IFD1 a 16x12
// thumbnail; IFD2 the sensor data as a lossless JPEG; the EXIF IFD says
// "uncalibrated" colour, as a Canon set to Adobe RGB does.
func cr2Like(t testing.TB, orient uint32) []byte {
	f := newTIFF(binary.LittleEndian, 42)
	big, small := tinyJPEG(t, 64, 48), tinyJPEG(t, 16, 12)
	bigAt, smallAt, rawAt := f.blob(big), f.blob(small), f.blob(losslessJPEG)
	exif := f.ifd(0, short(tagColorSpace, 0xFFFF), long(tagPixelX, 4000), long(tagPixelY, 3000))
	ifd2 := f.ifd(0, short(tagCompression, 6), long(tagStripOffsets, rawAt), long(tagStripByteCounts, uint32(len(losslessJPEG))))
	ifd1 := f.ifd(ifd2, long(tagJPEGOffset, smallAt), long(tagJPEGLength, uint32(len(small))))
	ifd0 := f.ifd(ifd1,
		short(tagWidth, 4000), short(tagHeight, 3000), short(tagCompression, 6),
		long(tagStripOffsets, bigAt), short(tagOrientation, orient), long(tagStripByteCounts, uint32(len(big))),
		long(tagExifIFD, exif),
	)
	return f.first(ifd0)
}

// exifRawLike is a big-endian raw-like file whose IFD0 holds a 32x24
// preview and the camera, its EXIF IFD the exposure, the dates and the
// lens, and its GPS IFD the place; IFD1 says another make, which is not
// the file's.
func exifRawLike(t testing.TB) []byte {
	f := newTIFF(binary.BigEndian, 42)
	pic := tinyJPEG(t, 32, 24)
	picAt := f.blob(pic)
	exif := f.ifd(0,
		f.rationals(0x829A, 5, 1, 250), f.rationals(0x829D, 5, 28, 10), short(0x8827, 400),
		f.text(0x9003, "2024:09:03 14:22:05"), f.text(0x9011, "+02:00"),
		f.rationals(0x9204, 10, 0xFFFFFFFF, 3), short(0x9207, 5), f.rationals(0x920A, 5, 50, 1),
		f.text(0xA434, "RF 50mm F1.8 STM"),
	)
	gps := f.ifd(0,
		f.text(0x0001, "N"), f.rationals(0x0002, 5, 48, 1, 8, 1, 5496, 100),
		f.text(0x0003, "E"), f.rationals(0x0004, 5, 17, 1, 6, 1, 2772, 100),
		f.byteOf(0x0005, 1), f.rationals(0x0006, 5, 4300, 10),
	)
	ifd1 := f.ifd(0, f.text(0x010F, "Other make"))
	ifd0 := f.ifd(ifd1,
		f.text(0x010F, "Canon"), f.text(0x0110, "Canon EOS R6"), long(tagJPEGOffset, picAt),
		long(tagJPEGLength, uint32(len(pic))), f.text(0x013B, "    "),
		f.text(0x8298, strings.Repeat("(c) M. Ilves. ", 10)), long(tagExifIFD, exif), long(tagGPSIFD, gps),
	)
	return f.first(ifd0)
}

// withExif is a JPEG with an EXIF APP1 holding the TIFF tiff after its
// SOI.
func withExif(pic, tiff []byte) []byte {
	seg := []byte{0xFF, 0xE1, 0, 0}
	seg = append(append(seg, exifTag...), tiff...)
	binary.BigEndian.PutUint16(seg[2:], uint16(len(seg)-2))
	return slices.Concat(pic[:2], seg, pic[2:])
}

// dngLike is a DNG-like file: IFD0 a 16x12 preview, and SubIFDs holding
// the raw image (lossless, with its crop size) and a 48x32 preview in
// Adobe RGB.
func dngLike(t testing.TB) []byte {
	f := newTIFF(binary.LittleEndian, 42)
	small, big := tinyJPEG(t, 16, 12), tinyJPEG(t, 48, 32)
	smallAt, bigAt, rawAt := f.blob(small), f.blob(big), f.blob(losslessJPEG)
	crop := f.longs(3000, 2000)
	raw := f.ifd(0, long(tagNewSubFileType, 0), short(tagWidth, 3040), short(tagHeight, 2016),
		short(tagCompression, 7), long(tagStripOffsets, rawAt), long(tagStripByteCounts, uint32(len(losslessJPEG))),
		ent{tagDefaultCropSize, 4, 2, crop})
	prev := f.ifd(0, long(tagNewSubFileType, 1), short(tagCompression, 7), long(tagStripOffsets, bigAt),
		long(tagStripByteCounts, uint32(len(big))), short(tagPreviewColorSpace, 3))
	subs := f.longs(raw, prev)
	ifd0 := f.ifd(0, long(tagNewSubFileType, 1), short(tagCompression, 7), long(tagStripOffsets, smallAt),
		short(tagOrientation, 1), long(tagStripByteCounts, uint32(len(small))), ent{tagSubIFDs, 4, 2, subs})
	return f.first(ifd0)
}

// nefLike is a big-endian NEF-like file whose largest JPEG is in the
// preview IFD of Nikon's maker note, a TIFF of its own.
func nefLike(t testing.TB) []byte {
	note := newTIFF(binary.BigEndian, 42)
	big := tinyJPEG(t, 40, 30)
	bigAt := note.blob(big)
	prev := note.ifd(0, long(tagJPEGOffset, bigAt), long(tagJPEGLength, uint32(len(big))))
	inner := note.first(note.ifd(0, long(tagNikonPreviewIFD, prev)))
	maker := append([]byte("Nikon\x00\x02\x10\x00\x00"), inner...)

	f := newTIFF(binary.BigEndian, 42)
	thumb := tinyJPEG(t, 16, 12)
	thumbAt, makerAt := f.blob(thumb), f.blob(maker)
	exif := f.ifd(0, ent{tagMakerNote, 7, uint32(len(maker)), makerAt})
	ifd0 := f.ifd(0, long(tagNewSubFileType, 1), short(tagOrientation, 8), long(tagJPEGOffset, thumbAt),
		long(tagJPEGLength, uint32(len(thumb))), long(tagExifIFD, exif))
	return f.first(ifd0)
}

// rafLike is a RAF-like file: the header, a 32x24 JPEG whose own EXIF
// names the make, and the records that say the image is 300 by 200,
// height first.
func rafLike(t testing.TB) []byte {
	own := newTIFF(binary.LittleEndian, 42)
	pic := withExif(tinyJPEG(t, 32, 24), own.first(own.ifd(0, own.text(0x010F, "FUJIFILM"))))
	b := make([]byte, 100)
	copy(b, rafMagic)
	be := binary.BigEndian
	be.PutUint32(b[84:], uint32(len(b)))
	be.PutUint32(b[88:], uint32(len(pic)))
	b = append(b, pic...)
	records := []byte{0, 0, 0, 2, 0x01, 0x00, 0, 4, 0x01, 0x00, 0x01, 0x40, 0x01, 0x11, 0, 4, 0, 200, 1, 44}
	be.PutUint32(b[92:], uint32(len(b)))
	be.PutUint32(b[96:], uint32(len(records)))
	return append(b, records...)
}

// isoBox is a box of the ISO base media format.
func isoBox(typ string, parts ...[]byte) []byte {
	body := bytes.Join(parts, nil)
	b := binary.BigEndian.AppendUint32(nil, uint32(8+len(body)))
	return append(append(b, typ...), body...)
}

// cr3Like is a CR3-like file: CMT1 turned by orient 6 and naming the
// make, CMT2 the ISO, CMT4 the latitude's side, THMB 16x12, PRVW 32x24 and the first track's sample 56x40, placed by co64.
func cr3Like(t testing.TB) []byte { return cr3Of(t, false) }

// cr3Of is cr3Like, its first track's size in stsz's table of sizes, with
// stsz's one size 0, when tabled.
func cr3Of(t testing.TB, tabled bool) []byte {
	cmt1 := newTIFF(binary.LittleEndian, 42)
	cmt1Data := cmt1.first(cmt1.ifd(0, short(tagWidth, 5600), short(tagHeight, 4000), short(tagOrientation, 6),
		cmt1.text(0x010F, "Canon")))
	cmt2 := newTIFF(binary.LittleEndian, 42)
	cmt2Data := cmt2.first(cmt2.ifd(0, short(0x8827, 800)))
	cmt4 := newTIFF(binary.LittleEndian, 42)
	cmt4Data := cmt4.first(cmt4.ifd(0, cmt4.text(0x0001, "S")))
	thmb := append(make([]byte, 16), tinyJPEG(t, 16, 12)...)
	canon := isoBox("uuid", uuidCanon, isoBox("CMT1", cmt1Data), isoBox("CMT2", cmt2Data),
		isoBox("CMT4", cmt4Data), isoBox("THMB", thmb))
	full := tinyJPEG(t, 56, 40)
	prvw := isoBox("uuid", uuidPRVW, make([]byte, 8), isoBox("PRVW", make([]byte, 16), tinyJPEG(t, 32, 24)))
	ftyp := isoBox("ftyp", []byte("crx "), make([]byte, 4))
	sample := func(at uint64) []byte {
		size := binary.BigEndian.AppendUint32(nil, uint32(len(full)))
		stsz := isoBox("stsz", make([]byte, 4), size, []byte{0, 0, 0, 1})
		if tabled {
			stsz = isoBox("stsz", make([]byte, 4), make([]byte, 4), []byte{0, 0, 0, 1}, size)
		}
		co64 := isoBox("co64", make([]byte, 4), []byte{0, 0, 0, 1}, binary.BigEndian.AppendUint64(nil, at))
		return isoBox("trak", isoBox("mdia", isoBox("minf", isoBox("stbl", stsz, co64))))
	}
	moov := isoBox("moov", canon, sample(0))
	at := uint64(len(ftyp) + len(moov) + len(prvw) + 8)
	moov = isoBox("moov", canon, sample(at))
	return bytes.Join([][]byte{ftyp, moov, prvw, isoBox("mdat", full)}, nil)
}
