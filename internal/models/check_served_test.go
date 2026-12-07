package models

import (
	"context"
	"encoding/json"
	"path/filepath"
	"testing"

	c "reflib/internal/contracts"
	"reflib/internal/models/modeltest"
)

// A model llama-server runs is checked through the server, never the
// worker (ADR 0059 §2): a description for each known image, a vector of
// the entry's size and length one for each known phrase.
func TestAModelTheServerRunsIsCheckedThroughTheServer(t *testing.T) {
	_, own := fakeServer(t)
	dir := t.TempDir()
	detail, err := checkServed(ctxFor(t), CheckRunners(), own, serverTestEntry(t, "test-captioner-v1"), dir, modeltest.FileImager{})
	if err != nil || detail != DetailUnreferenced {
		t.Fatalf("the captioner: %q, %v", detail, err)
	}
	if !fileExists(filepath.Join(dir, "check", "checkerboard.png")) {
		t.Error("the known images are not in the model's check folder")
	}
	emb := serverTestEntry(t, "test-text-embedder-v1")
	if detail, err := checkServed(ctxFor(t), CheckRunners(), own, emb, dir, nil); err != nil || detail != DetailUnreferenced {
		t.Fatalf("the text embedder: %q, %v", detail, err)
	}
	emb.Dim = 3
	if detail, err := checkServed(ctxFor(t), CheckRunners(), own, emb, dir, nil); err != nil || detail == "" || detail == DetailUnreferenced {
		t.Errorf("vectors of another size passed: %q, %v", detail, err)
	}
}

// servedRow installs the entry's row in the manager's store, checking.
func servedRow(t *testing.T, m *Manager, e CatalogueEntry) {
	t.Helper()
	manifest, err := json.Marshal(e)
	if err != nil {
		t.Fatal(err)
	}
	must(t, m.store.PutModel(context.Background(), c.InstalledModel{ID: e.ID, Role: e.Roles[0], Manifest: manifest, State: c.ModelChecking}))
}

// The check waits for llama-server, then runs on the server the app gives
// and stops it after; a server that does not answer fails the model.
func TestTheManagerChecksAServedModelOnItsServer(t *testing.T) {
	m, _, _ := newTestManager(t)
	m.Served = CheckRunners()
	ctx := context.Background()
	e := serverTestEntry(t, "test-text-embedder-v1")
	servedRow(t, m, e)
	must(t, m.check(ctx, e.ID))
	if row, _ := m.store.Model(ctx, e.ID); row.State != c.ModelChecking || row.StateDetail != DetailWaitingServer {
		t.Fatalf("without a server: %s %s", row.State, row.StateDetail)
	}
	_, own := fakeServer(t)
	stops := &stopCount{}
	m.ServerFor = func(CatalogueEntry, string) (c.ModelServer, string) { return stoppedAfter{own, stops}, "" }
	must(t, m.check(ctx, e.ID))
	if row, _ := m.store.Model(ctx, e.ID); row.State != c.ModelReady || row.StateDetail != DetailUnreferenced || stops.count() != 1 {
		t.Fatalf("on its server: %s %s, stopped %d times", row.State, row.StateDetail, stops.count())
	}
	down, err := NewOwnServer("http://127.0.0.1:1/v1", "")
	must(t, err)
	m.ServerFor = func(CatalogueEntry, string) (c.ModelServer, string) { return down, "" }
	if err := m.check(ctx, e.ID); err == nil {
		t.Error("a server that does not answer passed")
	}
	if row, _ := m.store.Model(ctx, e.ID); row.State != c.ModelFailed || row.StateDetail != DetailLoadServer {
		t.Errorf("a server that does not answer: %s %s", row.State, row.StateDetail)
	}
}

// stoppedAfter is a server whose Stop is counted.
type stoppedAfter struct {
	*OwnServer
	stops *stopCount
}

func (s stoppedAfter) Stop(ctx context.Context) error { return s.stops.Stop(ctx) }
