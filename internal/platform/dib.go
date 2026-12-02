package platform

import (
	"bytes"
	"encoding/binary"
	"errors"
	"image"
	"image/png"
)

// A device-independent bitmap, as the clipboard holds a picture (CF_DIB,
// CF_DIBV5): a BITMAPINFOHEADER, or a larger header that starts with one,
// the masks of BI_BITFIELDS when they follow it, then the rows. Only the
// forms a copied picture takes are read: 24 and 32 bits a pixel,
// uncompressed or with masks, bottom-up or top-down. It is plain Go on
// every system, so its tests run anywhere.

// errDIB is a bitmap this reader does not take.
var errDIB = errors.New("platform: a clipboard bitmap of a form not read")

// The compressions of a DIB header that are read.
const (
	biRGB       = 0
	biBitfields = 3
)

// dibHeaderMin is the size of BITMAPINFOHEADER, the smallest header read.
const dibHeaderMin = 40

// dibMaxSide bounds a side, so a broken header cannot ask for a huge image.
const dibMaxSide = 1 << 15

// dibHead is what the reader needs of a DIB's header.
type dibHead struct {
	size, width, height, bits, compression int
	topDown                                bool
	masks                                  [4]uint32 // red, green, blue, alpha; zero when not given
}

// readDIBHead reads the header and, for BI_BITFIELDS, the masks.
func readDIBHead(b []byte) (dibHead, error) {
	if len(b) < dibHeaderMin {
		return dibHead{}, errDIB
	}
	le := binary.LittleEndian
	h := dibHead{
		size: int(le.Uint32(b[0:])), width: int(int32(le.Uint32(b[4:]))), height: int(int32(le.Uint32(b[8:]))),
		bits: int(le.Uint16(b[14:])), compression: int(le.Uint32(b[16:])),
	}
	if h.height < 0 {
		h.height, h.topDown = -h.height, true
	}
	switch {
	case h.size < dibHeaderMin || h.size > len(b), h.width <= 0, h.height <= 0,
		h.width > dibMaxSide, h.height > dibMaxSide, h.bits != 24 && h.bits != 32,
		h.compression != biRGB && h.compression != biBitfields:
		return dibHead{}, errDIB
	}
	return h, readMasks(b, &h)
}

// readMasks takes the colour masks: inside a larger header, or after a
// BITMAPINFOHEADER for BI_BITFIELDS; size then counts them in.
func readMasks(b []byte, h *dibHead) error {
	if h.compression != biBitfields {
		return nil
	}
	at := dibHeaderMin
	if h.size == dibHeaderMin {
		if len(b) < at+12 {
			return errDIB
		}
		h.size += 12
	}
	if len(b) < at+12 {
		return errDIB
	}
	for i := range 3 {
		h.masks[i] = binary.LittleEndian.Uint32(b[at+4*i:])
	}
	if h.size >= at+16 && len(b) >= at+16 {
		h.masks[3] = binary.LittleEndian.Uint32(b[at+12:])
	}
	return nil
}

// decodeDIB turns a DIB into an image.
func decodeDIB(b []byte) (*image.NRGBA, error) {
	h, err := readDIBHead(b)
	if err != nil {
		return nil, err
	}
	stride := (h.width*h.bits/8 + 3) &^ 3
	pixels := b[h.size:]
	if len(pixels) < stride*h.height {
		return nil, errDIB
	}
	img := image.NewNRGBA(image.Rect(0, 0, h.width, h.height))
	for y := range h.height {
		row := y
		if !h.topDown {
			row = h.height - 1 - y
		}
		readRow(pixels[row*stride:], img.Pix[y*img.Stride:], h)
	}
	if h.bits == 32 && !hasAlphaChannel(img) {
		opaque(img)
	}
	return img, nil
}

// readRow writes one row of BGR(A) pixels, or of masked ones, as RGBA.
func readRow(src, dst []byte, h dibHead) {
	step := h.bits / 8
	for x := range h.width {
		p := src[x*step:]
		var r, g, b, a byte
		switch {
		case h.compression == biBitfields:
			v := binary.LittleEndian.Uint32(p)
			r, g, b, a = masked(v, h.masks[0]), masked(v, h.masks[1]), masked(v, h.masks[2]), masked(v, h.masks[3])
		case step == 4:
			b, g, r, a = p[0], p[1], p[2], p[3]
		default:
			b, g, r, a = p[0], p[1], p[2], 255
		}
		copy(dst[x*4:], []byte{r, g, b, a})
	}
}

// masked is a channel of a pixel by its mask, as 8 bits; 0 for no mask.
func masked(v, mask uint32) byte {
	if mask == 0 {
		return 0
	}
	shift := 0
	for mask>>shift&1 == 0 {
		shift++
	}
	top := mask >> shift
	return byte((v >> shift & top) * 255 / top)
}

// hasAlphaChannel says whether any pixel has some alpha: a 32-bit bitmap
// whose alpha is all zero is not transparent but has none.
func hasAlphaChannel(img *image.NRGBA) bool {
	for i := 3; i < len(img.Pix); i += 4 {
		if img.Pix[i] != 0 {
			return true
		}
	}
	return false
}

// opaque makes every pixel opaque.
func opaque(img *image.NRGBA) {
	for i := 3; i < len(img.Pix); i += 4 {
		img.Pix[i] = 255
	}
}

// dibToPNG is a DIB written as PNG.
func dibToPNG(b []byte) ([]byte, error) {
	img, err := decodeDIB(b)
	if err != nil {
		return nil, err
	}
	var out bytes.Buffer
	if err := png.Encode(&out, img); err != nil {
		return nil, err
	}
	return out.Bytes(), nil
}
