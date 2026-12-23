package modelmanager

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"reflib/internal/app/setting"
	c "reflib/internal/contracts"
	"reflib/internal/models"
	"reflib/internal/testkit"
)

// videoTest is a manager that offers a small video pack on a computer
// without a graphics card, and what it told about the videos.
func videoTest(t *testing.T) (dl, *[]string) {
	t.Helper()
	m, plat, lib := newTestManager(t)
	plat.Card = c.GPUInfo{}
	s, url := serveFile(t, nil)
	zipped, e := testArchive(t, url)
	s.body = zipped
	e.ID, e.Roles, e.Homepage = "test-ffmpeg", []c.ModelRole{c.RoleVideoRuntime}, "https://example.com/ffmpeg"
	m.mu.Lock()
	m.cat.Entries = []models.CatalogueEntry{e}
	m.mu.Unlock()
	told := &[]string{}
	m.StopVideos = func(context.Context) error { *told = append(*told, "stop"); return nil }
	m.VideosChanged = func() { *told = append(*told, "changed") }
	return dl{m: m, plat: plat, lib: lib, srv: s, url: url, e: e}, told
}

func TestTheVideoPackNeedsNoCardAndIsNotAmongTheModels(t *testing.T) {
	t.Parallel()
	d, told := videoTest(t)
	ctx := context.Background()
	if d.m.Features().On {
		t.Fatal("the fake computer has a card")
	}
	offered, err := d.m.VideoPack(ctx)
	if err != nil || offered.ID != d.e.ID || offered.Name != d.e.Name || offered.State != "" || offered.Page != d.e.Homepage ||
		offered.DiskBytes != int64(len(testDLL)+len(testLicence)) {
		t.Fatalf("offered: %+v, %v", offered, err)
	}
	if d.m.VideoDir(ctx) != "" {
		t.Error("a pack not fetched has a folder")
	}
	if err := d.m.Download(ctx, offered.ID, offered.LicenceKey); err != nil {
		t.Fatal(err)
	}
	settle(t, d.m)
	if got, err := d.m.VideoPack(ctx); err != nil || got.State != string(c.ModelReady) {
		t.Fatalf("fetched: %+v, %v", got, err)
	}
	if want := filepath.Join(d.m.rootPath(ctx), "ffmpeg", "9.9.9"); d.m.VideoDir(ctx) != want {
		t.Errorf("its folder is %q, want %q", d.m.VideoDir(ctx), want)
	}
	if len(*told) != 1 || (*told)[0] != "changed" {
		t.Errorf("told %v", *told)
	}
	state, err := d.m.State(ctx)
	if err != nil || len(state.Models) != 0 {
		t.Errorf("among the models: %+v, %v", state.Models, err)
	}
}

// A program that is not the one the pack names is never run.
func TestAChangedVideoPackIsNotUsedAndIsFetchedAgain(t *testing.T) {
	t.Parallel()
	d, _ := videoTest(t)
	ctx := context.Background()
	d.download(t)
	settle(t, d.m)
	program := filepath.Join(d.m.VideoDir(ctx), "x.dll")
	if err := os.WriteFile(program, bytes.Repeat([]byte("bad "), 500), 0o600); err != nil {
		t.Fatal(err)
	}
	later := time.Now().Add(time.Minute)
	_ = os.Chtimes(program, later, later)
	if dir := d.m.VideoDir(ctx); dir != "" {
		t.Fatalf("a changed pack is used, from %s", dir)
	}
	if got, _ := d.m.VideoPack(ctx); got.State != string(c.ModelFailed) || got.Detail != models.DetailPackFile+"x.dll" {
		t.Errorf("it says %+v", got)
	}
}

func TestADamagedDownloadOfTheVideoPackIsThrownAway(t *testing.T) {
	t.Parallel()
	d, _ := videoTest(t)
	whole := d.srv.body
	d.srv.body = bytes.Repeat([]byte("x"), len(whole))
	d.download(t)
	settle(t, d.m)
	got, err := d.m.VideoPack(context.Background())
	if err != nil || got.State != string(c.ModelFailed) || got.Detail != models.DetailHash+"pack.zip" {
		t.Fatalf("it says %+v, %v", got, err)
	}
	d.srv.mu.Lock()
	d.srv.body = whole
	d.srv.mu.Unlock()
	if err := d.m.Retry(context.Background(), d.e.ID); err != nil {
		t.Fatal(err)
	}
	settle(t, d.m)
	if d.m.VideoDir(context.Background()) == "" {
		t.Error("Try again did not fetch it")
	}
}

func TestACancelledVideoPackLeavesNothing(t *testing.T) {
	t.Parallel()
	d, _ := videoTest(t)
	ctx := context.Background()
	hold := make(chan struct{})
	defer close(hold)
	d.srv.hold = hold
	d.download(t)
	part := filepath.Join(models.EntryDir(d.m.rootPath(ctx), d.e), models.ArchiveDir, "pack.zip.part")
	waitFor(t, d.m, func() bool { return models.FileExists(part) })
	if err := d.m.CancelVideoPack(ctx); err != nil {
		t.Fatal(err)
	}
	if models.FileExists(part) {
		t.Error("the part is still there")
	}
	if got, err := d.m.VideoPack(ctx); err != nil || got.State != "" {
		t.Errorf("after the cancel: %+v, %v", got, err)
	}
	if err := d.m.CancelVideoPack(ctx); err != nil {
		t.Errorf("a cancel of nothing: %v", err)
	}
}

// A pack that became ready while its download was being given up goes too;
// one that was ready before the Cancel stays.
func TestALateCancelRemovesTheVideoPack(t *testing.T) {
	t.Parallel()
	d, told := videoTest(t)
	ctx := context.Background()
	d.download(t)
	settle(t, d.m)
	if err := d.m.CancelVideoPack(ctx); err != nil || d.m.VideoDir(ctx) == "" {
		t.Fatalf("a ready pack was given up: %v", err)
	}
	if err := d.m.giveUpVideoPack(ctx, d.e.ID); err != nil {
		t.Fatal(err)
	}
	if got, err := d.m.VideoPack(ctx); err != nil || got.State != "" {
		t.Errorf("after a late cancel: %+v, %v", got, err)
	}
	if last := (*told)[len(*told)-1]; last != "changed" {
		t.Errorf("told %v", *told)
	}
}

func TestRemovingTheVideoPackStopsTheVideosFirst(t *testing.T) {
	t.Parallel()
	d, told := videoTest(t)
	ctx := context.Background()
	d.download(t)
	settle(t, d.m)
	if err := setting.Write(ctx, d.lib, settingAllowDelete, true); err != nil {
		t.Fatal(err)
	}
	d.plat.BinDir = t.TempDir()
	dir := d.m.VideoDir(ctx)
	out, err := d.m.Remove(ctx, d.e.ID)
	if err != nil || out.Trashed == 0 || models.FileExists(dir) {
		t.Fatalf("removed: %+v, %v", out, err)
	}
	if len(*told) != 3 || (*told)[1] != "stop" || (*told)[2] != "changed" {
		t.Errorf("told %v", *told)
	}
}

// A fast download comes whole between two stores of its bytes: the last one
// is stored at once, so the bar does not stand still while it is checked.
func TestTheLastByteOfAFileIsStoredAtOnce(t *testing.T) {
	t.Parallel()
	d, _ := videoTest(t)
	ctx := context.Background()
	d.download(t)
	settle(t, d.m)
	d.m.saveEvery, d.m.emitEvery = time.Hour, time.Hour
	p := d.m.newProgress(ctx, d.e.ID, 10)
	for _, step := range []struct {
		n    int64
		want int64
	}{{1, 1}, {5, 1}, {10, 10}} {
		p.at(step.n, step.n == 10)
		if row, err := d.lib.Model(ctx, d.e.ID); err != nil || row.BytesDone != step.want {
			t.Errorf("at %d: %d stored, want %d (%v)", step.n, row.BytesDone, step.want, err)
		}
	}
}

// offerNewer has the catalogue offer a newer pack than the one installed, as
// a release of the app that moved the pin does; the server gives its bytes.
func (d dl) offerNewer(t *testing.T) models.CatalogueEntry {
	t.Helper()
	next := d.e
	next.ID, next.Version = "test-ffmpeg-10", "10.0-20270131"
	d.m.mu.Lock()
	d.m.cat.Entries = []models.CatalogueEntry{next}
	d.m.mu.Unlock()
	return next
}

func TestANewerVideoPackIsOfferedAndTakesThePlaceOfTheOld(t *testing.T) {
	t.Parallel()
	d, told := videoTest(t)
	ctx := context.Background()
	d.download(t)
	settle(t, d.m)
	if got, _ := d.m.VideoPack(ctx); got.Update != nil {
		t.Fatalf("the pack offered is its own update: %+v", got.Update)
	}
	testkit.Must(t, setting.Write(ctx, d.lib, settingAllowDelete, true))
	d.plat.BinDir = t.TempDir()
	old, next := d.m.VideoDir(ctx), d.offerNewer(t)
	got, err := d.m.VideoPack(ctx)
	if err != nil || got.ID != d.e.ID || got.Update == nil || got.Update.ID != next.ID || got.Update.State != "" {
		t.Fatalf("offered: %+v, %v", got, err)
	}
	hold := make(chan struct{})
	d.srv.hold = hold
	testkit.Must(t, d.m.Download(ctx, next.ID, got.Update.LicenceKey))
	waitFor(t, d.m, func() bool {
		got, _ := d.m.VideoPack(ctx)
		return got.Update != nil && got.Update.State == string(c.ModelDownloading)
	})
	if d.m.VideoDir(ctx) != old {
		t.Error("the old one does not serve while the new one is fetched")
	}
	close(hold) // the connection breaks: the update stops, and Try again goes on
	settle(t, d.m)
	if got, _ := d.m.VideoPack(ctx); got.Update == nil || got.Update.State != string(c.ModelPaused) || d.m.VideoDir(ctx) != old {
		t.Fatalf("a stopped update: %+v", got)
	}
	testkit.Must(t, d.m.Resume(ctx, next.ID))
	settle(t, d.m)
	got, err = d.m.VideoPack(ctx)
	if err != nil || got.ID != next.ID || got.State != string(c.ModelReady) || got.Update != nil {
		t.Errorf("updated: %+v, %v", got, err)
	}
	if dir := d.m.VideoDir(ctx); dir != models.EntryDir(d.m.rootPath(ctx), next) || models.FileExists(old) {
		t.Errorf("used from %q; the old one is there: %v", dir, models.FileExists(old))
	}
	if !slices.Equal(*told, []string{"changed", "stop", "changed"}) {
		t.Errorf("told %v", *told)
	}
}

// With deleting off, the old pack's files stay and only its row goes; an
// update given up leaves the old one serving; a catalogue older than what is
// installed offers nothing.
func TestAnUpdateOfTheVideoPackGivenUpKeepsTheOld(t *testing.T) {
	t.Parallel()
	d, _ := videoTest(t)
	ctx := context.Background()
	d.download(t)
	settle(t, d.m)
	old, next := d.m.VideoDir(ctx), d.offerNewer(t)
	testkit.Must(t, d.m.CancelVideoPack(ctx)) // only offered
	hold := make(chan struct{})
	d.srv.hold = hold
	testkit.Must(t, d.m.Download(ctx, next.ID, next.LicenceKey()))
	part := filepath.Join(models.EntryDir(d.m.rootPath(ctx), next), models.ArchiveDir, "pack.zip.part")
	waitFor(t, d.m, func() bool { return models.FileExists(part) })
	testkit.Must(t, d.m.CancelVideoPack(ctx))
	got, err := d.m.VideoPack(ctx)
	if err != nil || got.State != string(c.ModelReady) || got.Update == nil || got.Update.State != "" || models.FileExists(part) || d.m.VideoDir(ctx) != old {
		t.Fatalf("after the cancel: %+v, %v", got, err)
	}
	close(hold)
	d.srv.mu.Lock()
	d.srv.hold = nil
	d.srv.mu.Unlock()
	testkit.Must(t, d.m.Download(ctx, next.ID, next.LicenceKey()))
	settle(t, d.m)
	if got, _ := d.m.VideoPack(ctx); got.ID != next.ID || !models.FileExists(old) {
		t.Errorf("updated with deleting off: %+v, the old files there: %v", got, models.FileExists(old))
	}
	d.m.mu.Lock()
	d.m.cat.Entries = []models.CatalogueEntry{d.e}
	d.m.mu.Unlock()
	if got, _ := d.m.VideoPack(ctx); got.ID != next.ID || got.Update != nil {
		t.Errorf("an older catalogue offers %+v", got.Update)
	}
}

// An app that closed after the new pack was ready and before the old one
// was removed removes it at the next start.
func TestAStartRemovesTheVideoPackBefore(t *testing.T) {
	t.Parallel()
	d, _ := videoTest(t)
	ctx := context.Background()
	d.download(t)
	settle(t, d.m)
	next := d.offerNewer(t)
	manifest, err := json.Marshal(next)
	testkit.Must(t, err)
	row := d.m.newRow(next, manifest)
	row.State = c.ModelReady
	testkit.Must(t, d.lib.PutModel(ctx, row))
	testkit.Must(t, d.m.Start(ctx))
	if _, err := d.lib.Model(ctx, d.e.ID); !errors.Is(err, c.ErrNoRow) {
		t.Errorf("the old one's row: %v", err)
	}
}

func TestVersionsOfThePackAreComparedByTheirNumbers(t *testing.T) {
	t.Parallel()
	order := []string{"8.1.3-20261130", "8.1.3-20261231", "8.1.10-20261130", "8.2", "10.0-20270131"}
	for i, a := range order {
		for j, b := range order {
			if got := compareVersions(a, b); (got < 0) != (i < j) || (got == 0) != (i == j) {
				t.Errorf("%s against %s: %d", a, b, got)
			}
		}
	}
}
