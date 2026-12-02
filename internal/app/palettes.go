package app

import (
	"bytes"
	"context"
	"errors"
	"log"

	"golang.org/x/image/webp"

	"reflib/internal/api"
	"reflib/internal/palette"

	c "reflib/internal/contracts"
)

// The palettes (ADR 0057): Go reads each image's normal thumbnail from
// thumbs.db and keeps its dominant colours in library.db. A thumbnail just
// made gets its palette at once; the job fills in the images that have a
// thumbnail and no palette of palette.Version, newest first. It is light
// work: it waits while the backlog is held or the owner paused it.

// palettePage is how many files a pass lists at a time.
const palettePage = 500

// Palettes makes the palettes. The zero value is not usable; call
// NewPalettes.
type Palettes struct {
	lib    c.Library
	thumbs c.ThumbStore
	exts   []string // the extensions the worker draws, as FileExt gives them
	// Held says whether the work is held; nil holds never. Set it before Start.
	Held func() bool
	// Line is the palettes' line of the Queue. nil reports to no one.
	Line *JobLine

	jobLoop
}

func NewPalettes(lib c.Library, thumbs c.ThumbStore) *Palettes {
	return &Palettes{lib: lib, thumbs: thumbs, exts: probedExts(), jobLoop: newLoop()}
}

// UsePalettes has the palettes made as the thumbnails are and filled in
// the background: held with the backlog, on its line of the Queue. Call it
// after StartThumbWork and UseBacklog.
func (k *Core) UsePalettes(p *Palettes) {
	k.Palettes = p
	p.Line = k.Jobs.Line(api.JobPalette, "")
	if k.Backlog != nil {
		p.Held = k.Backlog.HeldFor(api.JobPalette)
	}
	if k.Thumbs != nil {
		k.Thumbs.Coloured = p.Made
	}
}

// Start fills in what the library lacks, then waits for a kick.
func (p *Palettes) Start() {
	p.Kick()
	p.start(p.loop)
}

func (p *Palettes) loop(ctx context.Context) {
	for {
		if !p.wait(ctx, 0) {
			return
		}
		err := p.pass(ctx)
		p.Line.End(err)
		if err != nil && ctx.Err() == nil {
			log.Printf("palettes: %v", err)
			if !turn(ctx, p.Held) || !sleep(ctx, backlogRetry) {
				return
			}
			p.Kick()
		}
	}
}

// pass makes the palettes of the files listed without one, a page at a
// time from the newest. A file whose thumbnail is not stored now is left
// for the next pass; its palette is made with its thumbnail.
func (p *Palettes) pass(ctx context.Context) error {
	left, err := p.lib.CountUnpaletted(ctx, palette.Version, p.exts)
	if err != nil {
		return err
	}
	p.Line.Begin(left)
	later := 0
	for before := c.FileID(0); ; {
		page, err := p.lib.Unpaletted(ctx, palette.Version, p.exts, before, palettePage)
		if err != nil {
			return err
		}
		for _, f := range page {
			if !turn(ctx, p.Held) {
				return ctx.Err()
			}
			made, err := p.one(ctx, f.ID)
			if err != nil {
				return err
			}
			if !made {
				later++
				p.Line.Later(later)
			}
			p.Line.Add(1)
			before = f.ID
		}
		if len(page) < palettePage {
			return nil
		}
	}
}

// one makes the palette of a file from its stored normal thumbnail, of
// whatever version; made is false when none is stored.
func (p *Palettes) one(ctx context.Context, id c.FileID) (made bool, err error) {
	version, ok, err := p.thumbs.StoredVersion(ctx, id, c.ThumbNormal)
	if err != nil || !ok {
		return false, err
	}
	data, ok, err := p.thumbs.Get(ctx, id, c.ThumbNormal, version)
	if err != nil || !ok {
		return false, err
	}
	return true, p.keep(ctx, id, data)
}

// Made makes the palette of a normal thumbnail just stored. While the
// work is held it only kicks the job, which makes it once it may.
func (p *Palettes) Made(ctx context.Context, id c.FileID, data []byte) {
	if p.Held != nil && p.Held() {
		p.Kick()
		return
	}
	if err := p.keep(ctx, id, data); err != nil && ctx.Err() == nil {
		log.Printf("palette of file %d: %v", id, err)
	}
}

// keep stores the palette of a thumbnail. A file that went meanwhile
// needs none.
func (p *Palettes) keep(ctx context.Context, id c.FileID, data []byte) error {
	err := p.lib.SetPalette(ctx, id, thumbPalette(id, data))
	if errors.Is(err, c.ErrNoRow) {
		return nil
	}
	return err
}

// thumbPalette is the palette of a WebP thumbnail. One that cannot be read
// has no colours, so it is not read again until palette.Version changes.
func thumbPalette(id c.FileID, data []byte) c.Palette {
	img, err := webp.Decode(bytes.NewReader(data))
	if err != nil {
		log.Printf("palette of file %d: the thumbnail cannot be read: %v", id, err)
		return c.Palette{Version: palette.Version, Swatches: []c.Swatch{}}
	}
	return palette.Of(img)
}
