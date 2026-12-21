package libtest

import (
	"path/filepath"
	"reflect"
	"testing"
	"time"

	"reflib/internal/testkit"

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
	"OwnDescriptionsGoOutAndComeIn":        testOwnDescriptionsGoOutAndComeIn,
	"AnAnswerAboutAFaceIsNotExported":      testAnAnswerAboutAFaceIsNotExported,
	"ImportKeepsAStoredPost":               testImportKeepsAStoredPost,
}

// stateOfTag is a file's state of one tag; "" when it has no row.
func stateOfTag(t *testing.T, l Store, file c.FileID, tag c.TagID) c.TagState {
	t.Helper()
	got, err := l.Assignments(ctx, file)
	testkit.Must(t, err)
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
	testkit.Must(t, l.SetNote(ctx, 0, noted, "folds"))
	testkit.Must(t, l.SetState(ctx, 0, []c.FileID{tagged}, tags[0], c.TagRejected))
	testkit.Must(t, saveMerge(l, suggested, c.MergeResult{Assignments: []c.TagAssignment{{Tag: tags[1], Confidence: 0.5}}}))
	col := newCollection(t, l, "Armor")
	_, err := l.AddToCollection(ctx, 0, col.ID, []c.FileID{kept})
	testkit.Must(t, err)
	testkit.Must(t, l.SetNote(ctx, 0, deleted, "gone"))
	testkit.Must(t, l.MarkDeleted(ctx, []c.FileID{deleted}, t0))
	answers := ownersAnswers(t, l, tags[0])

	all, err := l.ExportIDs(ctx, 0)
	testkit.Must(t, err)
	testkit.Same(t, "exported", all, append([]c.FileID{noted, tagged, kept}, answers...))
	in, err := l.ExportIDs(ctx, col.ID)
	testkit.Must(t, err)
	testkit.Same(t, "exported of the collection", in, []c.FileID{kept})
}

// ownersAnswers gives new files the owner's answers that make a file
// exported: a pair said not to be a sequence, and a tag's picture cut
// from one.
func ownersAnswers(t *testing.T, l Store, tag c.TagID) []c.FileID {
	t.Helper()
	var files []c.FileID
	for i, name := range []string{"notseq1.jpg", "notseq2.jpg", "cut.jpg"} {
		files = append(files, scanOne(t, l, "D:/Refs", name, int64(20+i), ""))
	}
	testkit.Must(t, l.AddSequenceNots(ctx, 0, []c.DuplicatePair{{A: files[0], B: files[1]}}))
	testkit.Must(t, l.SetTagPicture(ctx, 0, cutFrom(tag, files[2], "webp")))
	return files
}

func testExportReadsEverythingOfAFile(t *testing.T, l Store) {
	libraryDir(t, l, "D:/Refs")
	id := scanOne(t, l, "D:/Refs/Coats", "coat.jpg", 1884210, "9b2fc41e")
	tags := makeTags(t, l, "coat", "hand", "sleeve")
	testkit.Must(t, l.SetNote(ctx, 0, id, "Fold direction"))
	testkit.Must(t, l.SetTurn(ctx, id, 1))
	testkit.Must(t, l.SetState(ctx, 0, []c.FileID{id}, tags[0], c.TagConfirmed))
	testkit.Must(t, l.SetState(ctx, 0, []c.FileID{id}, tags[2], c.TagRejected))
	testkit.Must(t, saveMerge(l, id, c.MergeResult{Assignments: []c.TagAssignment{{Tag: tags[1], Confidence: 0.5}}}))
	batch, err := l.CreateBatch(ctx, c.Batch{Site: "pixiv.net", StartedAt: t0}, []c.FileID{id})
	testkit.Must(t, err)
	src, err := l.PutSource(ctx, c.Source{Site: "pixiv.net", PostURL: "https://pixiv.net/1", Author: "A", Hashtags: []string{"coat"}})
	testkit.Must(t, err)
	testkit.Must(t, setOrigin(l, id, c.Origin{Zone: 3, HostURL: "https://i.pximg.net/1.jpg"}))
	testkit.Must(t, l.LinkSource(ctx, id, src))

	got, err := l.ExportFiles(ctx, []c.FileID{id, 999})
	testkit.Must(t, err)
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
	testkit.Must(t, err)
	if ids := atIDs(got); !reflect.DeepEqual(ids, []c.FileID{a, b}) {
		t.Errorf("by content %v, want %v", ids, []c.FileID{a, b})
	}
	if got[0].Path != filepath.Join(p("E:/Refs"), "a.jpg") || got[0].MD5 != "aaaa" || got[0].Size != 100 {
		t.Errorf("first %+v", got[0])
	}
	at, err := l.FilesAt(ctx, []string{p("e:/refs/B.JPG"), p("E:/Refs/c.jpg"), p("E:/Refs/none.jpg")})
	testkit.Must(t, err)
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
	testkit.Must(t, err)
	if n != (c.HashCount{Files: 3, Hashed: 2}) {
		t.Errorf("counts %+v, want 3 files, 2 read", n)
	}
	n, err = l.HashCounts(ctx, []c.DirID{root.ID}, 0)
	testkit.Must(t, err)
	if n != (c.HashCount{Files: 3, Hashed: 1}) {
		t.Errorf("counts with no limit %+v, want 3 files, 1 read", n)
	}
}

func testImportNeverOverrides(t *testing.T, l Store) {
	libraryDir(t, l, "E:/Refs")
	here := scanOne(t, l, "E:/Refs", "a.jpg", 10, "aaaa")
	empty := scanOne(t, l, "E:/Refs", "b.jpg", 10, "bbbb")
	tags := makeTags(t, l, "coat", "hand", "sleeve")
	testkit.Must(t, l.SetNote(ctx, 0, here, "mine"))
	testkit.Must(t, l.SetTurn(ctx, here, 2))
	testkit.Must(t, l.SetState(ctx, 0, []c.FileID{here}, tags[0], c.TagConfirmed))
	testkit.Must(t, l.SetState(ctx, 0, []c.FileID{here}, tags[1], c.TagRejected))
	testkit.Must(t, saveMerge(l, empty, c.MergeResult{Assignments: []c.TagAssignment{{Tag: tags[2], Confidence: 0.5}}}))
	mine, err := l.CreateBatch(ctx, c.Batch{Site: "x.com", StartedAt: t0}, []c.FileID{here})
	testkit.Must(t, err)
	theirs, err := l.CreateBatch(ctx, c.Batch{Site: "pixiv.net", StartedAt: t0.Add(time.Hour)}, nil)
	testkit.Must(t, err)
	testkit.Must(t, setOrigin(l, here, c.Origin{HostURL: "mine"}))

	src := c.Source{Site: "pixiv.net", PostURL: "https://pixiv.net/1"}
	theirTags := []c.FileTag{{Tag: tags[0], State: c.TagRejected}, {Tag: tags[1], State: c.TagConfirmed}, {Tag: tags[2], State: c.TagConfirmed}, {Tag: 999, State: c.TagConfirmed}}
	n, err := l.ImportFiles(ctx, 0, []c.ImportFile{
		{File: here, Note: "theirs", Turn: 1, Tags: theirTags, Batch: theirs, Origin: &c.Origin{HostURL: "theirs"}, Sources: []c.Source{src}},
		{File: empty, Note: "theirs", Turn: 3, Tags: theirTags, Batch: theirs, Origin: &c.Origin{HostURL: "theirs"}, Sources: []c.Source{src}},
		{File: 999, Note: "nobody"},
	})
	testkit.Must(t, err)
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
	testkit.Must(t, err)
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
	testkit.Must(t, err)
	if exp[0].Batch != batch || exp[0].Origin == nil || exp[0].Origin.HostURL != "theirs" || len(exp[0].Sources) != 1 {
		t.Errorf("batch %d, origin %+v, sources %+v: want the export's", exp[0].Batch, exp[0].Origin, exp[0].Sources)
	}
	batches, err := l.Batches(ctx)
	testkit.Must(t, err)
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

// The owner's own description makes a file one of the export's and is read
// with it; a model's is neither. An import writes one where the file has
// none, keeps and counts a different one, however old, and is undone and
// done again with its step.
func testOwnDescriptionsGoOutAndComeIn(t *testing.T, l Store) {
	libraryDir(t, l, "E:/Refs")
	mine := scanOne(t, l, "E:/Refs", "a.jpg", 10, "aaaa")
	empty := scanOne(t, l, "E:/Refs", "b.jpg", 10, "bbbb")
	same := scanOne(t, l, "E:/Refs", "c.jpg", 10, "cccc")
	own := func(text string, at time.Time) c.OwnCaption { return c.OwnCaption{Text: text, At: at} }
	testkit.Must(t, l.PutEvidence(ctx, []c.Evidence{
		c.OwnCaptionEvidence(mine, own("my words", t0)),
		c.OwnCaptionEvidence(same, own("a knight", t0)),
		{File: empty, Producer: c.ProducerCaptioner, Model: "qwen", Kind: c.EvidenceCaption, Payload: []byte(`{"text":"a model's"}`)},
	}))
	ids, err := l.ExportIDs(ctx, 0)
	testkit.Must(t, err)
	want2 := []c.FileID{mine, same}
	if !reflect.DeepEqual(ids, want2) {
		t.Errorf("exported %v, want %v: a model's description is not the owner's work", ids, want2)
	}
	later := t0.Add(48 * time.Hour)
	step := newStep(t, l, "import")
	n, err := l.ImportFiles(ctx, step, []c.ImportFile{
		{File: mine, Own: own("their words", later)},
		{File: empty, Own: own("their words", later)},
		{File: same, Own: own("a knight", later)},
	})
	testkit.Must(t, err)
	if n != (c.ImportCounts{Files: 3, DescriptionsKept: 1}) {
		t.Errorf("counts %+v, want 3 files, 1 description kept", n)
	}
	want := []c.OwnCaption{own("my words", t0), own("their words", later), own("a knight", t0)}
	files := []c.FileID{mine, empty, same}
	wantOwn(t, l, "imported", files, want)
	turn := func(what string, res c.UndoResult, err error, state c.StepState) {
		t.Helper()
		testkit.Must(t, err)
		if res.State != state {
			t.Fatalf("%s: %+v", what, res)
		}
	}
	res, err := l.UndoStep(ctx, step)
	turn("undo", res, err, c.StepUndone)
	wantOwn(t, l, "undone", files, []c.OwnCaption{want[0], {}, want[2]})
	res, err = l.RedoStep(ctx, step)
	turn("redo", res, err, c.StepDone)
	wantOwn(t, l, "done again", files, want)
}

// wantOwn checks the files' own descriptions as the export reads them.
func wantOwn(t *testing.T, l Store, what string, files []c.FileID, want []c.OwnCaption) {
	t.Helper()
	got, err := l.ExportFiles(ctx, files)
	testkit.Must(t, err)
	for i, f := range got {
		if f.Own.Text != want[i].Text || !f.Own.At.Equal(want[i].At) {
			t.Errorf("%s: file %d has %+v, want %+v", what, f.ID, f.Own, want[i])
		}
	}
}

// Nothing of faces goes into the export (ADR 0081), so a file whose only
// work of the owner's is an answer about a face is not one of its files.
func testAnAnswerAboutAFaceIsNotExported(t *testing.T, l Store) {
	files := libFiles(t, l, 3)
	no := c.TagFace{Tag: person(t, l, "Ganyu"), File: files[0], Box: faceRight, Answer: c.FaceNo}
	testkit.Must(t, l.SetTagFace(ctx, 0, no))
	testkit.Must(t, l.SetFaceMark(ctx, 0, notFace(files[0], faceLeft)))
	testkit.Must(t, l.SetFacesHidden(ctx, 0, []c.FaceSpot{spot(files[1], faceLeft)}))
	testkit.Must(t, l.SetFacesApart(ctx, 0, []c.FaceApart{{A: spot(files[1], faceRight), B: spot(files[2], faceLeft)}}))
	ids, err := l.ExportIDs(ctx, 0)
	testkit.Must(t, err)
	testkit.Same(t, "exported", ids, []c.FileID{})
}

// A post the import names that is stored here is linked as it is here.
func testImportKeepsAStoredPost(t *testing.T, l Store) {
	files := libFiles(t, l, 1)
	here := c.Source{Site: "pixiv", PostURL: "https://pixiv.net/1", Author: "mine"}
	id, err := l.PutSource(ctx, here)
	testkit.Must(t, err)
	theirs := here
	theirs.ID, theirs.Author = 99, "theirs"
	_, err = l.ImportFiles(ctx, 0, []c.ImportFile{{File: files[0], Sources: []c.Source{theirs}}})
	testkit.Must(t, err)
	got, err := l.SourcesOf(ctx, files[0])
	testkit.Must(t, err)
	if len(got) != 1 || got[0].ID != id || got[0].Author != "mine" {
		t.Errorf("the post after the import: %+v, want it as it was stored", got)
	}
}
