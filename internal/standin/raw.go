package standin

import (
	"bytes"
	"context"
	"encoding/binary"
	"io"
)

// Raw reads a camera raw file's largest embedded JPEG (ADR 0056):
// through the TIFF walker for the formats built on TIFF, CR3's boxes,
// RAF's header. The raw's orientation goes into the stand-in as EXIF, and
// the Adobe RGB profile when the file says its previews are in Adobe RGB;
// the raw's own EXIF (exif.go) is the picture's Metadata.
type Raw struct{}

func (Raw) Name() string { return "raw" }

// Version 2 reads the raw's own EXIF; 3 a CR3's full-size JPEG whose size
// is in stsz's table; 4 whether the altitude is below sea level (ADR 0067).
func (Raw) Version() int { return 4 }

func (Raw) Extensions() []string {
	return []string{
		"3fr", "arw", "cr2", "cr3", "dng", "iiq", "nef", "nrw", "orf", "pef", "raf", "rw2", "sr2", "srw",
	}
}

// rafMagic starts every Fujifilm RAF file.
var rafMagic = []byte("FUJIFILMCCD-RAW ")

func (Raw) Extract(ctx context.Context, r io.ReaderAt, size int64) (Picture, error) {
	s := &source{r: r, size: size}
	head := s.small(0, 16)
	if head == nil {
		return Picture{}, s.broken()
	}
	var facts tiffFacts
	switch {
	case bytes.Equal(head, rafMagic):
		readRAF(s, &facts)
	case string(head[4:12]) == "ftypcrx ":
		readCR3(s, &facts)
	case !readTIFF(s, 0, &facts):
		return Picture{}, s.broken()
	}
	best, ok := s.largest(ctx, facts.previews)
	if !ok {
		if err := ctx.Err(); err != nil {
			return Picture{}, err
		}
		return Picture{}, s.failed()
	}
	return picture(s, best, &facts)
}

// headerRoom is what finish can add to a preview's header: the
// orientation's EXIF and the Adobe RGB profile. The preview is read after
// that much room, so its header grows in place and the preview, up to
// MaxPreview, is not copied.
var headerRoom = len(exifSegment(1)) + len(appendICC(nil, adobeRGB))

// picture reads the chosen JPEG and makes the stand-in of it.
func picture(s *source, best preview, facts *tiffFacts) (Picture, error) {
	buf := s.readRoom(best.off, best.n, MaxPreview, headerRoom)
	if buf == nil {
		return Picture{}, s.failed()
	}
	data := buf[headerRoom:]
	own := ownFacts(data)
	orient := facts.orientation
	if orient < 1 || orient > 8 {
		orient = 0 // the JPEG's own EXIF stays
	}
	var profile []byte
	if facts.adobe || best.adobe || own.adobe {
		profile = adobeRGB
	}
	data = finishIn(buf, headerRoom, orient, profile)
	if orient == 0 {
		orient = own.orientation
	}
	w, h := facts.original()
	if w*h < best.w*best.h {
		w, h = best.w, best.h
	}
	about := About{Width: w, Height: h, Source: SourceEmbeddedJPEG, PreviewWidth: best.w, PreviewHeight: best.h}
	if orient >= 5 && orient <= 8 {
		about.Width, about.Height = h, w
		about.PreviewWidth, about.PreviewHeight = best.h, best.w
	}
	return Picture{Data: data, About: about, Metadata: mergeMeta(facts.meta, own.meta)}, nil
}

// readRAF takes the JPEG RAF's header names at bytes 84 and 88, and the
// image size from its directory of records. The JPEG carries its own
// EXIF, which stays.
func readRAF(s *source, facts *tiffFacts) {
	h := s.small(0, 100)
	if h == nil {
		return
	}
	be := binary.BigEndian
	facts.previews = append(facts.previews, preview{off: int64(be.Uint32(h[84:])), n: int64(be.Uint32(h[88:]))})
	facts.mainW, facts.mainH = rafSize(s, int64(be.Uint32(h[92:])), int64(be.Uint32(h[96:])))
}

// RAF's records: the image's size as cropped, and in full.
const (
	rafFullSize    = 0x100
	rafCroppedSize = 0x111
	maxRAFRecords  = 256
)

// rafSize reads the image's size from RAF's records: a count, then records
// of a tag, a length and the data. The size is two 16-bit numbers, height
// first; 0 when no record says.
func rafSize(s *source, off, n int64) (w, h int) {
	d := s.small(off, n)
	if len(d) < 4 {
		return 0, 0
	}
	be := binary.BigEndian
	count := be.Uint32(d)
	for i, p := uint32(0), 4; i < count && i < maxRAFRecords && p+4 <= len(d); i++ {
		tag, size := be.Uint16(d[p:]), int(be.Uint16(d[p+2:]))
		p += 4
		if p+size > len(d) {
			break
		}
		if (tag == rafCroppedSize || (tag == rafFullSize && w == 0)) && size == 4 {
			h, w = int(be.Uint16(d[p:])), int(be.Uint16(d[p+2:]))
		}
		p += size
	}
	return w, h
}
