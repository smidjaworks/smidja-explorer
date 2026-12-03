package standin

import (
	"bytes"
	"database/sql"
	"encoding/binary"
	"errors"
	"image"
	"image/color"
	"image/png"
	"testing"
)

// Generated .clip-shaped files: a CSFCHUNK container around a SQLite
// database made here, with the tables the adapter reads.

// tinyPNG is a PNG of w by h pixels.
func tinyPNG(t testing.TB, w, h int) []byte {
	t.Helper()
	img := image.NewNRGBA(image.Rect(0, 0, w, h))
	for i := range img.Pix {
		img.Pix[i] = 0xC0
	}
	img.SetNRGBA(0, 0, color.NRGBA{0, 0, 0, 0})
	var b bytes.Buffer
	if err := png.Encode(&b, img); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

// clipDB is a database's bytes, made by running the statements.
func clipDB(t testing.TB, stmts ...string) []byte {
	t.Helper()
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	conn, err := db.Conn(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	for _, s := range stmts {
		if _, err := conn.ExecContext(ctx, s); err != nil {
			t.Fatalf("%s: %v", s, err)
		}
	}
	var out []byte
	err = conn.Raw(func(dc any) error {
		s, ok := dc.(interface{ Serialize() ([]byte, error) })
		if !ok {
			return errors.New("no Serialize")
		}
		out, err = s.Serialize()
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return out
}

// clipTables are the tables of the sample, the columns the adapter reads.
const clipTables = `CREATE TABLE Canvas (MainId INTEGER PRIMARY KEY, CanvasWidth REAL, CanvasHeight REAL, CanvasResolution REAL);
CREATE TABLE CanvasPreview (MainId INTEGER PRIMARY KEY, CanvasId INTEGER, ImageType INTEGER, ImageWidth INTEGER, ImageHeight INTEGER, ImageData BLOB)`

// clipWith is a database with a 300 by 200 canvas and the previews.
func clipWith(t testing.TB, previews ...[]byte) []byte {
	t.Helper()
	stmts := []string{clipTables, "INSERT INTO Canvas VALUES (1, 300, 200, 350)"}
	for _, p := range previews {
		stmts = append(stmts, "INSERT INTO CanvasPreview (CanvasId, ImageType, ImageWidth, ImageHeight, ImageData) VALUES (1, 1, 0, 0, x'"+hexOf(p)+"')")
	}
	return clipDB(t, stmts...)
}

func hexOf(d []byte) string {
	const digits = "0123456789abcdef"
	out := make([]byte, 0, 2*len(d))
	for _, b := range d {
		out = append(out, digits[b>>4], digits[b&15])
	}
	return string(out)
}

// chunk is one chunk of the container.
type chunk struct {
	typ  string
	data []byte
}

// container wraps chunks as a .clip file.
func container(chunks ...chunk) []byte {
	b := []byte("CSFCHUNK")
	b = binary.BigEndian.AppendUint64(b, 0) // the file's size, set below
	b = binary.BigEndian.AppendUint64(b, 24)
	for _, c := range chunks {
		b = append(b, "CHNK"+c.typ...)
		b = binary.BigEndian.AppendUint64(b, uint64(len(c.data)))
		b = append(b, c.data...)
	}
	binary.BigEndian.PutUint64(b[8:], uint64(len(b)))
	return b
}

// clipFile is a .clip with a head, a layer block, the database and a foot.
func clipFile(db []byte) []byte {
	return container(chunk{"Head", make([]byte, 40)}, chunk{"Exta", bytes.Repeat([]byte{7}, 100)},
		chunk{"SQLi", db}, chunk{"Foot", nil})
}

func extractClip(t *testing.T, data []byte) (Picture, error) {
	t.Helper()
	return Extract(ctx, Clip{}, bytes.NewReader(data), int64(len(data)))
}

func TestTheCanvasPreviewIsTheStandIn(t *testing.T) {
	big := tinyPNG(t, 30, 20)
	p, err := extractClip(t, clipFile(clipWith(t, tinyPNG(t, 6, 4), big, []byte("not a picture"))))
	if err != nil {
		t.Fatal(err)
	}
	want := About{Width: 300, Height: 200, Source: SourceCanvasPreview, PreviewWidth: 30, PreviewHeight: 20}
	if p.About != want || !bytes.Equal(p.Data, big) {
		t.Errorf("%+v, want %+v and the largest PNG", p.About, want)
	}
}

func TestAJPEGPreviewAndNoCanvasTable(t *testing.T) {
	jpg := tinyJPEG(t, 24, 16)
	db := clipDB(t, "CREATE TABLE CanvasPreview (ImageWidth INTEGER, ImageHeight INTEGER, ImageData BLOB)",
		"INSERT INTO CanvasPreview VALUES (24, 16, x'"+hexOf(jpg)+"')")
	p, err := extractClip(t, clipFile(db))
	if err != nil {
		t.Fatal(err)
	}
	want := About{Width: 24, Height: 16, Source: SourceCanvasPreview, PreviewWidth: 24, PreviewHeight: 16}
	if p.About != want {
		t.Errorf("%+v, want %+v: the preview's size without a Canvas", p.About, want)
	}
}

func TestAClipWithoutAPreviewIsNoPreview(t *testing.T) {
	noTable := clipDB(t, "CREATE TABLE Canvas (CanvasWidth REAL, CanvasHeight REAL)")
	view := clipDB(t, "CREATE TABLE t (ImageData BLOB)", "CREATE VIEW CanvasPreview AS SELECT ImageData FROM t")
	noSQLi := container(chunk{"Head", nil}, chunk{"Foot", nil})
	long := clipFile(clipWith(t, tinyPNG(t, 4, 4)))
	binary.BigEndian.PutUint64(long[24+8:], 1<<40) // the Head chunk past the end
	for name, data := range map[string][]byte{
		"no rows": clipFile(clipWith(t)), "no table": clipFile(noTable), "a view": clipFile(view),
		"no SQLi": noSQLi,
	} {
		if _, err := extractClip(t, data); !errors.Is(err, ErrNoPreview) {
			t.Errorf("%s: got %v, want ErrNoPreview", name, err)
		}
	}
	// Not a container, or one that reaches past the file: damaged, not without a preview.
	for name, data := range map[string][]byte{
		"a chunk past the end": long, "not a .clip": []byte("CSFCHUNX and more bytes after it"),
		"cut in a chunk header": noSQLi[:len(noSQLi)-4], "empty": {},
	} {
		if _, err := extractClip(t, data); !errors.Is(err, ErrMalformed) {
			t.Errorf("%s: got %v, want ErrMalformed", name, err)
		}
	}
}

func TestABrokenDatabaseIsMalformed(t *testing.T) {
	db := clipWith(t, tinyPNG(t, 4, 4))
	broken := bytes.Clone(db)
	copy(broken[100:], bytes.Repeat([]byte{0xEE}, 400)) // the schema's page
	for name, data := range map[string][]byte{
		"not SQLite": []byte("SQLite format 2\x00 and nothing of a database"),
		"broken":     broken,
	} {
		if _, err := extractClip(t, clipFile(data)); !errors.Is(err, ErrMalformed) {
			t.Errorf("%s: got %v, want ErrMalformed", name, err)
		}
	}
}

// clipSeeds are generated files for the fuzzer.
func clipSeeds(t testing.TB) [][]byte {
	return [][]byte{clipFile(clipWith(t, tinyPNG(t, 8, 6))), clipFile(clipWith(t)), container(chunk{"Head", nil})}
}
