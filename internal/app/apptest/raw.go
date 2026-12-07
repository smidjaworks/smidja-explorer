package apptest

import (
	"bytes"
	"encoding/binary"
	"image"
	"image/jpeg"
	"testing"
)

// RawFile is a tiny TIFF-based raw file of orientation orient: IFD0 names a 40x30 JPEG preview,
// the orientation and the camera's make.
func RawFile(t *testing.T, orient uint16) []byte {
	t.Helper()
	var pic bytes.Buffer
	if err := jpeg.Encode(&pic, image.NewGray(image.Rect(0, 0, 40, 30)), nil); err != nil {
		t.Fatal(err)
	}
	le := binary.LittleEndian
	b := []byte{'I', 'I', 42, 0, 0, 0, 0, 0}
	const maker = "NIKON CORPORATION\x00"
	makerAt := uint32(len(b))
	b = append(b, maker...)
	jpegAt := uint32(len(b))
	b = append(b, pic.Bytes()...)
	if len(b)%2 == 1 {
		b = append(b, 0)
	}
	le.PutUint32(b[4:], uint32(len(b)))
	b = le.AppendUint16(b, 4)
	entry := func(tag, typ uint16, n, v uint32) {
		b = le.AppendUint16(b, tag)
		b = le.AppendUint16(b, typ)
		b = le.AppendUint32(b, n)
		b = le.AppendUint32(b, v)
	}
	entry(0x010F, 2, uint32(len(maker)), makerAt)
	entry(0x0112, 3, 1, uint32(orient))
	entry(0x0201, 4, 1, jpegAt)
	entry(0x0202, 4, 1, uint32(pic.Len()))
	return le.AppendUint32(b, 0)
}
