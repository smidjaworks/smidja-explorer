package app

import (
	"context"
	"errors"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"

	c "reflib/internal/contracts"
)

// The thumbnail settings until the settings screen stores them (ADR 0026).
const (
	DefaultThumbSize    = 384
	DefaultThumbQuality = 80
)

// A preview is the picture the viewer shows of an image the webview cannot
// draw: large enough for a screen, and good enough to study.
const (
	PreviewSize    = 2560
	PreviewQuality = 90
)

// thumbDeadline is how long the worker gets for one image.
const thumbDeadline = 30 * time.Second

// ThumbMaker is the one worker method the thumbnails need. The worker host
// is the real one; tests pass a fake.
type ThumbMaker interface {
	Thumbnail(ctx context.Context, p c.ThumbnailParams) (c.ThumbnailResult, error)
}

// errNoThumb says the worker cannot draw this file. It is remembered, so a
// broken file is decoded once and not at every scroll.
var errNoThumb = errors.New("no thumbnail can be made of this file")

// thumbFormats lists the extensions the worker decodes. An image with
// another extension gets no thumbnail address, and the UI falls back to the
// file itself or to a plain tile.
var thumbFormats = map[string]bool{
	".jpg": true, ".jpeg": true, ".jpe": true, ".jfif": true, ".png": true, ".gif": true,
	".webp": true, ".avif": true, ".tif": true, ".tiff": true, ".svg": true,
}

// Thumbs makes a thumbnail the first time it is asked for and keeps it in
// the store. Only what the UI asks for is made, and the newest request goes
// to the worker first: after a fast scroll the pictures now on screen are not
// kept waiting by the ones that scrolled past. The backlog of a library
// folder is the job queue's.
type Thumbs struct {
	Store   c.ThumbStore
	Maker   ThumbMaker
	Size    int // longest side of the normal size, pixels; the large one is twice this
	Quality int

	turns *turns // how many images are with the worker at once

	mu      sync.Mutex
	making  map[thumbKey]*thumbCall
	refused map[thumbKey]bool
}

type thumbKey struct {
	id      c.FileID
	size    c.ThumbSize
	version string
}

// thumbCall is one image being made; everyone who asks for it meanwhile
// waits for the same answer.
type thumbCall struct {
	done chan struct{}
	data []byte
	err  error
}

func NewThumbs(store c.ThumbStore, maker ThumbMaker) *Thumbs {
	return &Thumbs{
		Store:   store,
		Maker:   maker,
		Size:    DefaultThumbSize,
		Quality: DefaultThumbQuality,
		turns:   newTurns(max(2, runtime.NumCPU()/2)),
		making:  map[thumbKey]*thumbCall{},
		refused: map[thumbKey]bool{},
	}
}

// Version is what goes into a thumbnail's address. It is empty for a file
// the worker cannot draw.
func (t *Thumbs) Version(f c.File) string {
	if t == nil || f.Kind != c.KindImage || !thumbFormats[strings.ToLower(filepath.Ext(f.Name))] {
		return ""
	}
	return c.ThumbVersion(f, t.Size, t.Quality)
}

func (t *Thumbs) pixels(size c.ThumbSize) int {
	if size == c.ThumbLarge {
		return 2 * t.Size
	}
	return t.Size
}

// Get returns the stored thumbnail of a file, making it first when it is
// not there. path is where the file is on disk. It fails with errNoThumb
// for a file the worker cannot draw.
func (t *Thumbs) Get(ctx context.Context, f c.File, path string, size c.ThumbSize) ([]byte, error) {
	key := thumbKey{f.ID, size, c.ThumbVersion(f, t.Size, t.Quality)}
	if data, ok, err := t.Store.Get(ctx, key.id, key.size, key.version); err != nil || ok {
		return data, err
	}
	call, mine := t.join(key)
	if call == nil {
		return nil, errNoThumb
	}
	if mine {
		go t.run(key, call, path)
	}
	select {
	case <-call.done:
		return call.data, call.err
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

// join returns the call that makes key, starting one when none is running;
// mine says the caller has to run it. It returns nil for a refused file.
func (t *Thumbs) join(key thumbKey) (call *thumbCall, mine bool) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.refused[key] {
		return nil, false
	}
	if call, ok := t.making[key]; ok {
		return call, false
	}
	call = &thumbCall{done: make(chan struct{})}
	t.making[key] = call
	return call, true
}

// run makes one thumbnail and stores it. It does not stop when the request
// that started it goes away: the image is wanted again at the next scroll.
func (t *Thumbs) run(key thumbKey, call *thumbCall, path string) {
	t.turns.take()
	call.data, call.err = t.make(key, path)
	t.turns.give()

	t.mu.Lock()
	delete(t.making, key)
	if errors.Is(call.err, errNoThumb) {
		t.refused[key] = true
	}
	t.mu.Unlock()
	close(call.done)
}

func (t *Thumbs) make(key thumbKey, path string) ([]byte, error) {
	ctx, cancel := context.WithTimeout(context.Background(), thumbDeadline)
	defer cancel()
	// A request that looked in the store just before an earlier call wrote to
	// it starts a call of its own. It finds the thumbnail here.
	if data, ok, err := t.Store.Get(ctx, key.id, key.size, key.version); err != nil || ok {
		return data, err
	}
	res, err := t.Maker.Thumbnail(ctx, c.ThumbnailParams{Path: path, Size: t.pixels(key.size), Quality: t.Quality})
	if err != nil {
		return nil, thumbError(err)
	}
	if err := t.Store.Put(ctx, key.id, key.size, key.version, res.Data); err != nil {
		return nil, err
	}
	return res.Data, nil
}

// Preview makes a large JPEG of the image at path. It takes a turn with the
// thumbnails, so a viewer and a scrolling grid share the worker, and stops
// when ctx does. It fails with errNoThumb for a file the worker cannot draw.
func (t *Thumbs) Preview(ctx context.Context, path string) ([]byte, error) {
	t.turns.take()
	defer t.turns.give()
	ctx, cancel := context.WithTimeout(ctx, thumbDeadline)
	defer cancel()
	p := c.ThumbnailParams{Path: path, Size: PreviewSize, Quality: PreviewQuality, Format: "jpeg"}
	res, err := t.Maker.Thumbnail(ctx, p)
	if err != nil {
		return nil, thumbError(err)
	}
	return res.Data, nil
}

// thumbError turns the worker's answer about the file itself into
// errNoThumb. Anything else (no worker, a deadline) may pass, and is tried
// again at the next request.
func thumbError(err error) error {
	var w *c.WorkerError
	if errors.As(err, &w) {
		switch w.Code {
		case c.ErrDecodeFailed, c.ErrUnsupported, c.ErrNotFound:
			return errNoThumb
		}
	}
	return err
}

// turns lets a fixed number of callers work at once. When all places are
// taken, the caller that came last is the next to get one.
type turns struct {
	mu      sync.Mutex
	free    int
	waiting []chan struct{} // oldest first
}

func newTurns(places int) *turns { return &turns{free: places} }

// take returns when the caller has a place.
func (q *turns) take() {
	q.mu.Lock()
	if q.free > 0 {
		q.free--
		q.mu.Unlock()
		return
	}
	mine := make(chan struct{})
	q.waiting = append(q.waiting, mine)
	q.mu.Unlock()
	<-mine
}

// give hands the caller's place to the newest waiter, or frees it.
func (q *turns) give() {
	q.mu.Lock()
	defer q.mu.Unlock()
	last := len(q.waiting) - 1
	if last < 0 {
		q.free++
		return
	}
	close(q.waiting[last])
	q.waiting = q.waiting[:last]
}
