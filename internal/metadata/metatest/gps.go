// Package metatest makes small pictures that carry a place in their EXIF,
// for the tests of the place a file gives (ADR 0067) and for a check of the
// app on a scratch folder. The places a test gives are public landmarks.
package metatest

import (
	"bytes"
	"encoding/binary"
	"image"
	"image/color"
	"image/jpeg"
	"math"
	"slices"
)

// GPS is a position as a camera writes it. Altitude is in metres, below
// sea level when negative; it is written only with HasAltitude.
type GPS struct {
	Lat, Lon    float64
	Altitude    float64
	HasAltitude bool
}

// The TIFF types of the entries written.
const (
	typeByte     = 1
	typeASCII    = 2
	typeLong     = 4
	typeRational = 5
)

const (
	tagGPSIFD   = 0x8825
	ifd0At      = 8
	gpsAt       = ifd0At + 2 + 12 + 4 // after an IFD0 of one entry
	entryBytes  = 12
	secondParts = 10000 // a second is written to four places
)

// JPEG is a 64 by 48 JPEG, grey with a lighter half, whose EXIF holds a
// GPS IFD of the position: the references, degrees, minutes and seconds
// as rationals, and the altitude with its reference.
func JPEG(g GPS) ([]byte, error) {
	img := image.NewGray(image.Rect(0, 0, 64, 48))
	for y := range 48 {
		for x := range 64 {
			img.SetGray(x, y, color.Gray{Y: uint8(90 + 100*(2*x/64))})
		}
	}
	var pic bytes.Buffer
	if err := jpeg.Encode(&pic, img, &jpeg.Options{Quality: 80}); err != nil {
		return nil, err
	}
	seg := append([]byte{0xFF, 0xE1, 0, 0, 'E', 'x', 'i', 'f', 0, 0}, tiff(g)...)
	binary.BigEndian.PutUint16(seg[2:], uint16(len(seg)-2))
	b := pic.Bytes()
	return slices.Concat(b[:2], seg, b[2:]), nil
}

// entry is one IFD entry; data longer than four bytes goes after the IFD.
type entry struct {
	tag, typ uint16
	count    uint32
	data     []byte
}

// tiff is the EXIF block: IFD0 pointing at the GPS IFD.
func tiff(g GPS) []byte {
	bo := binary.LittleEndian
	out := []byte{'I', 'I', 42, 0, ifd0At, 0, 0, 0}
	out = bo.AppendUint16(out, 1)
	out = appendEntry(out, entry{tagGPSIFD, typeLong, 1, bo.AppendUint32(nil, gpsAt)}, 0)
	out = bo.AppendUint32(out, 0)
	entries := gpsEntries(g)
	dataAt := uint32(gpsAt + 2 + len(entries)*entryBytes + 4)
	out = bo.AppendUint16(out, uint16(len(entries)))
	var data []byte
	for _, e := range entries {
		out = appendEntry(out, e, dataAt+uint32(len(data)))
		if len(e.data) > 4 {
			data = append(data, e.data...)
		}
	}
	out = bo.AppendUint32(out, 0)
	return append(out, data...)
}

// appendEntry writes an entry, its value in place or at the offset at.
func appendEntry(out []byte, e entry, at uint32) []byte {
	bo := binary.LittleEndian
	out = bo.AppendUint16(out, e.tag)
	out = bo.AppendUint16(out, e.typ)
	out = bo.AppendUint32(out, e.count)
	if len(e.data) > 4 {
		return bo.AppendUint32(out, at)
	}
	return append(out, append(slices.Clone(e.data), 0, 0, 0, 0)[:4]...)
}

// gpsEntries are the GPS IFD's entries, in the order of their tags.
func gpsEntries(g GPS) []entry {
	es := []entry{
		{0x0000, typeByte, 4, []byte{2, 3, 0, 0}},
		{0x0001, typeASCII, 2, []byte{side(g.Lat, 'N', 'S'), 0}},
		{0x0002, typeRational, 3, dms(g.Lat)},
		{0x0003, typeASCII, 2, []byte{side(g.Lon, 'E', 'W'), 0}},
		{0x0004, typeRational, 3, dms(g.Lon)},
	}
	if g.HasAltitude {
		below := byte(0)
		if g.Altitude < 0 {
			below = 1
		}
		metres := binary.LittleEndian.AppendUint32(nil, uint32(math.Round(math.Abs(g.Altitude)*10)))
		es = append(es,
			entry{0x0005, typeByte, 1, []byte{below}},
			entry{0x0006, typeRational, 1, binary.LittleEndian.AppendUint32(metres, 10)},
		)
	}
	return es
}

func side(degrees float64, positive, negative byte) byte {
	if degrees < 0 {
		return negative
	}
	return positive
}

// dms is degrees, minutes and seconds as three rationals.
func dms(degrees float64) []byte {
	total := uint32(math.Round(math.Abs(degrees) * 3600 * secondParts))
	d, rest := total/(3600*secondParts), total%(3600*secondParts)
	var out []byte
	for _, pair := range [][2]uint32{{d, 1}, {rest / (60 * secondParts), 1}, {rest % (60 * secondParts), secondParts}} {
		out = binary.LittleEndian.AppendUint32(out, pair[0])
		out = binary.LittleEndian.AppendUint32(out, pair[1])
	}
	return out
}
