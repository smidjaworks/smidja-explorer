package libtest

import (
	"path/filepath"
	"reflect"
	"testing"
	"time"

	c "reflib/internal/contracts"
)

// The export's reads and the import's writes (ADR 0046 §4, §5).

var exchangeTests = map[string]func(*testing.T, Store){
	"ExportListsTheFilesWithTheOwnersWork": testExportListsTheFilesWithTheOwnersWork,
	"ExportReadsEverythingOfAFile":         testExportReadsEverythingOfAFile,
	"FilesAreFoundByContentAndByPath":      testFilesAreFoundByContentAndByPath,
	"HashCountsBelowFolders":               testHashCountsBelowFolders,
	"ImportNeverOverrides":                 testImportNeverOverrides,
	"ImportIsOneStepOfManyChunks":          testImportIsOneStepOfManyChunks,
}

// stateOfTag is a file's state of one tag; "" when it has no row.
func stateOfTag(t *testing.T, l Store, file c.FileID, tag c.TagID) c.TagState {
	t.Helper()
	got, err := l.Assignments(ctx, file)
	must(t, err)
	for _, a := range got {
		if a.Tag == tag {
			return a.State
		}
	}
	return ""
}

func testExportListsTheFilesWithTheOwnersWork(t *testing.T, l Store) {
	libraryDir(t, l, "D:/Refs")
	noted := scanOne(t, l, "D:/Refs", "noted.jpg", 10, "")
	tagged := scanOne(t, l, "D:/Refs", "tagged.jpg", 11, "")
	suggested := scanOne(t, l, "D:/Refs", "suggested.jpg", 12, "")
	kept := scanOne(t, l, "D:/Refs", "kept.jpg", 13, "")
	deleted := scanOne(t, l, "D:/Refs", "deleted.jpg", 14, "")
	scanOne(t, l, "D:/Refs", "plain.jpg", 15, "")
	tags := makeTags(t, l, "coat", "hand")
	must(t, l.SetNote(ctx, 0, noted, "folds"))
	must(t, l.SetState(ctx, 0, []c.FileID{tagged}, tags[0], c.TagRejected))
	must(t, l.ReplaceSuggestions(ctx, suggested, c.MergeResult{Assignments: []c.TagAssignment{{Tag: tags[1], Confidence: 0.5}}}))
	col := newCollection(t, l, "Armor")
	_, err := l.AddToCollection(ctx, 0, col.ID, []c.FileID{kept})
	must(t, err)
	must(t, l.SetNote(ctx, 0, deleted, "gone"))
	must(t, l.MarkDeleted(ctx, []c.FileID{deleted}, t0))

	all, err := l.ExportIDs(ctx, 0)
	must(t, err)
	same(t, "exported", all, []c.FileID{noted, tagged, kept})
	in, err := l.ExportIDs(ctx, col.ID)
	must(t, err)
	same(t, "exported of the collection", in, []c.FileID{kept})
}

func testExportReadsEverythingOfAFile(t *testing.T, l Store) {
	libraryDir(t, l, "D:/Refs")
	id := scanOne(t, l, "D:/Refs/Coats", "coat.jpg", 1884210, "9b2fc41e")
	tags := makeTags(t, l, "coat", "hand", "sleeve")
	must(t, l.SetNote(ctx, 0, id, "Fold direction"))
	must(t, l.SetTurn(ctx, id, 1))
	must(t, l.SetState(ctx, 0, []c.FileID{id}, tags[0], c.TagConfirmed))
	must(t, l.SetState(ctx, 0, []c.FileID{id}, tags[2], c.TagRejected))
	must(t, l.ReplaceSuggestions(ctx, id, c.MergeResult{Assignments: []c.TagAssignment{{Tag: tags[1], Confidence: 0.5}}}))
	batch, err := l.CreateBatch(ctx, c.Batch{Site: "pixiv.net", StartedAt: t0}, []c.FileID{id})
	must(t, err)
	src, err := l.PutSource(ctx, c.Source{Site: "pixiv.net", PostURL: "https://pixiv.net/1", Author: "A", Hashtags: []string{"coat"}})
	must(t, err)
	must(t, l.LinkSource(ctx, id, src))
	must(t, l.SetOrigin(ctx, id, c.Origin{Zone: 3, HostURL: "https://i.pximg.net/1.jpg"}))

	got, err := l.ExportFiles(ctx, []c.FileID{id, 999})
	must(t, err)
	if len(got) != 1 {
		t.Fatalf("read %d files, want 1", len(got))
	}
	f := got[0]
	if f.ID != id || f.Path != filepath.Join(p("D:/Refs/Coats"), "coat.jpg") || f.Size != 1884210 || f.MD5 != "9b2fc41e" ||
		f.Note != "Fold direction" || f.Turn != 1 || f.Batch != batch || !f.Created.Equal(t0) {
		t.Errorf("file: %+v", f)
	}
	want := []c.FileTag{{Tag: tags[0], State: c.TagConfirmed}, {Tag: tags[2], State: c.TagRejected}}
	if !reflect.DeepEqual(f.Tags, want) {
		t.Errorf("tags %+v, want %+v", f.Tags, want)
	}
	if len(f.Sources) != 1 || f.Sources[0].PostURL != "https://pixiv.net/1" || f.Sources[0].Author != "A" {
		t.Errorf("sources %+v", f.Sources)
	}
	if f.Origin == nil || f.Origin.HostURL != "https://i.pximg.net/1.jpg" {
		t.Errorf("origin %+v", f.Origin)
	}
}

func testFilesAreFoundByContentAndByPath(t *testing.T, l Store) {
	libraryDir(t, l, "E:/Refs")
	a := scanOne(t, l, "E:/Refs", "a.jpg", 100, "aaaa")
	b := scanOne(t, l, "E:/Refs/Old", "a.jpg", 100, "aaaa")
	other := scanOne(t, l, "E:/Refs", "b.jpg", 200, "aaaa") // same MD5, other size: not the same content
	away := scanOne(t, l, "E:/Refs", "c.jpg", 300, "cccc")
	gone(t, l, away)

	got, err := l.FilesByContent(ctx, []c.ContentKey{{Size: 100, MD5: "aaaa"}, {Size: 300, MD5: "cccc"}})
	must(t, err)
	if ids := atIDs(got); !reflect.DeepEqual(ids, []c.FileID{a, b}) {
		t.Errorf("by content %v, want %v", ids, []c.FileID{a, b})
	}
	if got[0].Path != filepath.Join(p("E:/Refs"), "a.jpg") || got[0].MD5 != "aaaa" || got[0].Size != 100 {
		t.Errorf("first %+v", got[0])
	}
	at, err := l.FilesAt(ctx, []string{p("e:/refs/B.JPG"), p("E:/Refs/c.jpg"), p("E:/Refs/none.jpg")})
	must(t, err)
	if ids := atIDs(at); !reflect.DeepEqual(ids, []c.FileID{other}) {
		t.Errorf("at the paths %v, want %v", ids, []c.FileID{other})
	}
}

func atIDs(files []c.FileAt) []c.FileID {
	out := []c.FileID{}
	for _, f := range files {
		out = append(out, f.ID)
	}
	return out
}

func testHashCountsBelowFolders(t *testing.T, l Store) {
	root := libraryDir(t, l, "E:/Refs")
	scanOne(t, l, "E:/Refs", "a.jpg", 10, "aaaa")
	scanOne(t, l, "E:/Refs/Deep", "b.jpg", 10, "")
	scanOne(t, l, "E:/Refs/Deep", "big.mp4", 5000, "")
	scanOne(t, l, "E:/Other", "c.jpg", 10, "")
	n, err := l.HashCounts(ctx, []c.DirID{root.ID}, 1000)
	must(t, err)
	if n != (c.HashCount{Files: 3, Hashed: 2}) {
		t.Errorf("counts %+v, want 3 files, 2 read", n)
	}
	n, err = l.HashCounts(ctx, []c.DirID{root.ID}, 0)
	must(t, err)
	if n != (c.HashCount{Files: 3, Hashed: 1}) {
		t.Errorf("counts with no limit %+v, want 3 files, 1 read", n)
	}
}

func testImportNeverOverrides(t *testing.T, l Store) {
	libraryDir(t, l, "E:/Refs")
	here := scanOne(t, l, "E:/Refs", "a.jpg", 10, "aaaa")
	empty := scanOne(t, l, "E:/Refs", "b.jpg", 10, "bbbb")
	tags := makeTags(t, l, "coat", "hand", "sleeve")
	must(t, l.SetNote(ctx, 0, here, "mine"))
	must(t, l.SetTurn(ctx, here, 2))
	must(t, l.SetState(ctx, 0, []c.FileID{here}, tags[0], c.TagConfirmed))
	must(t, l.SetState(ctx, 0, []c.FileID{here}, tags[1], c.TagRejected))
	must(t, l.ReplaceSuggestions(ctx, empty, c.MergeResult{Assignments: []c.TagAssignment{{Tag: tags[2], Confidence: 0.5}}}))
	mine, err := l.CreateBatch(ctx, c.Batch{Site: "x.com", StartedAt: t0}, []c.FileID{here})
	must(t, err)
	theirs, err := l.CreateBatch(ctx, c.Batch{Site: "pixiv.net", StartedAt: t0.Add(time.Hour)}, nil)
	must(t, err)
	must(t, l.SetOrigin(ctx, here, c.Origin{HostURL: "mine"}))

	src := c.Source{Site: "pixiv.net", PostURL: "https://pixiv.net/1"}
	theirTags := []c.FileTag{{Tag: tags[0], State: c.TagRejected}, {Tag: tags[1], State: c.TagConfirmed}, {Tag: tags[2], State: c.TagConfirmed}, {Tag: 999, State: c.TagConfirmed}}
	n, err := l.ImportFiles(ctx, 0, []c.ImportFile{
		{File: here, Note: "theirs", Turn: 1, Tags: theirTags, Batch: theirs, Origin: &c.Origin{HostURL: "theirs"}, Sources: []c.Source{src}},
		{File: empty, Note: "theirs", Turn: 3, Tags: theirTags, Batch: theirs, Origin: &c.Origin{HostURL: "theirs"}, Sources: []c.Source{src}},
		{File: 999, Note: "nobody"},
	})
	must(t, err)
	if n != (c.ImportCounts{Files: 2, NotesKept: 1}) {
		t.Errorf("counts %+v, want 2 files, 1 note kept", n)
	}
	checkKeptHere(t, l, here, tags, mine)
	checkTakenThere(t, l, empty, tags, theirs)
	due := mergeDueFiles(t, l)
	if !containsAll(due, here, empty) {
		t.Errorf("due for the merge %v, want %d and %d", due, here, empty)
	}
}

func containsAll(xs []c.FileID, want ...c.FileID) bool {
	set := map[c.FileID]bool{}
	for _, x := range xs {
		set[x] = true
	}
	for _, w := range want {
		if !set[w] {
			return false
		}
	}
	return true
}

// checkKeptHere: a file with the owner's own work keeps all of it.
func checkKeptHere(t *testing.T, l Store, id c.FileID, tags []c.TagID, batch c.BatchID) {
	t.Helper()
	f := fileOf(t, l, id)
	if f.Note != "mine" || f.Turn != 2 {
		t.Errorf("note %q, turn %d: want mine, 2", f.Note, f.Turn)
	}
	if s0, s1 := stateOfTag(t, l, id, tags[0]), stateOfTag(t, l, id, tags[1]); s0 != c.TagConfirmed || s1 != c.TagRejected {
		t.Errorf("states %s, %s: want confirmed, rejected", s0, s1)
	}
	if s := stateOfTag(t, l, id, tags[2]); s != c.TagConfirmed {
		t.Errorf("a tag it did not have: %q, want confirmed", s)
	}
	exp, err := l.ExportFiles(ctx, []c.FileID{id})
	must(t, err)
	if exp[0].Batch != batch || exp[0].Origin == nil || exp[0].Origin.HostURL != "mine" || len(exp[0].Sources) != 1 {
		t.Errorf("batch %d, origin %+v, sources %+v: want its own batch and origin, and the source", exp[0].Batch, exp[0].Origin, exp[0].Sources)
	}
}

// checkTakenThere: a file with nothing of the owner's takes the export's.
func checkTakenThere(t *testing.T, l Store, id c.FileID, tags []c.TagID, batch c.BatchID) {
	t.Helper()
	f := fileOf(t, l, id)
	if f.Note != "theirs" || f.Turn != 3 {
		t.Errorf("note %q, turn %d: want theirs, 3", f.Note, f.Turn)
	}
	want := []c.TagState{c.TagRejected, c.TagConfirmed, c.TagConfirmed}
	for i, tag := range tags {
		if s := stateOfTag(t, l, id, tag); s != want[i] {
			t.Errorf("tag %d: %q, want %q", i, s, want[i])
		}
	}
	exp, err := l.ExportFiles(ctx, []c.FileID{id})
	must(t, err)
	if exp[0].Batch != batch || exp[0].Origin == nil || exp[0].Origin.HostURL != "theirs" || len(exp[0].Sources) != 1 {
		t.Errorf("batch %d, origin %+v, sources %+v: want the export's", exp[0].Batch, exp[0].Origin, exp[0].Sources)
	}
	batches, err := l.Batches(ctx)
	must(t, err)
	for _, b := range batches {
		if b.ID == batch && b.FileCount != 1 {
			t.Errorf("the batch counts %d files, want 1", b.FileCount)
		}
	}
}

// An import written in several chunks is one step: undone whole, and done
// again.
func testImportIsOneStepOfManyChunks(t *testing.T, l Store) {
	libraryDir(t, l, "E:/Refs")
	a := scanOne(t, l, "E:/Refs", "a.jpg", 10, "aaaa")
	b := scanOne(t, l, "E:/Refs", "b.jpg", 10, "bbbb")
	tags := makeTags(t, l, "coat")
	files := []c.FileID{a, b}
	roundTrip(t, l, files, "import", func(step c.StepID) error {
		for _, f := range files {
			if _, err := l.ImportFiles(ctx, step, []c.ImportFile{
				{File: f, Note: "theirs", Tags: []c.FileTag{{Tag: tags[0], State: c.TagConfirmed}}},
			}); err != nil {
				return err
			}
		}
		return nil
	})
}
