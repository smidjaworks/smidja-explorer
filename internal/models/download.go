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
	"strconv"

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

// newClient is an HTTP client through the system's proxy.
func newClient(plat c.Platform) *http.Client {
	tr := http.DefaultTransport.(*http.Transport).Clone()
	tr.Proxy = func(r *http.Request) (*url.URL, error) { return plat.Proxy(r.URL) }
	return &http.Client{Transport: tr}
}

// fetcher downloads files; progress is told the bytes of the file so far.
type fetcher struct {
	client   *http.Client
	progress func(done int64)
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
	if _, err := os.Stat(path); err != nil {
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

// get appends the bytes from have on to the part.
func (d *fetcher) get(ctx context.Context, f File, p *exchange.Part, h hash.Hash, have int64) error {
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
	n, err := io.Copy(io.MultiWriter(p.File(), h, w), resp.Body)
	if err != nil {
		return err
	}
	if have+n != f.Size {
		return fmt.Errorf("%s: %w at %d of %d bytes", f.Name, errShort, have+n, f.Size)
	}
	return nil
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
