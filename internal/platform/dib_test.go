package platform

import (
	"bytes"
	"encoding/binary"
	"image/png"
	"testing"
)

// dib builds a bitmap of 2 × 2 pixels: header size, bits, compression,
// rows top-down or not, and the rows' bytes as given.
func dib(size, bits, compression int, topDown bool, masks []uint32, rows []byte) []byte {
	head := make([]byte, size)
	le := binary.LittleEndian
	le.PutUint32(head[0:], uint32(size))
	le.PutUint32(head[4:], 2)
	h := int32(2)
	if topDown {
		h = -2
	}
	le.PutUint32(head[8:], uint32(h))
	le.PutUint16(head[12:], 1)
	le.PutUint16(head[14:], uint16(bits))
	le.PutUint32(head[16:], uint32(compression))
	var extra []byte
	for i, m := range masks {
		if size > dibHeaderMin {
			le.PutUint32(head[dibHeaderMin+4*i:], m)
			continue
		}
		extra = le.AppendUint32(extra, m)
	}
	return append(append(head, extra...), rows...)
}

func TestABitmapOfTheClipboardIsReadInEachForm(t *testing.T) {
	// Two rows of two pixels: red, green above; blue, white below.
	bgr := []byte{0, 0, 255, 0, 255, 0, 0, 0, 255, 0, 0, 255, 255, 255, 0, 0} // 24 bits, rows of 6 padded to 8, top first
	bgrUp := append(append([]byte{}, bgr[8:]...), bgr[:8]...)
	bgra := []byte{0, 0, 255, 0, 0, 255, 0, 0, 255, 0, 0, 0, 255, 255, 255, 0} // alpha all zero: none
	cases := map[string][]byte{
		"24 bits, top-down":     dib(40, 24, biRGB, true, nil, bgr),
		"24 bits, bottom-up":    dib(40, 24, biRGB, false, nil, bgrUp),
		"32 bits without alpha": dib(40, 32, biRGB, true, nil, bgra),
		"32 bits with masks":    dib(40, 32, biBitfields, true, []uint32{0xff0000, 0xff00, 0xff}, bgra),
		"version 5 with masks":  dib(124, 32, biBitfields, true, []uint32{0xff0000, 0xff00, 0xff, 0}, bgra),
	}
	for name, b := range cases {
		img, err := decodeDIB(b)
		if err != nil {
			t.Errorf("%s: %v", name, err)
			continue
		}
		want := [][4]uint8{{255, 0, 0, 255}, {0, 255, 0, 255}, {0, 0, 255, 255}, {255, 255, 255, 255}}
		for i, w := range want {
			got := img.Pix[i*4 : i*4+4]
			if !bytes.Equal(got, w[:]) {
				t.Errorf("%s: pixel %d is %v, want %v", name, i, got, w)
			}
		}
	}
}

func TestAPictureWithAlphaKeepsIt(t *testing.T) {
	bgra := []byte{0, 0, 255, 128, 0, 255, 0, 255, 255, 0, 0, 255, 255, 255, 255, 0}
	img, err := decodeDIB(dib(40, 32, biRGB, true, nil, bgra))
	if err != nil || img.Pix[3] != 128 || img.Pix[15] != 0 {
		t.Fatalf("alpha: %v, %v", img, err)
	}
	out, err := dibToPNG(dib(40, 32, biRGB, true, nil, bgra))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := png.Decode(bytes.NewReader(out)); err != nil {
		t.Errorf("the PNG does not read back: %v", err)
	}
}

func TestBitmapsNotReadAreRefused(t *testing.T) {
	rows := make([]byte, 16)
	for name, b := range map[string][]byte{
		"too short":     {1, 2, 3},
		"8 bits":        dib(40, 8, biRGB, true, nil, rows),
		"compressed":    dib(40, 24, 1, true, nil, rows),
		"rows missing":  dib(40, 32, biRGB, true, nil, rows[:4]),
		"masks missing": dib(40, 32, biBitfields, true, nil, nil),
	} {
		if _, err := decodeDIB(b); err == nil {
			t.Errorf("%s: read", name)
		}
	}
}
