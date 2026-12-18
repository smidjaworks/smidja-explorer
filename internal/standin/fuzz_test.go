package standin

import (
	"bytes"
	"strings"
	"testing"
	"unicode/utf8"
)

// The fuzzers run their seeds, the generated files, in every go test; a
// longer run is `go test -fuzz FuzzRaw ./internal/standin` by hand (and
// FuzzPSD, FuzzClip, FuzzPureRef, FuzzKrita, FuzzBMP). They
// call the adapter itself, not Extract, so a panic fails them instead of
// being turned into ErrMalformed.

// seeds are the generated raw-like files.
func seeds(f *testing.F) [][]byte {
	return [][]byte{cr2Like(f, 1), cr2Like(f, 6), dngLike(f), nefLike(f), rafLike(f), cr3Like(f), exifRawLike(f), losslessJPEG, {}}
}

func FuzzRaw(f *testing.F) {
	for _, s := range seeds(f) {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, data []byte) {
		p, err := Raw{}.Extract(ctx, bytes.NewReader(data), int64(len(data)))
		if err != nil {
			return
		}
		if len(p.Data) < 4 || p.Data[0] != 0xFF || p.Data[1] != 0xD8 {
			t.Fatal("a stand-in that is not a JPEG")
		}
		if p.Width <= 0 || p.Height <= 0 || p.PreviewWidth <= 0 || p.PreviewHeight <= 0 {
			t.Fatalf("sizes: %+v", p.About)
		}
		checkMeta(t, p.Metadata)
	})
}

// checkMeta fails metadata that is not EXIF fields of valid, bounded,
// non-empty text.
func checkMeta(t *testing.T, meta map[string]string) {
	t.Helper()
	if len(meta) > len(ifd0Fields)+len(exifFields)+len(gpsFields)+1 { // and GPSAltitudeRef
		t.Fatalf("%d fields", len(meta))
	}
	for k, v := range meta {
		if !strings.HasPrefix(k, ExifPrefix) || v == "" || len(v) > maxText || !utf8.ValidString(v) {
			t.Fatalf("field %q: %q", k, v)
		}
	}
}

// checkDrawn fails a stand-in that is not a PNG or JPEG of the size About
// says, or whose sizes are not positive.
func checkDrawn(t *testing.T, p Picture) {
	t.Helper()
	w, h, ok := pictureSize(p.Data)
	if !ok {
		t.Fatal("a stand-in that is not a PNG or JPEG")
	}
	if w != p.PreviewWidth || h != p.PreviewHeight || p.Width <= 0 || p.Height <= 0 {
		t.Fatalf("sizes: %+v, the picture %dx%d", p.About, w, h)
	}
}

func FuzzPSD(f *testing.F) {
	for _, s := range psdSeeds(f) {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, data []byte) {
		p, err := PSD{}.Extract(ctx, bytes.NewReader(data), int64(len(data)))
		if err == nil {
			checkDrawn(t, p)
		}
	})
}

func FuzzClip(f *testing.F) {
	for _, s := range clipSeeds(f) {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, data []byte) {
		p, err := Clip{}.Extract(ctx, bytes.NewReader(data), int64(len(data)))
		if err == nil {
			checkDrawn(t, p)
		}
	})
}

func FuzzPureRef(f *testing.F) {
	for _, s := range boardSeeds(f) {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, data []byte) {
		p, err := PureRef{}.Extract(ctx, bytes.NewReader(data), int64(len(data)))
		if err != nil {
			return
		}
		w, h, ok := pictureSize(p.Data)
		if !ok || w != p.PreviewWidth || h != p.PreviewHeight {
			t.Fatalf("sizes: %+v, the picture %dx%d", p.About, w, h)
		}
	})
}

func FuzzKrita(f *testing.F) {
	for _, k := range []kra{kraOf(f, 30, 20), {mimetype: kritaType, preview: tinyPNG(f, 4, 3)}} {
		f.Add(k.file(f))
	}
	f.Fuzz(func(t *testing.T, data []byte) {
		p, err := Krita{}.Extract(ctx, bytes.NewReader(data), int64(len(data)))
		if err != nil {
			return
		}
		w, h, ok := pictureSize(p.Data)
		if !ok || w != p.PreviewWidth || h != p.PreviewHeight {
			t.Fatalf("sizes: %+v, the picture %dx%d", p.About, w, h)
		}
	})
}

func FuzzBMP(f *testing.F) {
	pal := [][3]byte{{0, 0, 0}, {255, 0, 0}, {0, 255, 0}, {0, 0, 255}}
	for _, s := range [][]byte{
		encoded(f, quad()),
		bmpOf(bmpHead{headerSize: bmpInfo, w: 4, h: 3, bpp: 8, comp: bmpRLE8, palette: pal}, []byte{3, 1, 0, 0, 0, 3, 2, 3, 2, 0, 0, 2, 1, 1, 0, 1}),
		bmpOf(bmpHead{headerSize: bmpInfo, w: 5, h: 2, bpp: 4, comp: bmpRLE4, palette: pal}, []byte{3, 0x12, 0, 3, 0x21, 0x20, 0, 0}),
		bmpOf(bmpHead{headerSize: 108, w: 2, h: -1, bpp: 32, comp: bmpBitFields, masks: []uint32{0xFF0000, 0xFF00, 0xFF, 0xFF000000}}, make([]byte, 8)),
		bmpOf(bmpHead{headerSize: bmpInfo, w: 2, h: 1, bpp: 16, comp: bmpBitFields, masks: []uint32{0xF800, 0x07E0, 0x001F}}, make([]byte, 4)),
	} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, data []byte) {
		p, err := BMP{}.Extract(ctx, bytes.NewReader(data), int64(len(data)))
		if err == nil {
			checkDrawn(t, p)
		}
	})
}

func FuzzFinish(f *testing.F) {
	for _, s := range seeds(f) {
		f.Add(s, 6, true)
	}
	f.Add(tinyJPEG(f, 4, 4), 3, false)
	f.Fuzz(func(t *testing.T, data []byte, orient int, adobe bool) {
		var profile []byte
		if adobe {
			profile = adobeRGB
		}
		out := finish(bytes.Clone(data), orient, profile)
		roomy := make([]byte, headerRoom+len(data))
		copy(roomy[headerRoom:], data)
		if !bytes.Equal(finishIn(roomy, headerRoom, orient, profile), out) {
			t.Fatal("the header written in place differs from the one copied")
		}
		_, scan, ok := header(data)
		if !ok {
			if !bytes.Equal(out, data) {
				t.Fatal("a JPEG whose header does not read was changed")
			}
			return
		}
		if !bytes.HasSuffix(out, data[scan:]) {
			t.Fatal("the scan was not kept as it was")
		}
		if _, _, ok := header(out); !ok {
			t.Fatal("the header written does not read")
		}
	})
}
