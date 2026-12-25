package libtest

import (
	"errors"
	"reflect"
	"slices"
	"testing"
	"time"

	"reflib/internal/testkit"

	c "reflib/internal/contracts"
)

// The metadata files the app wrote (ADR 0061 §5): the record of each by
// what it describes, and
// the grid that leaves them out unless asked.

// writtenPictures lists two pictures and gives their IDs, by name.
func writtenPictures(t *testing.T, l Store) (x, y c.FileID) {
	testkit.Must(t, l.UpsertScan(ctx, p("/lib/a"), []c.ScanEntry{entry("x.png", 30, t0), entry("y.png", 31, t0.Add(time.Hour))}))
	dir, _ := l.EnsureDir(ctx, p("/lib/a"))
	ids := query(t, l, c.Query{Dirs: []c.DirID{dir.ID}, Order: oldestFirst})
	if len(ids) != 2 {
		t.Fatalf("pictures: %v", ids)
	}
	return ids[0], ids[1]
}

// testWrittenFilesAreKnownByWhatTheyDescribe: a record is the picture's
// (or the sequence's), whatever its path: a second record of one picture
// replaces the first, also at another path; it is read back by the
// picture and by the key of its path in any case; a record forgotten is
// gone.
func testWrittenFilesAreKnownByWhatTheyDescribe(t *testing.T, l Store) {
	x, y := writtenPictures(t, l)
	at := t0.Add(time.Hour)
	first := c.WrittenFile{Kind: c.WrittenSidecar, File: x, Path: p("/lib/a/x.png.reflib.json"), MD5: "aa", Size: 10, Modified: t0, WrittenAt: t0, Step: 3}
	other := c.WrittenFile{Kind: c.WrittenSidecar, File: y, Path: p("/lib/a/y.png.reflib.json"), MD5: "bb", Size: 12, Modified: t0, WrittenAt: t0}
	xmp := c.WrittenFile{Kind: c.WrittenXMP, File: x, Path: p("/lib/a/x.png.xmp"), MD5: "dd", Size: 9, Modified: t0, WrittenAt: t0}
	testkit.Must(t, l.RecordWritten(ctx, []c.WrittenFile{first, other, xmp}))
	again := first
	again.Path, again.MD5, again.Size, again.Modified, again.WrittenAt, again.Step = p("/lib/b/X.PNG.reflib.json"), "cc", 11, at, at, 4
	testkit.Must(t, l.RecordWritten(ctx, []c.WrittenFile{again}))

	got, err := l.WrittenOf(ctx, c.WrittenSidecar, []c.FileID{x, y, 999})
	testkit.Must(t, err)
	if len(got) != 2 {
		t.Fatalf("records: %+v, want 2", got)
	}
	if r := got[x]; r.Path != again.Path || r.MD5 != "cc" || r.Size != 11 || !r.Modified.Equal(at) || r.Step != 4 ||
		r.Kind != c.WrittenSidecar || r.File != x {
		t.Errorf("the record written again: %+v", r)
	}
	if r := got[y]; r.MD5 != "bb" || r.Step != 0 {
		t.Errorf("the other record: %+v", r)
	}
	if xs, _ := l.WrittenOf(ctx, c.WrittenXMP, []c.FileID{x, y}); len(xs) != 1 || xs[x].MD5 != "dd" {
		t.Errorf("the XMP records: %+v", xs)
	}
	byPath, err := l.WrittenFiles(ctx, []string{p("/lib/b/x.png.reflib.json"), first.Path})
	testkit.Must(t, err)
	if len(byPath) != 1 || byPath[c.PathKey(again.Path)].MD5 != "cc" {
		t.Errorf("by path: %+v", byPath)
	}
	testkit.Must(t, l.ForgetWritten(ctx, []string{again.Path}))
	if got, _ := l.WrittenOf(ctx, c.WrittenSidecar, []c.FileID{x, y}); len(got) != 1 {
		t.Errorf("after forgetting one: %+v", got)
	}
}

// testWhatAFileHeldIsKeptWithItsStep: two steps that wrote one file again
// each keep what it held before them, and whose it was; it goes with its step, and a step
// that is not there keeps nothing.
func testWhatAFileHeldIsKeptWithItsStep(t *testing.T, l Store) {
	path, other := p("/lib/a/x.png.reflib.json"), p("/lib/a/y.png.reflib.json")
	wrote := func(held map[string]c.HeldFile) c.StepID {
		step, err := l.NewStep(ctx, c.StepInfo{Action: "file.metadata"})
		testkit.Must(t, err)
		testkit.Must(t, l.AddPaths(ctx, step, []c.PathChange{{Kind: c.PathFile, Before: path, After: path}}))
		testkit.Must(t, l.KeepHeld(ctx, step, held))
		return step
	}
	one := map[string]c.HeldFile{path: {Data: []byte("one"), Theirs: true}, other: {Data: []byte{0xff, 0}}}
	two := map[string]c.HeldFile{path: {Data: []byte("two")}}
	first, second := wrote(one), wrote(two)
	for step, want := range map[c.StepID]map[string]c.HeldFile{first: one, second: two, 999: {}} {
		if got, err := l.HeldBefore(ctx, step); err != nil || !reflect.DeepEqual(got, want) {
			t.Errorf("step %d kept %+v, %v; want %+v", step, got, err, want)
		}
	}
	testkit.Must(t, l.KeepHeld(ctx, second, map[string]c.HeldFile{path: {Data: []byte("three"), Theirs: true}}))
	if got, _ := l.HeldBefore(ctx, second); string(got[path].Data) != "three" || !got[path].Theirs {
		t.Errorf("kept again: %+v", got)
	}
	if err := l.KeepHeld(ctx, 999, map[string]c.HeldFile{path: {Data: []byte("x")}}); !errors.Is(err, c.ErrNoRow) {
		t.Errorf("kept with no step: %v, want ErrNoRow", err)
	}
	testkit.Must(t, l.SetStepState(ctx, second, c.StepUndone))
	_, err := l.NewStep(ctx, c.StepInfo{Action: "file.metadata"}) // drops the undone one
	testkit.Must(t, err)
	if got, _ := l.HeldBefore(ctx, second); len(got) != 0 {
		t.Errorf("left after its step went: %+v", got)
	}
}

// testWrittenFilesFollowAMove: a record at a moved file, or below a moved
// folder, is found at the new path and still by its picture.
func testWrittenFilesFollowAMove(t *testing.T, l Store) {
	x, y := writtenPictures(t, l)
	testkit.Must(t, l.RecordWritten(ctx, []c.WrittenFile{
		{Kind: c.WrittenSidecar, File: x, Path: p("/lib/a/x.png.reflib.json"), MD5: "aa", WrittenAt: t0},
		{Kind: c.WrittenSidecar, File: y, Path: p("/lib/a/sub/y.png.reflib.json"), MD5: "bb", WrittenAt: t0},
		{Kind: c.WrittenSequence, Sequence: "uid-1", Path: p("/lib/a/sub/k.sequence.reflib.json"), MD5: "ee", WrittenAt: t0},
	}))
	testkit.Must(t, l.RepathWritten(ctx, p("/lib/a/X.png.reflib.json"), p("/lib/a/x (2).png.reflib.json")))
	testkit.Must(t, l.RepathWritten(ctx, p("/lib/a/sub"), p("/lib/c/moved")))
	got, err := l.WrittenFiles(ctx, []string{
		p("/lib/a/x (2).png.reflib.json"), p("/lib/c/moved/y.png.reflib.json"), p("/lib/c/moved/k.sequence.reflib.json"),
	})
	testkit.Must(t, err)
	if len(got) != 3 {
		t.Fatalf("after the moves: %+v", got)
	}
	if r, _ := l.WrittenOf(ctx, c.WrittenSidecar, []c.FileID{x}); r[x].Path != p("/lib/a/x (2).png.reflib.json") {
		t.Errorf("by picture after a rename: %+v", r)
	}
	seqs, err := l.WrittenSequencesOf(ctx, []string{"uid-1", "uid-2"})
	testkit.Must(t, err)
	if len(seqs) != 1 || seqs["uid-1"].Path != p("/lib/c/moved/k.sequence.reflib.json") || seqs["uid-1"].Kind != c.WrittenSequence {
		t.Errorf("the sequence's record: %+v", seqs)
	}
	if old, _ := l.WrittenFiles(ctx, []string{p("/lib/a/x.png.reflib.json"), p("/lib/a/sub/y.png.reflib.json")}); len(old) != 0 {
		t.Errorf("records left at the old paths: %+v", old)
	}
}

// testAppFilesAreLeftOutUnlessAsked: a query leaves out the app's own
// metadata files, in any case of their names, unless AppFiles; another
// JSON file stays.
func testAppFilesAreLeftOutUnlessAsked(t *testing.T, l Store) {
	testkit.Must(t, l.UpsertScan(ctx, p("/lib/a"), []c.ScanEntry{
		entry("a.png", 30, t0),
		{Name: "a.png.reflib.json", Kind: c.KindOther, Size: 2, CreatedAt: t0.Add(time.Hour), ModifiedAt: t0},
		{Name: "Knight.Sequence.REFLIB.json", Kind: c.KindOther, Size: 2, CreatedAt: t0.Add(2 * time.Hour), ModifiedAt: t0},
		{Name: "a.png.json", Kind: c.KindOther, Size: 2, CreatedAt: t0.Add(3 * time.Hour), ModifiedAt: t0},
	}))
	dir, _ := l.EnsureDir(ctx, p("/lib/a"))
	all := query(t, l, c.Query{Dirs: []c.DirID{dir.ID}, Order: oldestFirst, AppFiles: true})
	if len(all) != 4 {
		t.Fatalf("with AppFiles: %v, want 4 files", all)
	}
	got := query(t, l, c.Query{Dirs: []c.DirID{dir.ID}, Order: oldestFirst})
	if want := []c.FileID{all[0], all[3]}; !slices.Equal(got, want) {
		t.Errorf("without AppFiles: %v, want %v", got, want)
	}
}
