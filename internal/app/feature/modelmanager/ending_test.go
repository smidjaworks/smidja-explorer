package modelmanager

import (
	"context"
	"path/filepath"
	"slices"
	"sync/atomic"
	"testing"

	c "reflib/internal/contracts"
	"reflib/internal/models"
	"reflib/internal/models/fetch"
)

// Downloads stopped as they reach their end, and moved while they wait.

// watchedStore is the tests' store as the database is: a read with an
// ended context fails. It counts the writes of the models folder, and
// tells onReady before a model is stored as ready.
type watchedStore struct {
	Store
	folders atomic.Int32
	onReady func(id string)
}

func (s *watchedStore) Model(ctx context.Context, id string) (c.InstalledModel, error) {
	if ctx.Err() != nil {
		return c.InstalledModel{}, ctx.Err()
	}
	return s.Store.Model(ctx, id)
}

func (s *watchedStore) Models(ctx context.Context) ([]c.InstalledModel, error) {
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	return s.Store.Models(ctx)
}

func (s *watchedStore) SetModelState(ctx context.Context, id string, state c.ModelState, detail string) error {
	if state == c.ModelReady && s.onReady != nil {
		s.onReady(id)
	}
	return s.Store.SetModelState(ctx, id, state, detail)
}

func (s *watchedStore) PutSetting(ctx context.Context, key, value string) error {
	if key == models.SettingFolder {
		s.folders.Add(1)
	}
	return s.Store.PutSetting(ctx, key, value)
}

// heldPack is the test pack and a watched store, not downloaded yet.
func heldPack(t *testing.T) (dl, *watchedStore) {
	t.Helper()
	m, plat, lib := newTestManager(t)
	s, url := serveFile(t, nil)
	zipped, e := testArchive(t, url)
	s.body = zipped
	offer(m, e)
	store := &watchedStore{Store: lib}
	m.store = store
	return dl{m: m, plat: plat, lib: lib, srv: s, url: url, e: e}, store
}

// A pack that becomes ready while it is being paused stays ready, and the
// models are checked on it.
func TestAPauseLeavesAPackThatBecameReady(t *testing.T) {
	t.Parallel()
	d, store := heldPack(t)
	ctx := context.Background()
	if err := d.lib.PutModel(ctx, c.InstalledModel{ID: "tagger", Role: c.RoleTaggerImage, Manifest: []byte("{}"), State: c.ModelReady}); err != nil {
		t.Fatal(err)
	}
	ending, halted := make(chan struct{}), make(chan struct{})
	store.onReady = func(id string) {
		if id == d.e.ID {
			close(ending)
			<-halted
		}
	}
	d.download(t)
	<-ending
	d.m.mu.Lock()
	j := d.m.jobs[d.e.ID]
	cancel := j.cancel
	j.cancel = func() { cancel(); close(halted) }
	d.m.mu.Unlock()
	if err := d.m.Pause(ctx, d.e.ID); err != nil {
		t.Fatal(err)
	}
	if row := rowOf(t, d.lib, d.e.ID); row.State != c.ModelReady {
		t.Errorf("the pack is %s", row.State)
	}
	settle(t, d.m)
	if row := rowOf(t, d.lib, "tagger"); row.State != c.ModelChecking {
		t.Errorf("the model is %s, not checked on the new pack", row.State)
	}
}

// What the app's end or a removal cuts short is no failure: the state
// stays downloading, to go on at the next start, wherever it was cut.
func TestADownloadCutShortStoresNoFailure(t *testing.T) {
	t.Parallel()
	d := downloadTest(t)
	d.m.store = &watchedStore{Store: d.lib}
	d.e.Load.LabelsFile = "tags.txt"
	ctx := context.Background()
	row := d.m.newRow(d.e, []byte("{}"))
	row.State = c.ModelDownloading
	if err := d.lib.PutModel(ctx, row); err != nil {
		t.Fatal(err)
	}
	dir := filepath.Dir(d.file())
	writeFile(t, dir, "tags.txt", "a tag\n")
	ended, cancel := context.WithCancel(ctx)
	cancel()
	for name, work := range map[string]func() error{
		"at its start":            func() error { return d.m.install(ended, d.e.ID) },
		"as its labels are kept":  func() error { return d.m.finish(ended, d.e.ID, d.e, dir) },
		"as its files are hashed": func() error { d.m.stopWith(ended, d.e.ID, d.e, dir, &fetch.HashError{Name: "x"}); return ended.Err() },
	} {
		if err := work(); err == nil {
			t.Errorf("%s: no error", name)
		}
		if got := rowOf(t, d.lib, d.e.ID); got.State != c.ModelDownloading || got.StateDetail != "" {
			t.Errorf("%s: %s %q", name, got.State, got.StateDetail)
		}
	}
}

// halfThenMove pauses d's download, whose file comes to path, halfway,
// moves the models to another drive and goes on there.
func halfThenMove(t *testing.T, d dl, store *watchedStore, path string) {
	t.Helper()
	ctx := context.Background()
	allowDelete(t, d)
	d.m.sameDrive = func(string, string) bool { return false }
	half := int64(len(d.srv.body) / 2)
	d.srv.hold = make(chan struct{})
	d.download(t)
	waitFor(t, d.m, func() bool { return fetch.PartSize(path) == half })
	if err := d.m.Pause(ctx, d.e.ID); err != nil {
		t.Fatal(err)
	}
	close(d.srv.hold)
	from, to := d.m.rootPath(ctx), filepath.Join(t.TempDir(), "other drive")
	out, err := d.m.MoveFolder(ctx, to)
	if err != nil {
		t.Fatal(err)
	}
	if fetch.PartSize(filepath.Join(to, relTo(from, path))) != half {
		t.Error("the part is not in the new folder")
	}
	if len(out.Left) != 0 || !slices.Contains(d.plat.Trashed, fetch.PartName(path)) {
		t.Errorf("left %v, trashed %v", out.Left, d.plat.Trashed)
	}
	if n := store.folders.Load(); n != 1 {
		t.Errorf("the folder was stored %d times", n)
	}
	if err := d.m.Resume(ctx, d.e.ID); err != nil {
		t.Fatal(err)
	}
	settle(t, d.m)
	if got := d.srv.asked(); len(got) != 2 || got[1] == "" {
		t.Errorf("requests %q; want the second from the part's end", got)
	}
}

// A paused download goes on from its part after a move to another drive: a
// model's, and a pack's archive.
func TestAMoveToAnotherDriveTakesThePartsAlong(t *testing.T) {
	t.Parallel()
	model := downloadTest(t)
	store := &watchedStore{Store: model.lib}
	model.m.store = store
	halfThenMove(t, model, store, model.file())
	pack, packStore := heldPack(t)
	dir := models.EntryDir(pack.m.rootPath(context.Background()), pack.e)
	halfThenMove(t, pack, packStore, filepath.Join(dir, models.ArchiveDir, "pack.zip"))
}
