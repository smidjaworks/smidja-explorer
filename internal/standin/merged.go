package standin

import (
	"bufio"
	"context"
	"encoding/binary"
	"errors"
	"image"
	"io"
)

// The merged image of a PSD: planar (every row of the first channel, then
// the second's), raw or PackBits, at 1, 8, 16 or 32 bits. It is read one
// row of each channel at a time and summed into the stand-in's row, a box
// filter, so the full-size picture is never held: memory is a few source
// rows, a row of sums and the stand-in.

// DrawnSide is the longest side of a stand-in an adapter draws itself (a
// PSD's merged image): the app's PreviewSize, so the viewer's preview is
// never made from less.
const DrawnSide = 2560

// errMerged says the merged image is in a form not read here or does not
// read; the thumbnail resource is tried instead.
var errMerged = errors.New("the merged image cannot be read")

// The compressions of the image data section: zip (2, 3) is not read.
const (
	compRaw = 0
	compRLE = 1
)

// mergedPicture decodes the merged image and encodes the stand-in.
func (f *psdFile) mergedPicture(ctx context.Context) (Picture, error) {
	img, err := f.composite(ctx)
	if err != nil {
		return Picture{}, err
	}
	grey := f.mode == modeGrey || f.mode == modeDuotone || f.mode == modeBitmap
	profile := f.profile
	if f.mode == modeCMYK || f.mode == modeLab { // turned into sRGB here
		profile = nil
	}
	data, err := encodePicture(img, grey, profile)
	if err != nil {
		return Picture{}, err
	}
	b := img.Bounds()
	about := About{
		Width: f.width, Height: f.height, Source: SourceMergedImage,
		PreviewWidth: b.Dx(), PreviewHeight: b.Dy(),
	}
	return Picture{Data: data, About: about}, nil
}

// composite decodes the merged image sampled down to DrawnSide.
func (f *psdFile) composite(ctx context.Context) (*image.NRGBA, error) {
	m, err := f.newMerged()
	if err != nil {
		return nil, err
	}
	if err := m.openPlanes(); err != nil {
		f.damaged = true
		return nil, err
	}
	for oy := range m.oh {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		if err := m.band(oy); err != nil {
			f.damaged = true
			return nil, f.readFailed(err)
		}
	}
	return m.out, nil
}

// readFailed records a read error of the file itself, so a file that
// could not be read is not taken for one without a preview.
func (f *psdFile) readFailed(err error) error {
	if !errors.Is(err, io.EOF) && !errors.Is(err, io.ErrUnexpectedEOF) && !errors.Is(err, errMerged) && f.s.err == nil {
		f.s.err = err
	}
	return errMerged
}

// merged is a merged image being read.
type merged struct {
	f        *psdFile
	ow, oh   int
	rowBytes int
	comp     int
	conv     converter
	planes   []plane // the channels read: the colour ones, then alpha
	alpha    bool    // the last of sums is alpha
	// alphaRead says a channel is read for alpha: indexed's comes from
	// its transparent colour.
	alphaRead bool
	sums      [][]uint64 // per channel of the stand-in, one per stand-in column
	row       []byte     // one source row
	packed    []byte     // one compressed source row
	out       *image.NRGBA
}

// plane is one channel's rows, read in order.
type plane struct {
	counts *bufio.Reader // RLE: the rows' lengths; nil for raw
	data   *bufio.Reader
}

// newMerged checks the form of the merged image and sizes the stand-in.
func (f *psdFile) newMerged() (*merged, error) {
	conv, ok := converterOf(f)
	if !ok {
		return nil, errMerged
	}
	head := f.s.small(f.data, 2)
	if head == nil {
		return nil, errMerged
	}
	m := &merged{f: f, comp: int(binary.BigEndian.Uint16(head)), conv: conv}
	if m.comp != compRaw && m.comp != compRLE {
		return nil, errMerged
	}
	m.alpha = f.transparent(conv.planes)
	m.alphaRead = m.alpha
	if f.mode == modeIndexed {
		m.alpha = f.transIndex >= 0 && f.transIndex < 256
	}
	m.rowBytes = (f.width*f.depth + 7) / 8
	m.ow, m.oh = drawnSize(f.width, f.height)
	work := conv.channels(m.alpha)
	m.sums = make([][]uint64, work)
	for i := range m.sums {
		m.sums[i] = make([]uint64, m.ow)
	}
	m.row = make([]byte, m.rowBytes)
	m.packed = make([]byte, maxPacked(m.rowBytes))
	m.out = image.NewNRGBA(image.Rect(0, 0, m.ow, m.oh))
	return m, nil
}

// transparent says whether the channel after the colour ones is the
// merged image's transparency: the layer count says so, or the extra
// channels are not all named alpha channels.
func (f *psdFile) transparent(colours int) bool {
	if f.channels <= colours || f.mode == modeIndexed || f.mode == modeBitmap {
		return false
	}
	return f.layers < 0 || !f.alphaIDs || !f.allNamed
}

// drawnSize is the stand-in's size for a w by h document: the same, or
// sampled down to DrawnSide on its long side.
func drawnSize(w, h int) (int, int) {
	long := max(w, h)
	if long <= DrawnSide {
		return w, h
	}
	return max(1, w*DrawnSide/long), max(1, h*DrawnSide/long)
}

// maxPacked is the longest PackBits row of n bytes accepted: twice it, as
// a writer that puts every byte in a literal of its own would.
func maxPacked(n int) int { return 2*n + 2 }

// readCount is the number of channels read: the colour ones and alpha.
func (m *merged) readCount() int {
	n := m.conv.planes
	if m.alphaRead {
		n++
	}
	return n
}

// openPlanes finds where each channel read starts.
func (m *merged) openPlanes() error {
	f := m.f
	start := f.data + 2
	rows := int64(f.height)
	if m.comp == compRaw {
		each := rows * int64(m.rowBytes)
		if int64(m.readCount())*each > f.s.size-start {
			return errMerged
		}
		for c := range m.readCount() {
			m.planes = append(m.planes, plane{data: m.reader(start+int64(c)*each, each)})
		}
		return nil
	}
	return m.openRLE(start)
}

// openRLE reads the table of row lengths once to find where each channel's
// rows start, then reads it again alongside them.
func (m *merged) openRLE(start int64) error {
	f := m.f
	width := int64(2)
	if f.psb {
		width = 4
	}
	rows := int64(f.height)
	table := int64(f.channels) * rows * width
	if table > f.s.size-start {
		return errMerged
	}
	totals, err := m.channelTotals(start, rows, width)
	if err != nil {
		return err
	}
	at := start + table
	for c := range m.readCount() {
		if totals[c] > f.s.size-at {
			return errMerged
		}
		m.planes = append(m.planes, plane{
			counts: m.reader(start+int64(c)*rows*width, rows*width),
			data:   m.reader(at, totals[c]),
		})
		at += totals[c]
	}
	return nil
}

// channelTotals sums the row lengths of each channel read.
func (m *merged) channelTotals(start, rows, width int64) ([]int64, error) {
	totals := make([]int64, m.readCount())
	r := m.reader(start, int64(len(totals))*rows*width)
	for c := range totals {
		for range rows {
			n, err := m.count(r, width)
			if err != nil {
				return nil, err
			}
			totals[c] += int64(n)
		}
	}
	return totals, nil
}

// count reads one row's length.
func (m *merged) count(r *bufio.Reader, width int64) (int, error) {
	var b [4]byte
	d := b[:width]
	if _, err := io.ReadFull(r, d); err != nil {
		return 0, err
	}
	n := int(binary.BigEndian.Uint16(d))
	if width == 4 {
		n = int(binary.BigEndian.Uint32(d))
	}
	if n > len(m.packed) {
		return 0, errMerged
	}
	return n, nil
}

// reader reads the file from off for n bytes, in order.
func (m *merged) reader(off, n int64) *bufio.Reader {
	return bufio.NewReaderSize(io.NewSectionReader(m.f.s.r, off, n), 64<<10)
}

// next reads the next row of a channel into m.row.
func (m *merged) next(p plane) error {
	if p.counts == nil {
		_, err := io.ReadFull(p.data, m.row)
		return err
	}
	width := int64(2)
	if m.f.psb {
		width = 4
	}
	n, err := m.count(p.counts, width)
	if err != nil {
		return err
	}
	if _, err := io.ReadFull(p.data, m.packed[:n]); err != nil {
		return err
	}
	if !unpackBits(m.packed[:n], m.row) {
		return errMerged
	}
	return nil
}

// unpackBits decodes one PackBits row into dst, which it must fill.
// Every byte read gives at most 128 bytes, so a crafted file costs work in
// proportion to its size.
func unpackBits(src, dst []byte) bool {
	o := 0
	for i := 0; i < len(src) && o < len(dst); {
		n := int(int8(src[i]))
		i++
		switch {
		case n >= 0:
			if i+n+1 > len(src) || o+n+1 > len(dst) {
				return false
			}
			o += copy(dst[o:], src[i:i+n+1])
			i += n + 1
		case n != -128:
			if i >= len(src) || o+1-n > len(dst) {
				return false
			}
			for end := o + 1 - n; o < end; o++ {
				dst[o] = src[i]
			}
			i++
		}
	}
	return o == len(dst)
}

// band reads the source rows of stand-in row oy and writes it.
func (m *merged) band(oy int) error {
	h := m.f.height
	y0, y1 := oy*h/m.oh, (oy+1)*h/m.oh
	for range y1 - y0 {
		for c, p := range m.planes {
			if err := m.next(p); err != nil {
				return err
			}
			m.add(c)
		}
	}
	m.emit(oy, y1-y0)
	return nil
}
