package libtest

import (
	"errors"
	"testing"
	"time"

	c "reflib/internal/contracts"
)

// unhashedIDs lists what Go is to hash, skipping what the probe reads.
func unhashedIDs(t *testing.T, l Store) []c.FileID {
	t.Helper()
	files, err := l.Unhashed(ctx, []string{"png"}, 0)
	must(t, err)
	out := []c.FileID{}
	for _, f := range files {
		out = append(out, f.ID)
	}
	return out
}

// Go hashes the library's files the probe does not read, smallest first,
// and a new file elsewhere only when a missing file has its size; the new
// ones with such a size come first.
func testUnhashedListsWhatGoReads(t *testing.T, l Store) {
	libraryDir(t, l, "/lib")
	video := scanOne(t, l, "/lib", "v.mp4", 300, "")
	psd := scanOne(t, l, "/lib/sub", "p.psd", 200, "")
	scanOne(t, l, "/lib", "a.png", 100, "")    // the probe reads it
	scanOne(t, l, "/lib", "done.mp4", 50, "m") // has its MD5
	gone(t, l, scanOne(t, l, "/lib", "lost.mp4", 60, ""))
	must(t, l.MarkDeleted(ctx, []c.FileID{scanOne(t, l, "/lib", "bin.mp4", 70, "")}, t0))
	away := scanOne(t, l, "/visited", "x.mp4", 7, "")
	same(t, "the library's", unhashedIDs(t, l), []c.FileID{psd, video})

	deleted := scanOne(t, l, "/lib", "old.png", 7, "m7")
	must(t, l.MarkDeleted(ctx, []c.FileID{deleted}, t0))
	gone(t, l, deleted)
	same(t, "a deleted twin", unhashedIDs(t, l), []c.FileID{psd, video})
	gone(t, l, scanOne(t, l, "/lib", "was.png", 7, "m7"))
	same(t, "a new file with a missing twin's size", unhashedIDs(t, l), []c.FileID{away, psd, video})
	claim(t, l, away)
	same(t, "a claim before its MD5 leaves it new", unhashedIDs(t, l), []c.FileID{away, psd, video})
}

// A library file over the size limit is listed only once it is new with a
// missing file's size; one at the limit is listed as any other.
func testUnhashedKeepsTheSizeLimit(t *testing.T, l Store) {
	libraryDir(t, l, "/lib")
	at := scanOne(t, l, "/lib", "at.mp4", 200, "")
	over := scanOne(t, l, "/lib", "over.mp4", 201, "")
	limited := func() []c.FileID {
		files, err := l.Unhashed(ctx, nil, 200)
		must(t, err)
		out := []c.FileID{}
		for _, f := range files {
			out = append(out, f.ID)
		}
		return out
	}
	same(t, "under the limit", limited(), []c.FileID{at})
	gone(t, l, scanOne(t, l, "/lib/old", "was.mp4", 201, "m1"))
	same(t, "with a missing twin", limited(), []c.FileID{over, at})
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
	same(t, "the duplicates' files", hashIDs(t, l), []c.FileID{id})
	if _, err := l.SetMD5(ctx, c.File{ID: 9999}, "m1"); !errors.Is(err, c.ErrNoRow) {
		t.Errorf("an unknown file: %v", err)
	}
}

// A row deleted in the app is never taken by a new file, even once its
// folder went missing too.
func testDeletedRowsAreNotTaken(t *testing.T, l Store) {
	deleted := scanOne(t, l, "/lib/old", "a.png", 10, "m1")
	must(t, l.MarkDeleted(ctx, []c.FileID{deleted}, t0))
	d, err := l.DirByPath(ctx, p("/lib/old"))
	must(t, err)
	must(t, l.MarkDirsMissing(ctx, []c.DirID{d.ID}))
	moved := scanOne(t, l, "/lib/new", "a.png", 10, "m1")
	same(t, "the twins", claim(t, l, moved), nil)
	if err := l.AttachFile(ctx, moved, deleted); !errors.Is(err, c.ErrNotMissing) {
		t.Errorf("an attach onto a deleted row: %v", err)
	}
	must(t, l.AddIdentityChoice(ctx, moved, []c.FileID{deleted}))
	checkChoices(t, l, []c.IdentityChoice{})
}
