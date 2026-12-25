package modelmanager

import (
	"context"
	"encoding/json"
	"slices"
	"strconv"
	"testing"

	c "reflib/internal/contracts"
	"reflib/internal/models"
	"reflib/internal/models/fetch"
	"reflib/internal/testkit"
)

// The queue of downloads: one at a time, the next when one ends, kept over
// a restart, the pack first.

// second is another small tagger on the same server.
func (d dl) second(t *testing.T) models.CatalogueEntry {
	t.Helper()
	e := testEntry(t, d.url, testBody)
	e.ID, e.Name = "test-tagger-2", "Test tagger 2"
	offer(d.m, e)
	return e
}

// release lets the held answer go on and later answers come whole.
func (d dl) release() {
	d.srv.mu.Lock()
	defer d.srv.mu.Unlock()
	close(d.srv.hold)
	d.srv.hold = nil
}

func (d dl) queue(t *testing.T, m *Manager, e models.CatalogueEntry) {
	t.Helper()
	if err := m.Download(context.Background(), e.ID, e.LicenceKey()); err != nil {
		t.Fatal(err)
	}
}

func TestDownloadsRunOneAtATimeInTheOrderAsked(t *testing.T) {
	t.Parallel()
	d := downloadTest(t)
	b := d.second(t)
	d.srv.hold = make(chan struct{})
	d.download(t)
	waitFor(t, d.m, func() bool { return fetch.PartSize(d.file()) > 0 })
	d.queue(t, d.m, b)
	if row := rowOf(t, d.lib, b.ID); row.State != c.ModelQueued {
		t.Fatalf("the second download is %s while the first runs", row.State)
	}
	if got := d.srv.asked(); len(got) != 1 {
		t.Fatalf("%d requests while the first runs, want 1", len(got))
	}
	d.release() // the held answer ends early: the first stops, and the second goes
	// Gone from the queue in any state: checking passes in a moment, so a
	// poll for it alone can come after it.
	waitFor(t, d.m, func() bool { return rowOf(t, d.lib, b.ID).State != c.ModelQueued })
	if row := rowOf(t, d.lib, d.e.ID); row.State != c.ModelPaused || row.StateDetail != models.DetailNetwork {
		t.Fatalf("the first download is %s (%s)", row.State, row.StateDetail)
	}
}

func TestAPauseLetsTheNextDownloadGo(t *testing.T) {
	t.Parallel()
	d := downloadTest(t)
	b := d.second(t)
	d.srv.hold = make(chan struct{})
	d.download(t)
	waitFor(t, d.m, func() bool { return fetch.PartSize(d.file()) > 0 })
	d.queue(t, d.m, b)
	if err := d.m.Pause(context.Background(), d.e.ID); err != nil {
		t.Fatal(err)
	}
	waitFor(t, d.m, func() bool { return rowOf(t, d.lib, b.ID).State == c.ModelDownloading })
	if row := rowOf(t, d.lib, d.e.ID); row.State != c.ModelPaused {
		t.Fatalf("the paused download is %s", row.State)
	}
	d.release()
}

func TestTheQueueOutlivesARestart(t *testing.T) {
	t.Parallel()
	d := downloadTest(t)
	b := d.second(t)
	d.srv.hold = make(chan struct{})
	d.download(t)
	waitFor(t, d.m, func() bool { return fetch.PartSize(d.file()) > 0 })
	d.queue(t, d.m, b)
	d.m.Stop()
	if a, q := rowOf(t, d.lib, d.e.ID), rowOf(t, d.lib, b.ID); a.State != c.ModelDownloading || q.State != c.ModelQueued {
		t.Fatalf("after the app's end: %s and %s", a.State, q.State)
	}
	m2, err := NewManager(d.lib, d.plat, d.plat, d.m.ProgramDir, d.m.appRun)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(m2.Stop)
	m2.saveEvery, m2.emitEvery = 0, 0
	m2.cat, m2.http = d.m.cat, memClient(d.plat)
	d.release()
	testkit.Must(t, m2.Start(context.Background()))
	waitFor(t, m2, func() bool {
		return rowOf(t, d.lib, d.e.ID).State == c.ModelChecking && rowOf(t, d.lib, b.ID).State == c.ModelChecking
	})
	// The first went on from its part, then the second was fetched whole.
	want := []string{"", "bytes=" + strconv.Itoa(len(testBody)/2) + "-", ""}
	if got := d.srv.asked(); !slices.Equal(got, want) {
		t.Fatalf("requests %q, want %q", got, want)
	}
}

func TestThePackGoesBeforeAnyModel(t *testing.T) {
	t.Parallel()
	m, _, lib := newTestManager(t)
	ctx := context.Background()
	put := func(id string, role c.ModelRole, at int64) {
		testkit.Must(t, lib.PutModel(ctx, c.InstalledModel{ID: id, Role: role, Manifest: json.RawMessage(`{}`), State: c.ModelQueued}))
		testkit.Must(t, lib.QueueModel(ctx, id, at))
	}
	put("tagger-b", c.RoleTaggerImage, 20)
	put("tagger-a", c.RoleTaggerImage, 10)
	put("gpu-pack", c.RoleRuntime, 30)
	next, ok, err := m.nextQueued(ctx)
	testkit.Must(t, err)
	if !ok || next != "gpu-pack" {
		t.Fatalf("next is %q, want the pack", next)
	}
	testkit.Must(t, lib.SetModelState(ctx, "gpu-pack", c.ModelReady, ""))
	if next, _, _ := m.nextQueued(ctx); next != "tagger-a" {
		t.Fatalf("next is %q, want the one queued first", next)
	}
}
