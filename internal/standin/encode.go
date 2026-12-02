package standin

import (
	"bytes"
	"compress/zlib"
	"encoding/binary"
	"hash/crc32"
	"image"
	"image/jpeg"
	"image/png"
)

// A stand-in an adapter draws itself is a JPEG at drawnQuality when it is
// opaque: a few times smaller than a PNG and quicker to write, and it is
// written to disk and read by the worker for the thumbnail, the probe, the
// preview and each model. It is a PNG when it has transparency, which a
// JPEG cannot carry. A grey document stays grey. The document's ICC
// profile goes with it when it describes the stand-in's colours (RGB for
// colour, grey for grey), so the worker turns it into sRGB.

// drawnQuality is the JPEG quality of a stand-in drawn here.
const drawnQuality = 90

// encodePicture encodes img; grey says the document is grey.
func encodePicture(img *image.NRGBA, grey bool, profile []byte) ([]byte, error) {
	var b bytes.Buffer
	opaque := img.Opaque()
	var out image.Image = img
	switch {
	case grey && opaque:
		out = greyOf(img)
	case opaque: // NRGBA without transparency is RGBA, which image/jpeg writes fast
		out = &image.RGBA{Pix: img.Pix, Stride: img.Stride, Rect: img.Rect}
	}
	if !matches(profile, grey && opaque) {
		profile = nil
	}
	if !opaque {
		if err := png.Encode(&b, out); err != nil {
			return nil, err
		}
		return withICCP(b.Bytes(), profile), nil
	}
	if err := jpeg.Encode(&b, out, &jpeg.Options{Quality: drawnQuality}); err != nil {
		return nil, err
	}
	return finish(b.Bytes(), 0, profile), nil
}

// greyOf is the grey channel of an opaque grey picture.
func greyOf(img *image.NRGBA) *image.Gray {
	g := image.NewGray(img.Rect)
	for i := range len(g.Pix) {
		g.Pix[i] = img.Pix[4*i]
	}
	return g
}

// matches says whether an ICC profile describes the stand-in's colours:
// its data colour space, at bytes 16 to 19 of its header, is grey for a
// grey stand-in and RGB otherwise.
func matches(profile []byte, grey bool) bool {
	if len(profile) < 128 {
		return false
	}
	space := string(profile[16:20])
	if grey {
		return space == "GRAY"
	}
	return space == "RGB "
}

// withICCP puts profile into a PNG as its iCCP chunk, after the header.
// A PNG that does not start as image/png writes it is left as it is.
func withICCP(d, profile []byte) []byte {
	const ihdrEnd = 8 + 8 + 13 + 4 // signature, then IHDR: length, type, data, CRC
	if len(profile) == 0 || len(d) < ihdrEnd || string(d[12:16]) != "IHDR" {
		return d
	}
	var z bytes.Buffer
	zw := zlib.NewWriter(&z)
	if _, err := zw.Write(profile); err != nil || zw.Close() != nil {
		return d
	}
	body := append([]byte("iCCPicc\x00\x00"), z.Bytes()...) // type, name, compression 0
	out := make([]byte, 0, len(d)+len(body)+8)
	out = append(out, d[:ihdrEnd]...)
	out = binary.BigEndian.AppendUint32(out, uint32(len(body)-4))
	out = append(out, body...)
	out = binary.BigEndian.AppendUint32(out, crc32.ChecksumIEEE(body))
	return append(out, d[ihdrEnd:]...)
}
