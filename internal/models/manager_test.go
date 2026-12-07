package models

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"reflib/internal/models/fetch"

	"reflib/internal/api"
	c "reflib/internal/contracts"
	"reflib/internal/library/memlib"
	"reflib/internal/platform/platformtest"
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
	http.ServeContent(w, r, "f", time.Time{}, bytes.NewReader(body))
}

func (s *served) asked() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return slices.Clone(s.ranges)
}

// serve runs a server for one file.
func serve(t *testing.T, body []byte) (*served, string) {
	t.Helper()
	s := &served{body: body}
	srv := httptest.NewServer(s)
	t.Cleanup(srv.Close)
	return s, srv.URL
}

func sha(b []byte) string {
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])
}

// testEntry is a small tagger of one file at url, under the built-in
// Apache licence, checked for sanity only.
func testEntry(t *testing.T, url string, body []byte) CatalogueEntry {
	t.Helper()
	cat, err := BuiltIn()
	if err != nil {
		t.Fatal(err)
	}
	joy, _ := cat.Entry("joytag-v1")
	return CatalogueEntry{
		ID: "test-tagger", Kind: KindModel, Name: "Test tagger", Roles: []c.ModelRole{c.RoleTaggerImage},
		Family: "danbooru-tagger", RunsIn: "worker", FileKinds: []c.MediaKind{c.KindImage}, Inputs: []c.ViewKind{c.ViewImage},
		Files:    []File{{Name: "model.onnx", URL: url + "/model.onnx", Size: int64(len(body)), SHA256: sha(body)}},
		Licences: joy.Licences, Load: LoadSpec{ImageFile: "model.onnx"}, Check: CheckSpec{Kind: CheckSanity},
		Verified: "downloaded",
	}
}

// offer adds an entry to the manager's catalogue.
func offer(m *Manager, e CatalogueEntry) {
	m.mu.Lock()
	m.cat.Entries = append(m.cat.Entries, e)
	m.mu.Unlock()
}

// settle waits for the downloads and checks to end.
func settle(t *testing.T, m *Manager) {
	t.Helper()
	waitFor(t, func() bool { return !m.anyRunning() })
}

func waitFor(t *testing.T, ok func() bool) {
	t.Helper()
	for end := time.Now().Add(10 * time.Second); time.Now().Before(end); time.Sleep(5 * time.Millisecond) {
		if ok() {
			return
		}
	}
	t.Fatal("timed out")
}

func rowOf(t *testing.T, lib *memlib.Library, id string) c.InstalledModel {
	t.Helper()
	row, err := lib.Model(context.Background(), id)
	if err != nil {
		t.Fatal(err)
	}
	return row
}

func reasonOf(err error) string {
	var apiErr *api.APIError
	if errors.As(err, &apiErr) {
		return apiErr.Reason
	}
	return ""
}

func TestTheBuiltInCatalogueIsWhole(t *testing.T) {
	cat, err := BuiltIn()
	if err != nil {
		t.Fatal(err)
	}
	want := []string{
		"siglip2-so400m-16-384-v1", "siglip2-base-16-384-v1", "pixai-tagger-v0.9",
		"wd-eva02-large-tagger-v3", "joytag-v1", "qwen3.5-2b-q8-v1", "minicpm-v-4.6-q8-v1",
		"qwen3-embedding-0.6b-q8-v1", "yunet-2023mar", "sface-2021dec", "auraface-v1",
		"gpu-pack-1.32.0", "llama-server-b12774",
	}
	var got []string
	for _, e := range cat.Entries {
		got = append(got, e.ID)
		if err := e.Valid(); err != nil || !e.Supported() {
			t.Errorf("%s: %v, supported %v", e.ID, err, e.Supported())
		}
		if e.Verified != "downloaded" && e.Unverified == "" {
			t.Errorf("%s: published only, without saying what was not checked", e.ID)
		}
	}
	if !slices.Equal(got, want) {
		t.Fatalf("entries %v, want %v", got, want)
	}
	for id, want := range map[string]float64{"siglip2-so400m-16-384-v1": -15.932409286499023, "siglip2-base-16-384-v1": -16.77224349975586} {
		e, _ := cat.Entry(id)
		if s := e.Scale(); s.Bias != want || s.Logit < 100 || s.Logit > 120 {
			t.Errorf("%s: scale %+v", id, s)
		}
	}
	for id, want := range map[string]string{
		"siglip2-so400m-16-384-v1": "SigLIP 2", "siglip2-base-16-384-v1": "SigLIP 2 base", "pixai-tagger-v0.9": "PixAI v0.9",
		"wd-eva02-large-tagger-v3": "WD EVA02", "joytag-v1": "JoyTag", "gpu-pack-1.32.0": "GPU runtime pack: ONNX Runtime 1.32.0, cuBLAS 13.1, cuDNN 9.28",
	} {
		if e, _ := cat.Entry(id); e.Short() != want {
			t.Errorf("%s: short name %q, want %q (board 60)", id, e.Short(), want)
		}
	}
	pack, ok := cat.Pack()
	if !ok || len(pack.Licences) != 3 || pack.LicenceKey() == pack.Licences[0].SHA256 {
		t.Fatalf("the pack's licences: %+v", pack.Licences)
	}
}

// The models llama-server runs are offered with llama-server's own
// download, which needs the GPU pack's cuBLAS (the spike of phase 5).
func TestTheModelsTheServerRunsAreOfferedWithTheServer(t *testing.T) {
	cat, err := BuiltIn()
	if err != nil {
		t.Fatal(err)
	}
	served := 0
	for _, e := range cat.Entries {
		d := modelDTO(e, c.InstalledModel{}, false, nil)
		if want := e.RunsIn == RunsInLlama; d.Served != want {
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

func TestTheEmbeddedLicenceAndImagesAreTheOnesNamed(t *testing.T) {
	sums, err := knownImageSums()
	if err != nil || len(sums) != 5 {
		t.Fatal(len(sums), err)
	}
	for name, s := range sums {
		if s[0] != s[1] {
			t.Errorf("%s: %s, expected.json says %s", name, s[1], s[0])
		}
	}
	if name, want, got, err := knownFaceSum(); err != nil || want != got {
		t.Errorf("%s: %s, its expected.json says %s (%v)", name, got, want, err)
	}
	cat, _ := BuiltIn()
	for _, e := range cat.Entries {
		if err := writeLicences(e, t.TempDir()); err != nil {
			t.Errorf("%s: %v", e.ID, err)
		}
	}
}

func TestAnEntryOffAnAllowedHostIsDropped(t *testing.T) {
	cat, _ := BuiltIn()
	e := cat.Entries[4]
	e.Files = slices.Clone(e.Files)
	e.Files[0].URL = "https://example.com/model.onnx"
	if e.Valid() == nil {
		t.Fatal("an address off the allowed hosts passed")
	}
}

func TestLabelsAreReadAsTheWorkerReadsThem(t *testing.T) {
	labels, err := csvLabels([]byte("tag_id,name,category,count,ips\n1,1girl,0,5,\n2,hatsune_miku,4,3,\"[\"\"vocaloid\"\"]\"\n3,general,9,1,\n"))
	if err != nil {
		t.Fatal(err)
	}
	want := []c.Label{{Name: "1girl", NS: "general"}, {Name: "hatsune_miku", NS: "character", Series: []string{"vocaloid"}}, {Name: "general", NS: "rating"}}
	if len(labels) != len(want) {
		t.Fatalf("%+v", labels)
	}
	for i := range want {
		if labels[i].Name != want[i].Name || labels[i].NS != want[i].NS || !slices.Equal(labels[i].Series, want[i].Series) {
			t.Errorf("label %d: %+v, want %+v", i, labels[i], want[i])
		}
	}
	list, err := listLabels([]byte("a\r\nb\n\n"))
	if err != nil || len(list) != 2 || list[1].Name != "b" {
		t.Fatalf("%+v %v", list, err)
	}
}

func TestTheFeaturesAreOffWithAReason(t *testing.T) {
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
		{c.GPUInfo{NVIDIA: true, Driver: "580.88", ComputeMajor: 7, ComputeMinor: 5, VCMissing: []string{"MSVCP140.dll"}}, nil, ReasonVCRuntime},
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
		if err := m.Download(context.Background(), "joytag-v1", key); reasonOf(err) != api.ReasonModelFeaturesOff {
			t.Errorf("%+v: a download with the features off: %v", tc.card, err)
		}
	}
}

func TestTheFolderIsBesideTheAppOrWhereTheOwnerChose(t *testing.T) {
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
	if _, err := m.root(ctx); reasonOf(err) != api.ReasonModelsFolder {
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
