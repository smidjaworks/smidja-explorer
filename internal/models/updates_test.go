package models

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"reflib/internal/models/fetch"

	"reflib/internal/api"
)

// The catalogue's updates against a local https server: the fetch, the
// copy in the data folder, once a day, the rules a fetched catalogue
// follows, the off state and the proxy.

// catalogueServer serves a catalogue and counts what it was asked.
type catalogueServer struct {
	*httptest.Server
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
	s.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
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
	t.Cleanup(s.Close)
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
	if err := json.Unmarshal(builtIn, &cat); err != nil {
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
// machine's Go does not trust httptest's certificate, and the address the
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
	m.http = &http.Client{Transport: toServer{base: fetch.ExternalClient(plat).Transport, srv: srv}}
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
	proxy := newCatalogueServer(t, nil)
	m, plat, _ := newTestManager(t)
	plat.ProxyAddr = proxy.URL
	m.http = fetch.ExternalClient(plat)
	if CatalogueURL != "" {
		t.Fatalf("the app's address is %q; it stays empty until the repository is published", CatalogueURL)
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

func TestTheAppsAddressIsUsedUnlessTheOwnerSetsOne(t *testing.T) {
	srv := newCatalogueServer(t, withNew(t))
	old := CatalogueURL
	CatalogueURL = testAddress
	t.Cleanup(func() { CatalogueURL = old })
	m, _ := updatingManager(t, srv, "")
	if err := m.SetCatalogueAddress(context.Background(), ""); err != nil {
		t.Fatal(err)
	}
	if u := m.Updates(context.Background()); !u.On || u.Custom || u.URL != CatalogueURL {
		t.Fatalf("%+v", u)
	}
	if out := check(t, m); out.Status != api.CatalogueDone || !out.Fetched {
		t.Fatalf("%+v", out)
	}
	err := m.SetCatalogueAddress(context.Background(), "http://example.com/catalogue.json")
	if reasonOf(err) != api.ReasonCatalogueAddress {
		t.Fatalf("an http address: %v", err)
	}
}

func TestACheckFetchesKeepsAndWorksOffline(t *testing.T) {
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
	pack, _ := mustBuiltIn(t).Pack()
	srv := newCatalogueServer(t, fetchedJSON(t, func(entries []map[string]any) []map[string]any {
		for _, e := range entries {
			if e["kind"] == KindRuntime {
				e["name"] = "A changed pack"
			}
		}
		other := copyOf(t, entries, "joytag-v1", "another-pack")
		other["kind"] = KindRuntime
		evil := copyOf(t, entries, "joytag-v1", pack.ID) // a model in the pack's place
		return append(entries, other, evil)
	}))
	m, _ := updatingManager(t, srv, "")
	check(t, m)
	cat := m.Catalogue()
	got, _ := cat.Pack()
	if got.Name != pack.Name || got.Kind != KindRuntime {
		t.Fatalf("the pack came from the fetched catalogue: %+v", got.Name)
	}
	if _, ok := cat.Entry("another-pack"); ok {
		t.Fatal("a fetched runtime entry was offered")
	}
}

func TestAFetchedModelHasOnlyAModelsKindsOfFile(t *testing.T) {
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
		if err := m.Download(context.Background(), id, e.LicenceKey()); reasonOf(err) != api.ReasonModelUnsupported {
			t.Errorf("%s: downloads: %v", id, err)
		}
	}
}

func TestTheBuiltInCatalogueWinsUnlessTheFetchedOneIsNewer(t *testing.T) {
	builtInCat := mustBuiltIn(t)
	fetched := withNew(t)
	same, _, err := ParseFetched(fetched)
	if err != nil {
		t.Fatal(err)
	}
	same.Version = builtInCat.Version
	if got, _ := merged(builtInCat, same); len(got.Entries) != len(builtInCat.Entries) {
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

func TestTheBuiltInModelsPassTheFetchedRules(t *testing.T) {
	cat, refused, err := ParseFetched(builtIn)
	if err != nil {
		t.Fatal(err)
	}
	if len(refused) != 2 || !strings.Contains(refused[0], "runtime pack") || !strings.Contains(refused[1], "runtime pack") {
		t.Fatalf("only the two runtimes are refused: %v", refused)
	}
	for _, e := range cat.Entries {
		if e.needsNewer || (!e.Supported() && !e.served()) {
			t.Errorf("%s needs a newer version", e.ID)
		}
	}
}

func TestTheFetchGoesThroughTheProxy(t *testing.T) {
	var mu sync.Mutex
	var asked []string
	proxy := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		asked = append(asked, r.Method+" "+r.Host)
		mu.Unlock()
		w.WriteHeader(http.StatusForbidden)
	}))
	t.Cleanup(proxy.Close)
	m, plat, _ := newTestManager(t)
	plat.ProxyAddr = proxy.URL
	m.http = fetch.ExternalClient(plat)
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

func mustBuiltIn(t *testing.T) Catalogue {
	t.Helper()
	cat, err := BuiltIn()
	if err != nil {
		t.Fatal(err)
	}
	return cat
}

// A server that sends its headers and then trickles nothing more ends
// the check at the time limit, and the next check is not held behind it
// (review MW-6).
func TestATricklingCatalogueEndsAtTheTimeLimit(t *testing.T) {
	srv := &catalogueServer{}
	srv.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"format": 2,`))
		w.(http.Flusher).Flush()
		<-r.Context().Done()
	}))
	t.Cleanup(srv.Close)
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
