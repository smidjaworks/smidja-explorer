package layouts

import (
	"bytes"
	"context"
	"slices"

	"golang.org/x/image/webp"

	"reflib/internal/api"
	"reflib/internal/app/job"
	"reflib/internal/layout"

	c "reflib/internal/contracts"
)

// The layouts (ADR 0077): a file the worker reads for the first time gets
// its layout from the greys of its probe. The job fills in the images that
// have a normal thumbnail and no layout of layout.Version, newest first,
// from the thumbnail decoded in Go, as the palettes are made. It is light
// work: it waits while the backlog is held or the owner paused it.

// layoutPage is how many files a pass looks at a time.
const layoutPage = 500

// stores are what the job reads and writes: the files, to know an image
// that is there; the thumbnails; the layouts in vectors.db.
type stores struct {
	files   c.FileLookup
	thumbs  c.ThumbStore
	layouts c.LayoutStore
}

// Layouts keeps the layouts. The zero value is not usable; call
// NewLayouts.
type Layouts struct {
	stores

	job.Parts
	job.Loop
}

// NewLayouts keeps the layouts of the images of files in layouts, read
// from their thumbnails in thumbs.
func NewLayouts(files c.FileLookup, thumbs c.ThumbStore, layouts c.LayoutStore) *Layouts {
	l := &Layouts{stores: stores{files: files, thumbs: thumbs, layouts: layouts}}
	l.Loop = job.NewLoop(api.JobLayout, l.loop)
	return l
}

// Start fills in what vectors.db lacks, then waits for a kick.
func (l *Layouts) Start() {
	l.Kick()
	l.Loop.Start()
}

func (l *Layouts) loop(ctx context.Context) {
	l.Passes(ctx, "layouts", l.Line, l.Held, l.pass, l.Kick)
}

// Made keeps the layout of a file from the worker's 32 by 32 greys, read
// with its probe. Greys of another length are passed over.
func (l *Layouts) Made(ctx context.Context, id c.FileID, grey []byte) {
	if len(grey) != layout.GreySide*layout.GreySide {
		return
	}
	m := layout.Of(layout.Greys(grey))
	if err := l.layouts.PutLayout(ctx, id, layout.Version, m[:]); err != nil && ctx.Err() == nil {
		logger.Error("layout of a file", "file", id, "err", err)
	}
}

// pass makes the layouts of the images with a thumbnail and none, newest
// first.
func (l *Layouts) pass(ctx context.Context) error {
	todo, err := l.missing(ctx)
	if err != nil {
		return err
	}
	l.Line.Begin(len(todo))
	later := 0
	for _, id := range todo {
		if !job.Turn(ctx, l.Held) {
			return ctx.Err()
		}
		made, err := l.one(ctx, id)
		if err != nil {
			return err
		}
		if !made {
			later++
			l.Line.Later(later)
		}
		l.Line.Add(1)
	}
	return nil
}

// missing lists the images on disk with a thumbnail and no layout of the
// version, newest (highest ID) first.
func (l *Layouts) missing(ctx context.Context) ([]c.FileID, error) {
	var out []c.FileID
	for after := c.FileID(0); ; {
		page, err := l.thumbs.FileIDs(ctx, after, layoutPage)
		if err != nil || len(page) == 0 {
			slices.Reverse(out)
			return out, err
		}
		after = page[len(page)-1]
		lacking, err := l.lacking(ctx, page)
		if err != nil {
			return nil, err
		}
		out = append(out, lacking...)
	}
}

// lacking are the images of a page on disk with no layout of the version.
func (l *Layouts) lacking(ctx context.Context, page []c.FileID) ([]c.FileID, error) {
	have, err := l.layouts.Layouts(ctx, layout.Version, page)
	if err != nil {
		return nil, err
	}
	files, err := l.files.Files(ctx, page)
	if err != nil {
		return nil, err
	}
	var out []c.FileID
	for _, f := range files {
		if _, ok := have[f.ID]; !ok && f.Kind == c.KindImage && !f.Missing && f.DeletedAt.IsZero() {
			out = append(out, f.ID)
		}
	}
	return out, nil
}

// one makes the layout of a file from its stored normal thumbnail, of
// whatever version; made is false when none is stored now.
func (l *Layouts) one(ctx context.Context, id c.FileID) (made bool, err error) {
	version, ok, err := l.thumbs.StoredVersion(ctx, id, c.ThumbNormal)
	if err != nil || !ok {
		return false, err
	}
	data, ok, err := l.thumbs.Get(ctx, id, c.ThumbNormal, version)
	if err != nil || !ok {
		return false, err
	}
	m := thumbLayout(id, data)
	return true, l.layouts.PutLayout(ctx, id, layout.Version, m[:])
}

// thumbLayout is the layout of a WebP thumbnail. One that cannot be read
// has no edge, so it is not read again until layout.Version changes.
func thumbLayout(id c.FileID, data []byte) layout.Map {
	img, err := webp.Decode(bytes.NewReader(data))
	if err != nil {
		logger.Warn("layout of a file: the thumbnail cannot be read", "file", id, "err", err)
		return layout.Map{}
	}
	return layout.Of(layout.GreysOf(img))
}
