package modelmanager

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"reflib/internal/api"
	"reflib/internal/app/apptest"
	c "reflib/internal/contracts"
	"reflib/internal/library/memlib"
	"reflib/internal/models"
	"reflib/internal/models/fetch"
	"reflib/internal/platform/platformtest"
	"reflib/internal/testkit"
)

// The model manager against a local HTTP server, the fake platform and the
// in-memory library: nothing leaves the machine and nothing large is made.

// goodCard is a card the features run on.
var goodCard = c.GPUInfo{NVIDIA: true, Name: "Test card", Driver: "621.01", ComputeMajor: 8, ComputeMinor: 6}

// newTestManager is a manager with its default folder in a temporary
// program folder.
func newTestManager(t *testing.T) (*Manager, *platformtest.Fake, *memlib.Library) {
	t.Helper()
	plat := platformtest.NewFake()
	plat.Card = goodCard
	lib := memlib.New()
	m, err := NewManager(lib, plat, plat, t.TempDir(), c.NewRun(time.Now()))
	if err != nil {
		t.Fatal(err)
	}
	m.saveEvery, m.emitEvery = 0, 0
	m.http = memClient(plat)
	t.Cleanup(m.Stop)
	return m, plat, lib
}

// served is a file on the test server, with Range, and what it was asked.
type served struct {
	mu     sync.Mutex
	body   []byte
	bad    int           // the next so many answers have other bytes
	hold   chan struct{} // when set, a whole-file answer sends half and waits
	ranges []string      // the Range header of each request
}

func (s *served) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	s.ranges = append(s.ranges, r.Header.Get("Range"))
	body, hold := s.body, s.hold
	if s.bad > 0 {
		s.bad--
		body = bytes.ToUpper(body)
	}
	s.mu.Unlock()
	if hold != nil && r.Header.Get("Range") == "" {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(body[:len(body)/2])
		w.(http.Flusher).Flush()
		select {
		case <-hold:
		case <-r.Context().Done():
		}
		return
	}
	// Typed here, so ServeContent does not look the name up: the first
	// look reads every extension in the registry, under one lock for the
	// whole process, which on a loaded machine held every test's server.
	w.Header().Set("Content-Type", "application/octet-stream")
	http.ServeContent(w, r, "f", time.Time{}, bytes.NewReader(body))
}

func (s *served) asked() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return slices.Clone(s.ranges)
}

// serveFile runs a server for one file.
func serveFile(t *testing.T, body []byte) (*served, string) {
	t.Helper()
	s := &served{body: body}
	return s, newMemServer(t, s).URL
}

func sha(b []byte) string {
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])
}

// testEntry is a small tagger of one file at url, under the built-in
// Apache licence, checked for sanity only.
func testEntry(t *testing.T, url string, body []byte) models.CatalogueEntry {
	t.Helper()
	cat, err := models.BuiltIn()
	if err != nil {
		t.Fatal(err)
	}
	joy, _ := cat.Entry("joytag-v1")
	return models.CatalogueEntry{
		ID: "test-tagger", Kind: models.KindModel, Name: "Test tagger", Roles: []c.ModelRole{c.RoleTaggerImage},
		Family: "danbooru-tagger", RunsIn: "worker", FileKinds: []c.MediaKind{c.KindImage}, Inputs: []c.ViewKind{c.ViewImage},
		Files:    []models.File{{Name: "model.onnx", URL: url + "/model.onnx", Size: int64(len(body)), SHA256: sha(body)}},
		Licences: joy.Licences, Load: models.LoadSpec{ImageFile: "model.onnx"}, Check: models.CheckSpec{Kind: models.CheckSanity},
		Verified: "downloaded",
	}
}

// offer adds an entry to the manager's catalogue.
func offer(m *Manager, e models.CatalogueEntry) {
	m.mu.Lock()
	m.cat.Entries = append(m.cat.Entries, e)
	m.mu.Unlock()
}

// settle waits for the downloads and checks to end, and for those their
// ends start (the next in the queue, a check): on each job's end, never on
// a clock. A job's file calls take as long as the machine makes them: with
// the whole suite at once, the antivirus held a create, rename or close
// for over 20 s. A job that never ends is go test's -timeout, which prints
// every goroutine.
func settle(t *testing.T, m *Manager) {
	t.Helper()
	for {
		ends := m.jobEnds()
		if len(ends) == 0 {
			return
		}
		for _, end := range ends {
			<-end
		}
	}
}

// jobEnds is the end of each job running now. A job's end is closed after
// it started the next (manager.go's begin), so none is missed between two.
func (m *Manager) jobEnds() []chan struct{} {
	m.mu.Lock()
	defer m.mu.Unlock()
	ends := make([]chan struct{}, 0, len(m.jobs))
	for _, j := range m.jobs {
		ends = append(ends, j.done)
	}
	return ends
}

// waitFor waits until ok, while m has work that could make it so: it fails
// when ok is still false with nothing left to run, never on a clock (as
// settle).
func waitFor(t *testing.T, m *Manager, ok func() bool) {
	t.Helper()
	for {
		idle := m.idle(t) // looked at before ok, so the last change is seen
		if ok() {
			return
		}
		if idle {
			t.Fatal("nothing runs or waits in the queue, and the state never came")
		}
		time.Sleep(5 * time.Millisecond)
	}
}

// idle says whether no job runs and none waits in the queue: between a
// download's end and the next one's start no job runs, but the next is
// still queued.
func (m *Manager) idle(t *testing.T) bool {
	t.Helper()
	if len(m.jobEnds()) > 0 {
		return false
	}
	rows, err := m.store.Models(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	return !slices.ContainsFunc(rows, func(r c.InstalledModel) bool { return r.State == c.ModelQueued })
}

func rowOf(t *testing.T, lib *memlib.Library, id string) c.InstalledModel {
	t.Helper()
	row, err := lib.Model(context.Background(), id)
	if err != nil {
		t.Fatal(err)
	}
	return row
}

// The models llama-server runs are offered with llama-server's own
// download, which needs the GPU pack's cuBLAS (the spike of phase 5).
func TestTheModelsTheServerRunsAreOfferedWithTheServer(t *testing.T) {
	testkit.Windows(t)
	t.Parallel()
	cat, err := models.BuiltIn()
	if err != nil {
		t.Fatal(err)
	}
	served := 0
	for _, e := range cat.Entries {
		d := modelDTO(e, c.InstalledModel{}, false, nil)
		if want := e.RunsIn == models.RunsInLlama; d.Served != want {
			t.Errorf("%s: served %v, want %v", e.ID, d.Served, want)
		}
		if d.Served {
			served++
			if !d.Supported {
				t.Errorf("%s is not offered", e.ID)
			}
		}
	}
	server, ok := cat.ServerPack()
	pack, _ := cat.Pack()
	if served < 3 || !ok || server.ID == pack.ID || server.Folder() != "llama-server/"+server.Version {
		t.Errorf("%d served models; llama-server %v %q in %q", served, ok, server.ID, server.Folder())
	}
}

// The embedded images are held to their sums by knownanswer_test.go.
func TestTheEmbeddedLicencesAreTheOnesNamed(t *testing.T) {
	t.Parallel()
	cat, _ := models.BuiltIn()
	for _, e := range cat.Entries {
		if err := writeLicences(e, t.TempDir()); err != nil {
			t.Errorf("%s: %v", e.ID, err)
		}
		for _, l := range e.Licences {
			if l.Embedded != "" && models.EmbeddedText(l) == "" {
				t.Errorf("%s: no text of %s with the SHA-256 named", e.ID, l.Embedded)
			}
		}
	}
}

// NVIDIA's terms are read in the app before anything is downloaded, as the
// pinned archives have them; the pack keeps the archive's own file.
func TestNvidiasLicencesAreShownBeforeTheDownload(t *testing.T) {
	testkit.Windows(t)
	t.Parallel()
	cat, _ := models.BuiltIn()
	pack, _ := cat.Pack()
	shown := 0
	for _, l := range pack.Licences {
		if !strings.Contains(l.SPDX, "NVIDIA") {
			continue
		}
		shown++
		if !strings.Contains(models.EmbeddedText(l), "legal age") {
			t.Errorf("the terms of %s are not held by the app", l.Part)
		}
		if pack.Writes(l) || partFrom(pack.Files, l.Text) == "" {
			t.Errorf("the terms of %s are not kept from the archive", l.Part)
		}
	}
	if shown != 2 {
		t.Errorf("%d parts of NVIDIA's, want 2", shown)
	}
}

func TestTheFeaturesAreOffWithAReason(t *testing.T) {
	t.Parallel()
	cases := []struct {
		card c.GPUInfo
		err  error
		want string
	}{
		{goodCard, nil, ""},
		{c.GPUInfo{}, errors.New("no NVML"), ReasonNoReading},
		{c.GPUInfo{Name: "Other card"}, nil, ReasonNoNVIDIA},
		{c.GPUInfo{NVIDIA: true, Driver: "577.00", ComputeMajor: 8, ComputeMinor: 6}, nil, ReasonDriverOld},
		{c.GPUInfo{NVIDIA: true, Driver: "580.88", ComputeMajor: 7, ComputeMinor: 0}, nil, ReasonCardOld},
		{c.GPUInfo{NVIDIA: true, Driver: "580.88", ComputeMajor: 7, ComputeMinor: 5, RuntimeMissing: []string{"MSVCP140.dll"}}, nil, ReasonVCRuntime},
	}
	for _, tc := range cases {
		m, plat, _ := newTestManager(t)
		plat.Card, plat.Err = tc.card, tc.err
		f := m.Features()
		if f.Reason != tc.want || f.On != (tc.want == "") {
			t.Errorf("%+v: %+v, want %q", tc.card, f, tc.want)
		}
		if tc.want == "" {
			continue
		}
		plat.Err = nil
		key := m.Catalogue().Entries[4].LicenceKey()
		if err := m.Download(context.Background(), "joytag-v1", key); apptest.Reason(err) != api.ReasonModelFeaturesOff {
			t.Errorf("%+v: a download with the features off: %v", tc.card, err)
		}
	}
}

func TestTheFolderIsBesideTheAppOrWhereTheOwnerChose(t *testing.T) {
	t.Parallel()
	m, _, _ := newTestManager(t)
	ctx := context.Background()
	f, err := m.Folder(ctx)
	if err != nil || !f.Default || f.State != "" || f.Path != filepath.Join(m.ProgramDir, "models") {
		t.Fatalf("%+v %v", f, err)
	}
	gone := filepath.Join(t.TempDir(), "unplugged")
	if err := m.setFolder(ctx, gone); err != nil {
		t.Fatal(err)
	}
	if f, _ := m.Folder(ctx); f.State != FolderMissing || f.Default {
		t.Fatalf("a folder not there: %+v", f)
	}
	if _, err := m.root(ctx); apptest.Reason(err) != api.ReasonModelsFolder {
		t.Fatalf("writing to a folder not there: %v", err)
	}
	m2, _, _ := newTestManager(t)
	m2.ProgramDir = filepath.Join(writeFile(t, t.TempDir(), "not-a-folder", "x"), "app")
	if f, _ := m2.Folder(ctx); f.State != FolderChoose || f.Path != "" {
		t.Fatalf("a program folder that cannot be written: %+v", f)
	}
}

// writeFile writes text into dir/name and returns its path.
func writeFile(t *testing.T, dir, name, text string) string {
	t.Helper()
	path := filepath.Join(dir, filepath.FromSlash(name))
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestTheStateListsTheCatalogueWithWhatIsInstalled(t *testing.T) {
	testkit.Windows(t)
	t.Parallel()
	m, _, _ := newTestManager(t)
	st, err := m.State(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if !st.Features.On || len(st.Models) != 13 || st.Models[0].State != "" || st.Models[0].LicenceKey == "" {
		t.Fatalf("%+v", st)
	}
	for _, d := range st.Models {
		for _, l := range d.Licences {
			if l.Note != "" || !strings.HasPrefix(l.Summary, "models.licence.") {
				t.Errorf("%s: %+v", d.ID, l)
			}
		}
	}
	if st.Updates.On {
		t.Fatalf("updates on with no address: %+v", st.Updates)
	}
}

func TestTheSentListNamesWhatADownloadGot(t *testing.T) {
	t.Parallel()
	cases := []struct {
		got  fetch.Outcome
		want string
	}{
		{fetch.OutcomeFile, "model.onnx"},
		{fetch.OutcomeStopped, api.SentStopped},
		{fetch.OutcomeBadReply, api.UpdateBadReply},
		{fetch.OutcomeUnreachable, api.UpdateUnreachable},
	}
	for _, tc := range cases {
		if got := sentGot("model.onnx", tc.got); got != tc.want {
			t.Errorf("%d: %q, want %q", tc.got, got, tc.want)
		}
	}
}
