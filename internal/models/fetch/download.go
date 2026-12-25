package fetch

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"hash"
	"io"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// The downloader (ADR 0047 §4): each file through its part, resumed with
// an HTTP range, checked by size and SHA-256, and renamed when whole. A
// part whose hash is wrong is abandoned and the file is fetched once more
// from nothing; a second wrong hash fails the download. A part that is
// whole and right but cannot be given its name is kept, and the next try
// only checks and names it, asking the server for nothing.

// HashError is a file whose bytes are not the catalogue's. InTheWay, its
// full path, is set when the file was already there, at its final name,
// before the download: not ours to replace.
type HashError struct {
	Name, Want, Got string
	InTheWay        string
}

func (e *HashError) Error() string {
	return fmt.Sprintf("%s: SHA-256 %s, the catalogue says %s", e.Name, e.Got, e.Want)
}

// errShort is a download that ended before its size.
var errShort = errors.New("the download ended early")

// errLong is a reply with more bytes than the file's size.
var errLong = errors.New("the server sent more than the file")

// errRange is a part of the file other than the one asked for.
var errRange = errors.New("the server sent another part of the file")

// errStatus is an answer other than the file or a part of it.
var errStatus = errors.New("the server answered")

// ErrStalled is a download whose server sent nothing for the stall time.
var ErrStalled = errors.New("the download stalled")

// StallAfter is how long a download waits for its next bytes, or for the
// server's answer, before it stops, to be resumed from its part.
const StallAfter = time.Minute

// Fetcher downloads files; progress is told the bytes of the file so far.
// A body that sends nothing for StallAfter stops it, timed by StallTimer
// (time.AfterFunc when nil).
type Fetcher struct {
	Client     *http.Client
	Progress   func(done int64)
	StallTimer AfterFunc
	// Sent is told each request: the address asked, the one answered
	// after redirects, the file's name and what the request got; nil
	// tells none.
	Sent func(asked, answered, name string, got Outcome)
}

// Fetch makes path the file f, resuming its part, and keeps it.
func (d *Fetcher) Fetch(ctx context.Context, f File, path string) error {
	p, err := d.FetchPart(ctx, f, path)
	if err != nil || p == nil {
		return err
	}
	return p.Finish(ctx)
}

// FetchPart downloads f into its part and checks it, and returns the part
// open and whole, or nil when path is whole already. A wrong hash is tried
// once more from nothing.
func (d *Fetcher) FetchPart(ctx context.Context, f File, path string) (*PartFile, error) {
	if done, err := Whole(f, path); done || err != nil {
		return nil, err
	}
	// A file's name can hold folders ("onnx/model.onnx").
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return nil, err
	}
	p, err := d.once(ctx, f, path)
	var bad *HashError
	if !errors.As(err, &bad) {
		return p, err
	}
	logger.Warn("download failed; fetching it again", "err", err)
	p, err = d.once(ctx, f, path)
	if errors.As(err, &bad) {
		logger.Error("download failed a second time", "err", err)
	}
	return p, err
}

// Whole says whether path is the file already. One with other bytes is
// not ours to replace.
func Whole(f File, path string) (bool, error) {
	if !exists(path) {
		return false, nil
	}
	sum, size, err := HashFile(path)
	if err != nil {
		return false, err
	}
	if size != f.Size || sum != f.SHA256 {
		return false, &HashError{Name: f.Name, Want: f.SHA256, Got: sum, InTheWay: path}
	}
	return true, nil
}

// once resumes the part from its end and checks the whole.
func (d *Fetcher) once(ctx context.Context, f File, path string) (*PartFile, error) {
	p, have, err := openPart(path)
	if err != nil {
		return nil, err
	}
	h := sha256.New()
	if have > f.Size || hashPrefix(p.File(), h, have) != nil {
		if err := restart(p, h); err != nil {
			_ = p.Close()
			return nil, err
		}
		have = 0
	}
	if have < f.Size {
		if err := d.get(ctx, f, p, h, have); err != nil {
			_ = p.Close()
			return nil, err
		}
	}
	if sum := hex.EncodeToString(h.Sum(nil)); sum != f.SHA256 {
		p.Abandon()
		return nil, &HashError{Name: f.Name, Want: f.SHA256, Got: sum}
	}
	return p, nil
}

// hashPrefix hashes the n bytes the part holds, leaving it at its end.
func hashPrefix(file *os.File, h hash.Hash, n int64) error {
	if _, err := file.Seek(0, io.SeekStart); err != nil {
		return err
	}
	if _, err := io.CopyN(h, file, n); err != nil {
		return err
	}
	_, err := file.Seek(0, io.SeekEnd)
	return err
}

// restart empties the part to fetch it from nothing. A part that cannot be
// emptied is an error: the hash is of the bytes that come, and would not
// tell what is left of the old ones.
func restart(p *PartFile, h hash.Hash) error {
	h.Reset()
	if err := p.File().Truncate(0); err != nil {
		return err
	}
	_, err := p.File().Seek(0, io.SeekStart)
	return err
}

// get appends the bytes from have on to the part. A server that sends
// nothing for the stall time ends it with ErrStalled.
func (d *Fetcher) get(ctx context.Context, f File, p *PartFile, h hash.Hash, have int64) error {
	rctx, cancel := context.WithCancelCause(ctx)
	defer cancel(nil)
	watch := NewStallWatch(d.StallTimer, StallAfter, func() { cancel(ErrStalled) })
	defer watch.Stop()
	err := d.request(rctx, f, p, h, have, watch)
	if err != nil && ctx.Err() == nil && errors.Is(context.Cause(rctx), ErrStalled) {
		return fmt.Errorf("%s: %w", f.Name, ErrStalled)
	}
	return err
}

// request asks for the bytes from have on and appends them to the part,
// telling watch of each read, and tells sent of the request.
func (d *Fetcher) request(ctx context.Context, f File, p *PartFile, h hash.Hash, have int64, watch *StallWatch) error {
	answered := ""
	err := d.ask(ctx, f, p, h, have, watch, &answered)
	if d.Sent != nil && answered != "-" {
		d.Sent(f.URL, answered, f.Name, outcomeOf(ctx, err))
	}
	return err
}

// ask is request's work: answered is set to the address the answer came
// from, or "-" when nothing was asked.
func (d *Fetcher) ask(ctx context.Context, f File, p *PartFile, h hash.Hash, have int64, watch *StallWatch, answered *string) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, f.URL, nil)
	if err != nil {
		*answered = "-"
		return err
	}
	req.Header.Set("User-Agent", UserAgent)
	if have > 0 {
		req.Header.Set("Range", "bytes="+strconv.FormatInt(have, 10)+"-")
	}
	resp, err := d.Client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	*answered = resp.Request.URL.String()
	have, err = replyFrom(resp, f, p, h, have)
	if err != nil {
		return err
	}
	// One byte past the size is read, to know the server sends too many;
	// no more is written, so a wrong reply cannot fill the drive.
	w := &counting{done: have, progress: d.Progress}
	n, err := io.Copy(io.MultiWriter(p.File(), h, w), io.LimitReader(watch.Reader(resp.Body), f.Size-have+1))
	switch {
	case err != nil:
		return err
	case have+n > f.Size:
		return fmt.Errorf("%s: %w: more than %d bytes", f.Name, errLong, f.Size)
	case have+n != f.Size:
		return fmt.Errorf("%s: %w at %d of %d bytes", f.Name, errShort, have+n, f.Size)
	}
	return nil
}

// replyFrom is where the reply's bytes go in the part: at have, or at 0
// when the server sends the whole file (the part emptied first). A part
// of the file from elsewhere, or another status, is an error.
func replyFrom(resp *http.Response, f File, p *PartFile, h hash.Hash, have int64) (int64, error) {
	switch resp.StatusCode {
	case http.StatusOK:
		if have > 0 {
			return 0, restart(p, h)
		}
		return 0, nil
	case http.StatusPartialContent:
		start, ok := rangeStart(resp.Header.Get("Content-Range"))
		switch {
		case ok && start == have:
			return have, nil
		case ok && start == 0:
			return 0, restart(p, h)
		}
		return 0, fmt.Errorf("%s: %w: %q, asked from %d", f.Name, errRange, resp.Header.Get("Content-Range"), have)
	}
	return 0, fmt.Errorf("%s: %w: %s", f.Name, errStatus, resp.Status)
}

// rangeStart is the first byte of a Content-Range, "bytes 100-199/200".
func rangeStart(v string) (int64, bool) {
	rest, ok := strings.CutPrefix(v, "bytes ")
	first, _, cut := strings.Cut(rest, "-")
	if !ok || !cut {
		return 0, false
	}
	n, err := strconv.ParseInt(first, 10, 64)
	return n, err == nil && n >= 0
}

// StallTimer is a stall watch's timer: a *time.Timer, or a test's.
type StallTimer interface {
	Reset(d time.Duration) bool
	Stop() bool
}

// AfterFunc starts a stall watch's timer, calling f after d unless reset
// or stopped: time.AfterFunc, or a test's, which fires when the test says.
type AfterFunc func(d time.Duration, f func()) StallTimer

// StallWatch calls its stalled func when no read brought bytes for its
// time: here, and for what else is downloaded from the internet
// (internal/extensions/market/reach).
type StallWatch struct {
	every time.Duration
	timer StallTimer
}

// NewStallWatch starts a watch of every through start, nil for
// time.AfterFunc.
func NewStallWatch(start AfterFunc, every time.Duration, stalled func()) *StallWatch {
	if start == nil {
		return &StallWatch{every: every, timer: time.AfterFunc(every, stalled)}
	}
	return &StallWatch{every: every, timer: start(every, stalled)}
}

// Stop ends the watch.
func (s *StallWatch) Stop() { _ = s.timer.Stop() }

// Reader is r, putting the stall off at every read that brings bytes.
func (s *StallWatch) Reader(r io.Reader) io.Reader { return &watchedReader{r: r, s: s} }

type watchedReader struct {
	r io.Reader
	s *StallWatch
}

func (w *watchedReader) Read(b []byte) (int, error) {
	n, err := w.r.Read(b)
	if n > 0 {
		_ = w.s.timer.Reset(w.s.every)
	}
	return n, err
}

// counting tells progress the bytes so far.
type counting struct {
	done     int64
	progress func(int64)
}

func (w *counting) Write(b []byte) (int, error) {
	w.done += int64(len(b))
	if w.progress != nil {
		w.progress(w.done)
	}
	return len(b), nil
}

// HashFile is a file's SHA-256, in lower-case hex, and its size: the one
// hash of a whole file the model manager, the downloader and the app's
// own update check with.
func HashFile(path string) (string, int64, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", 0, err
	}
	defer f.Close()
	return HashReader(f)
}

// HashReader is the SHA-256 of all r holds, in lower-case hex, and how
// many bytes that was.
func HashReader(r io.Reader) (string, int64, error) {
	h := sha256.New()
	n, err := io.Copy(h, r)
	if err != nil {
		return "", 0, err
	}
	return hex.EncodeToString(h.Sum(nil)), n, nil
}

// Outcome is what one request of the downloader got, as it tells the
// sent list; the one who asked names it with the list's codes.
type Outcome int

const (
	OutcomeFile        Outcome = iota // the file, or the part of it asked for
	OutcomeStopped                    // stopped before its end: a pause, the app closing
	OutcomeBadReply                   // an answer that was not the file
	OutcomeUnreachable                // the server could not be reached, or stalled
	OutcomeDisk                       // the bytes came and could not be written
)

// outcomeOf is what a request that ended with err got.
func outcomeOf(ctx context.Context, err error) Outcome {
	switch {
	case err == nil:
		return OutcomeFile
	case ctx.Err() != nil && !errors.Is(context.Cause(ctx), ErrStalled):
		return OutcomeStopped
	case errors.Is(err, errStatus), errors.Is(err, errLong), errors.Is(err, errShort), errors.Is(err, errRange):
		return OutcomeBadReply
	case FileError(err):
		return OutcomeDisk
	}
	return OutcomeUnreachable
}

// FileError says whether err is one of the files a download writes, not of
// the network: a folder or a part that cannot be made or written, or a name
// that is taken.
func FileError(err error) bool {
	var path *fs.PathError
	var link *os.LinkError
	return errors.As(err, &path) || errors.As(err, &link) || errors.Is(err, errPartExists)
}

// Room says whether the drive of dir has room for left more bytes and a
// tenth over them, as other programs write to it meanwhile: need is that
// many bytes, has the drive's free ones. A drive whose room free cannot
// tell is let try: the download finds out.
func Room(free func(path string) (int64, error), dir string, left int64) (need, has int64, ok bool) {
	need = left * 11 / 10
	if need <= 0 {
		return 0, 0, true
	}
	has, err := free(dir)
	return need, has, err != nil || has >= need
}

// exists says something is at path.
func exists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}
