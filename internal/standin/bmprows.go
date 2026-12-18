package standin

import (
	"bufio"
	"context"
	"encoding/binary"
	"image"
	"io"
	"math/bits"
)

// The palette, the profile and the pixels of a bitmap (bmp.go).

// bmpEmbedded is V5's colour space type of a profile in the file: "MBED".
const bmpEmbedded = 0x4D424544

// readPalette reads the colours of a bitmap of 8 bits or fewer, as many
// as the header says and fit before the pixels: OS/2's 3 bytes each,
// Windows' 4.
func (f *bmpFile) readPalette() bool {
	if f.bpp > 8 || f.comp == bmpJPEG || f.comp == bmpPNG {
		return true
	}
	entry, n := int64(4), int64(1)<<f.bpp
	if len(f.head) == bmpCore {
		entry = 3
	} else if used := int64(binary.LittleEndian.Uint32(f.head[32:])); used > 0 && used < n {
		n = used
	}
	at := int64(bmpFileHeader + f.headerBytes)
	n = min(n, (f.data-at)/entry)
	b := f.s.small(at, n*entry)
	if n <= 0 || b == nil {
		return false
	}
	f.palette = make([][4]byte, n)
	for i := range f.palette {
		e := b[int64(i)*entry:]
		f.palette[i] = [4]byte{e[2], e[1], e[0], 255}
	}
	return true
}

// readProfile reads V5's embedded ICC profile; a profile that is not
// there or does not read is left out.
func (f *bmpFile) readProfile() {
	if len(f.head) < bmpV5 || binary.LittleEndian.Uint32(f.head[56:]) != bmpEmbedded {
		return
	}
	at := int64(binary.LittleEndian.Uint32(f.head[112:]))
	n := int64(binary.LittleEndian.Uint32(f.head[116:]))
	f.profile = f.s.read(bmpFileHeader+at, n, maxProfile)
}

// embedded is the JPEG or PNG a bitmap holds, as it is.
func (f *bmpFile) embedded() (Picture, error) {
	data := f.s.read(f.data, f.size, MaxPreview)
	if data == nil {
		return Picture{}, f.s.broken()
	}
	w, h, ok := pictureSize(data)
	if !ok {
		return Picture{}, f.s.broken()
	}
	about := About{Width: w, Height: h, Source: SourceWhole, PreviewWidth: w, PreviewHeight: h}
	return Picture{Data: data, About: about}, nil
}

// decode reads the pixels into the sampled picture.
func (f *bmpFile) decode(ctx context.Context) (*image.NRGBA, error) {
	sh := newShrink(f.w, f.h)
	var err error
	if f.comp == bmpRLE8 || f.comp == bmpRLE4 {
		err = f.rle(ctx, sh)
	} else {
		err = f.plain(ctx, sh)
	}
	if err != nil {
		return nil, err
	}
	img := sh.picture()
	if f.masks[3] != 0 && unseen(img) { // an alpha mask nobody filled in
		for i := 3; i < len(img.Pix); i += 4 {
			img.Pix[i] = 255
		}
	}
	return img, nil
}

// unseen says whether every pixel is clear.
func unseen(img *image.NRGBA) bool {
	for i := 3; i < len(img.Pix); i += 4 {
		if img.Pix[i] != 0 {
			return false
		}
	}
	return true
}

// plain reads uncompressed rows, each padded to 4 bytes.
func (f *bmpFile) plain(ctx context.Context, sh *shrink) error {
	stride := (int64(f.w)*int64(f.bpp) + 31) / 32 * 4
	sec, ok := f.s.section(f.data, stride*int64(f.h))
	if !ok {
		return f.s.broken()
	}
	r := bufio.NewReaderSize(sec, 1<<16)
	src, dst := make([]byte, stride), make([]byte, 4*f.w)
	conv := f.converter()
	for i := range f.h {
		if err := ctx.Err(); err != nil {
			return err
		}
		if _, err := io.ReadFull(r, src); err != nil {
			return f.s.readError(err)
		}
		conv(src, dst)
		sh.add(f.row(i), dst)
	}
	return nil
}

// row is the picture's row of the i-th row stored.
func (f *bmpFile) row(i int) int {
	if f.topDown {
		return i
	}
	return f.h - 1 - i
}

// converter turns a stored row into NRGBA.
func (f *bmpFile) converter() func(src, dst []byte) {
	switch {
	case f.bpp <= 8:
		return f.indexed
	case f.bpp == 24:
		return bgr
	}
	return f.masked()
}

// indexed looks the row's indices up in the palette; one past its end is
// black.
func (f *bmpFile) indexed(src, dst []byte) {
	b := f.bpp
	mask := byte(1)<<b - 1
	for x := range len(dst) / 4 {
		bit := x * b
		i := int(src[bit/8]>>(8-b-bit%8)) & int(mask)
		c := [4]byte{0, 0, 0, 255}
		if i < len(f.palette) {
			c = f.palette[i]
		}
		copy(dst[4*x:], c[:])
	}
}

// bgr is a 24-bit row.
func bgr(src, dst []byte) {
	for x := range len(dst) / 4 {
		p := src[3*x:]
		dst[4*x], dst[4*x+1], dst[4*x+2], dst[4*x+3] = p[2], p[1], p[0], 255
	}
}

// field is one channel's mask: its value shifted down and scaled to 8 bits.
type field struct {
	mask, shift, top uint32
}

func fieldOf(mask uint32) field {
	if mask == 0 {
		return field{}
	}
	shift := uint32(bits.TrailingZeros32(mask))
	return field{mask: mask, shift: shift, top: 1<<bits.Len32(mask>>shift) - 1}
}

func (c field) of(px uint32, none uint8) uint8 {
	if c.mask == 0 {
		return none
	}
	return uint8(uint64((px&c.mask)>>c.shift) * 255 / uint64(c.top))
}

// masked reads a 16 or 32-bit row by its masks.
func (f *bmpFile) masked() func(src, dst []byte) {
	var fs [4]field
	for i, m := range f.masks {
		fs[i] = fieldOf(m)
	}
	step := f.bpp / 8
	return func(src, dst []byte) {
		for x := range len(dst) / 4 {
			var px uint32
			if step == 2 {
				px = uint32(binary.LittleEndian.Uint16(src[2*x:]))
			} else {
				px = binary.LittleEndian.Uint32(src[4*x:])
			}
			d := dst[4*x:]
			d[0], d[1], d[2], d[3] = fs[0].of(px, 0), fs[1].of(px, 0), fs[2].of(px, 0), fs[3].of(px, 255)
		}
	}
}
