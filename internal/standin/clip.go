package standin

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/binary"
	"errors"
	"fmt"
	"image"
	"image/jpeg"
	"image/png"
	"io"
	"math"
	"time"

	"reflib/internal/sqlitedb"
)

// Clip reads Clip Studio Paint's .clip (phase4e-spike.md §4): a chunk
// container whose SQLi chunk is a whole SQLite database, opened from its
// bytes in memory and read only (sqlitedb.OpenEmbedded). The stand-in is
// the largest image of its CanvasPreview table, a PNG (a JPEG is taken
// too); the original's size is the Canvas table's. Only the chunk headers
// and the database are read, never the layers.
type Clip struct{}

func (Clip) Name() string { return "clip" }

func (Clip) Version() int { return 1 }

func (Clip) Extensions() []string { return []string{"clip"} }

// The container's bounds, and how long the database's queries may take.
const (
	maxDatabase = 64 << 20 // the SQLi chunk holds previews and settings, not the layers
	maxChunks   = 1 << 16
	clipQueries = 30 * time.Second
)

func (Clip) Extract(ctx context.Context, r io.ReaderAt, size int64) (Picture, error) {
	s := &source{r: r, size: size}
	off, n, err := sqliChunk(s)
	if err != nil {
		return Picture{}, err
	}
	data := s.read(off, n, maxDatabase)
	if data == nil {
		return Picture{}, s.failed()
	}
	ctx, cancel := context.WithTimeout(ctx, clipQueries)
	defer cancel()
	db, err := sqlitedb.OpenEmbedded(ctx, data)
	if err != nil {
		return Picture{}, clipFailed(ctx, err)
	}
	defer db.Close()
	pic, err := canvasPreview(ctx, db)
	if err != nil {
		return Picture{}, clipFailed(ctx, err)
	}
	return pic, nil
}

// clipFailed is the error of a database that does not read: the context's
// when it ended, ErrNoPreview as it is, otherwise ErrMalformed.
func clipFailed(ctx context.Context, err error) error {
	switch {
	case ctx.Err() != nil:
		return ctx.Err()
	case errors.Is(err, ErrNoPreview):
		return err
	}
	return fmt.Errorf("%w: %w", ErrMalformed, err)
}

// sqliChunk walks the chunks to the SQLi chunk: where its data starts and
// how long it is. A container whose chunks end without one is
// ErrNoPreview; one that is not a container, or a chunk that reaches past
// the file, is broken.
func sqliChunk(s *source) (off, n int64, err error) {
	h := s.small(0, 24)
	if h == nil || string(h[:8]) != "CSFCHUNK" {
		return 0, 0, s.broken()
	}
	be := binary.BigEndian
	p := be.Uint64(h[16:])
	for i := 0; i < maxChunks && p != uint64(s.size); i++ {
		if p > uint64(s.size) {
			return 0, 0, s.broken()
		}
		c := s.small(int64(p), 16)
		if c == nil || string(c[:4]) != "CHNK" {
			return 0, 0, s.broken()
		}
		body, length := int64(p)+16, be.Uint64(c[8:])
		if length > uint64(s.size-body) {
			return 0, 0, s.broken()
		}
		if string(c[4:8]) == "SQLi" {
			return body, int64(length), nil
		}
		p = uint64(body) + length
	}
	return 0, 0, s.failed()
}

// The queries: names checked to be tables first, so a crafted schema's
// view runs nothing.
const (
	isTableQuery  = "SELECT count(*) FROM sqlite_master WHERE type = 'table' AND name = ?"
	previewsQuery = "SELECT ImageData FROM CanvasPreview WHERE typeof(ImageData) = 'blob' AND length(ImageData) <= ? LIMIT ?"
	canvasQuery   = "SELECT CanvasWidth, CanvasHeight FROM Canvas LIMIT 1"
)

// canvasPreview is the stand-in from the database.
func canvasPreview(ctx context.Context, db *sqlitedb.Embedded) (Picture, error) {
	if ok, err := isTable(ctx, db, "CanvasPreview"); err != nil || !ok {
		if err == nil {
			err = ErrNoPreview
		}
		return Picture{}, err
	}
	data, w, h, err := largestPreview(ctx, db)
	if err != nil {
		return Picture{}, err
	}
	about := About{Width: w, Height: h, Source: SourceCanvasPreview, PreviewWidth: w, PreviewHeight: h}
	if cw, ch, ok := canvasSize(ctx, db); ok {
		about.Width, about.Height = cw, ch
	}
	return Picture{Data: data, About: about}, nil
}

// isTable says whether the database has a table of that name.
func isTable(ctx context.Context, db *sqlitedb.Embedded, name string) (bool, error) {
	var n int
	err := db.QueryRowContext(ctx, isTableQuery, name).Scan(&n)
	return n > 0, err
}

// largestPreview is the largest preview that reads as a PNG or JPEG, by
// area, with its size.
func largestPreview(ctx context.Context, db *sqlitedb.Embedded) (best []byte, w, h int, err error) {
	rows, err := db.QueryContext(ctx, previewsQuery, MaxPreview, maxPreviews)
	if err != nil {
		return nil, 0, 0, err
	}
	defer rows.Close()
	for rows.Next() {
		var data []byte
		if err := rows.Scan(&data); err != nil {
			return nil, 0, 0, err
		}
		if pw, ph, ok := pictureSize(data); ok && pw*ph > w*h {
			best, w, h = data, pw, ph
		}
	}
	if err := rows.Err(); err != nil {
		return nil, 0, 0, err
	}
	if best == nil {
		return nil, 0, 0, ErrNoPreview
	}
	return best, w, h, nil
}

// pictureSize is the size of a PNG or JPEG, by its header.
func pictureSize(data []byte) (w, h int, ok bool) {
	var cfg image.Config
	var err error
	switch {
	case bytes.HasPrefix(data, []byte("\x89PNG\r\n\x1a\n")):
		cfg, err = png.DecodeConfig(bytes.NewReader(data))
	case bytes.HasPrefix(data, []byte{0xFF, 0xD8}):
		cfg, err = jpeg.DecodeConfig(bytes.NewReader(data))
	default:
		return 0, 0, false
	}
	if err != nil || !sane(int64(cfg.Width), int64(cfg.Height)) {
		return 0, 0, false
	}
	return cfg.Width, cfg.Height, true
}

// canvasSize is the canvas's size in pixels, from the Canvas table.
func canvasSize(ctx context.Context, db *sqlitedb.Embedded) (w, h int, ok bool) {
	if ok, err := isTable(ctx, db, "Canvas"); err != nil || !ok {
		return 0, 0, false
	}
	var cw, ch sql.NullFloat64
	if err := db.QueryRowContext(ctx, canvasQuery).Scan(&cw, &ch); err != nil {
		return 0, 0, false
	}
	in := func(v sql.NullFloat64) bool { return v.Valid && v.Float64 >= 1 && v.Float64 <= maxSide }
	if !in(cw) || !in(ch) {
		return 0, 0, false
	}
	return int(math.Round(cw.Float64)), int(math.Round(ch.Float64)), true
}
