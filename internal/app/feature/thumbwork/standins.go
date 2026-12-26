package thumbwork

import (
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"path/filepath"
	"strconv"
	"sync"
	"time"

	"reflib/internal/app/base"
	"reflib/internal/formats"
	"reflib/internal/previews"
	"reflib/internal/standin"

	c "reflib/internal/contracts"
)

// The stand-ins (ADR 0056): for a file whose format the worker does not
// decode, an adapter of internal/standin makes a picture it does, usually
// the preview the file embeds. The worker reads files, not bytes, so the
// picture is written to the data folder's standins\ and its path is what
// the thumbnail, the probe, the viewer's preview and the models are given.
// A file's thumbnail, probe and models of one pass are made one after the
// other, so a stand-in is kept while it is used and standInKeep after,
// the oldest going first once they pass standInCap; all of them go at
// shutdown and at the next start.

const (
	standInKeep = time.Minute
	standInCap  = 256 << 20
)

// StandIn is a stand-in's file and what it says of the original. Format
// is empty, and Path the file itself, for a file the worker reads.
type StandIn struct {
	Path   string
	Format string // the adapter's name: the probe's Format
	Size   int64  // the original's size when the stand-in was made
	standin.About
	// Metadata is the original's own, read by the adapter, which the probe
	// keeps in place of the stand-in's (a raw's EXIF).
	Metadata map[string]string
	// Video is what was read of a video, whose frame this is; nil for an
	// image.
	Video *c.VideoProbe
}

// StandIns makes and keeps the stand-ins. The zero value is not usable;
// call NewStandIns.
type StandIns struct {
	dir   string
	files c.Files // the originals are read through it (ADR 0050)
	keep  time.Duration
	cap   int64
	// Kept are the pictures extensions made (file.preview): what is read
	// of a file whose format is one's. Set before the first Take; nil has
	// none.
	Kept *previews.Store

	videos videoReader // makes the frames of the videos (videos.go)

	mu     sync.Mutex
	made   map[string]*standInEntry // by name: file, size, time and adapter
	bytes  int64
	closed bool
}

// standInEntry is one stand-in, made or being made.
type standInEntry struct {
	ready chan struct{} // closed once made or failed
	in    StandIn
	err   error
	refs  int       // takers that have not released it
	last  time.Time // when the last one did
	size  int64     // its bytes on disk
}

// errStandInsClosed says the app is stopping.
var errStandInsClosed = errors.New("the stand-ins are closed")

// NewStandIns keeps the stand-ins in dataDir's standins\, reading the
// originals through files.
func NewStandIns(dataDir string, files c.Files) *StandIns {
	return &StandIns{
		dir: filepath.Join(dataDir, base.StandInsFolder), files: files,
		keep: standInKeep, cap: standInCap, made: map[string]*standInEntry{},
	}
}

// Reads says whether the file at path is read through a stand-in: one an
// adapter makes, the picture an extension made, or a video's frame.
func (s *StandIns) Reads(path string) bool {
	if s == nil {
		return false
	}
	_, ok := formats.App().Adapter(path)
	return ok || formats.App().Owner(path) != "" || formats.App().Framed(path)
}

// Take returns the stand-in of file id at path, making it or joining the
// one made, and the function that says the caller is done with it. A
// file of its format without a usable picture fails as no_preview, one
// that is not of its format or whose structure breaks the adapter as
// decode_failed.
func (s *StandIns) Take(ctx context.Context, id c.FileID, path string) (StandIn, func(), error) {
	if owner := formats.App().Owner(path); owner != "" {
		in, err := s.takeKept(ctx, owner, id, path)
		return in, func() {}, err // kept for good: nothing to release
	}
	e, err := s.joinFor(ctx, id, path)
	if err != nil {
		return StandIn{}, nil, err
	}
	return s.await(ctx, e)
}

// joinFor joins the making of the file's stand-in, and makes it when no
// one makes it yet.
func (s *StandIns) joinFor(ctx context.Context, id c.FileID, path string) (*standInEntry, error) {
	if formats.App().Framed(path) {
		return s.joinFrame(ctx, id, path)
	}
	a, ok := formats.App().Adapter(path)
	if !ok {
		return nil, &c.WorkerError{Code: c.ErrUnsupported, Message: "no stand-in adapter reads this file"}
	}
	file, err := s.files.Open(ctx, path)
	if err != nil {
		return nil, standInError(err)
	}
	defer func() { _ = file.Close() }() // read only
	info, err := file.Stat()
	if err != nil {
		return nil, standInError(err)
	}
	key := standInName(id, info, a.Name(), a.Version())
	e, mine, err := s.join(key)
	if err != nil {
		return nil, err
	}
	if mine {
		// Not stopped by the caller: the others that joined want it too.
		life := context.WithoutCancel(ctx)
		s.make(key, e, func() (StandIn, int64, error) { return s.extract(life, key, a, file, info.Size()) })
	}
	return e, nil
}

// stat is what the disk says of the file at path.
func (s *StandIns) stat(ctx context.Context, path string) (fs.FileInfo, error) {
	file, err := s.files.Open(ctx, path)
	if err != nil {
		return nil, err
	}
	defer func() { _ = file.Close() }() // read only
	return file.Stat()
}

// await waits for a stand-in joined, and gives it with its release; an
// error or the end of ctx releases it at once.
func (s *StandIns) await(ctx context.Context, e *standInEntry) (StandIn, func(), error) {
	select {
	case <-e.ready:
	case <-ctx.Done():
		s.release(e)
		return StandIn{}, nil, ctx.Err()
	}
	if e.err != nil {
		s.release(e)
		return StandIn{}, nil, e.err
	}
	return e.in, func() { s.release(e) }, nil
}

// HeldStandIns are the core's stand-ins, kept with its thumbnails; nil before
// they are built.
func (k *Thumbwork) HeldStandIns() *StandIns {
	if k.Thumbs == nil {
		return nil
	}
	return k.Thumbs.StandIns
}

// standInName names a stand-in by the file, its state and the adapter's name
// and version, so a changed file or a better adapter makes another.
func standInName(id c.FileID, info fs.FileInfo, adapter string, version int) string {
	return fmt.Sprintf("%d-%s-%s-%s%d", id, strconv.FormatInt(info.Size(), 36),
		strconv.FormatInt(info.ModTime().UnixNano(), 36), adapter, version)
}

// join returns the entry of key, counting the caller in; mine says the
// caller makes it.
func (s *StandIns) join(key string) (e *standInEntry, mine bool, err error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return nil, false, errStandInsClosed
	}
	if e, ok := s.made[key]; ok {
		e.refs++
		return e, false, nil
	}
	e = &standInEntry{ready: make(chan struct{}), refs: 1}
	s.made[key] = e
	return e, true, nil
}

// extract has the adapter make the stand-in of the file r of size bytes,
// writes it and gives it with its size on disk.
func (s *StandIns) extract(ctx context.Context, key string, a standin.Adapter, r io.ReadSeeker, size int64) (StandIn, int64, error) {
	pic, err := standin.Extract(ctx, a, readerAt(r), size)
	if err != nil {
		return StandIn{}, 0, err
	}
	path, err := base.WriteStandIn(s.dir, key+pictureExt(pic.Data), pic.Data)
	in := StandIn{Path: path, Format: a.Name(), Size: size, About: pic.About, Metadata: pic.Metadata}
	return in, int64(len(pic.Data)), err
}

// make has one stand-in made and keeps it with its size on disk. One that
// failed leaves the map, so a later call tries again.
func (s *StandIns) make(key string, e *standInEntry, making func() (StandIn, int64, error)) {
	defer close(e.ready)
	in, size, err := making()
	s.mu.Lock()
	if err != nil {
		e.err = standInError(err)
		delete(s.made, key)
	} else {
		e.in, e.size = in, size
		s.bytes += e.size
	}
	s.mu.Unlock()
	if err == nil {
		s.sweep()
	}
}

// release counts a taker out; the stand-in goes standInKeep later unless
// another takes it meanwhile.
func (s *StandIns) release(e *standInEntry) {
	s.mu.Lock()
	e.refs--
	e.last = time.Now()
	s.mu.Unlock()
	time.AfterFunc(s.keep, s.sweep)
}

// sweep removes the stand-ins no one has used for standInKeep, then the
// oldest unused ones while they take more than standInCap.
func (s *StandIns) sweep() {
	s.mu.Lock()
	var drop []string
	now := time.Now()
	for key, e := range s.made {
		if s.idle(e) && now.Sub(e.last) >= s.keep {
			drop = append(drop, s.forget(key, e))
		}
	}
	for s.bytes > s.cap {
		key, e := s.oldestIdle()
		if e == nil {
			break
		}
		drop = append(drop, s.forget(key, e))
	}
	s.mu.Unlock()
	for _, p := range drop {
		base.DropStandIn(p)
	}
}

// idle says a stand-in is made and no one uses it. Under s.mu.
func (s *StandIns) idle(e *standInEntry) bool {
	return e.refs == 0 && e.in.Path != ""
}

// oldestIdle is the unused stand-in released first. Under s.mu.
func (s *StandIns) oldestIdle() (string, *standInEntry) {
	var key string
	var old *standInEntry
	for k, e := range s.made {
		if s.idle(e) && (old == nil || e.last.Before(old.last)) {
			key, old = k, e
		}
	}
	return key, old
}

// forget takes a stand-in out of the map and returns its file's path.
// Under s.mu.
func (s *StandIns) forget(key string, e *standInEntry) string {
	delete(s.made, key)
	s.bytes -= e.size
	return e.in.Path
}

// Close makes no more stand-ins and removes every one: the worker has
// stopped when it is called.
func (s *StandIns) Close() {
	if s == nil {
		return
	}
	s.mu.Lock()
	s.closed = true
	clear(s.made)
	s.bytes = 0
	s.mu.Unlock()
	base.DropStandIns(s.dir)
}

// AdapterName is the name of the stand-in adapter that reads a file of
// this name, ByExtension when an extension makes its picture, "" when
// none does.
func AdapterName(name string) string {
	if formats.App().Owner(name) != "" {
		return ByExtension
	}
	if a, ok := formats.App().Adapter(name); ok {
		return a.Name()
	}
	return ""
}

// The extensions of a stand-in's file.
const (
	StandInJPEG = ".jpg"
	StandInPNG  = ".png"
)

// pictureExt is the extension of a stand-in's bytes: JPEG or PNG.
func pictureExt(data []byte) string {
	if len(data) > 1 && data[0] == 0xFF && data[1] == 0xD8 {
		return StandInJPEG
	}
	return StandInPNG
}

// standInError turns an adapter's failure into the worker's code for the
// same failure, so the thumbnails and the describe jobs record it alike.
// Anything else (the file locked, a read that failed) may pass.
func standInError(err error) error {
	var code string
	switch {
	case errors.Is(err, standin.ErrNoPreview):
		code = c.ErrNoPreview
	case errors.Is(err, standin.ErrMalformed):
		code = c.ErrDecodeFailed
	case errors.Is(err, fs.ErrNotExist):
		code = c.ErrNotFound
	default:
		return err
	}
	return &c.WorkerError{Code: code, Message: err.Error()}
}

// readerAt reads r at offsets: itself when it can, otherwise by seeking,
// one read at a time.
func readerAt(r io.ReadSeeker) io.ReaderAt {
	if ra, ok := r.(io.ReaderAt); ok {
		return ra
	}
	return &seekReader{r: r}
}

// seekReader is an io.ReaderAt over an io.ReadSeeker.
type seekReader struct {
	mu sync.Mutex
	r  io.ReadSeeker
}

func (s *seekReader) ReadAt(p []byte, off int64) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, err := s.r.Seek(off, io.SeekStart); err != nil {
		return 0, err
	}
	return io.ReadFull(s.r, p)
}
