package standin

import (
	"context"
	"encoding/binary"
	"io"
)

// BMP reads Windows bitmaps (.bmp): the worker's libvips has no loader for
// them. The header of every version (OS/2's core header, Windows' 40-byte
// one and its versions 2 to 5) is read, and the pixels at 1, 2, 4, 8, 16,
// 24 and 32 bits, uncompressed, as bit fields or RLE, a row at a time and
// box-sampled to DrawnSide (bmprows.go, bmprle.go). A bitmap that holds a
// JPEG or a PNG gives it as it is. The stand-in is the whole picture, not
// a preview, so its source is SourceWhole and the screens show the file
// as one the worker read.
type BMP struct{}

func (BMP) Name() string { return "bmp" }

func (BMP) Version() int { return 1 }

func (BMP) Extensions() []string { return []string{"bmp"} }

// The compressions of a bitmap's header.
const (
	bmpRGB       = 0
	bmpRLE8      = 1
	bmpRLE4      = 2
	bmpBitFields = 3
	bmpJPEG      = 4
	bmpPNG       = 5
	bmpAlphaBits = 6
)

// The sizes of the headers: OS/2's core header, Windows' first, and the
// first that holds the masks, the alpha mask, and the colour space (V5's
// profile).
const (
	bmpFileHeader = 14
	bmpCore       = 12
	bmpInfo       = 40
	bmpMasks      = 52
	bmpAlphaMask  = 56
	bmpV5         = 124
	bmpMaxHeader  = 1024
)

// maxRLEPixels is the largest RLE picture read: a few bytes of runs and
// jumps cover any number of rows, so its size, not the file's, is the
// work it costs.
const maxRLEPixels = 1 << 28

// bmpFile is what the header says of a bitmap.
type bmpFile struct {
	s           *source
	head        []byte // the info header
	w, h        int
	topDown     bool
	bpp, comp   int
	data, size  int64 // where the pixels are, and their length when the header says it
	palette     [][4]byte
	masks       [4]uint32 // red, green, blue, alpha; 0 for none
	profile     []byte
	headerBytes int
}

func (BMP) Extract(ctx context.Context, r io.ReaderAt, size int64) (Picture, error) {
	f, err := readBMP(&source{r: r, size: size})
	if err != nil {
		return Picture{}, err
	}
	if f.comp == bmpJPEG || f.comp == bmpPNG {
		return f.embedded()
	}
	img, err := f.decode(ctx)
	if err != nil {
		return Picture{}, err
	}
	data, err := encodePicture(img, false, f.profile)
	if err != nil {
		return Picture{}, err
	}
	b := img.Bounds()
	about := About{Width: f.w, Height: f.h, Source: SourceWhole, PreviewWidth: b.Dx(), PreviewHeight: b.Dy()}
	return Picture{Data: data, About: about}, nil
}

// readBMP reads the file header, the info header, the masks, the palette
// and the profile, and checks the form is one read here.
func readBMP(s *source) (*bmpFile, error) {
	fh := s.small(0, bmpFileHeader+4)
	if fh == nil || fh[0] != 'B' || fh[1] != 'M' {
		return nil, s.broken()
	}
	n := int64(binary.LittleEndian.Uint32(fh[bmpFileHeader:]))
	if n != bmpCore && (n < bmpInfo || n > bmpMaxHeader) {
		return nil, s.broken()
	}
	f := &bmpFile{s: s, data: int64(binary.LittleEndian.Uint32(fh[10:])), headerBytes: int(n)}
	if f.head = s.small(bmpFileHeader, n); f.head == nil {
		return nil, s.broken()
	}
	if n == bmpCore {
		f.core()
	} else if !f.info() {
		return nil, s.broken()
	}
	if !f.readable() || !f.readMasks() || !f.readPalette() {
		return nil, s.broken()
	}
	f.readProfile()
	return f, nil
}

// core reads OS/2's header: sizes of 16 bits, always bottom up.
func (f *bmpFile) core() {
	le := binary.LittleEndian
	f.w, f.h = int(le.Uint16(f.head[4:])), int(le.Uint16(f.head[6:]))
	f.bpp = int(le.Uint16(f.head[10:]))
}

// info reads Windows' header and its later versions.
func (f *bmpFile) info() bool {
	le := binary.LittleEndian
	w, h := int32(le.Uint32(f.head[4:])), int32(le.Uint32(f.head[8:]))
	if h < 0 && h != -h { // math.MinInt32 has no positive
		f.topDown, h = true, -h
	}
	f.w, f.h = int(w), int(h)
	f.bpp = int(le.Uint16(f.head[14:]))
	f.comp = int(le.Uint32(f.head[16:]))
	f.size = int64(le.Uint32(f.head[20:]))
	if f.comp == bmpBitFields && f.headerBytes == 64 { // OS/2 2's Huffman, not bit fields
		return false
	}
	return true
}

// readable says whether the sizes, depth and compression go together.
func (f *bmpFile) readable() bool {
	if !sane(int64(f.w), int64(f.h)) || f.data < bmpFileHeader+int64(f.headerBytes) || f.data > f.s.size {
		return false
	}
	return f.depthFits()
}

// plainDepths are the depths of an uncompressed bitmap.
var plainDepths = map[int]bool{1: true, 2: true, 4: true, 8: true, 16: true, 24: true, 32: true}

// depthFits says whether the compression is one read here, at this depth.
func (f *bmpFile) depthFits() bool {
	switch f.comp {
	case bmpRGB:
		return plainDepths[f.bpp]
	case bmpRLE8:
		return f.bpp == 8 && f.rleFits()
	case bmpRLE4:
		return f.bpp == 4 && f.rleFits()
	case bmpBitFields, bmpAlphaBits:
		return f.bpp == 16 || f.bpp == 32
	case bmpJPEG, bmpPNG:
		return f.size > 0
	}
	return false
}

// rleFits says an RLE picture is stored bottom up, as it must be, and is
// not above maxRLEPixels.
func (f *bmpFile) rleFits() bool {
	return !f.topDown && int64(f.w)*int64(f.h) <= maxRLEPixels
}

// readMasks reads the bit fields, or sets the masks of the plain depths.
func (f *bmpFile) readMasks() bool {
	switch {
	case f.comp == bmpBitFields || f.comp == bmpAlphaBits:
		return f.fieldMasks()
	case f.bpp == 16:
		f.masks = [4]uint32{0x7C00, 0x03E0, 0x001F, 0}
	case f.bpp == 24 || f.bpp == 32: // a plain 32-bit bitmap's fourth byte is unused
		f.masks = [4]uint32{0xFF0000, 0xFF00, 0xFF, 0}
	}
	return true
}

// fieldMasks are in the header from its version 2, else right after it.
func (f *bmpFile) fieldMasks() bool {
	n := 3
	if f.comp == bmpAlphaBits || f.headerBytes >= bmpAlphaMask {
		n = 4
	}
	b := f.head[bmpInfo:]
	if f.headerBytes < bmpMasks {
		if b = f.s.small(bmpFileHeader+int64(f.headerBytes), int64(4*n)); b == nil {
			return false
		}
		f.headerBytes += 4 * n
	}
	for i := range n {
		f.masks[i] = binary.LittleEndian.Uint32(b[4*i:])
	}
	return f.masks[0]|f.masks[1]|f.masks[2] != 0
}
