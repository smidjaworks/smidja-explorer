package models

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"hash"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// The downloader (ADR 0047 §4): each file through its part, resumed with
// an HTTP range, checked by size and SHA-256, and renamed when whole. A
// part whose hash is wrong is abandoned, the one way a part the app wrote
// is removed, and the file is fetched once more from nothing; a second
// wrong hash fails the download.

// hashError is a file whose bytes are not the catalogue's. inTheWay, its
// full path, is set when the file was already there, at its final name,
// before the download: not ours to replace.
type hashError struct {
	name, want, got string
	inTheWay        string
}

func (e *hashError) Error() string {
	return fmt.Sprintf("%s: SHA-256 %s, the catalogue says %s", e.name, e.got, e.want)
}

// errShort is a download that ended before its size.
var errShort = errors.New("the download ended early")

// errLong is a reply with more bytes than the file's size.
var errLong = errors.New("the server sent more than the file")

// errRange is a part of the file other than the one asked for.
var errRange = errors.New("the server sent another part of the file")

// errStatus is an answer other than the file or a part of it.
var errStatus = errors.New("the server answered")

// errStalled is a download whose server sent nothing for the stall time.
var errStalled = errors.New("the download stalled")

// stallAfter is how long a download waits for its next bytes, or for the
// server's answer, before it stops, to be resumed from its part.
const stallAfter = time.Minute

// fetcher downloads files; progress is told the bytes of the file so far.
// A body that sends nothing for stallAfter stops it, timed by stallTimer
// (time.AfterFunc when nil).
type fetcher struct {
	client     *http.Client
	progress   func(done int64)
	stallTimer afterFunc
	// sent is told each request: the address asked, the one answered
	// after redirects, the file's name and what the request got; nil
	// tells none.
	sent func(asked, answered, name string, got outcome)
}

// fetch makes path the file f, resuming its part, and keeps it.
func (d *fetcher) fetch(ctx context.Context, f File, path string) error {
	p, err := d.fetchPart(ctx, f, path)
	if err != nil || p == nil {
		return err
	}
	return p.Finish()
}

// fetchPart downloads f into its part and checks it, and returns the part
// open and whole, or nil when path is whole already. A wrong hash is tried
// once more from nothing.
func (d *fetcher) fetchPart(ctx context.Context, f File, path string) (*partFile, error) {
	if done, err := whole(f, path); done || err != nil {
		return nil, err
	}
	// A file's name can hold folders ("onnx/model.onnx").
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return nil, err
	}
	p, err := d.once(ctx, f, path)
	var bad *hashError
	if !errors.As(err, &bad) {
		return p, err
	}
	log.Printf("models: %v; fetching it again", err)
	p, err = d.once(ctx, f, path)
	if errors.As(err, &bad) {
		log.Printf("models: %v, a second time", err)
	}
	return p, err
}

// whole says whether path is the file already. One with other bytes is
// not ours to replace.
func whole(f File, path string) (bool, error) {
	if !fileExists(path) {
		return false, nil
	}
	sum, size, err := hashFile(path)
	if err != nil {
		return false, err
	}
	if size != f.Size || sum != f.SHA256 {
		return false, &hashError{name: f.Name, want: f.SHA256, got: sum, inTheWay: path}
	}
	return true, nil
}

// once resumes the part from its end and checks the whole.
func (d *fetcher) once(ctx context.Context, f File, path string) (*partFile, error) {
	p, have, err := openPart(path)
	if err != nil {
		return nil, err
	}
	h := sha256.New()
	if have > f.Size || hashPrefix(p.File(), h, have) != nil {
		have = restart(p, h)
	}
	if have < f.Size {
		if err := d.get(ctx, f, p, h, have); err != nil {
			_ = p.Close()
			return nil, err
		}
	}
	if sum := hex.EncodeToString(h.Sum(nil)); sum != f.SHA256 {
		p.Abandon()
		return nil, &hashError{name: f.Name, want: f.SHA256, got: sum}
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

// restart empties the part to fetch it from nothing.
func restart(p *partFile, h hash.Hash) int64 {
	h.Reset()
	_ = p.File().Truncate(0)
	_, _ = p.File().Seek(0, io.SeekStart)
	return 0
}

// get appends the bytes from have on to the part. A server that sends
// nothing for the stall time ends it with errStalled.
func (d *fetcher) get(ctx context.Context, f File, p *partFile, h hash.Hash, have int64) error {
	rctx, cancel := context.WithCancelCause(ctx)
	defer cancel(nil)
	watch := newStallWatch(d.stallTimer, stallAfter, func() { cancel(errStalled) })
	defer watch.stop()
	err := d.request(rctx, f, p, h, have, watch)
	if err != nil && ctx.Err() == nil && errors.Is(context.Cause(rctx), errStalled) {
		return fmt.Errorf("%s: %w", f.Name, errStalled)
	}
	return err
}

// request asks for the bytes from have on and appends them to the part,
// telling watch of each read, and tells sent of the request.
func (d *fetcher) request(ctx context.Context, f File, p *partFile, h hash.Hash, have int64, watch *stallWatch) error {
	answered := ""
	err := d.ask(ctx, f, p, h, have, watch, &answered)
	if d.sent != nil && answered != "-" {
		d.sent(f.URL, answered, f.Name, outcomeOf(ctx, err))
	}
	return err
}

// ask is request's work: answered is set to the address the answer came
// from, or "-" when nothing was asked.
func (d *fetcher) ask(ctx context.Context, f File, p *partFile, h hash.Hash, have int64, watch *stallWatch, answered *string) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, f.URL, nil)
	if err != nil {
		*answered = "-"
		return err
	}
	req.Header.Set("User-Agent", userAgent)
	if have > 0 {
		req.Header.Set("Range", "bytes="+strconv.FormatInt(have, 10)+"-")
	}
	resp, err := d.client.Do(req)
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
	w := &counting{done: have, progress: d.progress}
	n, err := io.Copy(io.MultiWriter(p.File(), h, w), io.LimitReader(watch.reader(resp.Body), f.Size-have+1))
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
func replyFrom(resp *http.Response, f File, p *partFile, h hash.Hash, have int64) (int64, error) {
	switch resp.StatusCode {
	case http.StatusOK:
		if have > 0 {
			return restart(p, h), nil
		}
		return 0, nil
	case http.StatusPartialContent:
		start, ok := rangeStart(resp.Header.Get("Content-Range"))
		switch {
		case ok && start == have:
			return have, nil
		case ok && start == 0:
			return restart(p, h), nil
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

// stallTimer is a stall watch's timer: a *time.Timer, or a test's.
type stallTimer interface {
	Reset(d time.Duration) bool
	Stop() bool
}

// afterFunc starts a stall watch's timer, calling f after d unless reset
// or stopped: time.AfterFunc, or a test's, which fires when the test says.
type afterFunc func(d time.Duration, f func()) stallTimer

// stallWatch calls its stalled func when no read brought bytes for its
// time.
type stallWatch struct {
	every time.Duration
	timer stallTimer
}

// newStallWatch starts a watch of every through start, nil for
// time.AfterFunc.
func newStallWatch(start afterFunc, every time.Duration, stalled func()) *stallWatch {
	if start == nil {
		return &stallWatch{every: every, timer: time.AfterFunc(every, stalled)}
	}
	return &stallWatch{every: every, timer: start(every, stalled)}
}

func (s *stallWatch) stop() { _ = s.timer.Stop() }

// reader is r, putting the stall off at every read that brings bytes.
func (s *stallWatch) reader(r io.Reader) io.Reader { return &watchedReader{r: r, s: s} }

type watchedReader struct {
	r io.Reader
	s *stallWatch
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

// hashFile is a file's SHA-256 and size.
func hashFile(path string) (string, int64, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", 0, err
	}
	defer f.Close()
	h := sha256.New()
	n, err := io.Copy(h, f)
	if err != nil {
		return "", 0, err
	}
	return hex.EncodeToString(h.Sum(nil)), n, nil
}

// outcome is what one request of the downloader got, as it tells the
// sent list; the one who asked names it with the list's codes.
type outcome int

const (
	outcomeFile        outcome = iota // the file, or the part of it asked for
	outcomeStopped                    // stopped before its end: a pause, the app closing
	outcomeBadReply                   // an answer that was not the file
	outcomeUnreachable                // the server could not be reached, or stalled
)

// outcomeOf is what a request that ended with err got.
func outcomeOf(ctx context.Context, err error) outcome {
	switch {
	case err == nil:
		return outcomeFile
	case ctx.Err() != nil && !errors.Is(context.Cause(ctx), errStalled):
		return outcomeStopped
	case errors.Is(err, errStatus), errors.Is(err, errLong), errors.Is(err, errShort), errors.Is(err, errRange):
		return outcomeBadReply
	}
	return outcomeUnreachable
}
