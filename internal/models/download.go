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
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"time"

	c "reflib/internal/contracts"
	"reflib/internal/exchange"
)

// The downloader (ADR 0047 §4): each file through its part, resumed with
// an HTTP range, checked by size and SHA-256, and renamed when whole. A
// part whose hash is wrong is abandoned, the one way a part the app wrote
// is removed, and the file is fetched once more from nothing; a second
// wrong hash fails the download.

// hashError is a file whose bytes are not the catalogue's.
type hashError struct {
	name, want, got string
}

func (e *hashError) Error() string {
	return fmt.Sprintf("%s: SHA-256 %s, the catalogue says %s", e.name, e.got, e.want)
}

// errShort is a download that ended before its size.
var errShort = errors.New("the download ended early")

// errStalled is a download whose server sent nothing for the stall time.
var errStalled = errors.New("the download stalled")

// stallAfter is how long a download waits for its next bytes, or for the
// server's answer, before it stops, to be resumed from its part.
const stallAfter = time.Minute

// newClient is an HTTP client through the system's proxy.
func newClient(plat c.Platform) *http.Client {
	tr := http.DefaultTransport.(*http.Transport).Clone()
	tr.Proxy = func(r *http.Request) (*url.URL, error) { return plat.Proxy(r.URL) }
	tr.ResponseHeaderTimeout = stallAfter
	return &http.Client{Transport: tr}
}

// fetcher downloads files; progress is told the bytes of the file so far.
// A body that sends nothing for stall (stallAfter when zero) stops it.
type fetcher struct {
	client   *http.Client
	progress func(done int64)
	stall    time.Duration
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
func (d *fetcher) fetchPart(ctx context.Context, f File, path string) (*exchange.Part, error) {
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
		return false, &hashError{name: f.Name, want: f.SHA256, got: sum}
	}
	return true, nil
}

// once resumes the part from its end and checks the whole.
func (d *fetcher) once(ctx context.Context, f File, path string) (*exchange.Part, error) {
	p, have, err := exchange.OpenPart(path)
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
func restart(p *exchange.Part, h hash.Hash) int64 {
	h.Reset()
	_ = p.File().Truncate(0)
	_, _ = p.File().Seek(0, io.SeekStart)
	return 0
}

// get appends the bytes from have on to the part. A server that sends
// nothing for the stall time ends it with errStalled.
func (d *fetcher) get(ctx context.Context, f File, p *exchange.Part, h hash.Hash, have int64) error {
	rctx, cancel := context.WithCancelCause(ctx)
	defer cancel(nil)
	watch := newStallWatch(d.stallTime(), func() { cancel(errStalled) })
	defer watch.stop()
	err := d.request(rctx, f, p, h, have, watch)
	if err != nil && ctx.Err() == nil && errors.Is(context.Cause(rctx), errStalled) {
		return fmt.Errorf("%s: %w", f.Name, errStalled)
	}
	return err
}

func (d *fetcher) stallTime() time.Duration {
	if d.stall > 0 {
		return d.stall
	}
	return stallAfter
}

// request asks for the bytes from have on and appends them to the part,
// telling watch of each read.
func (d *fetcher) request(ctx context.Context, f File, p *exchange.Part, h hash.Hash, have int64, watch *stallWatch) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, f.URL, nil)
	if err != nil {
		return err
	}
	if have > 0 {
		req.Header.Set("Range", "bytes="+strconv.FormatInt(have, 10)+"-")
	}
	resp, err := d.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	switch {
	case resp.StatusCode == http.StatusOK && have > 0:
		have = restart(p, h) // the server sends the whole file
	case resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusPartialContent:
		return fmt.Errorf("%s: %s", f.Name, resp.Status)
	}
	w := &counting{done: have, progress: d.progress}
	n, err := io.Copy(io.MultiWriter(p.File(), h, w), watch.reader(resp.Body))
	if err != nil {
		return err
	}
	if have+n != f.Size {
		return fmt.Errorf("%s: %w at %d of %d bytes", f.Name, errShort, have+n, f.Size)
	}
	return nil
}

// stallWatch calls its stalled func when no read brought bytes for its
// time.
type stallWatch struct {
	every time.Duration
	timer *time.Timer
}

func newStallWatch(every time.Duration, stalled func()) *stallWatch {
	return &stallWatch{every: every, timer: time.AfterFunc(every, stalled)}
}

func (s *stallWatch) stop() { s.timer.Stop() }

// reader is r, putting the stall off at every read that brings bytes.
func (s *stallWatch) reader(r io.Reader) io.Reader { return &watchedReader{r: r, s: s} }

type watchedReader struct {
	r io.Reader
	s *stallWatch
}

func (w *watchedReader) Read(b []byte) (int, error) {
	n, err := w.r.Read(b)
	if n > 0 {
		w.s.timer.Reset(w.s.every)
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
