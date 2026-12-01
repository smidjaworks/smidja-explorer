package app

import (
	"context"
	"crypto/md5"
	"encoding/hex"
	"errors"
	"io"
	"log"
	"maps"
	"slices"
	"strings"
	"time"

	"reflib/internal/api"

	c "reflib/internal/contracts"
)

// The hasher (ADR 0043): Go reads the MD5 of every file the worker's probe
// never reads (videos, documents, the images it does not draw), so that
// file identity and the exact duplicates cover every kind of file. It
// hashes the library folders' files once each, smallest first, and before
// them any new file, wherever it is, whose size a missing file has: the
// one a move outside the app left behind. It keeps its place in the
// library's files between passes, so a kick goes on from there. It only reads the files, in the
// background, and waits while the background work is held.

// hashChunk is how much of a file is read between two looks at the pause
// and at Stop: a file of many gigabytes stops within a chunk.
const hashChunk = 4 << 20

// preHashLimit is the largest library file hashed ahead of a move. A
// larger one is hashed only on demand: when it is new and a missing file
// with an MD5 has its size. The trade-off (ADR 0043): a file over 1 GiB
// moved outside the app before it was ever hashed shows as one missing
// file and one new one, and exact duplicates leave it out unless it was
// hashed.
const preHashLimit = 1 << 30

// errUnread says a file could not be read now: it is away, locked, or
// changed since its listing. A later pass reads it again.
var errUnread = errors.New("the file could not be read now")

// Hasher runs the hashing. The zero value is not usable; call NewHasher.
type Hasher struct {
	lib   c.Library
	files c.Files  // the files are read through it (ADR 0050)
	skip  []string // the extensions the worker's probe reads
	// limit is the largest library file hashed ahead of a move:
	// preHashLimit, smaller in tests.
	limit int64
	// Held says whether background work is held; nil holds never. Set it before Start.
	Held func() bool
	// Hashed is told of each file whose MD5 was stored; nil tells no one.
	// Set it before Start.
	Hashed func(ctx context.Context, id c.FileID)
	// Line is the hashing's line of the Queue. nil reports to no one.
	Line *JobLine

	// at is where the sweep of the library's files is: past the last one
	// a pass hashed or could not read. Only the loop reads and sets it.
	at   c.HashCursor
	wake chan struct{}
	life group
}

func NewHasher(lib c.Library, files c.Files) *Hasher {
	return &Hasher{lib: lib, files: files, limit: preHashLimit, wake: make(chan struct{}, 1)}
}

// UseHasher has the files the probe never reads hashed in the background:
// held with the backlog, kicked by what the scans find, and each file
// hashed handled as one the worker read first (probed): matched against
// the missing ones, its sources read again when its name carries an MD5.
// Call it after UseBacklog.
func (k *Core) UseHasher(h *Hasher) {
	if k.Thumbs != nil {
		h.skip = probedExts()
	}
	if k.Backlog != nil {
		h.Held = k.Backlog.HeldFor(api.JobHash)
	}
	h.Hashed = k.probed
	h.Line = k.Jobs.Line(api.JobHash, "")
	found := k.Scans.Found
	k.Scans.Found = func(ctx context.Context, root string, dirs []c.DirID) {
		if found != nil {
			found(ctx, root, dirs)
		}
		h.Kick()
	}
}

// probedExts are the extensions the worker's probe reads, as FileExt
// gives them.
func probedExts() []string {
	exts := slices.Sorted(maps.Keys(thumbFormats))
	for i, e := range exts {
		exts[i] = strings.TrimPrefix(e, ".")
	}
	return exts
}

// Start hashes what the library lacks, then waits for more.
func (h *Hasher) Start() {
	h.Kick()
	h.life.Go(h.loop)
}

// Stop ends the loop within a chunk of a file and waits for it.
func (h *Hasher) Stop() { h.life.Stop() }

// Kick says that there may be files to hash.
func (h *Hasher) Kick() {
	select {
	case h.wake <- struct{}{}:
	default:
	}
}

func (h *Hasher) loop(ctx context.Context) {
	for {
		select {
		case <-ctx.Done():
			return
		case <-h.wake:
		}
		err := h.pass(ctx)
		h.Line.End(err)
		if err != nil && ctx.Err() == nil {
			log.Printf("hashing: %v", err)
			if !h.turn(ctx) || !sleepFor(ctx, backlogRetry) {
				return
			}
			h.Kick()
		}
	}
}

// hashPage is how many of the library's files a pass lists at a time.
const hashPage = 1000

// pass hashes the files that lack an MD5: first the new ones with a
// missing file's size, then the library's, a page at a time from where
// the last pass stopped. Its line's total is both, counted at its start. A kick while it runs ends it after the file
// under way; the next pass lists the new ones again and goes on from the
// cursor, so a new file found meanwhile does not wait behind the
// library's backlog, and the library's are not listed again from the
// first. Once the sweep reaches the end it starts again from the first,
// once in a pass, for the files found behind the cursor and those that
// could not be read.
func (h *Hasher) pass(ctx context.Context) error {
	ctx = c.Acting(ctx, c.ByHash, api.JobHash)
	run := &hashRun{}
	defer run.report()
	twins, err := h.lib.UnhashedTwins(ctx, h.skip)
	if err != nil {
		return err
	}
	left, err := h.lib.CountUnhashed(ctx, h.skip, h.limit)
	if err != nil {
		return err
	}
	h.Line.Begin(len(twins) + left)
	if done, err := h.hashAll(ctx, run, twins, false); !done || err != nil {
		return err
	}
	wrapped := h.at == c.HashCursor{}
	for {
		page, err := h.lib.Unhashed(ctx, h.skip, h.limit, h.at, hashPage)
		if err != nil {
			return err
		}
		if done, err := h.hashAll(ctx, run, page, true); !done || err != nil {
			return err
		}
		if len(page) == hashPage {
			continue
		}
		h.at = c.HashCursor{}
		if wrapped {
			return nil
		}
		wrapped = true
	}
}

// hashRun is what a pass counts: the files done and those not read now.
type hashRun struct {
	done, unread int
}

// report logs the files that could not be read.
func (r *hashRun) report() {
	if r.unread > 0 {
		log.Printf("hashing: %d files could not be read now; they are read again later", r.unread)
	}
}

// hashAll hashes the files in their order, moving the cursor past each of
// the library's when sweep says they are. It says false when the pass is
// to end: stopped, kicked, or failed.
func (h *Hasher) hashAll(ctx context.Context, run *hashRun, files []c.File, sweep bool) (bool, error) {
	for _, f := range files {
		if !h.turn(ctx) {
			return false, ctx.Err()
		}
		if h.kicked() {
			return false, nil
		}
		err := h.one(ctx, f)
		run.done++
		h.Line.Add(1)
		switch {
		case errors.Is(err, errUnread):
			run.unread++
			h.Line.Later(run.unread)
		case err != nil:
			return false, err
		}
		if sweep {
			h.at = f.HashAfter()
		}
	}
	return true, nil
}

// kicked says whether a kick came, and keeps it for the loop.
func (h *Hasher) kicked() bool {
	select {
	case <-h.wake:
		h.Kick()
		return true
	default:
		return false
	}
}

// one hashes a file, stores its MD5 and has it matched. A file that went
// from the library meanwhile needs nothing.
func (h *Hasher) one(ctx context.Context, f c.File) error {
	path, err := h.lib.Path(ctx, f.ID)
	if errors.Is(err, c.ErrNoRow) {
		return nil
	}
	if err != nil {
		return err
	}
	if awayIn(ctx, h.lib, h.files, path) != "" {
		return errUnread
	}
	sum, err := hashFile(ctx, h.files, path, f.Size, h.held, h.turn)
	if err != nil {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		return errUnread
	}
	stored, err := h.lib.SetMD5(ctx, f, sum)
	if errors.Is(err, c.ErrNoRow) || (err == nil && !stored) {
		return nil
	}
	if err == nil && h.Hashed != nil {
		h.Hashed(ctx, f.ID)
	}
	return err
}

// held says whether the background work is held now.
func (h *Hasher) held() bool { return h.Held != nil && h.Held() }

// turn waits while the work is held; false once Stop was called.
func (h *Hasher) turn(ctx context.Context) bool {
	for h.held() {
		if !sleepFor(ctx, backlogIdle) {
			return false
		}
	}
	return ctx.Err() == nil
}

// sleepFor waits for d or for Stop; false for Stop.
func sleepFor(ctx context.Context, d time.Duration) bool {
	timer := time.NewTimer(d)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return false
	case <-timer.C:
		return true
	}
}

// hashFile reads the file at path, only reading, and returns its MD5 in
// hex. Before each chunk it waits for turn, and it gives up when turn
// says to stop or the file's size is not size, the one its listing saw.
// While held says the work is held it keeps the file closed, so the owner
// can move or delete it meanwhile; it then opens it again where it was,
// and gives up when the size or the modification time changed.
func hashFile(ctx context.Context, files c.Files, path string, size int64, held func() bool, turn func(context.Context) bool) (string, error) {
	r := &hashReader{ctx: ctx, files: files, path: path, size: size}
	defer r.close()
	sum := md5.New()
	for {
		if held() {
			r.close()
		}
		if !turn(ctx) {
			return "", ctx.Err()
		}
		if err := r.open(); err != nil {
			return "", err
		}
		n, err := io.CopyN(sum, r.file, hashChunk)
		r.at += n
		if errors.Is(err, io.EOF) {
			return hex.EncodeToString(sum.Sum(nil)), nil
		}
		if err != nil {
			return "", err
		}
	}
}

// hashReader is a file being hashed, which may be closed between chunks.
type hashReader struct {
	ctx   context.Context
	files c.Files
	path  string
	size  int64      // the size its listing saw
	mod   time.Time  // its modification time when first opened
	file  c.ReadFile // nil while closed
	at    int64      // how much of it was read
}

// open opens the file again where it was read to, unless it is open. It
// gives up with errUnread when the file is not as it was.
func (r *hashReader) open() error {
	if r.file != nil {
		return nil
	}
	file, err := r.files.Open(r.ctx, r.path)
	if err != nil {
		return err
	}
	info, err := file.Stat()
	if err == nil && (info.Size() != r.size || (!r.mod.IsZero() && !info.ModTime().Equal(r.mod))) {
		err = errUnread
	}
	if err == nil {
		_, err = file.Seek(r.at, io.SeekStart)
	}
	if err != nil {
		_ = file.Close()
		return err
	}
	r.file, r.mod = file, info.ModTime()
	return nil
}

// close closes the file if it is open.
func (r *hashReader) close() {
	if r.file != nil {
		_ = r.file.Close()
		r.file = nil
	}
}
