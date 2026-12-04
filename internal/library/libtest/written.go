package libtest

import (
	"slices"
	"testing"
	"time"

	c "reflib/internal/contracts"
)

// The metadata files the app wrote (ADR 0061 §5): the record of each, and
// the grid that leaves them out unless asked.

// testWrittenFilesAreRecordedByPath: a record is read back by the key of
// its path whatever its case, a second record of a path replaces the first
// with what it held before, and a record forgotten is gone.
func testWrittenFilesAreRecordedByPath(t *testing.T, l Store) {
	at := t0.Add(time.Hour)
	first := c.WrittenFile{Path: p("/lib/a/x.png.reflib.json"), MD5: "aa", Size: 10, Modified: t0, WrittenAt: t0, Step: 3}
	other := c.WrittenFile{Path: p("/lib/a/y.png.reflib.json"), MD5: "bb", Size: 12, Modified: t0, WrittenAt: t0}
	must(t, l.RecordWritten(ctx, []c.WrittenFile{first, other}))
	again := first
	again.Path, again.MD5, again.Size, again.Modified, again.WrittenAt, again.Step = p("/lib/a/X.PNG.reflib.json"), "cc", 11, at, at, 4
	again.Before = []byte(`{"old":true}`)
	must(t, l.RecordWritten(ctx, []c.WrittenFile{again}))

	got, err := l.WrittenFiles(ctx, []string{first.Path, other.Path, p("/lib/a/none.json")})
	must(t, err)
	if len(got) != 2 {
		t.Fatalf("records: %+v, want 2", got)
	}
	x := got[c.PathKey(first.Path)]
	if x.Path != again.Path || x.MD5 != "cc" || x.Size != 11 || !x.Modified.Equal(at) || x.Step != 4 ||
		string(x.Before) != `{"old":true}` {
		t.Errorf("the record written again: %+v", x)
	}
	if y := got[c.PathKey(other.Path)]; y.MD5 != "bb" || y.Before != nil || y.Step != 0 {
		t.Errorf("the other record: %+v", y)
	}
	must(t, l.ForgetWritten(ctx, []string{again.Path}))
	if got, _ := l.WrittenFiles(ctx, []string{first.Path, other.Path}); len(got) != 1 {
		t.Errorf("after forgetting one: %+v", got)
	}
}

// testAppFilesAreLeftOutUnlessAsked: a query leaves out the app's own
// metadata files, in any case of their names, unless AppFiles; another
// JSON file stays.
func testAppFilesAreLeftOutUnlessAsked(t *testing.T, l Store) {
	must(t, l.UpsertScan(ctx, p("/lib/a"), []c.ScanEntry{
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
