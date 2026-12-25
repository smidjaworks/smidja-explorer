package modelmanager

import (
	"bytes"
	"context"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"reflib/internal/api"
	"reflib/internal/app/apptest"
	c "reflib/internal/contracts"
	"reflib/internal/library/memlib"
	"reflib/internal/models"
	"reflib/internal/models/fetch"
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
	e    models.CatalogueEntry
}

func downloadTest(t *testing.T) dl {
	t.Helper()
	m, plat, lib := newTestManager(t)
	s, url := serveFile(t, testBody)
	e := testEntry(t, url, testBody)
	offer(m, e)
	return dl{m: m, plat: plat, lib: lib, srv: s, url: url, e: e}
}

func (d dl) file() string {
	return filepath.Join(models.EntryDir(d.m.rootPath(context.Background()), d.e), "model.onnx")
}

func (d dl) download(t *testing.T) {
	t.Helper()
	if err := d.m.Download(context.Background(), d.e.ID, d.e.LicenceKey()); err != nil {
		t.Fatal(err)
	}
}

func TestNothingIsFetchedBeforeTheLicenceIsAccepted(t *testing.T) {
	t.Parallel()
	d := downloadTest(t)
	for _, key := range []string{"", "0000", d.e.Licences[0].SHA256 + "x"} {
		if err := d.m.Download(context.Background(), d.e.ID, key); apptest.Reason(err) != api.ReasonLicenceNotAccepted {
			t.Fatalf("key %q: %v", key, err)
		}
	}
	if _, err := d.lib.Model(context.Background(), d.e.ID); err == nil || len(d.srv.asked()) != 0 {
		t.Fatalf("a row or a request without the licence: %v %v", err, d.srv.asked())
	}
}

func TestADownloadIsStoredWithItsLicenceAndWaitsForTheWorker(t *testing.T) {
	t.Parallel()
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
	if row.State != c.ModelChecking || row.StateDetail != models.DetailWaitingWorker {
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
	for _, name := range []string{models.ManifestName, d.e.Licences[0].Text} {
		if !models.FileExists(filepath.Join(dir, filepath.FromSlash(name))) {
			t.Errorf("%s is not beside the model", name)
		}
	}
	if models.FileExists(d.file()+".part") || events.Load() == 0 {
		t.Fatalf("a part left, or no event (%d)", events.Load())
	}
}

func TestADownloadResumesFromItsPart(t *testing.T) {
	t.Parallel()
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
	t.Parallel()
	d := downloadTest(t)
	d.srv.bad = 1
	d.download(t)
	settle(t, d.m)
	if row := rowOf(t, d.lib, d.e.ID); row.State != c.ModelChecking || len(d.srv.asked()) != 2 {
		t.Fatalf("state %s after %d requests", row.State, len(d.srv.asked()))
	}
}

func TestAHashWrongTwiceFailsAndAbandonsThePart(t *testing.T) {
	t.Parallel()
	d := downloadTest(t)
	d.srv.bad = 2
	d.download(t)
	settle(t, d.m)
	row := rowOf(t, d.lib, d.e.ID)
	if row.State != c.ModelFailed || row.StateDetail != "sha256:model.onnx" {
		t.Fatalf("state %s %q", row.State, row.StateDetail)
	}
	if models.FileExists(d.file()) || models.FileExists(d.file()+".part") {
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
	t.Parallel()
	d := downloadTest(t)
	d.srv.hold = make(chan struct{})
	d.download(t)
	part := d.file() + ".part"
	waitFor(t, d.m, func() bool { return fetch.PartSize(d.file()) == int64(len(testBody)/2) })
	if err := d.m.Pause(context.Background(), d.e.ID); err != nil {
		t.Fatal(err)
	}
	row := rowOf(t, d.lib, d.e.ID)
	if row.State != c.ModelPaused || !models.FileExists(part) || row.BytesDone != int64(len(testBody)/2) {
		t.Fatalf("paused: %s, %d bytes, part %v", row.State, row.BytesDone, models.FileExists(part))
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
	t.Parallel()
	d := downloadTest(t)
	d.srv.hold = make(chan struct{})
	d.download(t)
	waitFor(t, d.m, func() bool { return fetch.PartSize(d.file()) > 0 })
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
	m2.cat, m2.http = d.m.cat, memClient(d.plat)
	if err := m2.Start(context.Background()); err != nil {
		t.Fatal(err)
	}
	settle(t, m2)
	if row := rowOf(t, d.lib, d.e.ID); row.State != c.ModelChecking {
		t.Fatalf("after the next start: %s", row.State)
	}
}

func TestAResumeAsksAgainForAChangedLicence(t *testing.T) {
	t.Parallel()
	d := downloadTest(t)
	d.srv.hold = make(chan struct{})
	d.download(t)
	if err := d.m.Pause(context.Background(), d.e.ID); err != nil {
		t.Fatal(err)
	}
	if err := d.lib.AcceptLicence(context.Background(), d.e.ID, "another text", d.m.clock()); err != nil {
		t.Fatal(err)
	}
	if err := d.m.Resume(context.Background(), d.e.ID); apptest.Reason(err) != api.ReasonLicenceNotAccepted {
		t.Fatalf("resumed under other terms: %v", err)
	}
	close(d.srv.hold)
}

func TestAFullDriveStopsADownloadBeforeItStarts(t *testing.T) {
	t.Parallel()
	d := downloadTest(t)
	d.plat.FreeBytes = int64(len(testBody))
	err := d.m.Download(context.Background(), d.e.ID, d.e.LicenceKey())
	if apptest.Reason(err) != api.ReasonModelsDiskFull {
		t.Fatalf("%v", err)
	}
	if _, err := d.lib.Model(context.Background(), d.e.ID); err == nil || len(d.srv.asked()) != 0 {
		t.Fatal("a download began on a full drive")
	}
}

// A drive that fills while a download runs pauses it as a full drive
// when the rest cannot be written, with its part kept; once there is room
// again it goes on from the part.
func TestADriveThatFillsMidDownloadPausesItWithThePartKept(t *testing.T) {
	t.Parallel()
	d := downloadTest(t)
	d.srv.hold = make(chan struct{})
	d.download(t)
	half := int64(len(testBody) / 2)
	waitFor(t, d.m, func() bool { return fetch.PartSize(d.file()) == half })
	d.plat.SetFreeBytes(1) // the drive filled meanwhile
	close(d.srv.hold)      // and the rest never reaches the part
	settle(t, d.m)
	d.pausedFull(t, "after the drive filled", half)
	if err := d.m.Resume(context.Background(), d.e.ID); err != nil {
		t.Fatal(err)
	}
	settle(t, d.m)
	d.pausedFull(t, "resumed with the drive still full", half)
	d.plat.SetFreeBytes(0) // room again
	if err := d.m.Resume(context.Background(), d.e.ID); err != nil {
		t.Fatal(err)
	}
	settle(t, d.m)
	if row := rowOf(t, d.lib, d.e.ID); row.State != c.ModelChecking {
		t.Fatalf("resumed: %s", row.State)
	}
	if got := d.srv.asked(); got[len(got)-1] != "bytes="+strconv.Itoa(int(half))+"-" {
		t.Fatalf("requests %q; want the last from the part's end", got)
	}
}

// pausedFull fails the test unless the download is paused for a full
// drive with a part of the bytes.
func (d dl) pausedFull(t *testing.T, when string, bytes int64) {
	t.Helper()
	row := rowOf(t, d.lib, d.e.ID)
	if row.State != c.ModelPaused || row.StateDetail != models.DetailDiskFull || fetch.PartSize(d.file()) != bytes {
		t.Fatalf("%s: %s %q, part of %d bytes", when, row.State, row.StateDetail, fetch.PartSize(d.file()))
	}
}

func TestADownloadGoesThroughTheSystemsProxy(t *testing.T) {
	t.Parallel()
	d := downloadTest(t)
	var through atomic.Int32
	proxy := newMemServer(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		through.Add(1)
		if r.URL.String() != d.e.Files[0].URL {
			http.Error(w, "not the file", http.StatusBadGateway)
			return
		}
		d.srv.ServeHTTP(w, r)
	}))
	d.plat.ProxyAddr = proxy.URL
	d.download(t)
	settle(t, d.m)
	if row := rowOf(t, d.lib, d.e.ID); row.State != c.ModelChecking || through.Load() != 1 {
		t.Fatalf("state %s, %d through the proxy", row.State, through.Load())
	}
}

func TestAFileInTheWayIsNotReplaced(t *testing.T) {
	t.Parallel()
	d := downloadTest(t)
	writeFile(t, filepath.Dir(d.file()), "model.onnx", "the owner's own")
	d.download(t)
	settle(t, d.m)
	row := rowOf(t, d.lib, d.e.ID)
	if row.State != c.ModelFailed || row.StateDetail != models.DetailInTheWay+":model.onnx" || len(d.srv.asked()) != 0 {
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
	cdn := newMemServer(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Range") != "" {
			d.srv.ServeHTTP(w, r)
			return
		}
		w.WriteHeader(http.StatusOK) // no length: sent in chunks
		w.(http.Flusher).Flush()
		_, _ = w.Write(testBody)
	}))
	hub := newMemServer(t, http.RedirectHandler(cdn.URL+"/blob", http.StatusFound))
	e := d.e
	e.ID = "test-embedder"
	e.Files = []models.File{{Name: "onnx/model.onnx", URL: hub.URL + "/resolve/onnx/model.onnx", Size: int64(len(testBody)), SHA256: sha(testBody)}}
	e.Load = models.LoadSpec{ImageFile: "onnx/model.onnx"}
	offer(d.m, e)
	d.e = e
	return d, filepath.Join(models.EntryDir(d.m.rootPath(context.Background()), e), "onnx", "model.onnx")
}

func TestAFileInASubfolderIsFetchedThroughARedirect(t *testing.T) {
	t.Parallel()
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
	t.Parallel()
	d, file := cdnTest(t)
	writeFile(t, filepath.Dir(filepath.Dir(file)), "onnx", "a file where the folder goes")
	d.download(t)
	settle(t, d.m)
	if row := rowOf(t, d.lib, d.e.ID); row.State != c.ModelPaused || row.StateDetail != models.DetailFolder {
		t.Fatalf("state %s %q", row.State, row.StateDetail)
	}
}

// heldTimer is a stall watch's timer that fires only when the test says,
// so a stall comes after the bytes it waits for, however slow the machine.
type heldTimer struct {
	mu      sync.Mutex
	stalled func()
}

func (h *heldTimer) start(_ time.Duration, stalled func()) fetch.StallTimer {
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
	t.Parallel()
	d := downloadTest(t)
	stall := &heldTimer{}
	d.m.stallTimer = stall.start
	d.srv.hold = make(chan struct{}) // half the file, then nothing
	d.download(t)
	waitFor(t, d.m, func() bool { return fetch.PartSize(d.file()) == int64(len(testBody)/2) })
	stall.fire()
	settle(t, d.m)
	row := rowOf(t, d.lib, d.e.ID)
	if row.State != c.ModelPaused || row.StateDetail != models.DetailNetwork || fetch.PartSize(d.file()) != int64(len(testBody)/2) {
		t.Fatalf("stalled: %s %q, part of %d", row.State, row.StateDetail, fetch.PartSize(d.file()))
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
	t.Parallel()
	m, _, _ := newTestManager(t)
	_, cdn := serveFile(t, testBody)
	var agent atomic.Value
	front := newMemServer(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		agent.Store(r.Header.Get("User-Agent"))
		http.Redirect(w, r, cdn+r.URL.Path, http.StatusFound)
	}))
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
	if agent.Load() != fetch.UserAgent {
		t.Fatalf("the request said it was %q", agent.Load())
	}
}
