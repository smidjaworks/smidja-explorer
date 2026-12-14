package libtest

import (
	"errors"
	"testing"
	"time"

	"reflib/internal/testkit"

	c "reflib/internal/contracts"
)

// duplicateTests are the tests of the DuplicateStore; Run runs them too.
var duplicateTests = map[string]func(*testing.T, Store){
	"DuplicateHashesAreTheLibrarysReadFiles": testDuplicateHashesAreTheLibrarysReadFiles,
	"DuplicateAnswersArePerPair":             testDuplicateAnswersArePerPair,
	"AnswerCopyAnswersOneFilesPairs":         testAnswerCopyAnswersOneFilesPairs,
	"MergeDuplicateFoldsIntoTheKept":         testMergeDuplicateFoldsIntoTheKept,
	"PurgeDeletedTakesOnlyOldDeletedRows":    testPurgeDeletedTakesOnlyOldDeletedRows,
	"UnhashedListsWhatGoReads":               testUnhashedListsWhatGoReads,
	"UnhashedKeepsTheSizeLimit":              testUnhashedKeepsTheSizeLimit,
	"UnhashedPagesFromTheCursor":             testUnhashedPagesFromTheCursor,
	"CountUnhashedCountsTheSweep":            testCountUnhashedCountsTheSweep,
	"SetMD5StoresUnderTheListing":            testSetMD5StoresUnderTheListing,
	"DeletedRowsAreNotTaken":                 testDeletedRowsAreNotTaken,
}

// libraryDir makes a folder a library folder.
func libraryDir(t *testing.T, l Store, path string) c.Dir {
	t.Helper()
	d, err := l.EnsureDir(ctx, p(path))
	testkit.Must(t, err)
	testkit.Must(t, l.SetLibrary(ctx, d.ID, true))
	return d
}

// hashed lists a file and gives it a probe with an MD5 and a perceptual
// hash.
func hashed(t *testing.T, l Store, dir, name string, size int64, md5 string, ph uint64) c.FileID {
	t.Helper()
	id := scanOne(t, l, dir, name, size, "")
	testkit.Must(t, l.SetProbe(ctx, id, c.ProbeInfo{Width: 4, Height: 3, MD5: md5, PHash: ph}))
	return id
}

func hashIDs(t *testing.T, l Store) []c.FileID {
	t.Helper()
	got, err := l.DuplicateHashes(ctx)
	testkit.Must(t, err)
	out := []c.FileID{}
	for _, h := range got {
		out = append(out, h.ID)
	}
	return out
}

// Only files of the library folders that are on disk and read are searched.
func testDuplicateHashesAreTheLibrarysReadFiles(t *testing.T, l Store) {
	testkit.Same(t, "no library", hashIDs(t, l), nil)
	libraryDir(t, l, "/lib")
	a := hashed(t, l, "/lib", "a.png", 10, "m1", 0xF0)
	b := hashed(t, l, "/lib/sub", "b.png", 11, "", 0x0F) // a hash and no MD5
	scanOne(t, l, "/lib", "unread.png", 10, "")
	hashed(t, l, "/lib", "blank.png", 10, "", 0) // read, but nothing to compare
	gone(t, l, hashed(t, l, "/lib", "missing.png", 10, "m1", 0xF0))
	testkit.Must(t, l.MarkDeleted(ctx, []c.FileID{hashed(t, l, "/lib", "deleted.png", 10, "m1", 0xF0)}, t0))
	hashed(t, l, "/lib/skip", "x.png", 10, "m1", 0xF0)
	skip, err := l.DirByPath(ctx, p("/lib/skip"))
	testkit.Must(t, err)
	testkit.Must(t, l.SetExcluded(ctx, skip.ID, c.ExcludedBySetting))
	hashed(t, l, "/visited", "y.png", 10, "m1", 0xF0)

	testkit.Same(t, "the files searched", hashIDs(t, l), []c.FileID{a, b})
	got, err := l.DuplicateHashes(ctx)
	testkit.Must(t, err)
	if got[0] != (c.FileHash{ID: a, Size: 10, MD5: "m1", PHash: 0xF0}) || got[1].PHash != 0x0F {
		t.Errorf("the hashes: %+v", got)
	}
}

func answers(t *testing.T, l Store) map[c.DuplicatePair]c.DuplicateAnswer {
	t.Helper()
	got, err := l.DuplicateAnswers(ctx)
	testkit.Must(t, err)
	return got
}

// An answer is kept for every pair; a later one replaces it; it goes with
// the row of either file.
func testDuplicateAnswersArePerPair(t *testing.T, l Store) {
	a := scanOne(t, l, "/lib", "a.png", 10, "m1")
	b := scanOne(t, l, "/lib", "b.png", 10, "m1")
	cc := scanOne(t, l, "/lib", "c.png", 10, "m1")
	testkit.Must(t, l.AnswerDuplicates(ctx, 0, []c.FileID{cc, a, b}, c.AnswerKeepAll))
	testkit.Must(t, l.AnswerDuplicates(ctx, 0, []c.FileID{b, a}, c.AnswerNotSame))
	testkit.Must(t, l.AnswerDuplicates(ctx, 0, []c.FileID{a}, c.AnswerNotSame))
	want := map[c.DuplicatePair]c.DuplicateAnswer{
		{A: a, B: b}: c.AnswerNotSame, {A: a, B: cc}: c.AnswerKeepAll, {A: b, B: cc}: c.AnswerKeepAll,
	}
	if got := answers(t, l); !mapsEqual(got, want) {
		t.Errorf("answers %v, want %v", got, want)
	}
	if err := l.AnswerDuplicates(ctx, 0, []c.FileID{a, 9999}, c.AnswerKeepAll); !errors.Is(err, c.ErrNoRow) {
		t.Errorf("an unknown file: %v", err)
	}
	gone(t, l, cc)
	_, err := l.RemoveMissing(ctx, []c.FileID{cc})
	testkit.Must(t, err)
	want = map[c.DuplicatePair]c.DuplicateAnswer{{A: a, B: b}: c.AnswerNotSame}
	if got := answers(t, l); !mapsEqual(got, want) {
		t.Errorf("after a row went: %v, want %v", got, want)
	}
}

// What the owner stored on a removed copy ends on the copy kept; the
// removed row keeps none of it.
func testMergeDuplicateFoldsIntoTheKept(t *testing.T, l Store) {
	tags := makeTags(t, l, "hands", "blurry", "kept")
	removed := scanOne(t, l, "/lib", "copy.png", 10, "m1")
	stored := keep(t, l, removed, tags)
	testkit.Must(t, l.Ensure(ctx, []c.Job{{File: removed, Kind: c.JobThumbnail}}, false))
	kept := scanOne(t, l, "/lib", "a.png", 10, "m1")
	testkit.Must(t, l.SetNote(ctx, 0, kept, "the best one"))
	testkit.Must(t, l.SetState(ctx, 0, []c.FileID{kept}, tags[2], c.TagConfirmed))
	testkit.Must(t, l.MarkDeleted(ctx, []c.FileID{removed}, t0))

	testkit.Must(t, l.MergeDuplicate(ctx, 0, removed, kept))
	checkMergedInto(t, l, kept, stored, tags)
	checkEmptied(t, l, removed)
	if err := l.MergeDuplicate(ctx, 0, kept, kept); !errors.Is(err, c.ErrNoRow) {
		t.Errorf("onto itself: %v", err)
	}
	if err := l.MergeDuplicate(ctx, 0, 9999, kept); !errors.Is(err, c.ErrNoRow) {
		t.Errorf("an unknown file: %v", err)
	}
}

// checkMergedInto checks the copy kept has what both had.
func checkMergedInto(t *testing.T, l Store, kept c.FileID, stored userData, tags []c.TagID) {
	t.Helper()
	if f := fileOf(t, l, kept); f.Note != "the best one\n\nhands study" {
		t.Errorf("note %q", f.Note)
	}
	want := map[c.TagID]c.TagState{tags[0]: c.TagConfirmed, tags[1]: c.TagRejected, tags[2]: c.TagConfirmed}
	if got := states(t, l, kept); !mapsEqual(got, want) {
		t.Errorf("tags %v, want %v", got, want)
	}
	srcs, err := l.SourcesOf(ctx, kept)
	testkit.Must(t, err)
	if len(srcs) != 1 || srcs[0].ID != stored.source {
		t.Errorf("sources %v", srcs)
	}
	if o, ok, err := l.OriginOf(ctx, kept); err != nil || !ok || o.HostURL == "" {
		t.Errorf("origin %v %v %v", o, ok, err)
	}
	if ev, err := l.EvidenceFor(ctx, kept); err != nil || len(ev) != 1 {
		t.Errorf("evidence %v %v", ev, err)
	}
	if pins := pinPaths(t, l); len(pins) != 1 || pins[0] != pathOf(t, l, kept) {
		t.Errorf("the pin is at %v", pins)
	}
}

// checkEmptied checks the removed row stays, deleted, with nothing of the
// owner's and no jobs.
func checkEmptied(t *testing.T, l Store, removed c.FileID) {
	t.Helper()
	f := fileOf(t, l, removed)
	if f.Note != "" || f.DeletedAt.IsZero() {
		t.Errorf("the removed row: %+v", f)
	}
	if got := states(t, l, removed); len(got) != 0 {
		t.Errorf("the removed row's tags: %v", got)
	}
	if srcs, err := l.SourcesOf(ctx, removed); err != nil || len(srcs) != 0 {
		t.Errorf("the removed row's sources: %v %v", srcs, err)
	}
	if ev, err := l.EvidenceFor(ctx, removed); err != nil || len(ev) != 0 {
		t.Errorf("the removed row's evidence: %v %v", ev, err)
	}
	for _, j := range jobs(t, l) {
		if j.File == removed {
			t.Errorf("the removed row's job: %+v", j)
		}
	}
}

// Rows deleted before the cutoff go with everything stored for them, also
// when their folder went missing since; a row deleted later, a row on disk
// and a row only missing stay.
func testPurgeDeletedTakesOnlyOldDeletedRows(t *testing.T, l Store) {
	tags := makeTags(t, l, "hands")
	old := scanOne(t, l, "/lib", "old.png", 10, "m1")
	testkit.Must(t, l.SetState(ctx, 0, []c.FileID{old}, tags[0], c.TagConfirmed))
	testkit.Must(t, l.AnswerDuplicates(ctx, 0, []c.FileID{old, scanOne(t, l, "/lib", "twin.png", 10, "m1")}, c.AnswerKeepAll))
	recent := scanOne(t, l, "/lib", "recent.png", 10, "m1")
	lost := scanOne(t, l, "/lib", "lost.png", 10, "m1")
	onDisk := scanOne(t, l, "/lib", "here.png", 10, "m1")
	missing := scanOne(t, l, "/lib", "missing.png", 10, "m1")
	cutoff := t0.Add(24 * time.Hour)
	testkit.Must(t, l.MarkDeleted(ctx, []c.FileID{old, lost}, t0))
	testkit.Must(t, l.MarkDeleted(ctx, []c.FileID{recent}, cutoff.Add(time.Second)))
	gone(t, l, lost, missing)

	got, err := l.PurgeDeleted(ctx, cutoff)
	testkit.Must(t, err)
	testkit.Same(t, "purged", got, []c.FileID{old, lost})
	existing, err := l.ExistingFiles(ctx, []c.FileID{old, recent, lost, onDisk, missing})
	testkit.Must(t, err)
	testkit.Same(t, "rows left", existing, []c.FileID{recent, onDisk, missing})
	if n := answers(t, l); len(n) != 0 {
		t.Errorf("the purged row's answers: %v", n)
	}
	again, err := l.PurgeDeleted(ctx, cutoff)
	testkit.Must(t, err)
	testkit.Same(t, "a second purge", again, nil)
}

// One copy's answer is kept for its pairs with the others, not for theirs
// among themselves; the answer "" forgets it.
func testAnswerCopyAnswersOneFilesPairs(t *testing.T, l Store) {
	a := scanOne(t, l, "/lib", "a.png", 10, "m1")
	b := scanOne(t, l, "/lib", "b.png", 10, "m1")
	cc := scanOne(t, l, "/lib", "c.png", 10, "m1")
	testkit.Must(t, l.AnswerDuplicates(ctx, 0, []c.FileID{b, cc}, c.AnswerKeepAll))
	testkit.Must(t, l.AnswerCopy(ctx, 0, a, []c.FileID{b, cc, a}, c.AnswerNotSame))
	want := map[c.DuplicatePair]c.DuplicateAnswer{
		c.PairOf(a, b): c.AnswerNotSame, c.PairOf(a, cc): c.AnswerNotSame, c.PairOf(b, cc): c.AnswerKeepAll,
	}
	if got := answers(t, l); !mapsEqual(got, want) {
		t.Errorf("answers %v, want %v", got, want)
	}
	testkit.Must(t, l.AnswerCopy(ctx, 0, cc, []c.FileID{a, b}, ""))
	want = map[c.DuplicatePair]c.DuplicateAnswer{c.PairOf(a, b): c.AnswerNotSame}
	if got := answers(t, l); !mapsEqual(got, want) {
		t.Errorf("forgotten: %v, want %v", got, want)
	}
	if err := l.AnswerCopy(ctx, 0, a, []c.FileID{9999}, c.AnswerKeepAll); !errors.Is(err, c.ErrNoRow) {
		t.Errorf("an unknown file: %v", err)
	}
}
