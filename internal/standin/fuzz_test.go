package standin

import (
	"bytes"
	"testing"
)

// The fuzzers run their seeds, the generated files, in every go test; a
// longer run is `go test -fuzz FuzzRaw ./internal/standin` by hand. They
// call the adapter itself, not Extract, so a panic fails them instead of
// being turned into ErrMalformed.

// seeds are the generated raw-like files.
func seeds(f *testing.F) [][]byte {
	return [][]byte{cr2Like(f, 1), cr2Like(f, 6), dngLike(f), nefLike(f), rafLike(f), cr3Like(f), losslessJPEG, {}}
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
	})
}

func FuzzFinish(f *testing.F) {
	for _, s := range seeds(f) {
		f.Add(s, 6, true)
	}
	f.Add(tinyJPEG(f, 4, 4), 3, false)
	f.Fuzz(func(t *testing.T, data []byte, orient int, adobe bool) {
		out := finish(data, orient, adobe)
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
