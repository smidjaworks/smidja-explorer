package libtest

import (
	"errors"
	"testing"
	"time"

	"reflib/internal/testkit"

	c "reflib/internal/contracts"
)

// fileIDs are the IDs of the files, in their order.
func fileIDs(files []c.File) []c.FileID {
	out := []c.FileID{}
	for _, f := range files {
		out = append(out, f.ID)
	}
	return out
}

// unhashedIDs lists the library's files Go is to hash, skipping what the
// probe reads.
func unhashedIDs(t *testing.T, l Store) []c.FileID {
	t.Helper()
	files, err := l.Unhashed(ctx, []string{"png"}, 0, c.HashCursor{}, -1)
	testkit.Must(t, err)
	return fileIDs(files)
}

// twinIDs lists the new files Go is to hash first.
func twinIDs(t *testing.T, l Store, skip ...string) []c.FileID {
	t.Helper()
	files, err := l.UnhashedTwins(ctx, skip)
	testkit.Must(t, err)
	return fileIDs(files)
}

// Go hashes the library's files the probe does not read, smallest first,
// and a new file elsewhere only when a missing file has its size: one of
// the twins, hashed before them.
func testUnhashedListsWhatGoReads(t *testing.T, l Store) {
	libraryDir(t, l, "/lib")
	video := scanOne(t, l, "/lib", "v.mp4", 300, "")
	psd := scanOne(t, l, "/lib/sub", "p.psd", 200, "")
	scanOne(t, l, "/lib", "a.png", 100, "")    // the probe reads it
	scanOne(t, l, "/lib", "done.mp4", 50, "m") // has its MD5
	gone(t, l, scanOne(t, l, "/lib", "lost.mp4", 60, ""))
	testkit.Must(t, l.MarkDeleted(ctx, []c.FileID{scanOne(t, l, "/lib", "bin.mp4", 70, "")}, t0))
	away := scanOne(t, l, "/visited", "x.mp4", 7, "")
	testkit.Must(t, l.UpsertScan(ctx, p("/lib"), []c.ScanEntry{ // the metadata files beside the pictures (ADR 0061 §5, D29): never hashed
		entry("v.mp4.reflib.json", 80, t0), entry("V.MP4.XMP", 90, t0), entry("knight.sequence.reflib.json", 85, t0),
	}))
	testkit.Same(t, "the library's", unhashedIDs(t, l), []c.FileID{psd, video})
	testkit.Same(t, "no twins", twinIDs(t, l, "png"), []c.FileID{})

	deleted := scanOne(t, l, "/lib", "old.png", 7, "m7")
	testkit.Must(t, l.MarkDeleted(ctx, []c.FileID{deleted}, t0))
	gone(t, l, deleted)
	testkit.Same(t, "a deleted twin", twinIDs(t, l, "png"), []c.FileID{})
	gone(t, l, scanOne(t, l, "/lib", "was.png", 7, "m7"))
	testkit.Must(t, l.UpsertScan(ctx, p("/visited"), []c.ScanEntry{entry("x.mp4.xmp", 7, t0)})) // fresh, of the size: still no twin
	testkit.Same(t, "a new file with a missing twin's size", twinIDs(t, l, "png"), []c.FileID{away})
	testkit.Same(t, "the library's beside it", unhashedIDs(t, l), []c.FileID{psd, video})
	claim(t, l, away)
	testkit.Same(t, "a claim before its MD5 leaves it new", twinIDs(t, l, "png"), []c.FileID{away})
}

// A library file over the size limit is left to the twins, listed once it
// is new with a missing file's size; one at the limit is listed as any
// other.
func testUnhashedKeepsTheSizeLimit(t *testing.T, l Store) {
	libraryDir(t, l, "/lib")
	at := scanOne(t, l, "/lib", "at.mp4", 200, "")
	over := scanOne(t, l, "/lib", "over.mp4", 201, "")
	limited := func() []c.FileID {
		files, err := l.Unhashed(ctx, nil, 200, c.HashCursor{}, -1)
		testkit.Must(t, err)
		return fileIDs(files)
	}
	testkit.Same(t, "under the limit", limited(), []c.FileID{at})
	gone(t, l, scanOne(t, l, "/lib/old", "was.mp4", 201, "m1"))
	testkit.Same(t, "with a missing twin", limited(), []c.FileID{at})
	testkit.Same(t, "the twin", twinIDs(t, l), []c.FileID{over})
}

// A sweep goes on from its cursor a page at a time, by size and then by
// ID, and a file found behind the cursor waits for the next sweep.
func testUnhashedPagesFromTheCursor(t *testing.T, l Store) {
	libraryDir(t, l, "/lib")
	b := scanOne(t, l, "/lib", "b.mp4", 20, "")
	a := scanOne(t, l, "/lib", "a.mp4", 10, "")
	c2 := scanOne(t, l, "/lib", "c.mp4", 20, "")
	d := scanOne(t, l, "/lib", "d.mp4", 30, "")
	page := func(after c.HashCursor) []c.File {
		files, err := l.Unhashed(ctx, nil, 0, after, 2)
		testkit.Must(t, err)
		return files
	}
	first := page(c.HashCursor{})
	testkit.Same(t, "the first page", fileIDs(first), []c.FileID{a, b})
	behind := scanOne(t, l, "/lib", "e.mp4", 5, "")
	second := page(first[1].HashAfter())
	testkit.Same(t, "the next page", fileIDs(second), []c.FileID{c2, d})
	testkit.Same(t, "past the end", fileIDs(page(second[1].HashAfter())), []c.FileID{})
	testkit.Same(t, "the next sweep", fileIDs(page(c.HashCursor{})), []c.FileID{behind, a})
}

// CountUnhashed counts what Unhashed lists from the first: the limit and
// the skipped kinds heeded, the twins outside the library and the hashed
// files left out.
func testCountUnhashedCountsTheSweep(t *testing.T, l Store) {
	libraryDir(t, l, "/lib")
	count := func() int {
		n, err := l.CountUnhashed(ctx, []string{"png"}, 200)
		testkit.Must(t, err)
		return n
	}
	if n := count(); n != 0 {
		t.Errorf("an empty library: %d", n)
	}
	scanOne(t, l, "/lib", "a.mp4", 100, "")
	scanOne(t, l, "/lib/sub", "b.psd", 200, "")
	scanOne(t, l, "/lib", "over.mp4", 201, "")
	scanOne(t, l, "/lib", "p.png", 50, "")
	scanOne(t, l, "/lib", "done.mp4", 50, "m")
	scanOne(t, l, "/visited", "x.mp4", 10, "")
	gone(t, l, scanOne(t, l, "/lib", "lost.mp4", 60, ""))
	if n := count(); n != 2 {
		t.Errorf("counted %d, want 2", n)
	}
	files, err := l.Unhashed(ctx, []string{"png"}, 200, c.HashCursor{}, -1)
	testkit.Must(t, err)
	if len(files) != count() {
		t.Errorf("listed %d, counted %d", len(files), count())
	}
}

// SetMD5 stores the MD5 once, only under the listing it was read with, and
// the file then counts among the duplicates.
func testSetMD5StoresUnderTheListing(t *testing.T, l Store) {
	libraryDir(t, l, "/lib")
	id := scanOne(t, l, "/lib", "v.mp4", 300, "")
	f := fileOf(t, l, id)
	stale := f
	stale.ModifiedAt = f.ModifiedAt.Add(time.Second)
	if ok, err := l.SetMD5(ctx, stale, "m1"); ok || err != nil {
		t.Errorf("under another listing: %v %v", ok, err)
	}
	if ok, err := l.SetMD5(ctx, f, "m1"); !ok || err != nil {
		t.Errorf("stored: %v %v", ok, err)
	}
	if ok, err := l.SetMD5(ctx, f, "m2"); ok || err != nil {
		t.Errorf("a second time: %v %v", ok, err)
	}
	got := fileOf(t, l, id)
	if got.MD5 != "m1" || got.Probed {
		t.Errorf("the row: MD5 %q, probed %v", got.MD5, got.Probed)
	}
	testkit.Same(t, "the duplicates' files", hashIDs(t, l), []c.FileID{id})
	if _, err := l.SetMD5(ctx, c.File{ID: 9999}, "m1"); !errors.Is(err, c.ErrNoRow) {
		t.Errorf("an unknown file: %v", err)
	}
}

// A row deleted in the app is never taken by a new file, even once its
// folder went missing too.
func testDeletedRowsAreNotTaken(t *testing.T, l Store) {
	deleted := scanOne(t, l, "/lib/old", "a.png", 10, "m1")
	testkit.Must(t, l.MarkDeleted(ctx, []c.FileID{deleted}, t0))
	d, err := l.DirByPath(ctx, p("/lib/old"))
	testkit.Must(t, err)
	testkit.Must(t, l.MarkDirsMissing(ctx, []c.DirID{d.ID}))
	moved := scanOne(t, l, "/lib/new", "a.png", 10, "m1")
	testkit.Same(t, "the twins", claim(t, l, moved), nil)
	if err := l.AttachFile(ctx, moved, deleted); !errors.Is(err, c.ErrNotMissing) {
		t.Errorf("an attach onto a deleted row: %v", err)
	}
	testkit.Must(t, l.AddIdentityChoice(ctx, moved, []c.FileID{deleted}))
	checkChoices(t, l, []c.IdentityChoice{})
}
