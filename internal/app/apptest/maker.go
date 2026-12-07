package apptest

import (
	"context"
	"path/filepath"
	"strings"
	"sync/atomic"

	"reflib/internal/worker"

	c "reflib/internal/contracts"
)

// FakeMaker stands in for the worker's thumbnails: it draws every file but a .tif, and
// counts what it was asked for. A file with "animated" in its name is a GIF
// of six frames that play for 700 ms; no other file gives an animation.
type FakeMaker struct {
	Calls atomic.Int32
	Last  atomic.Value  // the last c.ThumbnailParams
	Hold  chan struct{} // when set, a call waits here
	Gone  atomic.Bool   // the worker has stopped
	Err   error         // when set before the first call, every call fails with it
}

// Thumbnail draws the file of p, or fails, as the worker would.
func (m *FakeMaker) Thumbnail(_ context.Context, p c.ThumbnailParams) (c.ThumbnailResult, error) {
	m.Calls.Add(1)
	m.Last.Store(p)
	if m.Hold != nil {
		<-m.Hold
	}
	switch {
	case m.Err != nil:
		return c.ThumbnailResult{}, m.Err
	case m.Gone.Load():
		return c.ThumbnailResult{}, worker.ErrStopped
	case strings.HasSuffix(p.Path, ".tif"):
		return c.ThumbnailResult{}, &c.WorkerError{Code: c.ErrDecodeFailed, Message: "not a TIFF"}
	}
	animated := strings.Contains(filepath.Base(p.Path), "animated")
	if p.Frames > 0 {
		if !animated {
			return c.ThumbnailResult{}, &c.WorkerError{Code: c.ErrUnsupported, Message: "not an animation"}
		}
		return c.ThumbnailResult{Width: 4, Height: 3, Data: []byte("animation of " + p.Path)}, nil
	}
	res := c.ThumbnailResult{Width: 4, Height: 3, Data: []byte("webp of " + p.Path), Frames: 1}
	if p.Probe {
		res.MD5, res.SourceFormat, res.Grey = "md5 of "+p.Path, "png", make([]byte, 32*32)
		if animated {
			res.SourceFormat, res.Frames, res.DurationMs = "gif", 6, 700
		}
		if strings.HasSuffix(p.Path, ".jpg") {
			res.Metadata = map[string]string{"exif.Make": "Canon", "xmp.packet": "<x:xmpmeta/>"}
		}
	}
	return res, nil
}
