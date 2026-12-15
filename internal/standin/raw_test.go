package standin

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"image/jpeg"
	"io"
	"slices"
	"testing"
)

var ctx = context.Background()

// extract runs the raw adapter over data.
func extract(t *testing.T, data []byte) (Picture, error) {
	t.Helper()
	return Extract(ctx, Raw{}, bytes.NewReader(data), int64(len(data)))
}

// mustExtract runs the raw adapter and checks the stand-in decodes.
func mustExtract(t *testing.T, data []byte) Picture {
	t.Helper()
	p, err := extract(t, data)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := jpeg.Decode(bytes.NewReader(p.Data)); err != nil {
		t.Fatalf("the stand-in does not decode: %v", err)
	}
	return p
}

func TestTheLargestJPEGOfATIFFRawIsTheStandIn(t *testing.T) {
	p := mustExtract(t, cr2Like(t, 1))
	want := About{Width: 4000, Height: 3000, Source: SourceEmbeddedJPEG, PreviewWidth: 64, PreviewHeight: 48}
	if p.About != want {
		t.Errorf("got %+v, want %+v", p.About, want)
	}
}

func TestTheRawsOrientationTurnsTheStandIn(t *testing.T) {
	p := mustExtract(t, cr2Like(t, 6))
	if p.Width != 3000 || p.Height != 4000 || p.PreviewWidth != 48 || p.PreviewHeight != 64 {
		t.Errorf("turned on its side, got %+v", p.About)
	}
	if got := ownFacts(p.Data).orientation; got != 6 {
		t.Errorf("the stand-in's EXIF orientation is %d, want 6", got)
	}
}

func TestUncalibratedColourGetsTheAdobeRGBProfile(t *testing.T) {
	p := mustExtract(t, cr2Like(t, 1))
	segs, _, ok := header(p.Data)
	if !ok || !hasProfile(p.Data, segs) {
		t.Fatal("no ICC profile in the stand-in of an Adobe RGB raw")
	}
	if !bytes.Contains(p.Data, adobeRGB) {
		t.Error("the profile is not AdobeCompat")
	}
}

func TestDNGPreviewsInSubIFDs(t *testing.T) {
	p := mustExtract(t, dngLike(t))
	want := About{Width: 3000, Height: 2000, Source: SourceEmbeddedJPEG, PreviewWidth: 48, PreviewHeight: 32}
	if p.About != want {
		t.Errorf("got %+v, want %+v", p.About, want)
	}
	if segs, _, _ := header(p.Data); !hasProfile(p.Data, segs) {
		t.Error("PreviewColorSpace 3 gave no Adobe RGB profile")
	}
}

func TestNikonsMakerNotePreview(t *testing.T) {
	p := mustExtract(t, nefLike(t))
	if p.PreviewWidth != 30 || p.PreviewHeight != 40 {
		t.Errorf("want the maker note's 40x30 turned by orientation 8, got %+v", p.About)
	}
	if segs, _, _ := header(p.Data); hasProfile(p.Data, segs) {
		t.Error("a profile was added without a colour hint")
	}
}

func TestRAFHeaderJPEGAndSize(t *testing.T) {
	p := mustExtract(t, rafLike(t))
	want := About{Width: 300, Height: 200, Source: SourceEmbeddedJPEG, PreviewWidth: 32, PreviewHeight: 24}
	if p.About != want {
		t.Errorf("got %+v, want %+v", p.About, want)
	}
}

func TestCR3TakesTheFullSizeTrack(t *testing.T) {
	p := mustExtract(t, cr3Like(t))
	want := About{Width: 4000, Height: 5600, Source: SourceEmbeddedJPEG, PreviewWidth: 40, PreviewHeight: 56}
	if p.About != want {
		t.Errorf("got %+v, want %+v", p.About, want)
	}
	// stsz may list its sizes in a table, its one size 0 (review MW-10).
	if tabled := mustExtract(t, cr3Of(t, true)); tabled.About != want {
		t.Errorf("sizes in a table: got %+v, want %+v", tabled.About, want)
	}
	if got := ownFacts(p.Data).orientation; got != 6 {
		t.Errorf("CMT1's orientation in the stand-in: %d, want 6", got)
	}
}

// A well-formed raw without a JPEG is no preview (board 81's no_preview);
// a file that is not a raw at all is malformed, never taken for one.
func TestNoUsablePreviewIsNoPreview(t *testing.T) {
	f := newTIFF(binary.LittleEndian, 42)
	raw := f.blob(losslessJPEG)
	onlyRaw := f.first(f.ifd(0, short(tagCompression, 7), long(tagStripOffsets, raw), long(tagStripByteCounts, uint32(len(losslessJPEG)))))
	for name, data := range map[string][]byte{
		"only sensor data":       onlyRaw,
		"a RAF without its JPEG": append(append([]byte{}, rafMagic...), make([]byte, 100)...),
	} {
		if _, err := extract(t, data); !errors.Is(err, ErrNoPreview) {
			t.Errorf("%s: got %v, want ErrNoPreview", name, err)
		}
	}
	for name, data := range map[string][]byte{
		"not a raw": []byte("this is a text file, not a picture at all"),
		"too short": {0xFF},
		"empty":     {},
	} {
		if _, err := extract(t, data); !errors.Is(err, ErrMalformed) {
			t.Errorf("%s: got %v, want ErrMalformed", name, err)
		}
	}
}

func TestOffsetsOutsideTheFileAreRefused(t *testing.T) {
	f := newTIFF(binary.LittleEndian, 42)
	ifd0 := f.ifd(0, long(tagJPEGOffset, 1<<30), long(tagJPEGLength, 1<<20),
		long(tagSubIFDs, 1<<31), long(tagExifIFD, 0xFFFFFFF0))
	if _, err := extract(t, f.first(ifd0)); !errors.Is(err, ErrNoPreview) {
		t.Errorf("got %v, want ErrNoPreview", err)
	}
}

func TestLoopsEnd(t *testing.T) {
	f := newTIFF(binary.LittleEndian, 42)
	pic := tinyJPEG(t, 8, 8)
	at := f.blob(pic)
	// IFD0 names itself as the next IFD, as its SubIFD and as its EXIF IFD.
	self := f.blob(nil) // where the IFD goes
	ifd0 := f.ifd(self, long(tagJPEGOffset, at), long(tagJPEGLength, uint32(len(pic))),
		long(tagSubIFDs, self), long(tagExifIFD, self))
	if ifd0 != self {
		t.Fatal("the IFD is not where it names itself")
	}
	if p := mustExtract(t, f.first(ifd0)); p.PreviewWidth != 8 {
		t.Errorf("got %+v", p.About)
	}
}

func TestReadErrorsAreNotNoPreview(t *testing.T) {
	broken := errors.New("the drive went away")
	_, err := Extract(ctx, Raw{}, failingReader{broken}, 1000)
	if !errors.Is(err, broken) {
		t.Errorf("got %v, want the read error", err)
	}
}

type failingReader struct{ err error }

func (r failingReader) ReadAt([]byte, int64) (int, error) { return 0, r.err }

func TestAPanicIsMalformed(t *testing.T) {
	_, err := Extract(ctx, panicking{}, bytes.NewReader(nil), 0)
	if !errors.Is(err, ErrMalformed) {
		t.Errorf("got %v, want ErrMalformed", err)
	}
}

type panicking struct{ Raw }

func (panicking) Extract(context.Context, io.ReaderAt, int64) (Picture, error) { panic("crafted") }

func TestTheRegistry(t *testing.T) {
	for _, ext := range []string{"cr2", "cr3", "nef", "arw", "dng", "raf"} {
		if a, ok := For(ext); !ok || a.Name() != "raw" {
			t.Errorf("%s: no raw adapter", ext)
		}
	}
	if _, ok := For("jpg"); ok {
		t.Error("an adapter claims jpg, which the worker reads")
	}
	for ext, name := range map[string]string{"psd": "psd", "psb": "psd", "clip": "clip", "pur": "pureref"} {
		if a, ok := For(ext); !ok || a.Name() != name {
			t.Errorf("%s: no %s adapter", ext, name)
		}
	}
	exts := Extensions()
	if !slices.IsSorted(exts) || len(exts) != len(Raw{}.Extensions())+4 {
		t.Errorf("extensions: %v", exts)
	}
	for _, a := range Adapters() {
		if a.Version() < 1 || a.Name() == "" {
			t.Errorf("adapter %T: name %q, version %d", a, a.Name(), a.Version())
		}
	}
}
