package modelmanager

import (
	"context"
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"reflib/internal/api"
	"reflib/internal/app/apptest"
	"reflib/internal/models"
	"reflib/internal/models/fetch"
	"reflib/internal/testkit"
)

// The catalogue's updates against a local https server: the fetch, the
// copy in the data folder, once a day, the rules a fetched catalogue
// follows, the off state and the proxy.

// catalogueServer serves a catalogue and counts what it was asked.
type catalogueServer struct {
	*memServer
	mu     sync.Mutex
	body   []byte
	status int
	hits   int
	agents []string
	extra  []string // headers that would say something of the owner
}

func newCatalogueServer(t *testing.T, body []byte) *catalogueServer {
	t.Helper()
	s := &catalogueServer{body: body, status: http.StatusOK}
	s.memServer = newMemServer(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		s.mu.Lock()
		defer s.mu.Unlock()
		s.hits++
		s.agents = append(s.agents, r.UserAgent())
		for _, h := range []string{"Cookie", "Authorization", "Referer"} {
			if r.Header.Get(h) != "" {
				s.extra = append(s.extra, h)
			}
		}
		w.WriteHeader(s.status)
		_, _ = w.Write(s.body)
	}))
	return s
}

func (s *catalogueServer) count() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.hits
}

func (s *catalogueServer) set(status int, body []byte) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.status, s.body = status, body
}

// fetchedJSON is the built-in catalogue with a higher version, edited by
// change, as a catalogue the server sends.
func fetchedJSON(t *testing.T, change func(entries []map[string]any) []map[string]any) []byte {
	t.Helper()
	var cat struct {
		Format  int              `json:"format"`
		Version int              `json:"version"`
		Entries []map[string]any `json:"entries"`
	}
	if err := json.Unmarshal(builtInJSON(t), &cat); err != nil {
		t.Fatal(err)
	}
	cat.Version += 10
	cat.Entries = change(cat.Entries)
	data, err := json.Marshal(cat)
	if err != nil {
		t.Fatal(err)
	}
	return data
}

// builtInJSON is the built-in catalogue's file, the bytes internal/models
// embeds.
func builtInJSON(t *testing.T) []byte {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("..", "..", "..", "models", "catalogue.json"))
	if err != nil {
		t.Fatal(err)
	}
	return data
}

// copyOf is a deep copy of the built-in entry id with a new ID.
func copyOf(t *testing.T, entries []map[string]any, id, newID string) map[string]any {
	t.Helper()
	for _, e := range entries {
		if e["id"] == id {
			data, _ := json.Marshal(e)
			var out map[string]any
			_ = json.Unmarshal(data, &out)
			out["id"] = newID
			return out
		}
	}
	t.Fatalf("no entry %s", id)
	return nil
}

// withNew is a fetched catalogue offering one more model, "joytag-v2".
func withNew(t *testing.T) []byte {
	return fetchedJSON(t, func(entries []map[string]any) []map[string]any {
		return append(entries, copyOf(t, entries, "joytag-v1", "joytag-v2"))
	})
}

// testAddress is the catalogue's address in the tests; toServer sends it
// to the test's server.
const testAddress = "https://catalogue.test/catalogue.json"

// toServer sends every https request to the test's plain server: the
// test servers speak http only (memnet_test.go), and the address the
// manager checks is https.
type toServer struct {
	base http.RoundTripper
	srv  *catalogueServer
}

func (s toServer) RoundTrip(r *http.Request) (*http.Response, error) {
	r = r.Clone(r.Context())
	r.URL.Scheme, r.URL.Host = "http", strings.TrimPrefix(s.srv.URL, "http://")
	return s.base.RoundTrip(r)
}

// updatingManager is a manager whose updates come from srv, through the
// platform's proxy as the app's client goes, trusting the test's server.
func updatingManager(t *testing.T, srv *catalogueServer, dataDir string) (*Manager, *time.Time) {
	t.Helper()
	m, plat, _ := newTestManager(t)
	m.http = memClient(plat)
	m.http.Transport = toServer{base: m.http.Transport, srv: srv}
	now := time.Date(2026, 11, 30, 12, 0, 0, 0, time.UTC)
	m.clock = func() time.Time { return now }
	if err := m.SetCatalogueAddress(context.Background(), testAddress); err != nil {
		t.Fatal(err)
	}
	m.UseDataFolder(context.Background(), dataDir)
	return m, &now
}

func check(t *testing.T, m *Manager) api.CatalogueCheck {
	t.Helper()
	out, err := m.CheckForModels(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func TestUpdatesAreOffWithNoAddress(t *testing.T) {
	t.Parallel()
	proxy := newCatalogueServer(t, nil)
	m, plat, _ := newTestManager(t)
	plat.ProxyAddr = proxy.URL
	m.http = memClient(plat)
	if models.CatalogueURL != "" {
		t.Fatalf("the app's address is %q; it stays empty until the repository is published", models.CatalogueURL)
	}
	if out := check(t, m); out.Status != api.CatalogueOff {
		t.Fatalf("%+v", out)
	}
	m.CheckIfDue()
	m.Stop()
	if proxy.count() != 0 || m.Updates(context.Background()).On {
		t.Fatalf("something was contacted with updates off: %d", proxy.count())
	}
}

// Not parallel: it sets models.CatalogueURL, which the parallel tests read.
func TestTheAppsAddressIsUsedUnlessTheOwnerSetsOne(t *testing.T) {
	srv := newCatalogueServer(t, withNew(t))
	old := models.CatalogueURL
	models.CatalogueURL = testAddress
	t.Cleanup(func() { models.CatalogueURL = old })
	m, _ := updatingManager(t, srv, "")
	if err := m.SetCatalogueAddress(context.Background(), ""); err != nil {
		t.Fatal(err)
	}
	if u := m.Updates(context.Background()); !u.On || u.Custom || u.URL != models.CatalogueURL {
		t.Fatalf("%+v", u)
	}
	if out := check(t, m); out.Status != api.CatalogueDone || !out.Fetched {
		t.Fatalf("%+v", out)
	}
	err := m.SetCatalogueAddress(context.Background(), "http://example.com/catalogue.json")
	if apptest.Reason(err) != api.ReasonCatalogueAddress {
		t.Fatalf("an http address: %v", err)
	}
}

func TestACheckFetchesKeepsAndWorksOffline(t *testing.T) {
	t.Parallel()
	srv := newCatalogueServer(t, withNew(t))
	dir := t.TempDir()
	m, _ := updatingManager(t, srv, dir)
	var events []string
	m.Emit = func(name string, _ any) { events = append(events, name) }
	out := check(t, m)
	if out.Status != api.CatalogueDone || !out.Fetched || out.Version != m.builtIn.Version+10 {
		t.Fatalf("%+v", out)
	}
	if _, ok := m.Catalogue().Entry("joytag-v2"); !ok || len(events) == 0 || events[0] != api.EvModelsChanged {
		t.Fatalf("the new model is not offered, or no event: %v", events)
	}
	if srv.agents[0] != fetch.UserAgent || len(srv.extra) > 0 {
		t.Fatalf("the request says more than it should: %q %v", srv.agents, srv.extra)
	}
	if _, err := os.Stat(filepath.Join(dir, cacheName)); err != nil {
		t.Fatal("not kept in the data folder: ", err)
	}

	srv.Close()
	m2, _, _ := newTestManager(t)
	m2.store = m.store
	m2.UseDataFolder(context.Background(), dir)
	if _, ok := m2.Catalogue().Entry("joytag-v2"); !ok {
		t.Fatal("the kept catalogue is not used offline")
	}
	if u := m2.Updates(context.Background()); u.CheckedMs != out.CheckedMs {
		t.Fatalf("the fetch's time: %+v", u)
	}
}

func TestTheCatalogueFetchIsToldToTheSentList(t *testing.T) {
	t.Parallel()
	srv := newCatalogueServer(t, withNew(t))
	m, _ := updatingManager(t, srv, t.TempDir())
	var s told
	m.Sent = s.sent
	check(t, m)
	got := s.all()
	if len(got) != 1 || got[0][0] != api.SentCatalogue || got[0][1] != testAddress || got[0][3] != "" {
		t.Fatalf("told %q", got)
	}
}

func TestTheCatalogueIsFetchedAtMostOnceADay(t *testing.T) {
	t.Parallel()
	srv := newCatalogueServer(t, withNew(t))
	m, now := updatingManager(t, srv, "")
	check(t, m)
	if out := check(t, m); out.Fetched || out.Status != api.CatalogueDone || srv.count() != 1 {
		t.Fatalf("a second check within the day: %+v, %d requests", out, srv.count())
	}
	m.CheckIfDue()
	m.Stop()
	if srv.count() != 1 {
		t.Fatalf("the opening fetched within the day: %d requests", srv.count())
	}
	*now = now.Add(25 * time.Hour)
	if out := check(t, m); !out.Fetched || srv.count() != 2 {
		t.Fatalf("a day later: %+v, %d requests", out, srv.count())
	}
}

func TestAFailedFetchSaysWhyAndTheOpeningTriesOnceADay(t *testing.T) {
	t.Parallel()
	srv := newCatalogueServer(t, nil)
	srv.set(http.StatusNotFound, nil)
	m, _ := updatingManager(t, srv, "")
	out := check(t, m)
	if out.Status != api.CatalogueFailed || out.Reason != api.ReasonCatalogueStatus || out.Detail != "404" {
		t.Fatalf("%+v", out)
	}
	srv.set(http.StatusOK, []byte("not a catalogue"))
	if out := check(t, m); out.Reason != api.ReasonCatalogueFormat || srv.count() != 2 {
		t.Fatalf("the button tries again after a failure: %+v", out)
	}
	m.CheckIfDue()
	m.Stop()
	if srv.count() != 2 {
		t.Fatalf("the opening tried within the day of a try: %d", srv.count())
	}
	if m.Catalogue().Version != m.builtIn.Version {
		t.Fatal("a failed fetch changed the catalogue")
	}
}

func TestAFetchedCatalogueCannotTouchTheRuntimePack(t *testing.T) {
	testkit.Windows(t)
	t.Parallel()
	pack, _ := mustBuiltIn(t).Pack()
	srv := newCatalogueServer(t, fetchedJSON(t, func(entries []map[string]any) []map[string]any {
		for _, e := range entries {
			if e["kind"] == models.KindRuntime {
				e["name"] = "A changed pack"
			}
		}
		other := copyOf(t, entries, "joytag-v1", "another-pack")
		other["kind"] = models.KindRuntime
		evil := copyOf(t, entries, "joytag-v1", pack.ID) // a model in the pack's place
		return append(entries, other, evil)
	}))
	m, _ := updatingManager(t, srv, "")
	check(t, m)
	cat := m.Catalogue()
	got, _ := cat.Pack()
	if got.Name != pack.Name || got.Kind != models.KindRuntime {
		t.Fatalf("the pack came from the fetched catalogue: %+v", got.Name)
	}
	if _, ok := cat.Entry("another-pack"); ok {
		t.Fatal("a fetched runtime entry was offered")
	}
}

func TestAFetchedModelHasOnlyAModelsKindsOfFile(t *testing.T) {
	t.Parallel()
	bad := map[string]string{"bad-dll": "onnxruntime.dll", "bad-exe": "setup.exe", "bad-up": "../model.onnx", "bad-ps": "run.ps1"}
	srv := newCatalogueServer(t, fetchedJSON(t, func(entries []map[string]any) []map[string]any {
		for id, name := range bad {
			e := copyOf(t, entries, "joytag-v1", id)
			e["files"].([]any)[0].(map[string]any)["name"] = name
			entries = append(entries, e)
		}
		arch := copyOf(t, entries, "joytag-v1", "bad-archive")
		arch["files"].([]any)[0].(map[string]any)["extract"] = []any{map[string]any{
			"from": "x.onnx", "to": "model.onnx", "size": 1, "sha256": strings.Repeat("a", 64),
		}}
		return append(entries, arch, copyOf(t, entries, "joytag-v1", "good"))
	}))
	m, _ := updatingManager(t, srv, "")
	check(t, m)
	cat := m.Catalogue()
	for id := range bad {
		if _, ok := cat.Entry(id); ok {
			t.Errorf("%s was offered", id)
		}
	}
	if _, ok := cat.Entry("bad-archive"); ok {
		t.Error("a model as an archive was offered")
	}
	if e, ok := cat.Entry("good"); !ok || !e.Supported() {
		t.Error("a whole model was not offered")
	}
}

func TestAnEntryTheAppCannotHonourNeedsANewerVersion(t *testing.T) {
	t.Parallel()
	srv := newCatalogueServer(t, fetchedJSON(t, func(entries []map[string]any) []map[string]any {
		unknown := copyOf(t, entries, "joytag-v1", "unknown-field")
		unknown["server_url"] = "https://example.com"
		nested := copyOf(t, entries, "joytag-v1", "unknown-nested")
		nested["load"].(map[string]any)["runner"] = "python"
		server := copyOf(t, entries, "joytag-v1", "on-a-server")
		server["runs_in"] = "server"
		family := copyOf(t, entries, "joytag-v1", "new-family")
		family["family"] = "florence"
		licence := copyOf(t, entries, "joytag-v1", "own-licence")
		licence["licences"].([]any)[0].(map[string]any)["embedded"] = "Some-Licence"
		// A text the app holds, but not of the bytes the entry names (review MW-27).
		otherText := copyOf(t, entries, "joytag-v1", "other-text")
		otherText["licences"].([]any)[0].(map[string]any)["sha256"] = strings.Repeat("ab", 32)
		return append(entries, unknown, nested, server, family, licence, otherText)
	}))
	m, _ := updatingManager(t, srv, "")
	check(t, m)
	for _, id := range []string{"unknown-field", "unknown-nested", "on-a-server", "new-family", "own-licence", "other-text"} {
		e, ok := m.Catalogue().Entry(id)
		if !ok || e.Supported() {
			t.Errorf("%s: listed %v, supported %v", id, ok, e.Supported())
			continue
		}
		if err := m.Download(context.Background(), id, e.LicenceKey()); apptest.Reason(err) != api.ReasonModelUnsupported {
			t.Errorf("%s: downloads: %v", id, err)
		}
	}
}

func TestTheBuiltInCatalogueWinsUnlessTheFetchedOneIsNewer(t *testing.T) {
	t.Parallel()
	builtInCat := mustBuiltIn(t)
	fetched := withNew(t)
	same, _, err := models.ParseFetched(fetched)
	if err != nil {
		t.Fatal(err)
	}
	same.Version = builtInCat.Version
	if got, _ := models.Merged(builtInCat, same); len(got.Entries) != len(builtInCat.Entries) {
		t.Fatal("a fetched catalogue no newer than the app's was used")
	}
	srv := newCatalogueServer(t, fetchedJSON(t, func(entries []map[string]any) []map[string]any {
		for _, e := range entries {
			if e["id"] == "joytag-v1" {
				e["trust"] = 0.7
			}
		}
		return entries
	}))
	m, _ := updatingManager(t, srv, "")
	check(t, m)
	if e, _ := m.Catalogue().Entry("joytag-v1"); e.Trust != 0.7 || len(m.Catalogue().Entries) != len(builtInCat.Entries) {
		t.Fatalf("a newer catalogue's model did not replace the built-in one: %v", e.Trust)
	}
}

func TestTheFetchGoesThroughTheProxy(t *testing.T) {
	t.Parallel()
	var mu sync.Mutex
	var asked []string
	proxy := newMemServer(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		asked = append(asked, r.Method+" "+r.Host)
		mu.Unlock()
		w.WriteHeader(http.StatusForbidden)
	}))
	m, plat, _ := newTestManager(t)
	plat.ProxyAddr = proxy.URL
	m.http = memClient(plat)
	if err := m.SetCatalogueAddress(context.Background(), "https://catalogue.example/catalogue.json"); err != nil {
		t.Fatal(err)
	}
	out := check(t, m)
	mu.Lock()
	defer mu.Unlock()
	if out.Status != api.CatalogueFailed || len(asked) != 1 || asked[0] != "CONNECT catalogue.example:443" {
		t.Fatalf("%+v, the proxy was asked %v", out, asked)
	}
}

func mustBuiltIn(t *testing.T) models.Catalogue {
	t.Helper()
	cat, err := models.BuiltIn()
	if err != nil {
		t.Fatal(err)
	}
	return cat
}

// A server that sends its headers and then trickles nothing more ends
// the check at the time limit, and the next check is not held behind it
// (review MW-6).
func TestATricklingCatalogueEndsAtTheTimeLimit(t *testing.T) {
	t.Parallel()
	srv := &catalogueServer{}
	srv.memServer = newMemServer(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"format": 2,`))
		w.(http.Flusher).Flush()
		<-r.Context().Done()
	}))
	m, _ := updatingManager(t, srv, "")
	m.catalogueFor = 200 * time.Millisecond
	start := time.Now()
	if out := check(t, m); out.Status != api.CatalogueFailed || out.Reason != api.ReasonCatalogueNetwork {
		t.Fatalf("a trickling server: %+v", out)
	}
	if took := time.Since(start); took > 10*time.Second {
		t.Fatalf("the check took %s", took)
	}
	if !m.checkMu.TryLock() {
		t.Fatal("the check is still held")
	}
	m.checkMu.Unlock()
}

// sentTo sends every request on to the address to, and keeps the schemes
// it was asked by.
type sentTo struct {
	to      string
	schemes []string
}

func (s *sentTo) RoundTrip(r *http.Request) (*http.Response, error) {
	s.schemes = append(s.schemes, r.URL.Scheme)
	return &http.Response{StatusCode: http.StatusFound, Header: http.Header{"Location": {s.to}}, Body: http.NoBody, Request: r}, nil
}

// The catalogue comes by https to the end: a redirect to http is not
// followed.
func TestACatalogueRedirectedToHTTPIsNotFetched(t *testing.T) {
	t.Parallel()
	m, _ := updatingManager(t, newCatalogueServer(t, withNew(t)), "")
	to := &sentTo{to: "http://catalogue.test/catalogue.json"}
	m.http.Transport = to
	out := check(t, m)
	if out.Status != api.CatalogueFailed || out.Reason != api.ReasonCatalogueNetwork || len(to.schemes) != 1 {
		t.Fatalf("%+v, asked by %v", out, to.schemes)
	}
}
