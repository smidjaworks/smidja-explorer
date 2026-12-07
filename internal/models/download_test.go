package models

import (
	"bytes"
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"reflib/internal/api"
	c "reflib/internal/contracts"
	"reflib/internal/library/memlib"
	"reflib/internal/platform/platformtest"
)

// testBody is a small file to download.
var testBody = bytes.Repeat([]byte("model bytes "), 2000)

// dl is a manager offering one small tagger on a test server.
type dl struct {
	m    *Manager
	plat *platformtest.Fake
	lib  *memlib.Library
	srv  *served
	url  string
	e    CatalogueEntry
}

func downloadTest(t *testing.T) dl {
	t.Helper()
	m, plat, lib := newTestManager(t)
	s, url := serve(t, testBody)
	e := testEntry(t, url, testBody)
	offer(m, e)
	return dl{m: m, plat: plat, lib: lib, srv: s, url: url, e: e}
}

func (d dl) file() string {
	return filepath.Join(entryDir(d.m.rootPath(context.Background()), d.e), "model.onnx")
}

func (d dl) download(t *testing.T) {
	t.Helper()
	if err := d.m.Download(context.Background(), d.e.ID, d.e.LicenceKey()); err != nil {
		t.Fatal(err)
	}
}

func TestNothingIsFetchedBeforeTheLicenceIsAccepted(t *testing.T) {
	d := downloadTest(t)
	for _, key := range []string{"", "0000", d.e.Licences[0].SHA256 + "x"} {
		if err := d.m.Download(context.Background(), d.e.ID, key); reasonOf(err) != api.ReasonLicenceNotAccepted {
			t.Fatalf("key %q: %v", key, err)
		}
	}
	if _, err := d.lib.Model(context.Background(), d.e.ID); err == nil || len(d.srv.asked()) != 0 {
		t.Fatalf("a row or a request without the licence: %v %v", err, d.srv.asked())
	}
}

func TestADownloadIsStoredWithItsLicenceAndWaitsForTheWorker(t *testing.T) {
	d := downloadTest(t)
	var events atomic.Int32
	d.m.Emit = func(name string, _ any) {
		if name == api.EvModelsChanged {
			events.Add(1)
		}
	}
	d.download(t)
	settle(t, d.m)
	row := rowOf(t, d.lib, d.e.ID)
	if row.State != c.ModelChecking || row.StateDetail != DetailWaitingWorker {
		t.Fatalf("state %s %q", row.State, row.StateDetail)
	}
	if row.LicenceSHA256 != d.e.LicenceKey() || row.LicenceAccepted.IsZero() || row.BytesDone != row.BytesTotal || row.BytesTotal != int64(len(testBody)) {
		t.Fatalf("row %+v", row)
	}
	data, err := os.ReadFile(d.file())
	if err != nil || !bytes.Equal(data, testBody) {
		t.Fatalf("the file: %v", err)
	}
	dir := filepath.Dir(d.file())
	for _, name := range []string{manifestName, d.e.Licences[0].Text} {
		if !fileExists(filepath.Join(dir, filepath.FromSlash(name))) {
			t.Errorf("%s is not beside the model", name)
		}
	}
	if fileExists(d.file()+".part") || events.Load() == 0 {
		t.Fatalf("a part left, or no event (%d)", events.Load())
	}
}

func TestADownloadResumesFromItsPart(t *testing.T) {
	d := downloadTest(t)
	half := len(testBody) / 3
	writeFile(t, filepath.Dir(d.file()), "model.onnx.part", string(testBody[:half]))
	d.download(t)
	settle(t, d.m)
	if got := d.srv.asked(); !slices.Equal(got, []string{"bytes=" + strconv.Itoa(half) + "-"}) {
		t.Fatalf("requests %q", got)
	}
	if data, _ := os.ReadFile(d.file()); !bytes.Equal(data, testBody) {
		t.Fatal("the resumed file is not the whole")
	}
}

func TestAWrongHashIsFetchedOnceMore(t *testing.T) {
	d := downloadTest(t)
	d.srv.bad = 1
	d.download(t)
	settle(t, d.m)
	if row := rowOf(t, d.lib, d.e.ID); row.State != c.ModelChecking || len(d.srv.asked()) != 2 {
		t.Fatalf("state %s after %d requests", row.State, len(d.srv.asked()))
	}
}

func TestAHashWrongTwiceFailsAndAbandonsThePart(t *testing.T) {
	d := downloadTest(t)
	d.srv.bad = 2
	d.download(t)
	settle(t, d.m)
	row := rowOf(t, d.lib, d.e.ID)
	if row.State != c.ModelFailed || row.StateDetail != "sha256:model.onnx" {
		t.Fatalf("state %s %q", row.State, row.StateDetail)
	}
	if fileExists(d.file()) || fileExists(d.file()+".part") {
		t.Fatal("a file of the wrong bytes was kept")
	}
	if err := d.m.Retry(context.Background(), d.e.ID); err != nil {
		t.Fatal(err)
	}
	settle(t, d.m)
	if row := rowOf(t, d.lib, d.e.ID); row.State != c.ModelChecking {
		t.Fatalf("after Download again: %s", row.State)
	}
}

func TestPauseKeepsThePartAndResumeGoesOn(t *testing.T) {
	d := downloadTest(t)
	d.srv.hold = make(chan struct{})
	d.download(t)
	part := d.file() + ".part"
	waitFor(t, func() bool { return partSize(d.file()) == int64(len(testBody)/2) })
	if err := d.m.Pause(context.Background(), d.e.ID); err != nil {
		t.Fatal(err)
	}
	row := rowOf(t, d.lib, d.e.ID)
	if row.State != c.ModelPaused || !fileExists(part) || row.BytesDone != int64(len(testBody)/2) {
		t.Fatalf("paused: %s, %d bytes, part %v", row.State, row.BytesDone, fileExists(part))
	}
	close(d.srv.hold)
	if err := d.m.Resume(context.Background(), d.e.ID); err != nil {
		t.Fatal(err)
	}
	settle(t, d.m)
	if row := rowOf(t, d.lib, d.e.ID); row.State != c.ModelChecking {
		t.Fatalf("resumed: %s", row.State)
	}
	if got := d.srv.asked(); len(got) != 2 || got[1] != "bytes="+strconv.Itoa(len(testBody)/2)+"-" {
		t.Fatalf("requests %q", got)
	}
}

func TestTheAppsEndKeepsADownloadToGoOn(t *testing.T) {
	d := downloadTest(t)
	d.srv.hold = make(chan struct{})
	d.download(t)
	waitFor(t, func() bool { return partSize(d.file()) > 0 })
	d.m.Stop()
	if row := rowOf(t, d.lib, d.e.ID); row.State != c.ModelDownloading {
		t.Fatalf("after the app's end: %s", row.State)
	}
	close(d.srv.hold)
	m2, err := NewManager(d.lib, d.plat, d.plat, d.m.ProgramDir, d.m.appRun)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(m2.Stop)
	m2.cat = d.m.cat
	if err := m2.Start(context.Background()); err != nil {
		t.Fatal(err)
	}
	settle(t, m2)
	if row := rowOf(t, d.lib, d.e.ID); row.State != c.ModelChecking {
		t.Fatalf("after the next start: %s", row.State)
	}
}

func TestAResumeAsksAgainForAChangedLicence(t *testing.T) {
	d := downloadTest(t)
	d.srv.hold = make(chan struct{})
	d.download(t)
	if err := d.m.Pause(context.Background(), d.e.ID); err != nil {
		t.Fatal(err)
	}
	if err := d.lib.AcceptLicence(context.Background(), d.e.ID, "another text", d.m.clock()); err != nil {
		t.Fatal(err)
	}
	if err := d.m.Resume(context.Background(), d.e.ID); reasonOf(err) != api.ReasonLicenceNotAccepted {
		t.Fatalf("resumed under other terms: %v", err)
	}
	close(d.srv.hold)
}

func TestAFullDriveStopsADownloadBeforeItStarts(t *testing.T) {
	d := downloadTest(t)
	d.plat.FreeBytes = int64(len(testBody))
	err := d.m.Download(context.Background(), d.e.ID, d.e.LicenceKey())
	if reasonOf(err) != api.ReasonModelsDiskFull {
		t.Fatalf("%v", err)
	}
	if _, err := d.lib.Model(context.Background(), d.e.ID); err == nil || len(d.srv.asked()) != 0 {
		t.Fatal("a download began on a full drive")
	}
}

func TestADownloadGoesThroughTheSystemsProxy(t *testing.T) {
	d := downloadTest(t)
	var through atomic.Int32
	proxy := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		through.Add(1)
		if r.URL.String() != d.e.Files[0].URL {
			http.Error(w, "not the file", http.StatusBadGateway)
			return
		}
		d.srv.ServeHTTP(w, r)
	}))
	t.Cleanup(proxy.Close)
	d.plat.ProxyAddr = proxy.URL
	d.download(t)
	settle(t, d.m)
	if row := rowOf(t, d.lib, d.e.ID); row.State != c.ModelChecking || through.Load() != 1 {
		t.Fatalf("state %s, %d through the proxy", row.State, through.Load())
	}
}

func TestAFileInTheWayIsNotReplaced(t *testing.T) {
	d := downloadTest(t)
	writeFile(t, filepath.Dir(d.file()), "model.onnx", "the owner's own")
	d.download(t)
	settle(t, d.m)
	row := rowOf(t, d.lib, d.e.ID)
	if row.State != c.ModelFailed || row.StateDetail != DetailInTheWay+":model.onnx" || len(d.srv.asked()) != 0 {
		t.Fatalf("state %s %q", row.State, row.StateDetail)
	}
	if data, _ := os.ReadFile(d.file()); string(data) != "the owner's own" {
		t.Fatal("the file in the way was changed")
	}
}

// cdnTest is a manager offering a model whose files sit in a subfolder, as
// SigLIP's "onnx/vision_model_fp16.onnx", asked of one host that redirects
// to another, as Hugging Face sends its large files to its CDN, which
// answers without a Content-Length.
func cdnTest(t *testing.T) (dl, string) {
	t.Helper()
	d := downloadTest(t)
	cdn := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Range") != "" {
			d.srv.ServeHTTP(w, r)
			return
		}
		w.WriteHeader(http.StatusOK) // no length: sent in chunks
		w.(http.Flusher).Flush()
		_, _ = w.Write(testBody)
	}))
	t.Cleanup(cdn.Close)
	hub := httptest.NewServer(http.RedirectHandler(cdn.URL+"/blob", http.StatusFound))
	t.Cleanup(hub.Close)
	e := d.e
	e.ID = "test-embedder"
	e.Files = []File{{Name: "onnx/model.onnx", URL: hub.URL + "/resolve/onnx/model.onnx", Size: int64(len(testBody)), SHA256: sha(testBody)}}
	e.Load = LoadSpec{ImageFile: "onnx/model.onnx"}
	offer(d.m, e)
	d.e = e
	return d, filepath.Join(entryDir(d.m.rootPath(context.Background()), e), "onnx", "model.onnx")
}

func TestAFileInASubfolderIsFetchedThroughARedirect(t *testing.T) {
	d, file := cdnTest(t)
	d.download(t)
	settle(t, d.m)
	if row := rowOf(t, d.lib, d.e.ID); row.State != c.ModelChecking {
		t.Fatalf("state %s %q", row.State, row.StateDetail)
	}
	if data, err := os.ReadFile(file); err != nil || !bytes.Equal(data, testBody) {
		t.Fatalf("the file: %v", err)
	}
}

func TestAFolderThatCannotBeMadeStopsWithTheFolder(t *testing.T) {
	d, file := cdnTest(t)
	writeFile(t, filepath.Dir(filepath.Dir(file)), "onnx", "a file where the folder goes")
	d.download(t)
	settle(t, d.m)
	if row := rowOf(t, d.lib, d.e.ID); row.State != c.ModelPaused || row.StateDetail != DetailFolder {
		t.Fatalf("state %s %q", row.State, row.StateDetail)
	}
}

// heldTimer is a stall watch's timer that fires only when the test says,
// so a stall comes after the bytes it waits for, however slow the machine.
type heldTimer struct {
	mu      sync.Mutex
	stalled func()
}

func (h *heldTimer) start(_ time.Duration, stalled func()) StallTimer {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.stalled = stalled
	return h
}

func (h *heldTimer) Reset(time.Duration) bool { return true }

func (h *heldTimer) Stop() bool { return true }

// fire calls the stalled func of the watch started last.
func (h *heldTimer) fire() {
	h.mu.Lock()
	stalled := h.stalled
	h.mu.Unlock()
	stalled()
}

func TestAStalledDownloadStopsAndResumesFromItsPart(t *testing.T) {
	d := downloadTest(t)
	stall := &heldTimer{}
	d.m.stallTimer = stall.start
	d.srv.hold = make(chan struct{}) // half the file, then nothing
	d.download(t)
	waitFor(t, func() bool { return partSize(d.file()) == int64(len(testBody)/2) })
	stall.fire()
	settle(t, d.m)
	row := rowOf(t, d.lib, d.e.ID)
	if row.State != c.ModelPaused || row.StateDetail != DetailNetwork || partSize(d.file()) != int64(len(testBody)/2) {
		t.Fatalf("stalled: %s %q, part of %d", row.State, row.StateDetail, partSize(d.file()))
	}
	close(d.srv.hold)
	if err := d.m.Resume(context.Background(), d.e.ID); err != nil {
		t.Fatal(err)
	}
	settle(t, d.m)
	if row := rowOf(t, d.lib, d.e.ID); row.State != c.ModelChecking {
		t.Fatalf("resumed: %s", row.State)
	}
	if data, _ := os.ReadFile(d.file()); !bytes.Equal(data, testBody) {
		t.Fatal("the resumed file is not the whole")
	}
}

// A reply longer than the file is cut one byte past its size and fails,
// so a wrong reply cannot fill the drive (review MW-5).
func TestAReplyLongerThanTheFileIsCutAndFails(t *testing.T) {
	long := bytes.Repeat([]byte("x"), 1<<20)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write(long) }))
	t.Cleanup(srv.Close)
	f := File{Name: "model.onnx", URL: srv.URL, Size: 100, SHA256: sha(long[:100])}
	path := filepath.Join(t.TempDir(), "model.onnx")
	d := &Fetcher{Client: srv.Client()}
	if err := d.Fetch(context.Background(), f, path); !errors.Is(err, errLong) {
		t.Fatalf("a long reply: %v", err)
	}
	if size := partSize(path); size != f.Size+1 {
		t.Errorf("the part holds %d bytes", size)
	}
}

// A part of the file from another place than the one asked for is
// refused; one from the start is taken as the whole file (review MW-5).
func TestAPartFromElsewhereIsRefused(t *testing.T) {
	body := bytes.Repeat([]byte("abcd"), 50)
	from := "bytes 7-199/200"
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Range") == "" {
			_, _ = w.Write(body)
			return
		}
		start, _ := rangeStart(from)
		w.Header().Set("Content-Range", from)
		w.WriteHeader(http.StatusPartialContent)
		_, _ = w.Write(body[start:])
	}))
	t.Cleanup(srv.Close)
	f := File{Name: "model.onnx", URL: srv.URL, Size: int64(len(body)), SHA256: sha(body)}
	path := filepath.Join(t.TempDir(), "model.onnx")
	writeFile(t, filepath.Dir(path), "model.onnx.part", string(body[:50]))
	d := &Fetcher{Client: srv.Client()}
	if err := d.Fetch(context.Background(), f, path); !errors.Is(err, errRange) {
		t.Fatalf("a part from elsewhere: %v", err)
	}
	from = "bytes 0-199/200"
	if err := d.Fetch(context.Background(), f, path); err != nil {
		t.Fatalf("the whole file as a part: %v", err)
	}
	if data, err := os.ReadFile(path); err != nil || !bytes.Equal(data, body) {
		t.Errorf("the file: %v", err)
	}
}

// told is what Sent was told, in order.
type told struct {
	mu   sync.Mutex
	list [][4]string
}

func (s *told) sent(what, asked, answered, got string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.list = append(s.list, [4]string{what, asked, answered, got})
}

func (s *told) all() [][4]string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return slices.Clone(s.list)
}

func TestEachDownloadRequestIsToldWithTheHostThatAnsweredAndTheAppsName(t *testing.T) {
	m, _, _ := newTestManager(t)
	_, cdn := serve(t, testBody)
	var agent atomic.Value
	front := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		agent.Store(r.Header.Get("User-Agent"))
		http.Redirect(w, r, cdn+r.URL.Path, http.StatusFound)
	}))
	t.Cleanup(front.Close)
	e := testEntry(t, front.URL, testBody)
	offer(m, e)
	var s told
	m.Sent = s.sent
	if err := m.Download(context.Background(), e.ID, e.LicenceKey()); err != nil {
		t.Fatal(err)
	}
	settle(t, m)
	want := [][4]string{{api.SentModelDownload, front.URL + "/model.onnx", cdn + "/model.onnx", "model.onnx"}}
	if got := s.all(); !slices.Equal(got, want) {
		t.Fatalf("told %q, want %q", got, want)
	}
	if agent.Load() != UserAgent {
		t.Fatalf("the request said it was %q", agent.Load())
	}
}

func TestARequestTellsWhatItGot(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	cases := []struct {
		ctx  context.Context
		err  error
		want Outcome
	}{
		{context.Background(), nil, OutcomeFile},
		{ctx, context.Canceled, OutcomeStopped},
		{context.Background(), errStatus, OutcomeBadReply},
		{context.Background(), errShort, OutcomeBadReply},
		{context.Background(), errors.New("dial tcp: refused"), OutcomeUnreachable},
	}
	for _, tc := range cases {
		if got := outcomeOf(tc.ctx, tc.err); got != tc.want {
			t.Errorf("%v: %d, want %d", tc.err, got, tc.want)
		}
	}
}
