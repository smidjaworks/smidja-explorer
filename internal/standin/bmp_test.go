package standin

import (
	"bytes"
	"encoding/binary"
	"errors"
	"image"
	"image/color"
	"testing"

	xbmp "golang.org/x/image/bmp"
)

// Generated bitmaps: x/image's encoder for the plain depths, and the
// header written here for the rest.

// bmpHead is what a generated bitmap's header says.
type bmpHead struct {
	headerSize     int // 12, 40, 108 or 124
	w, h, bpp      int // h < 0 for top down
	comp           int
	masks          []uint32 // put in the header from 52 bytes, after it below
	palette        [][3]byte
	used           int // the header's colours used; 0 for all
	sizeImage      int
	profileEmbeded []byte // V5's
}

// bmpOf is a bitmap of h with pixels px.
func bmpOf(h bmpHead, px []byte) []byte {
	info := h.info()
	extra := []byte{}
	if h.headerSize == bmpInfo {
		for _, m := range h.masks {
			extra = binary.LittleEndian.AppendUint32(extra, m)
		}
	}
	pal := h.paletteBytes()
	data := bmpFileHeader + len(info) + len(extra) + len(pal)
	b := []byte{'B', 'M'}
	b = binary.LittleEndian.AppendUint32(b, uint32(data+len(px)+len(h.profileEmbeded)))
	b = binary.LittleEndian.AppendUint32(b, 0)
	b = binary.LittleEndian.AppendUint32(b, uint32(data))
	b = append(append(append(append(b, info...), extra...), pal...), px...)
	if len(h.profileEmbeded) > 0 {
		binary.LittleEndian.PutUint32(b[bmpFileHeader+112:], uint32(data+len(px)-bmpFileHeader))
		b = append(b, h.profileEmbeded...)
	}
	return b
}

func (h bmpHead) info() []byte {
	le := binary.LittleEndian
	if h.headerSize == bmpCore {
		b := le.AppendUint32(nil, bmpCore)
		b = le.AppendUint16(le.AppendUint16(b, uint16(h.w)), uint16(h.h))
		return le.AppendUint16(le.AppendUint16(b, 1), uint16(h.bpp))
	}
	b := make([]byte, h.headerSize)
	le.PutUint32(b, uint32(h.headerSize))
	le.PutUint32(b[4:], uint32(int32(h.w)))
	le.PutUint32(b[8:], uint32(int32(h.h)))
	le.PutUint16(b[12:], 1)
	le.PutUint16(b[14:], uint16(h.bpp))
	le.PutUint32(b[16:], uint32(h.comp))
	le.PutUint32(b[20:], uint32(h.sizeImage))
	le.PutUint32(b[32:], uint32(h.used))
	if h.headerSize > bmpInfo {
		for i, m := range h.masks {
			le.PutUint32(b[40+4*i:], m)
		}
	}
	if len(h.profileEmbeded) > 0 {
		le.PutUint32(b[56:], bmpEmbedded)
		le.PutUint32(b[116:], uint32(len(h.profileEmbeded)))
	}
	return b
}

func (h bmpHead) paletteBytes() []byte {
	var b []byte
	for _, c := range h.palette {
		b = append(b, c[2], c[1], c[0])
		if h.headerSize != bmpCore {
			b = append(b, 0)
		}
	}
	return b
}

// decoded is the picture a generated bitmap decodes to, at full size.
func decoded(t *testing.T, data []byte) *image.NRGBA {
	t.Helper()
	f, err := readBMP(&source{r: bytes.NewReader(data), size: int64(len(data))})
	if err != nil {
		t.Fatalf("header: %v", err)
	}
	img, err := f.decode(ctx)
	if err != nil {
		t.Fatalf("pixels: %v", err)
	}
	return img
}

// wantPixels checks img row by row, top down.
func wantPixels(t *testing.T, img *image.NRGBA, want [][]color.NRGBA) {
	t.Helper()
	if b := img.Bounds(); b.Dx() != len(want[0]) || b.Dy() != len(want) {
		t.Fatalf("size %v, want %d × %d", b, len(want[0]), len(want))
	}
	for y, row := range want {
		for x, c := range row {
			if got := img.NRGBAAt(x, y); got != c {
				t.Errorf("(%d, %d) = %v, want %v", x, y, got, c)
			}
		}
	}
}

var (
	red   = color.NRGBA{255, 0, 0, 255}
	green = color.NRGBA{0, 255, 0, 255}
	blue  = color.NRGBA{0, 0, 255, 255}
	white = color.NRGBA{255, 255, 255, 255}
	black = color.NRGBA{0, 0, 0, 255}
)

// encoded is img as x/image writes it: 24 bits for opaque RGBA, 8 for a
// paletted picture, bottom up.
func encoded(t testing.TB, img image.Image) []byte {
	t.Helper()
	var b bytes.Buffer
	if err := xbmp.Encode(&b, img); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

func quad() *image.NRGBA {
	img := image.NewNRGBA(image.Rect(0, 0, 3, 2))
	img.SetNRGBA(0, 0, red)
	img.SetNRGBA(1, 0, green)
	img.SetNRGBA(2, 0, blue)
	img.SetNRGBA(0, 1, white)
	img.SetNRGBA(1, 1, black)
	img.SetNRGBA(2, 1, red)
	return img
}

func TestBMPTwentyFourBits(t *testing.T) {
	wantPixels(t, decoded(t, encoded(t, quad())), [][]color.NRGBA{{red, green, blue}, {white, black, red}})
}

func TestBMPPaletted(t *testing.T) {
	p := image.NewPaletted(image.Rect(0, 0, 3, 2), color.Palette{red, green, blue, white})
	p.Pix = []uint8{0, 1, 2, 3, 3, 0}
	wantPixels(t, decoded(t, encoded(t, p)), [][]color.NRGBA{{red, green, blue}, {white, white, red}})
}

func TestBMPOneBitTopDown(t *testing.T) {
	head := bmpHead{headerSize: bmpInfo, w: 9, h: -2, bpp: 1, palette: [][3]byte{{0, 0, 0}, {255, 255, 255}}}
	px := []byte{0b10100000, 0b10000000, 0, 0, 0b01000000, 0, 0, 0} // two rows of 4 bytes
	k, w := black, white
	wantPixels(t, decoded(t, bmpOf(head, px)), [][]color.NRGBA{{w, k, w, k, k, k, k, k, w}, {k, w, k, k, k, k, k, k, k}})
}

func TestBMPFourBitsWithFewerColours(t *testing.T) {
	head := bmpHead{headerSize: bmpInfo, w: 3, h: 1, bpp: 4, used: 2, palette: [][3]byte{{255, 0, 0}, {0, 0, 255}}}
	px := []byte{0x01, 0x50, 0, 0} // index 5 is past the palette: black
	wantPixels(t, decoded(t, bmpOf(head, px)), [][]color.NRGBA{{red, blue, black}})
}

func TestBMPSixteenBits(t *testing.T) {
	plain := bmpHead{headerSize: bmpInfo, w: 2, h: 1, bpp: 16}
	px := binary.LittleEndian.AppendUint16(binary.LittleEndian.AppendUint16(nil, 0x7C00), 0x001F) // 5-5-5
	wantPixels(t, decoded(t, bmpOf(plain, px)), [][]color.NRGBA{{red, blue}})
	fields := bmpHead{headerSize: bmpInfo, w: 2, h: 1, bpp: 16, comp: bmpBitFields, masks: []uint32{0xF800, 0x07E0, 0x001F}}
	px = binary.LittleEndian.AppendUint16(binary.LittleEndian.AppendUint16(nil, 0x07E0), 0xFFFF) // 5-6-5
	wantPixels(t, decoded(t, bmpOf(fields, px)), [][]color.NRGBA{{green, white}})
}

func TestBMPThirtyTwoBits(t *testing.T) {
	plain := bmpHead{headerSize: bmpInfo, w: 2, h: 1, bpp: 32}
	px := []byte{0, 0, 255, 0, 255, 0, 0, 0} // BGRX, the fourth byte unused
	wantPixels(t, decoded(t, bmpOf(plain, px)), [][]color.NRGBA{{red, blue}})
	alpha := bmpHead{headerSize: 108, w: 2, h: 1, bpp: 32, comp: bmpBitFields, masks: []uint32{0xFF0000, 0xFF00, 0xFF, 0xFF000000}}
	px = []byte{0, 0, 255, 128, 0, 255, 0, 255}
	wantPixels(t, decoded(t, bmpOf(alpha, px)), [][]color.NRGBA{{{255, 0, 0, 128}, green}})
	px = []byte{0, 0, 255, 0, 0, 255, 0, 0} // an alpha mask, every pixel 0: opaque
	wantPixels(t, decoded(t, bmpOf(alpha, px)), [][]color.NRGBA{{red, green}})
}

func TestBMPOS2(t *testing.T) {
	head := bmpHead{headerSize: bmpCore, w: 2, h: 1, bpp: 8, palette: make([][3]byte, 256)}
	head.palette[7] = [3]byte{0, 255, 0}
	wantPixels(t, decoded(t, bmpOf(head, []byte{7, 0, 0, 0})), [][]color.NRGBA{{green, black}})
}

func TestBMPRLE8(t *testing.T) {
	head := bmpHead{headerSize: bmpInfo, w: 4, h: 3, bpp: 8, comp: bmpRLE8, palette: [][3]byte{{0, 0, 0}, {255, 0, 0}, {0, 255, 0}, {0, 0, 255}}}
	px := []byte{
		3, 1, 0, 0, // bottom row: three red, the end of the row
		0, 3, 2, 3, 2, 0, 0, 0, // a span of three, padded, the end of the row
		0, 2, 1, 0, 1, 3, // a jump one right, a blue
		0, 1, // the end of the picture
	}
	wantPixels(t, decoded(t, bmpOf(head, px)), [][]color.NRGBA{{black, blue, black, black}, {green, blue, green, black}, {red, red, red, black}})
}

func TestBMPRLE4(t *testing.T) {
	head := bmpHead{headerSize: bmpInfo, w: 5, h: 1, bpp: 4, comp: bmpRLE4, palette: [][3]byte{{0, 0, 0}, {255, 0, 0}, {0, 0, 255}}}
	px := []byte{3, 0x12, 0, 3, 0x21, 0x20, 0, 0} // red blue red, a span: blue red blue, the end of the row
	wantPixels(t, decoded(t, bmpOf(head, px)), [][]color.NRGBA{{red, blue, red, blue, red}})
}

func TestBMPStandIn(t *testing.T) {
	big := image.NewNRGBA(image.Rect(0, 0, 3*DrawnSide, 2))
	for i := range big.Pix {
		big.Pix[i] = 255
	}
	p, err := Extract(ctx, BMP{}, bytes.NewReader(encoded(t, big)), int64(len(encoded(t, big))))
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.HasPrefix(p.Data, []byte{0xFF, 0xD8}) {
		t.Error("an opaque bitmap's stand-in is not a JPEG")
	}
	want := About{Width: 3 * DrawnSide, Height: 2, Source: SourceWhole, PreviewWidth: DrawnSide, PreviewHeight: 1}
	if p.About != want {
		t.Errorf("about %+v, want %+v", p.About, want)
	}
}

func TestBMPWithTransparencyIsAPNGWithItsProfile(t *testing.T) {
	profile := append(make([]byte, 16), []byte("RGB ")...)
	profile = append(profile, make([]byte, 128)...)
	head := bmpHead{headerSize: bmpV5, w: 1, h: 1, bpp: 32, comp: bmpBitFields, masks: []uint32{0xFF0000, 0xFF00, 0xFF, 0xFF000000}, profileEmbeded: profile}
	data := bmpOf(head, []byte{0, 0, 255, 100})
	p, err := Extract(ctx, BMP{}, bytes.NewReader(data), int64(len(data)))
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.HasPrefix(p.Data, []byte("\x89PNG")) || !bytes.Contains(p.Data, []byte("iCCP")) {
		t.Error("a transparent bitmap's stand-in is not a PNG with the bitmap's profile")
	}
}

func TestBMPHoldingAPNG(t *testing.T) {
	inner := tinyPNG(t, 5, 4)
	head := bmpHead{headerSize: bmpInfo, w: 5, h: 4, comp: bmpPNG, sizeImage: len(inner)}
	data := bmpOf(head, inner)
	p, err := Extract(ctx, BMP{}, bytes.NewReader(data), int64(len(data)))
	if err != nil || !bytes.Equal(p.Data, inner) || p.Width != 5 || p.Height != 4 || p.Source != SourceWhole {
		t.Errorf("got %+v, %v", p.About, err)
	}
}

// headerSized is data with its header's size said to be n.
func headerSized(data []byte, n uint32) []byte {
	b := bytes.Clone(data)
	binary.LittleEndian.PutUint32(b[bmpFileHeader:], n)
	return b
}

func TestBMPBroken(t *testing.T) {
	whole := encoded(t, quad())
	for name, data := range map[string][]byte{
		"not a bitmap":     append([]byte("XX"), whole[2:]...),
		"cut short":        whole[:len(whole)-4],
		"run of 24 bits":   bmpOf(bmpHead{headerSize: bmpInfo, w: 1, h: 1, bpp: 24, comp: bmpRLE8}, []byte{0, 1}),
		"no width":         bmpOf(bmpHead{headerSize: bmpInfo, w: 0, h: 1, bpp: 24}, nil),
		"a header of 20":   headerSized(whole, 20),
		"no palette":       bmpOf(bmpHead{headerSize: bmpInfo, w: 1, h: 1, bpp: 8}, []byte{0, 0, 0, 0}),
		"no masks":         bmpOf(bmpHead{headerSize: bmpInfo, w: 1, h: 1, bpp: 16, comp: bmpBitFields, masks: []uint32{0, 0, 0}}, []byte{1, 2, 0, 0}),
		"an empty file":    {},
		"RLE too large":    bmpOf(bmpHead{headerSize: bmpInfo, w: 1 << 15, h: 1 << 14, bpp: 8, comp: bmpRLE8, palette: [][3]byte{{1, 2, 3}}}, []byte{0, 1}),
		"RLE written down": bmpOf(bmpHead{headerSize: bmpInfo, w: 1, h: -1, bpp: 8, comp: bmpRLE8, palette: [][3]byte{{1, 2, 3}}}, []byte{0, 1}),
	} {
		_, err := Extract(ctx, BMP{}, bytes.NewReader(data), int64(len(data)))
		if !errors.Is(err, ErrMalformed) {
			t.Errorf("%s: %v, want ErrMalformed", name, err)
		}
	}
}
