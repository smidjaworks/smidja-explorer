package reach

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
	"testing/synctest"
	"time"

	"reflib/internal/extensions/market"
	"reflib/internal/extensions/market/markettest"
	"reflib/internal/extensions/pack"
	"reflib/internal/models/fetch"
)

var now = time.Date(2026, 12, 10, 12, 0, 0, 0, time.UTC)

// rig is a source served on loopback and a client of it, its requests
// kept.
type rig struct {
	src  *markettest.Source
	at   market.Source
	c    *Client
	mu   sync.Mutex
	sent []Request
}

func newRig(t *testing.T, kind market.SourceKind) *rig {
	t.Helper()
	r := &rig{src: markettest.New(t, now)}
	srv := r.src.Serve(t)
	r.at = r.src.Market("test", kind, srv.URL)
	r.c = &Client{
		HTTP: &http.Client{Timeout: 60 * time.Second}, Now: func() time.Time { return now.Add(time.Minute) },
		Record: func(q Request) { r.mu.Lock(); r.sent = append(r.sent, q); r.mu.Unlock() },
	}
	return r
}

func (r *rig) read(t *testing.T, last Serials) (Read, error) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()
	return r.c.Read(ctx, r.at, last)
}

// A source is read in four requests, each recorded with its name; the
// package comes by the index's URL, resolved against the index's address,
// checked by size and SHA-256.
func TestASourceIsReadAndItsPackageChecked(t *testing.T) {
	r := newRig(t, market.KindStatic)
	v := r.src.Add("a.b", "1.0.0", market.LevelSigned, "ed25519:k", []byte("package bytes"))
	got, err := r.read(t, Serials{})
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Index.Items) != 1 || got.Serials != (Serials{Catalog: 100, Index: 100}) || !strings.HasSuffix(got.IndexURL, markettest.IndexPath) {
		t.Fatalf("read %+v", got)
	}
	whats := []string{}
	for _, q := range r.sent {
		whats = append(whats, q.What)
		if q.Source != "test" {
			t.Errorf("a request names source %q", q.Source)
		}
	}
	if !slices.Equal(whats, []string{WhatCatalogue, WhatSignature, WhatIndex, WhatSignature}) {
		t.Errorf("requests %v", whats)
	}
	var told int64
	data, err := r.c.Package(context.Background(), r.at, got.IndexURL, got.Index.Items[0].Versions[0], nil, func(n int64) { told = n })
	if err != nil || string(data) != "package bytes" {
		t.Fatalf("package %q, %v", data, err)
	}
	if told != int64(len(data)) {
		t.Errorf("progress told %d bytes, want %d", told, len(data))
	}
	r.src.Replace(v, []byte("other bytes!!"))
	if _, err := r.c.Package(context.Background(), r.at, got.IndexURL, v, nil, nil); FailureCode(err) != FailedCheck {
		t.Errorf("other bytes of the same size: %v", err)
	}
	r.src.Replace(v, []byte("far more bytes than the index lists"))
	if _, err := r.c.Package(context.Background(), r.at, got.IndexURL, v, nil, nil); FailureCode(err) != FailedTooLarge {
		t.Errorf("more bytes: %v", err)
	}
}

// Each document refused, by its code: another key, a level above Signed
// from a static source, expired, a serial lower than the last kept.
func TestASourcesDocumentsAreRefused(t *testing.T) {
	r := newRig(t, market.KindStatic)
	r.src.Add("a.b", "1.0.0", market.LevelReviewed, "ed25519:k", []byte("x"))
	if _, err := r.read(t, Serials{}); FailureCode(err) != market.RefusedLevel {
		t.Errorf("Reviewed from a static source: %v", err)
	}
	r.at.Kind = market.KindMarketplace
	if _, err := r.read(t, Serials{}); err != nil {
		t.Errorf("Reviewed from the marketplace: %v", err)
	}
	_, other, _ := ed25519.GenerateKey(nil)
	pub, _ := other.Public().(ed25519.PublicKey)
	wrong := r.at
	wrong.Key = strings.TrimSpace(pack.PublicText(pub))
	ctx := context.Background()
	if _, err := r.c.Read(ctx, wrong, Serials{}); FailureCode(err) != market.RefusedSignature {
		t.Errorf("another key: %v", err)
	}
	if _, err := r.read(t, Serials{Catalog: 101}); FailureCode(err) != market.RefusedSerial {
		t.Errorf("rollback of the catalogue: %v", err)
	}
	if _, err := r.read(t, Serials{Index: 101}); FailureCode(err) != market.RefusedSerial {
		t.Errorf("rollback of the index: %v", err)
	}
	r.src.SetTTL(30 * time.Second)
	if _, err := r.read(t, Serials{}); FailureCode(err) != market.RefusedExpired {
		t.Errorf("expired: %v", err)
	}
	r.at.Base += "missing/"
	if _, err := r.read(t, Serials{}); FailureCode(err) != FailedStatus {
		t.Errorf("no catalogue: %v", err)
	}
	if last := r.sent[len(r.sent)-1]; last.Got != FailedStatus {
		t.Errorf("a failed request is recorded as %q", last.Got)
	}
}

// A package whose source stopped answering keeps what it got, and the
// next try asks for the rest alone; a source that answers with the whole
// file again is read whole.
func TestAPackageCutShortGoesOnFromWhatItGot(t *testing.T) {
	whole := []byte(strings.Repeat("package bytes ", 64))
	sum := sha256.Sum256(whole)
	var mu sync.Mutex
	ranges := []string{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		ranges = append(ranges, r.Header.Get("Range"))
		first := len(ranges) == 1
		mu.Unlock()
		if first {
			w.Header().Set("Content-Length", strconv.Itoa(len(whole)))
			_, _ = w.Write(whole[:300])
			w.(http.Flusher).Flush()
			panic(http.ErrAbortHandler) // the connection breaks
		}
		http.ServeContent(w, r, "", time.Time{}, bytes.NewReader(whole))
	}))
	t.Cleanup(srv.Close)
	c := &Client{HTTP: srv.Client()}
	v := market.Version{URL: srv.URL + "/p.smidja-extension", Size: int64(len(whole)), SHA256: hex.EncodeToString(sum[:])}
	_, err := c.Package(context.Background(), market.Source{ID: "test", Base: srv.URL}, srv.URL+"/index.json", v, nil, nil)
	var cut *Error
	if !errors.As(err, &cut) || cut.Code != FailedUnreachable || len(cut.Got) != 300 {
		t.Fatalf("cut short: %v", err)
	}
	var told int64
	data, err := c.Package(context.Background(), market.Source{ID: "test", Base: srv.URL}, srv.URL+"/index.json", v, cut.Got, func(n int64) { told = n })
	if err != nil || !bytes.Equal(data, whole) || told != int64(len(whole)) {
		t.Fatalf("went on: %d bytes, told %d, %v", len(data), told, err)
	}
	if ranges[1] != "bytes=300-" {
		t.Errorf("the second try asked %q", ranges[1])
	}
	data, err = c.Package(context.Background(), market.Source{ID: "test", Base: srv.URL}, srv.URL+"/index.json", v, []byte("other"), nil)
	if err == nil || bytes.Equal(data, whole) {
		t.Errorf("bytes held of another file went on: %v", err)
	}
}

// stoppedTimer is a stall watch's timer the test fires itself.
type stoppedTimer struct{}

func (stoppedTimer) Reset(time.Duration) bool { return true }
func (stoppedTimer) Stop() bool               { return true }

// A body that brings nothing more ends the request as unreachable, with
// what came for the next try to go on from; the caller's own cancel does
// not wait for it.
func TestAStalledBodyEndsTheRequest(t *testing.T) {
	ended := make(chan struct{}, 1)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Length", "1000")
		_, _ = w.Write(make([]byte, 300))
		w.(http.Flusher).Flush()
		<-r.Context().Done() // never more
		ended <- struct{}{}
	}))
	t.Cleanup(srv.Close)
	stall := make(chan func(), 1)
	c := &Client{HTTP: srv.Client(), StallTimer: func(d time.Duration, f func()) fetch.StallTimer {
		if d != fetch.StallAfter {
			t.Errorf("a stall after %v", d)
		}
		stall <- f
		return stoppedTimer{}
	}}
	v := market.Version{URL: srv.URL + "/p.smidja-extension", Size: 1000, SHA256: "x"}
	_, err := c.Package(context.Background(), market.Source{ID: "test", Base: srv.URL}, srv.URL+"/index.json", v, nil, func(got int64) {
		if got == 300 {
			(<-stall)()
		}
	})
	var cut *Error
	if !errors.As(err, &cut) || cut.Code != FailedUnreachable || len(cut.Got) != 300 || !errors.Is(err, fetch.ErrStalled) {
		t.Fatalf("stalled: %v", err)
	}
	select {
	case <-ended:
	case <-time.After(60 * time.Second):
		t.Error("the request goes on after the stall")
	}
}

// A version's README comes by its index's URL, recorded in Sent, checked
// against the index's size and SHA-256.
func TestAReadmeIsReadAndChecked(t *testing.T) {
	r := newRig(t, market.KindStatic)
	r.src.Add("a.b", "1.0.0", market.LevelSigned, "ed25519:k", []byte("package bytes"))
	r.src.SetReadme("a.b", "1.0.0", "# A\n\nWhat it does.\n")
	got, err := r.read(t, Serials{})
	if err != nil {
		t.Fatal(err)
	}
	v := got.Index.Items[0].Versions[0]
	text, err := r.c.Readme(context.Background(), r.at, got.IndexURL, v)
	if err != nil || text != "# A\n\nWhat it does.\n" {
		t.Fatalf("readme %q, %v", text, err)
	}
	if last := r.sent[len(r.sent)-1]; last.What != WhatReadme || last.Source != "test" {
		t.Errorf("sent %+v", last)
	}
	r.src.ReplaceAt(v.ReadmeURL, []byte("# B\n\nOther bytes.\n"))
	if _, err := r.c.Readme(context.Background(), r.at, got.IndexURL, v); FailureCode(err) != FailedCheck {
		t.Errorf("another README: %v", err)
	}
	v.ReadmeURL = ""
	if _, err := r.c.Readme(context.Background(), r.at, got.IndexURL, v); err == nil {
		t.Error("a version without a README was read")
	}
}

func TestAnIconIsReadAndChecked(t *testing.T) {
	const drawn = `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24"><path d="M4 4h16v16H4z"/></svg>`
	r := newRig(t, market.KindStatic)
	r.src.Add("a.b", "1.0.0", market.LevelSigned, "ed25519:k", []byte("package bytes"))
	icon := func(ext, data string) (market.Version, string) {
		t.Helper()
		r.src.SetIcon("a.b", "1.0.0", ext, []byte(data))
		got, err := r.read(t, Serials{})
		if err != nil {
			t.Fatal(err)
		}
		return got.Index.Items[0].Versions[0], got.IndexURL
	}
	v, index := icon(".svg", drawn)
	pic, err := r.c.Icon(context.Background(), r.at, index, v)
	if err != nil || pic.Type != "image/svg+xml" || string(pic.Data) != drawn {
		t.Fatalf("icon %+v, %v", pic, err)
	}
	if last := r.sent[len(r.sent)-1]; last.What != WhatIcon || last.Source != "test" {
		t.Errorf("sent %+v", last)
	}
	r.src.ReplaceAt(v.IconURL, []byte(drawn+" "))
	if _, err := r.c.Icon(context.Background(), r.at, index, v); FailureCode(err) != FailedCheck {
		t.Errorf("another picture: %v", err)
	}
	for ext, data := range map[string]string{
		".svg": `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24"><script>1</script></svg>`,
		".png": "no png", ".html": "<p>page</p>",
	} {
		v, index := icon(ext, data)
		if _, err := r.c.Icon(context.Background(), r.at, index, v); FailureCode(err) != FailedCheck {
			t.Errorf("%s: %v", ext, err)
		}
	}
	v, index = icon(".svg", strings.Repeat(" ", 65<<10))
	if _, err := r.c.Icon(context.Background(), r.at, index, v); FailureCode(err) != FailedTooLarge {
		t.Errorf("a picture over the limit: %v", err)
	}
	v.IconURL = ""
	if _, err := r.c.Icon(context.Background(), r.at, index, v); err == nil {
		t.Error("a version without a picture was read")
	}
}

// trickling answers every request with a byte a second, for good, on the
// clock of a bubble (testing/synctest).
type trickling struct{}

func (trickling) RoundTrip(r *http.Request) (*http.Response, error) {
	return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(trickle{r.Context().Done()}), Request: r}, nil
}

type trickle struct{ done <-chan struct{} }

func (s trickle) Read(b []byte) (int, error) {
	select {
	case <-s.done:
		return 0, errors.New("the request was let go")
	case <-time.After(time.Second):
		return copy(b, "x"), nil
	}
}

// A source whose document trickles never stalls, and is let go at the limit
// of a document's time.
func TestATricklingDocumentEndsAtItsTime(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		c := &Client{Public: &http.Client{Transport: trickling{}}}
		start := time.Now()
		_, err := c.get(context.Background(), market.Source{ID: "test", Base: "https://source.test/"}, WhatIndex, download{address: "https://source.test/index.json", limit: maxIndex})
		if FailureCode(err) != FailedUnreachable || !errors.Is(err, context.DeadlineExceeded) {
			t.Fatalf("a trickling index: %v", err)
		}
		if took := time.Since(start); took != documentWithin {
			t.Errorf("the read took %v", took)
		}
	})
}
