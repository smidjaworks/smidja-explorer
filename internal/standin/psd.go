package standin

import (
	"context"
	"encoding/binary"
	"errors"
	"io"
)

// PSD reads Photoshop's PSD and PSB (phase4e-spike.md §3). The stand-in is
// the merged image at the end of the file, decoded row by row and sampled
// down to at most DrawnSide pixels (merged.go), so even a huge PSB costs a
// few rows of memory; when the file says its merged image is not real
// (hasRealMergedData 0, Photoshop's "Maximize compatibility" off), or it is
// in a form not read here, the stand-in is the thumbnail resource, a JPEG
// of at most 160 pixels. The original's size is the document's.
type PSD struct{}

func (PSD) Name() string { return "psd" }

func (PSD) Version() int { return 1 }

func (PSD) Extensions() []string { return []string{"psb", "psd"} }

func (PSD) Extract(ctx context.Context, r io.ReaderAt, size int64) (Picture, error) {
	s := &source{r: r, size: size}
	f, ok := readPSD(s)
	if !ok {
		return Picture{}, s.broken()
	}
	if f.merged {
		pic, err := f.mergedPicture(ctx)
		if err == nil {
			return pic, nil
		}
		if ctx.Err() != nil {
			return Picture{}, ctx.Err()
		}
	}
	pic, err := f.thumbnail(ctx)
	if errors.Is(err, ErrNoPreview) && f.damaged {
		return Picture{}, s.broken() // its merged image is cut short or broken, and nothing else is there
	}
	return pic, err
}

// The colour modes of a PSD's header.
const (
	modeBitmap       = 0
	modeGrey         = 1
	modeIndexed      = 2
	modeRGB          = 3
	modeCMYK         = 4
	modeMultichannel = 7
	modeDuotone      = 8
	modeLab          = 9
)

// The sizes a PSD and a PSB may have, and the most channels.
const (
	psdMaxSide  = 30000
	psbMaxSide  = 300000
	maxChannels = 56
)

// psdFile is what the sections before the merged image say.
type psdFile struct {
	s                                    *source
	psb                                  bool
	channels, width, height, depth, mode int

	palette    []byte // indexed: 256 reds, 256 greens, 256 blues
	transIndex int    // indexed: the transparent colour, -1 for none
	merged     bool   // the merged image is the picture (hasRealMergedData)
	thumb      preview
	profile    []byte // the ICC profile, when not too large
	// alphaIDs and allNamed are the alpha channels' identifiers: a document
	// whose extra channels all have one has no transparency among them.
	alphaIDs, allNamed bool
	layers             int   // the layer count; negative: the merged image has transparency
	data               int64 // where the image data section starts
	// damaged says the merged image is in a form read here but its data
	// does not read: cut short, or a row that does not fill.
	damaged bool
}

// readPSD reads the header and walks the sections to the merged image.
func readPSD(s *source) (*psdFile, bool) {
	f, ok := psdHeader(s)
	if !ok {
		return nil, false
	}
	start, next, ok := f.section(26, false)
	if !ok {
		return nil, false
	}
	if f.mode == modeIndexed && next-start >= 768 {
		f.palette = s.small(start, 768)
	}
	if start, next, ok = f.section(next, false); !ok {
		return nil, false
	}
	f.resources(start, next)
	if start, next, ok = f.section(next, f.psb); !ok {
		return nil, false
	}
	f.layerCount(start, next)
	f.data = next
	return f, true
}

// psdHeader reads the 26-byte header; ok is false for a file that is not
// a PSD or PSB, or one whose sizes are out of bounds.
func psdHeader(s *source) (*psdFile, bool) {
	h := s.small(0, 26)
	if h == nil || string(h[:4]) != "8BPS" {
		return nil, false
	}
	be := binary.BigEndian
	version := be.Uint16(h[4:])
	f := &psdFile{
		s: s, psb: version == 2, channels: int(be.Uint16(h[12:])),
		height: int(be.Uint32(h[14:])), width: int(be.Uint32(h[18:])),
		depth: int(be.Uint16(h[22:])), mode: int(be.Uint16(h[24:])),
		merged: true, transIndex: -1,
	}
	limit := psdMaxSide
	if f.psb {
		limit = psbMaxSide
	}
	ok := (version == 1 || version == 2) && f.channels >= 1 && f.channels <= maxChannels &&
		f.width >= 1 && f.height >= 1 && f.width <= limit && f.height <= limit
	return f, ok
}

// section reads the length at off, 8 bytes when wide and 4 otherwise, and
// returns where the section's body starts and where the next one does.
func (f *psdFile) section(off int64, wide bool) (start, next int64, ok bool) {
	width := int64(4)
	if wide {
		width = 8
	}
	d := f.s.small(off, width)
	if d == nil {
		return 0, 0, false
	}
	var n uint64
	if wide {
		n = binary.BigEndian.Uint64(d)
	} else {
		n = uint64(binary.BigEndian.Uint32(d))
	}
	start = off + width
	if n > uint64(f.s.size-start) {
		return 0, 0, false
	}
	return start, start + int64(n), true
}

// rowCountWidth is the width of one row's byte count in a table of RLE
// rows: 2 bytes in a PSD, 4 in a PSB.
func (f *psdFile) rowCountWidth() int64 {
	if f.psb {
		return 4
	}
	return 2
}

// layerCount reads the layer count at the start of the layer and mask
// section, if it has one.
func (f *psdFile) layerCount(start, end int64) {
	if end-start < 2 {
		return
	}
	body, next, ok := f.section(start, f.psb)
	if !ok || next > end || next-body < 2 {
		return
	}
	if d := f.s.small(body, 2); d != nil {
		f.layers = int(int16(binary.BigEndian.Uint16(d)))
	}
}

// The image resources read.
const (
	resVersionInfo  = 0x0421
	resThumbnail    = 0x040C
	resICCProfile   = 0x040F
	resTransparency = 0x0417
	resAlphaIDs     = 0x041D
	maxResources    = 4096
)

// resources walks the image resources between start and end.
func (f *psdFile) resources(start, end int64) {
	for q, i := start, 0; q < end && i < maxResources; i++ {
		id, body, n, ok := f.resourceAt(q, end)
		if !ok {
			return
		}
		f.resource(id, body, n)
		q = body + n + n&1
	}
}

// resourceSignatures start an image resource: Photoshop's and those other
// programs write.
var resourceSignatures = map[string]bool{"8BIM": true, "MeSa": true, "AgHg": true, "PHUT": true, "DCSR": true}

// resourceAt reads the resource block at q: its ID, where its data starts
// and how long it is.
func (f *psdFile) resourceAt(q, end int64) (id uint16, body, n int64, ok bool) {
	h := f.s.small(q, 7)
	if h == nil || !resourceSignatures[string(h[:4])] {
		return 0, 0, 0, false
	}
	name := int64(h[6]) + 1 // a Pascal string, its length byte included
	name += name & 1        // padded to even
	size := f.s.small(q+6+name, 4)
	if size == nil {
		return 0, 0, 0, false
	}
	body = q + 6 + name + 4
	n = int64(binary.BigEndian.Uint32(size))
	if body > end || n > end-body {
		return 0, 0, 0, false
	}
	return binary.BigEndian.Uint16(h[4:]), body, n, true
}

// resource takes what a resource says.
func (f *psdFile) resource(id uint16, body, n int64) {
	switch id {
	case resVersionInfo:
		if d := f.s.small(body, min(n, 5)); len(d) == 5 {
			f.merged = d[4] != 0
		}
	case resThumbnail:
		if d := f.s.small(body, min(n, 28)); len(d) == 28 && binary.BigEndian.Uint32(d) == 1 { // 1: JPEG
			f.thumb = preview{off: body + 28, n: n - 28}
		}
	case resICCProfile:
		f.profile = f.s.small(body, n)
	case resTransparency:
		if d := f.s.small(body, min(n, 2)); len(d) == 2 {
			f.transIndex = int(binary.BigEndian.Uint16(d))
		}
	case resAlphaIDs:
		f.alphaIDs = true
		d := f.s.small(body, n-n%4)
		f.allNamed = len(d) > 0
		for i := 0; i+4 <= len(d); i += 4 {
			f.allNamed = f.allNamed && binary.BigEndian.Uint32(d[i:]) > 0
		}
	}
}

// thumbnail is the stand-in from the thumbnail resource.
func (f *psdFile) thumbnail(ctx context.Context) (Picture, error) {
	best, ok := f.s.largest(ctx, []preview{f.thumb})
	if !ok {
		if err := ctx.Err(); err != nil {
			return Picture{}, err
		}
		return Picture{}, f.s.failed()
	}
	data := f.s.read(best.off, best.n, MaxPreview)
	if data == nil {
		return Picture{}, f.s.failed()
	}
	about := About{
		Width: f.width, Height: f.height, Source: SourceEmbeddedThumbnail,
		PreviewWidth: best.w, PreviewHeight: best.h,
	}
	return Picture{Data: data, About: about}, nil
}
