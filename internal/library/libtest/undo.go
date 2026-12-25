package libtest

import (
	"errors"
	"reflect"
	"testing"
	"time"

	"reflib/internal/testkit"

	c "reflib/internal/contracts"
)

// The undo log (ADR 0046 §3): every store method that is a step, undone and
// done again, the limits, and a step refused after an outside change.

var undoTests = map[string]func(*testing.T, Store){
	"EveryStepIsUndoneAndDoneAgain":   testEveryStepIsUndoneAndDoneAgain,
	"StepsAreListedNewestFirst":       testStepsAreListedNewestFirst,
	"ANewStepEndsTheRedoLine":         testANewStepEndsTheRedoLine,
	"UndoKeepsFiftyStepsOrThirtyDays": testUndoKeepsFiftyStepsOrThirtyDays,
	"UndoRefusesAfterAnOutsideChange": testUndoRefusesAfterAnOutsideChange,
	"RedoRefusesAfterAnOutsideChange": testRedoRefusesAfterAnOutsideChange,
	"CheckStepWritesNothing":          testCheckStepWritesNothing,
	"UndoPassesOverTheMergesRows":     testUndoPassesOverTheMergesRows,
	"UndoLeavesOutFilesGone":          testUndoLeavesOutFilesGone,
	"FileStepsKeepTheirPaths":         testFileStepsKeepTheirPaths,
	"ANotUndoableStepIsListed":        testANotUndoableStepIsListed,
	"AStepOfSeveralCalls":             testAStepOfSeveralCalls,
	"AnImportsResultGoesWithItsStep":  testAnImportsResultGoesWithItsStep,
	"AnImportsCopiesWaitForTags":      testAnImportsCopiesWaitForTags,
	"AnImportsCopiesFollowTheirTags":  testAnImportsCopiesFollowTheirTags,
}

// The copies of an import kept with their tags until dropped, by path,
// the tags of a path put twice joined, a tag that does not exist skipped
// (ADR 0052 §3).
func testAnImportsCopiesWaitForTags(t *testing.T, l Store) {
	none, err := l.ImportTaggings(ctx)
	if err != nil || len(none) != 0 {
		t.Fatalf("before any: %v, %v", none, err)
	}
	tags := makeTags(t, l, "x", "y", "z")
	x, y, z := tags[0], tags[1], tags[2]
	a, b, empty := p("/lib/in/a.png"), p("/lib/in/b.png"), p("/lib/in/c.png")
	testkit.Must(t, l.PutImportTaggings(ctx, []c.ImportTagging{{Path: b, Tags: []c.TagID{y, x}}, {Path: a, Tags: []c.TagID{x}}, {Path: empty, Tags: []c.TagID{9999}}}))
	testkit.Must(t, l.PutImportTaggings(ctx, []c.ImportTagging{{Path: a, Tags: []c.TagID{z, x}}}))
	got, err := l.ImportTaggings(ctx)
	testkit.Must(t, err)
	want := []c.ImportTagging{{Path: a, Tags: []c.TagID{x, z}}, {Path: b, Tags: []c.TagID{x, y}}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("kept\n got %+v\nwant %+v", got, want)
	}
	testkit.Must(t, l.DropImportTaggings(ctx, []string{a, p("/lib/in/never.png")}))
	got, err = l.ImportTaggings(ctx)
	testkit.Must(t, err)
	if !reflect.DeepEqual(got, want[1:]) {
		t.Errorf("after the drop: %+v", got)
	}
}

// The copies follow their tags: a merge has them wait for the tag kept,
// a delete drops them (review GS-4).
func testAnImportsCopiesFollowTheirTags(t *testing.T, l Store) {
	tags := makeTags(t, l, "x", "y", "z")
	x, y, z := tags[0], tags[1], tags[2]
	a, b := p("/lib/in/a.png"), p("/lib/in/b.png")
	testkit.Must(t, l.PutImportTaggings(ctx, []c.ImportTagging{{Path: a, Tags: []c.TagID{x, y}}, {Path: b, Tags: []c.TagID{x, z}}}))
	testkit.Must(t, l.MergeTags(ctx, 0, x, y))
	got, err := l.ImportTaggings(ctx)
	testkit.Must(t, err)
	want := []c.ImportTagging{{Path: a, Tags: []c.TagID{y}}, {Path: b, Tags: []c.TagID{y, z}}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("after the merge\n got %+v\nwant %+v", got, want)
	}
	testkit.Must(t, l.DeleteTag(ctx, 0, y))
	got, err = l.ImportTaggings(ctx)
	testkit.Must(t, err)
	if want := []c.ImportTagging{{Path: b, Tags: []c.TagID{z}}}; !reflect.DeepEqual(got, want) {
		t.Errorf("after the delete\n got %+v\nwant %+v", got, want)
	}
}

// libraryState is everything of the owner's a step can change, as the
// store's own reads give it.
type libraryState struct {
	Tags        []c.Tag
	Aliases     []c.Alias
	Links       map[c.TagID][]c.TagLink
	Pictures    []c.TagPicture
	Faces       map[c.FileID][]c.TagFace
	Apart       []c.FaceApart
	Hidden      []c.FaceSpot
	Marks       map[c.FileID][]c.FaceMark
	Assigned    map[c.FileID][]c.TagAssignment
	NotDupes    []c.TagPair
	Ignored     []c.IgnoredName
	Answers     map[c.DuplicatePair]c.DuplicateAnswer
	Notes       map[c.FileID]string
	Batches     []c.Batch
	Collections []c.Collection
	InThem      map[c.CollectionID][]c.FileID
	Views       []c.SavedView
	Sequences   []c.Sequence
	SeqNots     []c.DuplicatePair
}

func stateOf(t *testing.T, l Store, files []c.FileID) libraryState {
	t.Helper()
	var s libraryState
	var err error
	s.Tags, err = l.Tags(ctx, "")
	testkit.Must(t, err)
	s.Aliases, err = l.Aliases(ctx)
	testkit.Must(t, err)
	s.Links, err = l.TagLinks(ctx, nil)
	testkit.Must(t, err)
	s.Pictures = tagPictures(t, l)
	s.NotDupes, err = l.NotDuplicates(ctx)
	testkit.Must(t, err)
	s.Ignored, err = l.IgnoredNames(ctx)
	testkit.Must(t, err)
	s.Answers, err = l.DuplicateAnswers(ctx)
	testkit.Must(t, err)
	s.Batches, err = l.Batches(ctx)
	testkit.Must(t, err)
	s.Collections, err = l.Collections(ctx, c.NsfwAll)
	testkit.Must(t, err)
	s.Views, err = l.Views(ctx)
	testkit.Must(t, err)
	s.Apart, err = l.FacesApart(ctx)
	testkit.Must(t, err)
	s.Hidden, err = l.FacesHidden(ctx)
	testkit.Must(t, err)
	s.Marks, err = l.FaceMarks(ctx, files)
	testkit.Must(t, err)
	s.Assigned, s.Notes, s.InThem = map[c.FileID][]c.TagAssignment{}, map[c.FileID]string{}, map[c.CollectionID][]c.FileID{}
	s.Faces = map[c.FileID][]c.TagFace{}
	for _, f := range files {
		s.Assigned[f], err = l.Assignments(ctx, f)
		testkit.Must(t, err)
		s.Faces[f], err = l.FileTagFaces(ctx, f)
		testkit.Must(t, err)
		rows, err := l.Files(ctx, []c.FileID{f})
		testkit.Must(t, err)
		for _, r := range rows {
			s.Notes[f] = r.Note
		}
	}
	for _, col := range s.Collections {
		s.InThem[col.ID] = collectionFiles(t, l, col.ID)
	}
	s.Sequences, s.SeqNots = sequencesOf(t, l, files)
	return s
}

// sequencesOf are the sequences of the files, by ID, and their pairs.
func sequencesOf(t *testing.T, l Store, files []c.FileID) ([]c.Sequence, []c.DuplicatePair) {
	t.Helper()
	seen := map[c.SequenceID]bool{}
	out := []c.Sequence{}
	for _, f := range files {
		if s, ok, err := l.SequenceOf(ctx, f); err != nil {
			t.Fatal(err)
		} else if ok && !seen[s.ID] {
			seen[s.ID] = true
			out = append(out, s)
		}
	}
	nots, err := l.SequenceNots(ctx, files)
	testkit.Must(t, err)
	return out, nots
}

// newStep starts a step of an action.
func newStep(t *testing.T, l Store, action string) c.StepID {
	t.Helper()
	id, err := l.NewStep(ctx, c.StepInfo{Action: action, Args: map[string]string{"name": action}, Files: 1})
	testkit.Must(t, err)
	return id
}

// roundTrip runs change as one step, undoes it and does it again: the
// store is as before after the undo and as after after the redo.
func roundTrip(t *testing.T, l Store, files []c.FileID, action string, change func(step c.StepID) error) {
	t.Helper()
	before := stateOf(t, l, files)
	step := newStep(t, l, action)
	testkit.Must(t, change(step))
	after := stateOf(t, l, files)
	if reflect.DeepEqual(before, after) {
		t.Fatalf("%s changed nothing", action)
	}
	res, err := l.UndoStep(ctx, step)
	testkit.Must(t, err)
	if res.State != c.StepUndone {
		t.Fatalf("%s undone: %+v", action, res)
	}
	if got := stateOf(t, l, files); !reflect.DeepEqual(got, before) {
		t.Errorf("%s undone:\n got %+v\nwant %+v", action, got, before)
	}
	res, err = l.RedoStep(ctx, step)
	testkit.Must(t, err)
	if res.State != c.StepDone {
		t.Fatalf("%s done again: %+v", action, res)
	}
	if got := stateOf(t, l, files); !reflect.DeepEqual(got, after) {
		t.Errorf("%s done again:\n got %+v\nwant %+v", action, got, after)
	}
}

// undoFixture is three files, three tags with an alias and a suggestion,
// a batch and a collection.
type undoFixture struct {
	files     []c.FileID
	x, y, z   c.TagID
	w         c.TagID // confirmed on the third file
	hero      c.TagID // a character with no series
	sagas     []c.TagID
	batch     c.BatchID
	coll      c.CollectionID
	viewSaved c.SavedView
}

func undoSetUp(t *testing.T, l Store) undoFixture {
	t.Helper()
	l.SetClock(func() time.Time { return t0 })
	a, b, cc := fill(t, l)
	f := undoFixture{files: []c.FileID{a, b, cc}}
	var err error
	for _, tag := range []struct {
		id   *c.TagID
		name string
	}{{&f.x, "rim light"}, {&f.y, "rim lite"}, {&f.z, "sketch"}, {&f.w, "lining"}} {
		*tag.id, err = l.PutTag(ctx, 0, c.Tag{Type: c.TagGeneral, Name: tag.name})
		testkit.Must(t, err)
	}
	testkit.Must(t, l.PutAlias(ctx, 0, c.Alias{Text: "rimlight", Tag: f.x}))
	f.hero, err = l.PutTag(ctx, 0, c.Tag{Type: c.TagCharacter, Name: "hero"})
	testkit.Must(t, err)
	for _, name := range []string{"saga", "tales"} {
		id, err := l.PutTag(ctx, 0, c.Tag{Type: c.TagSeries, Name: name})
		testkit.Must(t, err)
		f.sagas = append(f.sagas, id)
	}
	testkit.Must(t, saveMerge(l, a, c.MergeResult{Assignments: []c.TagAssignment{{Tag: f.y, Confidence: 0.8, Producers: []string{"tagger"}}}}))
	testkit.Must(t, l.SetState(ctx, 0, []c.FileID{b}, f.y, c.TagConfirmed))
	testkit.Must(t, l.SetState(ctx, 0, []c.FileID{cc}, f.w, c.TagConfirmed))
	f.batch, err = l.CreateBatch(ctx, c.Batch{Site: "pixiv"}, []c.FileID{a, b})
	testkit.Must(t, err)
	f.coll = newCollection(t, l, "Coats").ID
	_, err = l.AddToCollection(ctx, 0, f.coll, []c.FileID{a, b})
	testkit.Must(t, err)
	f.viewSaved = saveView(t, l, "Armour", "")
	return f
}

func testEveryStepIsUndoneAndDoneAgain(t *testing.T, l Store) {
	f := undoSetUp(t, l)
	a, b, cc := f.files[0], f.files[1], f.files[2]
	steps := []struct {
		action string
		change func(step c.StepID) error
	}{
		{"tags.add", func(s c.StepID) error { return l.SetState(ctx, s, f.files, f.x, c.TagConfirmed) }},
		{"tags.off", func(s c.StepID) error { return l.TakeOff(ctx, s, []c.FileID{b}, f.y) }},
		{"review.answer", func(s c.StepID) error {
			return l.SettleTags(ctx, s, []c.FileID{a}, []c.TagDecision{{Tag: f.y, State: c.TagConfirmed}, {Tag: f.z, State: c.TagRejected}})
		}},
		{"tag.new", func(s c.StepID) error {
			_, err := l.PutTag(ctx, s, c.Tag{Type: c.TagArtist, Name: "someone"})
			return err
		}},
		{"tag.rename", func(s c.StepID) error {
			_, err := l.PutTag(ctx, s, c.Tag{ID: f.z, Type: c.TagMedium, Name: "Sketches"})
			return err
		}},
		{"tag.alias", func(s c.StepID) error {
			return l.PutAlias(ctx, s, c.Alias{Text: "rim-light", Tag: f.y, Origin: c.AliasManual, Site: "pixiv"})
		}},
		{"tag.keepAlias", func(s c.StepID) error { return l.CheckAlias(ctx, s, "rimlight") }},
		{"tag.series", func(s c.StepID) error { return l.SetSeries(ctx, s, f.hero, f.sagas) }},
		{"tag.series", func(s c.StepID) error { return l.SetSeries(ctx, s, f.hero, f.sagas[1:]) }},
		{"tag.kind", func(s c.StepID) error {
			_, err := l.PutTag(ctx, s, c.Tag{ID: f.sagas[1], Type: c.TagGeneral, Name: "tales"}) // its character goes
			return err
		}},
		{"tag.unalias", func(s c.StepID) error { return l.DeleteAlias(ctx, s, "rimlight") }},
		{"tag.description", func(s c.StepID) error { return l.SetTagDescription(ctx, s, f.x, "light from behind") }},
		{"tag.media", func(s c.StepID) error { return l.SetTagMedia(ctx, s, f.x, c.TagForImage) }},
		{"tag.links", func(s c.StepID) error {
			return l.SetTagLinks(ctx, s, f.x, []c.TagLink{{URL: "https://a.example/rim", Title: "Rim"}, {URL: "https://b.example/"}})
		}},
		{"tag.links", func(s c.StepID) error {
			return l.SetTagLinks(ctx, s, f.x, []c.TagLink{{URL: "https://b.example/", Title: "B"}})
		}},
		{"tag.links", func(s c.StepID) error {
			return l.SetTagLinks(ctx, s, f.y, []c.TagLink{{URL: "https://b.example/"}, {URL: "http://c.example/y"}})
		}},
		{"tag.merge", func(s c.StepID) error { return l.MergeTags(ctx, s, f.y, f.x) }},
		{"tag.delete", func(s c.StepID) error { return l.DeleteTag(ctx, s, f.z) }},
		{"tags.empty", func(s c.StepID) error { _, err := l.DeleteEmptyTags(ctx, s, nil); return err }},
		{"tag.notSame", func(s c.StepID) error { return l.SetNotDuplicate(ctx, s, c.NewTagPair(f.x, f.w)) }},
		{"name.ignore", func(s c.StepID) error { return l.SetIgnored(ctx, s, "highres", true) }},
		{"file.note", func(s c.StepID) error { return l.SetNote(ctx, s, cc, "hands study") }},
		{"batch.label", func(s c.StepID) error { return l.LabelBatch(ctx, s, f.batch, "trip") }},
		{"dupes.keepAll", func(s c.StepID) error { return l.AnswerDuplicates(ctx, s, []c.FileID{a, b}, c.AnswerKeepAll) }},
		{"dupes.copy", func(s c.StepID) error { return l.AnswerCopy(ctx, s, cc, []c.FileID{a, b}, c.AnswerNotSame) }},
		{"dupes.uncopy", func(s c.StepID) error { return l.AnswerCopy(ctx, s, b, []c.FileID{a}, "") }},
		{"collection.new", func(s c.StepID) error { _, err := l.CreateCollection(ctx, s, "Hands"); return err }},
		{"collection.rename", func(s c.StepID) error { return l.RenameCollection(ctx, s, f.coll, "Winter") }},
		{"collection.add", func(s c.StepID) error { _, err := l.AddToCollection(ctx, s, f.coll, []c.FileID{cc}); return err }},
		{"collection.remove", func(s c.StepID) error { _, err := l.RemoveFromCollection(ctx, s, f.coll, []c.FileID{a}); return err }},
		{"collection.reorder", func(s c.StepID) error { return l.ReorderCollection(ctx, s, f.coll, []c.FileID{cc}, 0) }},
		{"collection.delete", func(s c.StepID) error { return l.DeleteCollection(ctx, s, f.coll) }},
		{"view.new", func(s c.StepID) error { _, err := l.SaveView(ctx, s, c.SavedView{Name: "Hands"}); return err }},
		{"view.change", func(s c.StepID) error {
			v := f.viewSaved
			v.Query.Text = "tag:hands"
			return l.UpdateView(ctx, s, v)
		}},
		{"view.delete", func(s c.StepID) error { return l.DeleteView(ctx, s, f.viewSaved.ID) }},
		{"dupes.remove", func(s c.StepID) error { return l.MergeDuplicate(ctx, s, cc, a) }},
	}
	for _, st := range steps {
		roundTrip(t, l, f.files, st.action, st.change)
	}
	// "Hands" is there, done again; a view after it moves before it.
	moved, err := l.SaveView(ctx, 0, c.SavedView{Name: "Second"})
	testkit.Must(t, err)
	roundTrip(t, l, f.files, "view.move", func(s c.StepID) error { return l.MoveView(ctx, s, moved.ID, 0) })
	second := newCollection(t, l, "Second")
	roundTrip(t, l, f.files, "collection.move", func(s c.StepID) error { return l.MoveCollection(ctx, s, second.ID, 1) })
}

// sequenceID is the sequence of a file, which must have one.
func sequenceID(t *testing.T, l Store, file c.FileID) c.SequenceID {
	t.Helper()
	s, ok, err := l.SequenceOf(ctx, file)
	testkit.Must(t, err)
	if !ok {
		t.Fatalf("file %d is in no sequence", file)
	}
	return s.ID
}

func testStepsAreListedNewestFirst(t *testing.T, l Store) {
	f := undoSetUp(t, l)
	first := newStep(t, l, "file.note")
	testkit.Must(t, l.SetNote(ctx, first, f.files[0], "one"))
	empty := newStep(t, l, "file.note")
	testkit.Must(t, l.SetNote(ctx, empty, f.files[0], "one")) // writes nothing new
	second := newStep(t, l, "tags.add")
	testkit.Must(t, l.SetState(ctx, second, f.files, f.x, c.TagConfirmed))
	steps, err := l.Steps(ctx, 10)
	testkit.Must(t, err)
	if len(steps) != 2 || steps[0].ID != second || steps[1].ID != first {
		t.Fatalf("steps: %+v; a step that wrote nothing is not listed", steps)
	}
	if s := steps[0]; s.Action != "tags.add" || s.Args["name"] != "tags.add" || s.Files != 1 ||
		s.State != c.StepDone || !s.Undoable() || s.Paths || !s.Created.Equal(t0) {
		t.Errorf("the step: %+v", s)
	}
	_, err = l.UndoStep(ctx, second)
	testkit.Must(t, err)
	steps, err = l.Steps(ctx, 1)
	testkit.Must(t, err)
	if len(steps) != 1 || steps[0].State != c.StepUndone || !steps[0].Undone.Equal(t0) {
		t.Errorf("after an undo, at most one: %+v", steps)
	}
	if _, err := l.UndoStep(ctx, second); !errors.Is(err, c.ErrNoRow) {
		t.Errorf("undone twice: %v", err)
	}
	if _, err := l.RedoStep(ctx, first); !errors.Is(err, c.ErrNoRow) {
		t.Errorf("redo of a done step: %v", err)
	}
}

func testANewStepEndsTheRedoLine(t *testing.T, l Store) {
	f := undoSetUp(t, l)
	s := newStep(t, l, "file.note")
	testkit.Must(t, l.SetNote(ctx, s, f.files[0], "one"))
	_, err := l.UndoStep(ctx, s)
	testkit.Must(t, err)
	newStep(t, l, "tags.add")
	steps, err := l.Steps(ctx, 10)
	testkit.Must(t, err)
	if len(steps) != 0 {
		t.Errorf("the undone step stayed: %+v", steps)
	}
	if _, err := l.RedoStep(ctx, s); !errors.Is(err, c.ErrNoRow) {
		t.Errorf("redo after a new step: %v", err)
	}
}

func testUndoKeepsFiftyStepsOrThirtyDays(t *testing.T, l Store) {
	f := undoSetUp(t, l)
	now := t0
	l.SetClock(func() time.Time { return now })
	note := func(i int) c.StepID {
		s := newStep(t, l, "file.note")
		testkit.Must(t, l.SetNote(ctx, s, f.files[0], time.Duration(i).String()))
		return s
	}
	var ids []c.StepID
	for i := range c.UndoKeep + 10 {
		now = t0.Add(time.Duration(i) * time.Minute)
		ids = append(ids, note(i))
	}
	steps, err := l.Steps(ctx, 1000)
	testkit.Must(t, err)
	if len(steps) != c.UndoKeep || steps[0].ID != ids[len(ids)-1] || steps[c.UndoKeep-1].ID != ids[10] {
		t.Fatalf("kept %d steps, want the newest %d", len(steps), c.UndoKeep)
	}
	if _, err := l.UndoStep(ctx, ids[5]); !errors.Is(err, c.ErrNoRow) {
		t.Errorf("a dropped step undone: %v", err)
	}
	now = t0.Add(c.UndoAge + 30*time.Minute)
	note(0)
	steps, err = l.Steps(ctx, 1000)
	testkit.Must(t, err)
	// Minutes 10 to 29 are older than 30 days now; 30 to 59 and the new one stay.
	if len(steps) != 31 {
		t.Errorf("after 30 days %d steps are left, want 31", len(steps))
	}
	for _, st := range steps {
		if st.Created.Before(now.Add(-c.UndoAge)) {
			t.Errorf("a step of %v outlived 30 days", st.Created)
		}
	}
	n, err := l.DropSteps(ctx, now.Add(time.Hour), 1000)
	testkit.Must(t, err)
	if steps, _ := l.Steps(ctx, 1000); len(steps) != 0 || n == 0 {
		t.Errorf("DropSteps left %d, dropped %d", len(steps), n)
	}
}

func testUndoRefusesAfterAnOutsideChange(t *testing.T, l Store) {
	f := undoSetUp(t, l)
	s := newStep(t, l, "tags.add")
	testkit.Must(t, l.SetState(ctx, s, f.files, f.x, c.TagConfirmed))
	testkit.Must(t, l.SetState(ctx, 0, f.files[:1], f.x, c.TagRejected)) // outside the log
	before := stateOf(t, l, f.files)
	res, err := l.UndoStep(ctx, s)
	testkit.Must(t, err)
	if res.State != c.StepBlocked || res.Reason != c.UndoChanged {
		t.Errorf("undo after an outside change: %+v", res)
	}
	if got := stateOf(t, l, f.files); !reflect.DeepEqual(got, before) {
		t.Errorf("a blocked undo changed rows")
	}
	steps, err := l.Steps(ctx, 1)
	testkit.Must(t, err)
	if steps[0].State != c.StepBlocked || steps[0].Reason != c.UndoChanged || steps[0].Undoable() {
		t.Errorf("the step after: %+v", steps[0])
	}
}

// A redo after an outside change is refused as an undo is, and the step
// is no longer undone, so it has no time of it.
func testRedoRefusesAfterAnOutsideChange(t *testing.T, l Store) {
	f := undoSetUp(t, l)
	s := newStep(t, l, "tags.add")
	testkit.Must(t, l.SetState(ctx, s, f.files, f.x, c.TagConfirmed))
	_, err := l.UndoStep(ctx, s)
	testkit.Must(t, err)
	testkit.Must(t, l.SetState(ctx, 0, f.files[:1], f.x, c.TagRejected)) // outside the log
	res, err := l.RedoStep(ctx, s)
	testkit.Must(t, err)
	steps, err := l.Steps(ctx, 1)
	testkit.Must(t, err)
	if res.State != c.StepBlocked || steps[0].State != c.StepBlocked || !steps[0].Undone.IsZero() {
		t.Errorf("redo after an outside change: %+v, the step %+v", res, steps[0])
	}
}

// CheckStep tells what a turn would find and writes nothing: the state it
// reaches, or blocked after an outside change, with the step as it was;
// a turn the step is not ready for is ErrNoRow.
func testCheckStepWritesNothing(t *testing.T, l Store) {
	f := undoSetUp(t, l)
	s := newStep(t, l, "tags.add")
	testkit.Must(t, l.SetState(ctx, s, f.files, f.x, c.TagConfirmed))
	checked := func(back bool, want c.StepState, reason string) {
		t.Helper()
		res, err := l.CheckStep(ctx, s, back)
		testkit.Must(t, err)
		if res.State != want || res.Reason != reason {
			t.Errorf("checked (back %v): %+v, want %s %q", back, res, want, reason)
		}
	}
	checked(true, c.StepUndone, "")
	if _, err := l.CheckStep(ctx, s, false); !errors.Is(err, c.ErrNoRow) {
		t.Errorf("a redo checked of a step done: %v, want ErrNoRow", err)
	}
	testkit.Must(t, l.SetState(ctx, 0, f.files[:1], f.x, c.TagRejected)) // outside the log
	before := stateOf(t, l, f.files)
	checked(true, c.StepBlocked, c.UndoChanged)
	if got := stateOf(t, l, f.files); !reflect.DeepEqual(got, before) {
		t.Errorf("a check changed rows")
	}
	steps, err := l.Steps(ctx, 1)
	testkit.Must(t, err)
	if steps[0].State != c.StepDone {
		t.Errorf("the step after a check: %+v", steps[0])
	}
}

func testUndoPassesOverTheMergesRows(t *testing.T, l Store) {
	f := undoSetUp(t, l)
	a := f.files[0]
	s := newStep(t, l, "tag.merge")
	testkit.Must(t, l.MergeTags(ctx, s, f.y, f.x)) // a's suggestion of y becomes one of x
	testkit.Must(t, saveMerge(l, a, c.MergeResult{Assignments: []c.TagAssignment{{Tag: f.x, Confidence: 0.5, Producers: []string{"tagger"}}}}))
	res, err := l.UndoStep(ctx, s)
	testkit.Must(t, err)
	if res.State != c.StepUndone {
		t.Fatalf("undo after the merge rewrote a suggestion: %+v", res)
	}
	got, err := l.Assignments(ctx, a)
	testkit.Must(t, err)
	if len(got) != 1 || got[0].Tag != f.y || got[0].State != c.TagSuggested {
		t.Errorf("a's tags after the undo: %+v", got)
	}
}

func testUndoLeavesOutFilesGone(t *testing.T, l Store) {
	f := undoSetUp(t, l)
	s := newStep(t, l, "tags.add")
	testkit.Must(t, l.SetState(ctx, s, f.files, f.z, c.TagConfirmed))
	gone := f.files[2]
	testkit.Must(t, l.MarkMissing(ctx, []c.FileID{gone}))
	_, err := l.RemoveMissing(ctx, []c.FileID{gone})
	testkit.Must(t, err)
	res, err := l.UndoStep(ctx, s)
	testkit.Must(t, err)
	if res.State != c.StepUndone || res.Gone != 1 {
		t.Fatalf("undo with a file gone: %+v", res)
	}
	testkit.Same(t, "files written", res.Files, f.files[:2])
	for _, id := range f.files[:2] {
		as, err := l.Assignments(ctx, id)
		testkit.Must(t, err)
		for _, a := range as {
			if a.Tag == f.z {
				t.Errorf("file %d keeps the tag undone", id)
			}
		}
	}
}

func testFileStepsKeepTheirPaths(t *testing.T, l Store) {
	s, err := l.NewStep(ctx, c.StepInfo{Action: "file.move", Files: 2})
	testkit.Must(t, err)
	when := t0.Add(time.Minute)
	changes := []c.PathChange{
		{Kind: c.PathFile, ID: 4, Before: p("/a/x.png"), After: p("/b/x.png"), Size: 10, Modified: when},
		{Kind: c.PathDir, Before: "", After: p("/b/new")},
		{Kind: c.PathFile, ID: 5, Before: p("/a/y.png"), At: when, Kept: 7},
		{Kind: c.PathDir, After: p("/b/old"), There: true},
	}
	testkit.Must(t, l.AddPaths(ctx, s, changes))
	got, err := l.StepPaths(ctx, s)
	testkit.Must(t, err)
	if len(got) != 4 || got[1].There || !got[3].There || got[0].Before != changes[0].Before || got[0].After != changes[0].After ||
		got[0].Size != 10 || !got[0].Modified.Equal(when) || got[1].Kind != c.PathDir || got[2].After != "" || !got[2].At.Equal(when) || got[0].Kept != 0 || got[2].Kept != 7 {
		t.Errorf("paths: %+v", got)
	}
	steps, err := l.Steps(ctx, 5)
	testkit.Must(t, err)
	if len(steps) != 1 || !steps[0].Paths {
		t.Fatalf("a file step: %+v", steps)
	}
	testkit.Must(t, l.SetStepState(ctx, s, c.StepUndone))
	steps, err = l.Steps(ctx, 5)
	testkit.Must(t, err)
	if steps[0].State != c.StepUndone {
		t.Errorf("after SetStepState: %+v", steps[0])
	}
	res, err := l.RedoStep(ctx, s)
	testkit.Must(t, err)
	if res.State != c.StepDone || len(res.Files) != 0 {
		t.Errorf("a file step has no library rows to redo: %+v", res)
	}
}

func testANotUndoableStepIsListed(t *testing.T, l Store) {
	s, err := l.NewStep(ctx, c.StepInfo{Action: "missing.remove", Files: 12, NotUndoable: c.UndoRemoved})
	testkit.Must(t, err)
	steps, err := l.Steps(ctx, 5)
	testkit.Must(t, err)
	if len(steps) != 1 || steps[0].ID != s || steps[0].Undoable() || steps[0].Reason != c.UndoRemoved {
		t.Fatalf("steps: %+v", steps)
	}
	if _, err := l.UndoStep(ctx, s); !errors.Is(err, c.ErrNoRow) {
		t.Errorf("undo of what cannot be undone: %v", err)
	}
}

func testAStepOfSeveralCalls(t *testing.T, l Store) {
	f := undoSetUp(t, l)
	before := stateOf(t, l, f.files)
	s := newStep(t, l, "tags.addNew")
	tag, err := l.PutTag(ctx, s, c.Tag{Type: c.TagGeneral, Name: "coat"})
	testkit.Must(t, err)
	testkit.Must(t, l.SetState(ctx, s, f.files, tag, c.TagConfirmed))
	testkit.Must(t, l.SetState(ctx, s, f.files[:1], tag, c.TagRejected))
	res, err := l.UndoStep(ctx, s)
	testkit.Must(t, err)
	if res.State != c.StepUndone {
		t.Fatalf("undo: %+v", res)
	}
	if got := stateOf(t, l, f.files); !reflect.DeepEqual(got, before) {
		t.Errorf("a step of three calls undone:\n got %+v\nwant %+v", got, before)
	}
}

// importStep is a file step of an import from a folder with its result.
func importStep(t *testing.T, l Store, result string) c.StepID {
	t.Helper()
	s, err := l.NewStep(ctx, c.StepInfo{Action: "file.import", Files: 1})
	testkit.Must(t, err)
	testkit.Must(t, l.AddPaths(ctx, s, []c.PathChange{{Kind: c.PathFile, Before: p("/a/x.png"), After: p("/b/x.png")}}))
	testkit.Must(t, l.PutImportResult(ctx, s, result))
	return s
}

// The result of an import is kept with its step, replaced when put again,
// and goes when the step goes: a new step after an undo, or the limits.
func testAnImportsResultGoesWithItsStep(t *testing.T, l Store) {
	if err := l.PutImportResult(ctx, 999, "{}"); !errors.Is(err, c.ErrNoRow) {
		t.Errorf("a result for no step: %v", err)
	}
	s := importStep(t, l, `{"copied":1}`)
	testkit.Must(t, l.PutImportResult(ctx, s, `{"copied":2}`))
	got, ok, err := l.ImportResult(ctx, s)
	if err != nil || !ok || got != `{"copied":2}` {
		t.Errorf("the result: %q, %v, %v", got, ok, err)
	}
	other, err := l.NewStep(ctx, c.StepInfo{Action: "file.newFolder"})
	testkit.Must(t, err)
	testkit.Must(t, l.AddPaths(ctx, other, []c.PathChange{{Kind: c.PathDir, After: p("/b/new")}}))
	steps, err := l.Steps(ctx, 5)
	testkit.Must(t, err)
	if len(steps) != 2 || steps[0].HasResult || !steps[1].HasResult {
		t.Errorf("which steps have a result: %+v", steps)
	}
	if _, ok, _ := l.ImportResult(ctx, other); ok {
		t.Error("a step with no result has one")
	}
	testkit.Must(t, l.SetStepState(ctx, other, c.StepUndone))
	testkit.Must(t, l.SetStepState(ctx, s, c.StepUndone))
	importStep(t, l, "{}") // ends the redo line
	if _, ok, err := l.ImportResult(ctx, s); ok || err != nil {
		t.Errorf("the result of a step dropped from the redo line: %v, %v", ok, err)
	}
	kept := importStep(t, l, "{}")
	_, err = l.DropSteps(ctx, time.Now().AddDate(100, 0, 0), 1000)
	testkit.Must(t, err)
	if _, ok, err := l.ImportResult(ctx, kept); ok || err != nil {
		t.Errorf("the result of a step pruned: %v, %v", ok, err)
	}
}
