package standin

import (
	"bytes"
	"encoding/binary"
	"math"
	"testing"
)

// Generated PSD and PSB files for the tests and the fuzzers' seeds: the
// header, the colour mode data, the resources the adapter reads, a layer
// count, and the merged image raw or PackBits. No third-party sample is in
// the repository (phase4e-spike.md §8).

// psdSpec is a file to write.
type psdSpec struct {
	psb         bool
	mode, depth int
	w, h        int
	planes      [][]byte // each channel's rows, the merged image's
	comp        int      // compRaw, compRLE, or another value written as is
	version     int      // -1: no version info; else hasRealMergedData
	thumb       []byte   // a JPEG for the thumbnail resource
	profile     []byte
	palette     []byte
	transIndex  int // -1: none
	alphaIDs    []uint32
	layers      int // the layer count; 0 writes no layer info
}

// psdOf is an 8-bit RGB spec, version info saying the merged image is real.
func psdOf(w, h int, planes ...[]byte) psdSpec {
	return psdSpec{mode: modeRGB, depth: 8, w: w, h: h, planes: planes, comp: compRLE, version: 1, transIndex: -1}
}

// bytes writes the file.
func (p psdSpec) bytes() []byte {
	var b bytes.Buffer
	put := func(v any) { _ = binary.Write(&b, binary.BigEndian, v) }
	b.WriteString("8BPS")
	if p.psb {
		put(uint16(2))
	} else {
		put(uint16(1))
	}
	b.Write(make([]byte, 6))
	put(uint16(len(p.planes)))
	put(uint32(p.h))
	put(uint32(p.w))
	put(uint16(p.depth))
	put(uint16(p.mode))
	put(uint32(len(p.palette)))
	b.Write(p.palette)
	res := p.resources()
	put(uint32(len(res)))
	b.Write(res)
	p.writeLength(&b, p.layerSection())
	p.imageData(&b)
	return b.Bytes()
}

// writeLength writes a section with its length, 8 bytes in a PSB.
func (p psdSpec) writeLength(b *bytes.Buffer, body []byte) {
	if p.psb {
		_ = binary.Write(b, binary.BigEndian, uint64(len(body)))
	} else {
		_ = binary.Write(b, binary.BigEndian, uint32(len(body)))
	}
	b.Write(body)
}

// layerSection is the layer and mask section: a layer info of only the
// count, when there is one.
func (p psdSpec) layerSection() []byte {
	if p.layers == 0 {
		return nil
	}
	var b bytes.Buffer
	count := binary.BigEndian.AppendUint16(nil, uint16(int16(p.layers)))
	p.writeLength(&b, count)
	return b.Bytes()
}

// resources writes the image resources the spec has.
func (p psdSpec) resources() []byte {
	var b bytes.Buffer
	if p.version >= 0 {
		resource(&b, resVersionInfo, []byte{0, 0, 0, 1, byte(p.version), 0, 0, 0, 0})
	}
	if p.thumb != nil {
		head := make([]byte, 28)
		binary.BigEndian.PutUint32(head, 1)
		resource(&b, resThumbnail, append(head, p.thumb...))
	}
	if p.profile != nil {
		resource(&b, resICCProfile, p.profile)
	}
	if p.transIndex >= 0 {
		resource(&b, resTransparency, binary.BigEndian.AppendUint16(nil, uint16(p.transIndex)))
	}
	if p.alphaIDs != nil {
		var ids []byte
		for _, id := range p.alphaIDs {
			ids = binary.BigEndian.AppendUint32(ids, id)
		}
		resource(&b, resAlphaIDs, ids)
	}
	return b.Bytes()
}

// resource writes one block, its name "ab" to test the padding.
func resource(b *bytes.Buffer, id uint16, data []byte) {
	b.WriteString("8BIM")
	_ = binary.Write(b, binary.BigEndian, id)
	b.Write([]byte{2, 'a', 'b', 0}) // a Pascal string padded to even
	_ = binary.Write(b, binary.BigEndian, uint32(len(data)))
	b.Write(data)
	if len(data)%2 == 1 {
		b.WriteByte(0)
	}
}

// imageData writes the merged image.
func (p psdSpec) imageData(b *bytes.Buffer) {
	_ = binary.Write(b, binary.BigEndian, uint16(p.comp))
	if p.comp != compRLE {
		for _, pl := range p.planes {
			b.Write(pl)
		}
		return
	}
	rowBytes := (p.w*p.depth + 7) / 8
	var rows [][]byte
	for _, pl := range p.planes {
		for y := range p.h {
			rows = append(rows, packBits(pl[y*rowBytes:(y+1)*rowBytes]))
		}
	}
	for _, r := range rows {
		if p.psb {
			_ = binary.Write(b, binary.BigEndian, uint32(len(r)))
		} else {
			_ = binary.Write(b, binary.BigEndian, uint16(len(r)))
		}
	}
	for _, r := range rows {
		b.Write(r)
	}
}

// packBits compresses one row as Photoshop's RLE does.
func packBits(src []byte) []byte {
	var out []byte
	for i := 0; i < len(src); {
		j := i + 1
		for j < len(src) && j-i < 128 && src[j] == src[i] {
			j++
		}
		if j-i >= 3 {
			out = append(out, byte(257-(j-i)), src[i])
			i = j
			continue
		}
		j = i
		for j < len(src) && j-i < 128 && (j+2 >= len(src) || src[j] != src[j+1] || src[j] != src[j+2]) {
			j++
		}
		out = append(out, byte(j-i-1))
		out = append(out, src[i:j]...)
		i = j
	}
	return out
}

// plane8 is an 8-bit channel of w by h made by at.
func plane8(w, h int, at func(x, y int) byte) []byte {
	out := make([]byte, 0, w*h)
	for y := range h {
		for x := range w {
			out = append(out, at(x, y))
		}
	}
	return out
}

// flat8 is an 8-bit channel of one value.
func flat8(w, h int, v byte) []byte { return bytes.Repeat([]byte{v}, w*h) }

// flat16 is a 16-bit channel of one value.
func flat16(w, h int, v uint16) []byte {
	return bytes.Repeat(binary.BigEndian.AppendUint16(nil, v), w*h)
}

// flat32 is a 32-bit channel of one value.
func flat32(w, h int, v float32) []byte {
	return bytes.Repeat(binary.BigEndian.AppendUint32(nil, math.Float32bits(v)), w*h)
}

// fakeProfile is an ICC profile's header naming its colour space, and
// padding: enough for the stand-in to carry it.
func fakeProfile(space string, n int) []byte {
	p := make([]byte, n)
	binary.BigEndian.PutUint32(p, uint32(n))
	copy(p[16:], space)
	copy(p[36:], "acsp")
	return p
}

// psdSeeds are generated files of each form, for the fuzzer.
func psdSeeds(t testing.TB) [][]byte {
	red := psdOf(6, 4, flat8(6, 4, 200), flat8(6, 4, 30), flat8(6, 4, 40))
	raw := red
	raw.comp = compRaw
	psb := red
	psb.psb, psb.layers = true, -1
	psb.planes = append(psb.planes, flat8(6, 4, 128))
	thumbOnly := red
	thumbOnly.version, thumbOnly.thumb = 0, tinyJPEG(t, 8, 6)
	grey16 := psdSpec{mode: modeGrey, depth: 16, w: 3, h: 3, planes: [][]byte{flat16(3, 3, 0x8000)}, comp: compRLE, version: -1, transIndex: -1}
	return [][]byte{red.bytes(), raw.bytes(), psb.bytes(), thumbOnly.bytes(), grey16.bytes(), indexedSpec().bytes()}
}

// indexedSpec is a 4 by 2 indexed file: index 0 red, 1 transparent.
func indexedSpec() psdSpec {
	pal := make([]byte, 768)
	pal[0], pal[256+1], pal[512+1] = 255, 255, 255
	return psdSpec{
		mode: modeIndexed, depth: 8, w: 4, h: 2, comp: compRLE, version: 1, palette: pal, transIndex: 1,
		planes: [][]byte{plane8(4, 2, func(x, _ int) byte { return byte(x / 2) })},
	}
}
