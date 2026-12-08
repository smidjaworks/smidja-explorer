package app

import (
	"context"
	"crypto/md5"
	"encoding/hex"
	"maps"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"testing"
	"time"

	"reflib/internal/api"
	"reflib/internal/app/feature/browse"
	"reflib/internal/conv"
	"reflib/internal/library/memlib"
	"reflib/internal/platform/platformtest"

	c "reflib/internal/contracts"
)

// dupLib is a library folder of copies: four of one picture, two near
// pictures, and a file of its own.
type dupLib struct {
	core *Core
	plat *platformtest.Fake
	lib  *LibraryService
	root string
	id   map[string]c.FileID // by name
	// hashes are the perceptual hashes the probe gives, by name.
	hashes map[string]uint64
}

// The perceptual hashes of the near pair: three bits apart.
const (
	nearA = uint64(0x0F0F_0F0F_0F0F_0F0F)
	nearB = uint64(0x0F0F_0F0F_0F0F_0F38)
)

func newDupLib(t *testing.T) *dupLib {
	t.Helper()
	return newDupLibWith(t, nil, nil)
}

// The files of every dupLib: four copies of one picture, the near pair,
// and a file of its own.
var dupFiles = map[string]string{
	"keep.png": "same", "copy.png": "same", "refused.png": "same", "changed.png": "same",
	"near-a.jpg": "near one", "near-b.jpg": "near two!", "alone.png": "alone",
}

// newDupLibWith is a dupLib with more files, by name with their bodies,
// and more perceptual hashes, by name.
func newDupLibWith(t *testing.T, more map[string]string, hashes map[string]uint64) *dupLib {
	t.Helper()
	ctx := tctx
	d := &dupLib{root: t.TempDir(), plat: platformtest.NewFake(), id: map[string]c.FileID{}}
	files := maps.Clone(dupFiles)
	maps.Copy(files, more)
	d.hashes = map[string]uint64{"near-a.jpg": nearA, "near-b.jpg": nearB}
	maps.Copy(d.hashes, hashes)
	for name, body := range files {
		must(t, os.WriteFile(filepath.Join(d.root, name), []byte(body), 0o644))
	}
	d.core = NewCore(memlib.New(), d.plat, d.plat, aRun())
	d.lib = NewLibraryService(d.core)
	loc, err := browse.NewNavService(d.core.Browser).Open(ctx, d.root)
	must(t, err)
	must(t, d.core.Lib.SetLibrary(ctx, c.DirID(loc.Dir.ID), true))
	ids, err := d.core.Lib.QueryIDs(ctx, c.Query{Dirs: []c.DirID{c.DirID(loc.Dir.ID)}})
	must(t, err)
	rows, err := d.core.Lib.Files(ctx, ids)
	must(t, err)
	for _, f := range rows {
		d.id[f.Name] = f.ID
		must(t, d.core.Lib.SetProbe(ctx, f.ID, d.probe(f.Name, files[f.Name])))
	}
	return d
}

// probe is what the worker would read of a file: the MD5 of its bytes,
// and a perceptual hash for the files given one.
func (d *dupLib) probe(name, body string) c.ProbeInfo {
	sum := md5.Sum([]byte(body))
	return c.ProbeInfo{Width: 2, Height: 2, MD5: hex.EncodeToString(sum[:]), Format: "png", PHash: d.hashes[name]}
}

func (d *dupLib) ids(names ...string) []int64 {
	out := make([]int64, len(names))
	for i, n := range names {
		out[i] = int64(d.id[n])
	}
	return out
}

func groupIDs(g api.DuplicateGroup) []int64 {
	return conv.Map(g.Files, func(r api.FileRow) int64 { return r.ID })
}

func TestDuplicateGroupsArePagedWithTheCopyToKeep(t *testing.T) {
	t.Parallel()
	d := newDupLib(t)
	must(t, d.lib.SetNote(int64(d.id["refused.png"]), "the one with notes"))

	first, err := d.lib.DuplicateGroups(tctx, api.DuplicateQuery{}, 0, 1)
	must(t, err)
	if first.Total != 2 || len(first.Groups) != 1 {
		t.Fatalf("the first page: %+v", first)
	}
	exact := first.Groups[0]
	want := sorted(d.ids("keep.png", "copy.png", "refused.png", "changed.png"))
	if !exact.Exact || !reflect.DeepEqual(groupIDs(exact), want) || exact.Keep != int64(d.id["refused.png"]) {
		t.Errorf("the exact group: %v, keep %d", groupIDs(exact), exact.Keep)
	}
	second, err := d.lib.DuplicateGroups(tctx, api.DuplicateQuery{}, 1, 0)
	must(t, err)
	near := second.Groups[0]
	if len(second.Groups) != 1 || near.Exact || !reflect.DeepEqual(groupIDs(near), sorted(d.ids("near-a.jpg", "near-b.jpg"))) {
		t.Errorf("the second page: %+v", second)
	}
	// near-b.jpg holds one byte more: the largest is suggested.
	if near.Keep != int64(d.id["near-b.jpg"]) {
		t.Errorf("keep %d, want near-b.jpg", near.Keep)
	}
	if past, err := d.lib.DuplicateGroups(tctx, api.DuplicateQuery{}, 5, 10); err != nil || len(past.Groups) != 0 || past.Total != 2 {
		t.Errorf("past the end: %+v, %v", past, err)
	}
}

func sorted(ids []int64) []int64 {
	out := slices.Clone(ids)
	slices.Sort(out)
	return out
}

func TestKeepAllAndNotADuplicateAreRemembered(t *testing.T) {
	t.Parallel()
	d := newDupLib(t)
	must(t, d.lib.KeepAllDuplicates(d.ids("keep.png", "copy.png", "refused.png", "changed.png")))
	must(t, d.lib.NotADuplicate(int64(d.id["near-b.jpg"])))
	if page, err := d.lib.DuplicateGroups(tctx, api.DuplicateQuery{}, 0, 0); err != nil || page.Total != 0 {
		t.Errorf("after both answers: %+v, %v", page, err)
	}
	if err := d.lib.KeepAllDuplicates(d.ids("keep.png", "keep.png")); reason(err) != api.ReasonTooFewFiles {
		t.Errorf("one file twice: %v", err)
	}
	if err := d.lib.KeepAllDuplicates([]int64{int64(d.id["keep.png"]), 9999}); reason(err) != api.ReasonFileUnknown {
		t.Errorf("an unknown file: %v", err)
	}
}

func TestRemovingDuplicatesNeedsTheSwitch(t *testing.T) {
	t.Parallel()
	d := newDupLib(t)
	res, err := d.lib.RemoveDuplicates(int64(d.id["keep.png"]), d.ids("copy.png"))
	if reason(err) != api.ReasonDeleteOff || len(res.Files) != 0 || len(d.plat.Trashed) != 0 {
		t.Errorf("with the switch off: %+v, %v, trashed %v", res, err, d.plat.Trashed)
	}
}

// Each copy goes to the bin on its own; what it had moves to the copy kept
// only once it is there. A refusal, a changed file, a file that is no copy
// and an unknown one are each reported and left as they were.
func TestRemovingDuplicatesRecyclesAndFolds(t *testing.T) {
	t.Parallel()
	ctx := tctx
	d := newDupLib(t)
	allowDelete(t, d.core, true)
	tag, err := d.core.Lib.PutTag(ctx, 0, c.Tag{Type: c.TagGeneral, Name: "hands"})
	must(t, err)
	must(t, d.core.Lib.SetState(ctx, 0, []c.FileID{d.id["copy.png"]}, tag, c.TagConfirmed))
	must(t, d.lib.SetNote(int64(d.id["copy.png"]), "from the copy"))
	must(t, d.lib.SetNote(int64(d.id["refused.png"]), "stays"))
	d.plat.FailTrash = map[string]error{"refused.png": c.ErrNoRecycleBin}
	must(t, os.WriteFile(filepath.Join(d.root, "changed.png"), []byte("edited since"), 0o644))

	res, err := d.lib.RemoveDuplicates(int64(d.id["keep.png"]),
		append(d.ids("copy.png", "refused.png", "changed.png", "near-a.jpg"), 9999))
	must(t, err)
	want := []api.DuplicateRemoval{
		{ID: int64(d.id["copy.png"]), Recycled: true},
		{ID: int64(d.id["refused.png"]), Reason: api.ReasonNoRecycleBin},
		{ID: int64(d.id["changed.png"]), Reason: api.ReasonChangedOnDisk},
		{ID: int64(d.id["near-a.jpg"]), Reason: api.ReasonNotDuplicate},
		{ID: 9999, Reason: api.ReasonFileUnknown},
	}
	if !reflect.DeepEqual(res.Files, want) {
		t.Errorf("results %+v, want %+v", res.Files, want)
	}
	if want := []string{filepath.Join(d.root, "copy.png")}; !reflect.DeepEqual(d.plat.Trashed, want) {
		t.Errorf("the bin got %v, want %v", d.plat.Trashed, want)
	}
	checkFoldedCopy(t, d, tag)
}

// checkFoldedCopy checks the kept file has the copy's tag and note, the
// copy's row is hidden and empty, and the refused file is as it was.
func checkFoldedCopy(t *testing.T, d *dupLib, tag c.TagID) {
	t.Helper()
	ctx := tctx
	rows, err := d.core.Lib.Files(ctx, []c.FileID{d.id["keep.png"], d.id["copy.png"], d.id["refused.png"]})
	must(t, err)
	kept, copied, refused := rows[0], rows[1], rows[2]
	if kept.Note != "from the copy" || copied.Note != "" || copied.DeletedAt.IsZero() {
		t.Errorf("kept %q, copy %q deleted %v", kept.Note, copied.Note, copied.DeletedAt)
	}
	if refused.Note != "stays" || !refused.DeletedAt.IsZero() {
		t.Errorf("the refused file's row: %+v", refused)
	}
	tags, err := d.core.Lib.TagsOf(ctx, []c.FileID{kept.ID, copied.ID})
	must(t, err)
	if !reflect.DeepEqual(tags, map[c.FileID][]c.TagID{kept.ID: {tag}}) {
		t.Errorf("tags %v", tags)
	}
}

// The switch is read again for each copy: turned off half way, the rest
// stay.
func TestRemovingDuplicatesStopsWhenTheSwitchGoesOff(t *testing.T) {
	t.Parallel()
	d := newDupLib(t)
	allowDelete(t, d.core, true)
	d.core.Lib = switchOffAfterTrash{Library: d.core.Lib}
	res, err := d.lib.RemoveDuplicates(int64(d.id["keep.png"]), d.ids("copy.png", "refused.png"))
	must(t, err)
	if len(res.Files) != 2 || !res.Files[0].Recycled || res.Files[1].Reason != api.ReasonDeleteOff {
		t.Errorf("results %+v", res.Files)
	}
	if len(d.plat.Trashed) != 1 {
		t.Errorf("the bin got %v", d.plat.Trashed)
	}
}

// switchOffAfterTrash turns deleting off once the first file is marked
// deleted, as the owner might in the settings while a removal runs.
type switchOffAfterTrash struct {
	c.Library
}

func (s switchOffAfterTrash) MarkDeleted(ctx context.Context, ids []c.FileID, when time.Time) error {
	if err := s.Library.MarkDeleted(ctx, ids, when); err != nil {
		return err
	}
	return s.PutSetting(ctx, keyAllowDelete, "false")
}

// The purge takes the rows deleted more than 30 days ago, never a missing
// row, and only rows: nothing reaches the bin.
func TestThePurgeTakesRowsDeletedAMonthAgo(t *testing.T) {
	t.Parallel()
	ctx := tctx
	d := newDupLib(t)
	now := time.Date(2026, 11, 26, 12, 0, 0, 0, time.UTC)
	day := 24 * time.Hour
	must(t, d.core.Lib.MarkDeleted(ctx, []c.FileID{d.id["keep.png"]}, now.Add(-29*day)))
	must(t, d.core.Lib.MarkDeleted(ctx, []c.FileID{d.id["copy.png"], d.id["refused.png"]}, now.Add(-31*day)))
	// refused.png was deleted, then its folder went: the deletion counts.
	// alone.png is only missing: it may come back, and stays.
	must(t, d.core.Lib.MarkMissing(ctx, []c.FileID{d.id["refused.png"], d.id["alone.png"]}))

	_, err := d.core.Purge(ctx, now)
	must(t, err)
	all := []c.FileID{d.id["keep.png"], d.id["copy.png"], d.id["refused.png"], d.id["alone.png"]}
	left, err := d.core.Lib.ExistingFiles(ctx, all)
	must(t, err)
	want := []c.FileID{d.id["keep.png"], d.id["alone.png"]}
	slices.Sort(want) // ExistingFiles answers in order of ID
	if !reflect.DeepEqual(left, want) {
		t.Errorf("rows left %v, want %v", left, want)
	}
	if len(d.plat.Trashed) != 0 {
		t.Errorf("the purge touched the disk: %v", d.plat.Trashed)
	}
	_, err = d.core.Purge(ctx, now.Add(2*day))
	must(t, err)
	if left, _ := d.core.Lib.ExistingFiles(ctx, []c.FileID{d.id["keep.png"]}); len(left) != 0 {
		t.Errorf("31 days on, the row is still there")
	}
}
