package standin

import (
	"bytes"
	"encoding/binary"
	"errors"
	"testing"
	"unicode/utf16"
)

// Generated .pur-shaped files: PureRef's header and, for the database it
// was written over, plain bytes, as the adapter never reads them.

// board is the header's fields.
type board struct {
	format, saved, checksum string
	thumb                   []byte
	thumbLen                uint32
	database                uint64 // 0 is where it belongs
}

// boardOf is a board of PureRef 2.1.3 with this thumbnail.
func boardOf(thumb []byte) board {
	return board{format: "2.1", saved: "2.1.3", checksum: "64dcaa0716886d1a44317684040b0a63", thumb: thumb, thumbLen: uint32(len(thumb))}
}

func boardString(b []byte, s string) []byte {
	units := utf16.Encode([]rune(s))
	b = binary.BigEndian.AppendUint32(b, uint32(2*len(units)))
	for _, u := range units {
		b = binary.BigEndian.AppendUint16(b, u)
	}
	return b
}

// file is the board as PureRef writes it: the header over the database's
// first bytes, which follow the database.
func (f board) file() []byte {
	b := append(boardString(nil, f.format), 0, 0, 0, 0)
	place := len(b)
	b = boardString(boardString(append(b, make([]byte, 8)...), f.saved), f.checksum)
	b = append(binary.BigEndian.AppendUint32(b, f.thumbLen), f.thumb...)
	head := len(b)
	b = append(b, make([]byte, 5000)...)
	if f.database == 0 {
		f.database = uint64(len(b))
	}
	binary.BigEndian.PutUint64(b[place:], f.database)
	return append(b, bytes.Repeat([]byte{7}, head)...)
}

func boardSeeds(t testing.TB) [][]byte {
	old := boardOf(nil)
	old.format = "1.10"
	return [][]byte{boardOf(tinyJPEG(t, 16, 16)).file(), boardOf(nil).file(), old.file(), {}}
}

func extractBoard(data []byte) (Picture, error) {
	return Extract(ctx, PureRef{}, bytes.NewReader(data), int64(len(data)))
}

func TestTheBoardsThumbnailIsTheStandIn(t *testing.T) {
	thumb := tinyJPEG(t, 256, 256)
	p, err := extractBoard(boardOf(thumb).file())
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(p.Data, thumb) {
		t.Error("the stand-in is not the thumbnail as it is")
	}
	// The board's own size is not known, and not said to be the thumbnail's.
	if want := (About{Source: SourceBoardThumbnail, PreviewWidth: 256, PreviewHeight: 256}); p.About != want {
		t.Errorf("about %+v, want %+v", p.About, want)
	}
}

func TestABoardWithoutAThumbnail(t *testing.T) {
	none, null, old := boardOf(nil), boardOf(nil), boardOf(nil)
	null.thumbLen = noBytes
	old.format = "1.10"
	for name, f := range map[string]board{"empty": none, "not there": null, "PureRef 1": old} {
		if _, err := extractBoard(f.file()); !errors.Is(err, ErrNoPreview) {
			t.Errorf("%s: %v, want ErrNoPreview", name, err)
		}
	}
}

func TestABrokenBoard(t *testing.T) {
	thumb := tinyJPEG(t, 16, 16)
	whole := boardOf(thumb)
	change := func(do func(*board)) []byte {
		f := whole
		do(&f)
		return f.file()
	}
	long := bytes.Repeat([]byte("7"), maxBoardText)
	for name, data := range map[string][]byte{
		"empty":                       {},
		"another file":                thumb,
		"no version":                  change(func(f *board) { f.format = "board" }),
		"a string too long":           change(func(f *board) { f.saved = string(long) }),
		"a thumbnail past the file":   change(func(f *board) { f.thumbLen = 1 << 30 }),
		"a thumbnail in the database": change(func(f *board) { f.database = 100 }),
		"a database past the file":    change(func(f *board) { f.database = 1 << 40 }),
		"a thumbnail of another kind": boardOf([]byte("not a picture")).file(),
		"cut in the place":            whole.file()[:14],
		"cut in the checksum":         whole.file()[:60],
		"cut before the thumbnail":    whole.file()[:104],
		"cut in the thumbnail":        whole.file()[:200],
	} {
		if _, err := extractBoard(data); !errors.Is(err, ErrMalformed) {
			t.Errorf("%s: %v, want ErrMalformed", name, err)
		}
	}
}
