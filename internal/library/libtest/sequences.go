package libtest

import (
	"errors"
	"reflect"
	"slices"
	"testing"

	"reflib/internal/testkit"

	c "reflib/internal/contracts"
)

// Sequences (ADR 0061).

var sequenceTests = map[string]func(*testing.T, Store){
	"SequencesAreMadeAndRead":              testSequencesAreMadeAndRead,
	"APictureIsInOneSequenceAtMost":        testAPictureIsInOneSequenceAtMost,
	"SequenceAnswersAreRemembered":         testSequenceAnswersAreRemembered,
	"FoundSequencesLeaveConfirmedOnes":     testFoundSequencesLeaveConfirmedOnes,
	"SequenceInputsAreTheFolderImages":     testSequenceInputsAreTheFolderImages,
	"SequenceStepsFollowTheirFiles":        testSequenceStepsFollowTheirFiles,
	"BadSequencesAreRefusedWritingNothing": testBadSequencesAreRefusedWritingNothing,
	"SequenceStepsAreUndoneAndDoneAgain":   testSequenceStepsAreUndoneAndDoneAgain,
	"FoundSequencesNameTheirFinders":       testFoundSequencesNameTheirFinders,
	"FoldersAreDueForOtherFinders":         testFoldersAreDueForOtherFinders,
	"SuggestedSequencesAreTheSurestFirst":  testSuggestedSequencesAreTheSurestFirst,
	"MaybeSequencesAreKeptAndMarked":       testMaybeSequencesAreKeptAndMarked,
	"SequencesAreSearched":                 testSequencesAreSearched,
	"ConfirmedSequencesAreListed":          testConfirmedSequencesAreListed,
	"ConfirmedSequencesFoldIntoTheirFirst": testConfirmedSequencesFoldIntoTheirFirst,
	"AStepLeftAloneIsFoundAgain":           testAStepLeftAloneIsFoundAgain,
	"SequencesAreSearchedInAnyCase":        testSequencesAreSearchedInAnyCase,
	"SequenceNotsAreListedAndAdded":        testSequenceNotsAreListedAndAdded,
	"SequencesInAFolderAreThoseWithAStep":  testSequencesInAFolderAreThoseWithAStep,
}

// steps are the files as steps without roles.
func steps(files ...c.FileID) []c.SequenceStep {
	out := make([]c.SequenceStep, len(files))
	for i, f := range files {
		out[i] = c.SequenceStep{File: f}
	}
	return out
}

// files of a sequence's steps, in order.
func seqFiles(s c.Sequence) []c.FileID {
	out := make([]c.FileID, len(s.Steps))
	for i, st := range s.Steps {
		out[i] = st.File
	}
	return out
}

func makeSeq(t *testing.T, l Store, name string, st []c.SequenceStep) c.SequenceID {
	t.Helper()
	id, err := l.MakeSequence(ctx, 0, c.Sequence{Name: name, FoundBy: c.FoundByOwner, Steps: st})
	testkit.Must(t, err)
	return id
}

func seqOf(t *testing.T, l Store, file c.FileID) (c.Sequence, bool) {
	t.Helper()
	s, ok, err := l.SequenceOf(ctx, file)
	testkit.Must(t, err)
	return s, ok
}

func counts(t *testing.T, l Store) c.SequenceCounts {
	t.Helper()
	n, err := l.CountSequences(ctx, c.NsfwAll)
	testkit.Must(t, err)
	return n
}

func testSequencesAreMadeAndRead(t *testing.T, l Store) {
	a, b, cc := fill(t, l)
	id := makeSeq(t, l, "knight", []c.SequenceStep{{File: b, Role: c.RoleSketch}, {File: a}, {File: cc, Role: c.RoleFinal}})
	s, err := l.Sequence(ctx, id)
	testkit.Must(t, err)
	if s.Name != "knight" || s.State != c.SequenceConfirmed || s.FoundBy != c.FoundByOwner || len(s.UID) != 36 {
		t.Errorf("made: %+v", s)
	}
	if !reflect.DeepEqual(s.Steps, []c.SequenceStep{{File: b, Role: c.RoleSketch}, {File: a}, {File: cc, Role: c.RoleFinal}}) {
		t.Errorf("steps: %+v", s.Steps)
	}
	if got, ok := seqOf(t, l, cc); !ok || got.ID != id {
		t.Errorf("the sequence of a step: %+v %v", got, ok)
	}
	marks, err := l.SequenceMarks(ctx, []c.FileID{a, cc, 999})
	testkit.Must(t, err)
	want := map[c.FileID]c.SequenceMark{
		a:  {Sequence: id, Name: "knight", Step: 2, Steps: 3, State: c.SequenceConfirmed},
		cc: {Sequence: id, Name: "knight", Step: 3, Steps: 3, Role: c.RoleFinal, State: c.SequenceConfirmed},
	}
	if !reflect.DeepEqual(marks, want) {
		t.Errorf("marks: %+v", marks)
	}
	testkit.Must(t, l.RenameSequence(ctx, 0, id, "rider"))
	testkit.Must(t, l.SetSequenceSteps(ctx, 0, id, []c.SequenceStep{{File: a, Role: c.RoleLines}, {File: b}}))
	s, err = l.Sequence(ctx, id)
	testkit.Must(t, err)
	if s.Name != "rider" || !reflect.DeepEqual(s.Steps, []c.SequenceStep{{File: a, Role: c.RoleLines}, {File: b}}) {
		t.Errorf("after the edits: %+v", s)
	}
	if _, ok := seqOf(t, l, cc); ok {
		t.Error("a step left out is still in the sequence")
	}
	if got := counts(t, l); got != (c.SequenceCounts{Confirmed: 1}) {
		t.Errorf("counts: %+v", got)
	}
}

func testAPictureIsInOneSequenceAtMost(t *testing.T, l Store) {
	a, b, cc := fill(t, l)
	d := scanOne(t, l, "/lib/a", "d.png", 5, "")
	first := makeSeq(t, l, "one", steps(a, b))
	second := makeSeq(t, l, "two", steps(cc, d, a))
	if _, err := l.Sequence(ctx, first); !errors.Is(err, c.ErrNoRow) {
		t.Errorf("a sequence left with one step: %v; want it gone", err)
	}
	if s, _ := seqOf(t, l, a); s.ID != second {
		t.Errorf("a is in %d; want the later %d", s.ID, second)
	}
	if _, ok := seqOf(t, l, b); ok {
		t.Error("b kept a sequence of one step")
	}
	third := makeSeq(t, l, "three", steps(b, d))
	s, err := l.Sequence(ctx, second)
	testkit.Must(t, err)
	if !reflect.DeepEqual(seqFiles(s), []c.FileID{cc, a}) {
		t.Errorf("second after d left: %v", seqFiles(s))
	}
	if got := counts(t, l); got != (c.SequenceCounts{Confirmed: 2}) {
		t.Errorf("counts: %+v (third %d)", got, third)
	}
}

func testSequenceAnswersAreRemembered(t *testing.T, l Store) {
	a, b, cc := fill(t, l)
	testkit.Must(t, l.SaveFoundSequences(ctx, nil, []c.Sequence{{Name: "found", FoundBy: "post,name", Steps: steps(a, b, cc)}}))
	s, ok := seqOf(t, l, a)
	if !ok || s.State != c.SequenceSuggested || s.FoundBy != "post,name" {
		t.Fatalf("found: %+v %v", s, ok)
	}
	if got := counts(t, l); got != (c.SequenceCounts{Suggested: 1}) {
		t.Errorf("counts: %+v", got)
	}
	testkit.Must(t, l.NotStep(ctx, 0, s.ID, cc))
	if err := l.NotStep(ctx, 0, s.ID, cc); !errors.Is(err, c.ErrNoRow) {
		t.Errorf("not a step twice: %v", err)
	}
	nots, err := l.SequenceNots(ctx, []c.FileID{a, b, cc})
	testkit.Must(t, err)
	if !reflect.DeepEqual(nots, []c.DuplicatePair{c.PairOf(a, cc), c.PairOf(b, cc)}) {
		t.Errorf("after not a step: %v", nots)
	}
	testkit.Must(t, l.ConfirmSequence(ctx, 0, s.ID))
	if got, _ := seqOf(t, l, a); got.State != c.SequenceConfirmed {
		t.Errorf("confirmed: %+v", got)
	}
	testkit.Must(t, l.RejectSequence(ctx, 0, s.ID))
	if _, ok := seqOf(t, l, a); ok {
		t.Error("a sequence answered Not a sequence is still there")
	}
	nots, err = l.SequenceNots(ctx, []c.FileID{a, b})
	testkit.Must(t, err)
	if !reflect.DeepEqual(nots, []c.DuplicatePair{c.PairOf(a, b)}) {
		t.Errorf("after not a sequence: %v", nots)
	}
	if err := l.ConfirmSequence(ctx, 0, s.ID); !errors.Is(err, c.ErrNoRow) {
		t.Errorf("confirming one gone: %v", err)
	}
}

func testFoundSequencesLeaveConfirmedOnes(t *testing.T, l Store) {
	a, b, cc := fill(t, l)
	d := scanOne(t, l, "/lib/a", "d.png", 5, "")
	e := scanOne(t, l, "/lib/a", "e.png", 6, "")
	mine := makeSeq(t, l, "mine", steps(a, b))
	testkit.Must(t, l.SaveFoundSequences(ctx, nil, []c.Sequence{{Name: "found", Steps: steps(b, cc, d)}}))
	found, ok := seqOf(t, l, cc)
	if !ok || !reflect.DeepEqual(seqFiles(found), []c.FileID{cc, d}) {
		t.Fatalf("a found sequence takes no step of a confirmed one: %+v", found)
	}
	testkit.Must(t, l.SaveFoundSequences(ctx, []c.SequenceID{found.ID, mine}, []c.Sequence{{ID: mine, Steps: steps(cc, e)}}))
	s, err := l.Sequence(ctx, mine)
	testkit.Must(t, err)
	want := []c.SequenceStep{{File: a}, {File: b}, {File: cc, Offered: true}, {File: e, Offered: true}}
	if !reflect.DeepEqual(s.Steps, want) {
		t.Errorf("a confirmed sequence offered steps: %+v", s.Steps)
	}
	if _, ok := seqOf(t, l, d); ok {
		t.Error("the suggested one dropped kept d")
	}
	marks, err := l.SequenceMarks(ctx, []c.FileID{e})
	testkit.Must(t, err)
	if !marks[e].Offered || marks[e].Step != 4 {
		t.Errorf("the mark of an offered step: %+v", marks[e])
	}
	testkit.Must(t, l.SaveFoundSequences(ctx, []c.SequenceID{mine}, []c.Sequence{{ID: mine, Steps: steps(e)}}))
	s, err = l.Sequence(ctx, mine)
	testkit.Must(t, err)
	want = []c.SequenceStep{{File: a}, {File: b}, {File: e, Offered: true}}
	if !reflect.DeepEqual(s.Steps, want) {
		t.Errorf("a confirmed sequence in drop loses its offered steps, its own stay: %+v", s.Steps)
	}
	testkit.Must(t, l.ConfirmSequence(ctx, 0, mine))
	s, err = l.Sequence(ctx, mine)
	testkit.Must(t, err)
	if s.Steps[2].Offered {
		t.Error("confirming kept the step offered")
	}
}

func testSequenceInputsAreTheFolderImages(t *testing.T, l Store) {
	lib := markLibrary(t, l, "/lib")
	a := scanOne(t, l, "/lib/s", "knight_01.png", 1, "m1")
	b := scanOne(t, l, "/lib/s", "knight_02.png", 2, "m2")
	gone := scanOne(t, l, "/lib/s", "knight_03.png", 3, "")
	scanOne(t, l, "/lib/one", "alone.png", 1, "")
	scanOne(t, l, "/outside", "x.png", 1, "")
	scanOne(t, l, "/outside", "y.png", 2, "")
	testkit.Must(t, l.MarkMissing(ctx, []c.FileID{gone}))
	testkit.Must(t, l.SetProbe(ctx, a, c.ProbeInfo{Width: 4, Height: 3, MD5: "m1", PHash: 0xF0F0_0000_0000_0001}))
	batch, err := l.CreateBatch(ctx, c.Batch{Site: "pixiv", Dir: lib, StartedAt: t0}, []c.FileID{b})
	testkit.Must(t, err)
	d, err := l.DirByPath(ctx, p("/lib/s"))
	testkit.Must(t, err)
	dirs, err := l.SequenceDirs(ctx)
	testkit.Must(t, err)
	if !reflect.DeepEqual(dirs, []c.DirID{d.ID}) {
		t.Errorf("dirs: %v; want only /lib/s", dirs)
	}
	in, err := l.SequenceInputs(ctx, d.ID)
	testkit.Must(t, err)
	want := []c.SequenceInput{
		{ID: a, Name: "knight_01.png", CreatedAt: t0, MD5: "m1", Width: 4, Height: 3, Bytes: 1, PHash: 0xF0F0_0000_0000_0001},
		{ID: b, Name: "knight_02.png", CreatedAt: t0, MD5: "m2", Batch: batch},
	}
	if len(in) != 2 || in[0].ID != want[0].ID || in[1].Batch != batch || in[0].MD5 != "m1" || !in[0].CreatedAt.Equal(t0) ||
		in[0].Width != 4 || in[0].Height != 3 || in[0].Bytes != 1 || in[0].PHash != 0xF0F0_0000_0000_0001 || in[1].Bytes != 2 {
		t.Errorf("inputs: %+v; want %+v", in, want)
	}
}

func testSequenceStepsFollowTheirFiles(t *testing.T, l Store) {
	a, b, cc := fill(t, l)
	id := makeSeq(t, l, "s", steps(a, b, cc))
	gone(t, l, cc)
	if got := counts(t, l); got != (c.SequenceCounts{Confirmed: 1}) {
		t.Errorf("with a step missing: %+v", got)
	}
	if s, err := l.Sequence(ctx, id); err != nil || len(s.Steps) != 3 {
		t.Errorf("a missing step keeps its place: %+v %v", s, err)
	}
	_, err := l.RemoveMissing(ctx, []c.FileID{cc})
	testkit.Must(t, err)
	testkit.Must(t, l.MarkDeleted(ctx, []c.FileID{b}, t0))
	if _, err := l.Sequence(ctx, id); !errors.Is(err, c.ErrNoRow) {
		t.Errorf("a sequence of one step left on disk: %v", err)
	}
	if got := counts(t, l); got != (c.SequenceCounts{}) {
		t.Errorf("counts with one step left: %+v", got)
	}
}

func testBadSequencesAreRefusedWritingNothing(t *testing.T, l Store) {
	a, b, _ := fill(t, l)
	for _, bad := range []c.Sequence{
		{Name: "", Steps: steps(a, b)},
		{Name: "one", Steps: steps(a)},
		{Name: "twice", Steps: steps(a, a)},
		{Name: "role", Steps: []c.SequenceStep{{File: a, Role: "colour"}, {File: b}}},
	} {
		if _, err := l.MakeSequence(ctx, 0, bad); !errors.Is(err, c.ErrBadSequence) {
			t.Errorf("%+v: %v; want ErrBadSequence", bad, err)
		}
	}
	if _, err := l.MakeSequence(ctx, 0, c.Sequence{Name: "x", Steps: steps(a, 999)}); !errors.Is(err, c.ErrNoRow) {
		t.Errorf("an unknown file: %v", err)
	}
	if got := counts(t, l); got != (c.SequenceCounts{}) {
		t.Errorf("a refused sequence was written: %+v", got)
	}
	if err := l.RenameSequence(ctx, 0, 999, "x"); !errors.Is(err, c.ErrNoRow) {
		t.Errorf("renaming none: %v", err)
	}
}

func testSequenceStepsAreUndoneAndDoneAgain(t *testing.T, l Store) {
	f := undoSetUp(t, l)
	a, b, cc := f.files[0], f.files[1], f.files[2]
	roundTrip(t, l, f.files, "sequence.make", func(s c.StepID) error {
		_, err := l.MakeSequence(ctx, s, c.Sequence{Name: "coat", Steps: steps(a, b, cc)})
		return err
	})
	roundTrip(t, l, f.files, "sequence.steps", func(s c.StepID) error {
		return l.SetSequenceSteps(ctx, s, sequenceID(t, l, a), []c.SequenceStep{{File: cc, Role: c.RoleSketch}, {File: a}, {File: b, Role: c.RoleFinal}})
	})
	roundTrip(t, l, f.files, "sequence.rename", func(s c.StepID) error { return l.RenameSequence(ctx, s, sequenceID(t, l, a), "cape") })
	roundTrip(t, l, f.files, "sequence.make", func(s c.StepID) error {
		_, err := l.MakeSequence(ctx, s, c.Sequence{Name: "pair", Steps: steps(b, a)}) // cc's sequence goes
		return err
	})
	testkit.Must(t, l.SaveFoundSequences(ctx, []c.SequenceID{sequenceID(t, l, a)}, nil))
	testkit.Must(t, l.RejectSequence(ctx, 0, sequenceID(t, l, a)))
	testkit.Must(t, l.SaveFoundSequences(ctx, nil, []c.Sequence{{Name: "found", Steps: steps(a, cc)}}))
	roundTrip(t, l, f.files, "sequence.confirm", func(s c.StepID) error { return l.ConfirmSequence(ctx, s, sequenceID(t, l, a)) })
	roundTrip(t, l, f.files, "sequence.notStep", func(s c.StepID) error { return l.NotStep(ctx, s, sequenceID(t, l, a), cc) })
	makeSeq(t, l, "again", steps(a, b, cc))
	roundTrip(t, l, f.files, "sequence.reject", func(s c.StepID) error { return l.RejectSequence(ctx, s, sequenceID(t, l, a)) })
}

func testFoundSequencesNameTheirFinders(t *testing.T, l Store) {
	a, b, cc := fill(t, l)
	rules := []c.FinderRef{{Name: "rules", Version: 1}}
	both := []c.FinderRef{{Name: "rules", Version: 2}, {Name: "other", Version: 1}}
	testkit.Must(t, l.SaveFoundSequences(ctx, nil, []c.Sequence{{Name: "found", FoundBy: "name", FoundWith: rules, Steps: steps(a, b)}}))
	s, _ := seqOf(t, l, a)
	if !reflect.DeepEqual(s.FoundWith, rules) {
		t.Fatalf("found with %+v; want %+v", s.FoundWith, rules)
	}
	testkit.Must(t, l.SaveFoundSequences(ctx, nil, []c.Sequence{{ID: s.ID, FoundBy: "name,time", FoundWith: both}}))
	again, _ := seqOf(t, l, a)
	if again.ID != s.ID || again.FoundBy != "name,time" || !reflect.DeepEqual(again.FoundWith, both) || !reflect.DeepEqual(seqFiles(again), []c.FileID{a, b}) {
		t.Errorf("found again: %+v; want the signals and finders set, the steps left", again)
	}
	mine := makeSeq(t, l, "mine", steps(cc, scanOne(t, l, "/lib/a", "d.png", 5, "")))
	testkit.Must(t, l.SaveFoundSequences(ctx, nil, []c.Sequence{{ID: mine, FoundBy: "post", FoundWith: rules}}))
	if got, err := l.Sequence(ctx, mine); err != nil || got.FoundBy != c.FoundByOwner || len(got.FoundWith) != 0 {
		t.Errorf("a confirmed sequence took a finding's signals: %+v %v", got, err)
	}
}

func testFoldersAreDueForOtherFinders(t *testing.T, l Store) {
	markLibrary(t, l, "/lib")
	scanOne(t, l, "/lib/s", "a.png", 1, "")
	scanOne(t, l, "/lib/s", "b.png", 2, "")
	scanOne(t, l, "/lib/t", "c.png", 1, "")
	scanOne(t, l, "/lib/t", "d.png", 2, "")
	s, err := l.DirByPath(ctx, p("/lib/s"))
	testkit.Must(t, err)
	tt, err := l.DirByPath(ctx, p("/lib/t"))
	testkit.Must(t, err)
	rules := []c.FinderRef{{Name: "rules", Version: 1}}
	due := func(with []c.FinderRef) []c.DirID {
		got, err := l.SequenceDirsDue(ctx, with)
		testkit.Must(t, err)
		return got
	}
	if got := due(rules); !reflect.DeepEqual(got, []c.DirID{s.ID, tt.ID}) {
		t.Errorf("none looked at: %v", got)
	}
	testkit.Must(t, l.LookedAtSequences(ctx, s.ID, rules))
	if got := due(rules); !reflect.DeepEqual(got, []c.DirID{tt.ID}) {
		t.Errorf("one looked at: %v", got)
	}
	if got := due([]c.FinderRef{{Name: "rules", Version: 2}}); len(got) != 2 {
		t.Errorf("a new version: %v; want both", got)
	}
	testkit.Must(t, l.LookedAtSequences(ctx, s.ID, []c.FinderRef{{Name: "rules", Version: 2}}))
	if got := due(rules); len(got) != 2 {
		t.Errorf("looked at with another since: %v; want both", got)
	}
	if err := l.LookedAtSequences(ctx, 9999, rules); !errors.Is(err, c.ErrNoRow) {
		t.Errorf("an unknown folder: %v", err)
	}
}

func testSuggestedSequencesAreTheSurestFirst(t *testing.T, l Store) {
	a, b, cc := fill(t, l)
	d := scanOne(t, l, "/lib/b", "d.png", 5, "")
	e := scanOne(t, l, "/lib/b", "e.png", 6, "")
	f := scanOne(t, l, "/lib/b", "f.png", 7, "")
	g := scanOne(t, l, "/lib/b", "g.png", 8, "")
	testkit.Must(t, l.SaveFoundSequences(ctx, nil, []c.Sequence{
		{Name: "likely", FoundBy: "name", Confidence: 0.8, Steps: steps(a, b)},
		{Name: "sure", FoundBy: "name,likeness", Confidence: 0.95, Steps: steps(d, e)},
		{Name: "gone", FoundBy: "name", Confidence: 0.99, Steps: steps(f, g)},
	}))
	makeSeq(t, l, "mine", steps(cc, scanOne(t, l, "/lib/b", "h.png", 9, "")))
	testkit.Must(t, l.MarkMissing(ctx, []c.FileID{g}))
	got, err := l.SuggestedSequences(ctx)
	testkit.Must(t, err)
	names := make([]string, len(got))
	for i, s := range got {
		names[i] = s.Name
	}
	if !reflect.DeepEqual(names, []string{"sure", "likely"}) || got[0].Confidence != 0.95 || !reflect.DeepEqual(seqFiles(got[0]), []c.FileID{d, e}) {
		t.Fatalf("suggested %v (%+v); want sure then likely, without the one off disk or the owner's", names, got)
	}
	if n := counts(t, l); n.Suggested != len(got) {
		t.Errorf("counted %d suggested; listed %d", n.Suggested, len(got))
	}
	testkit.Must(t, l.SaveFoundSequences(ctx, nil, []c.Sequence{{ID: got[1].ID, FoundBy: "name,time", Confidence: 0.97}}))
	again, err := l.SuggestedSequences(ctx)
	testkit.Must(t, err)
	if len(again) != 2 || again[0].Name != "likely" || again[0].Confidence != 0.97 {
		t.Errorf("found again surer: %+v; want it first", again)
	}
}

func testMaybeSequencesAreKeptAndMarked(t *testing.T, l Store) {
	a, b, cc := fill(t, l)
	testkit.Must(t, l.SaveFoundSequences(ctx, nil, []c.Sequence{{Name: "maybe", FoundBy: "name", Confidence: 0.6, Maybe: true, Steps: steps(a, b, cc)}}))
	s, ok := seqOf(t, l, a)
	if !ok || !s.Maybe || s.Confidence != 0.6 {
		t.Fatalf("saved a maybe: %+v (%v); want it kept as one", s, ok)
	}
	marks, err := l.SequenceMarks(ctx, []c.FileID{a, b})
	testkit.Must(t, err)
	if !marks[a].Maybe || !marks[b].Maybe {
		t.Errorf("marks %+v; want them maybe", marks)
	}
	testkit.Must(t, l.SaveFoundSequences(ctx, nil, []c.Sequence{{ID: s.ID, FoundBy: "name,likeness", Confidence: 0.9}}))
	if again, _ := seqOf(t, l, a); again.Maybe || again.Confidence != 0.9 {
		t.Errorf("found sure in the background: %+v; want no longer a maybe", again)
	}
	testkit.Must(t, l.ConfirmSequence(ctx, 0, s.ID))
	if marks, _ := l.SequenceMarks(ctx, []c.FileID{a}); marks[a].Maybe {
		t.Errorf("a confirmed sequence marked maybe: %+v", marks[a])
	}
}

func testSequencesAreSearched(t *testing.T, l Store) {
	a, b, cc := fill(t, l)
	d := scanOne(t, l, "/lib/b", "d.png", 5, "")
	e := scanOne(t, l, "/lib/b", "e.png", 6, "")
	f := scanOne(t, l, "/lib/b", "f.png", 7, "")
	g := scanOne(t, l, "/lib/b", "g.png", 8, "")
	makeSeq(t, l, "Knight", steps(a, b))
	testkit.Must(t, l.SaveFoundSequences(ctx, nil, []c.Sequence{
		{Name: "tree", FoundBy: "name", Confidence: 0.8, Steps: steps(d, e)},
		{Name: "maybe", FoundBy: "name", Confidence: 0.6, Maybe: true, Steps: steps(f, g)},
	}))
	order := []c.SortBy{{Key: c.SortName, Ascending: true}}
	cases := []struct {
		name  string
		terms []c.SequenceTerm
		want  []c.FileID
	}{
		{"any", []c.SequenceTerm{{}}, []c.FileID{a, b, d, e}},
		{"confirmed", []c.SequenceTerm{{State: c.SequenceConfirmed}}, []c.FileID{a, b}},
		{"suggested", []c.SequenceTerm{{State: c.SequenceSuggested}}, []c.FileID{d, e}},
		{"by name in any case", []c.SequenceTerm{{Name: "knight"}}, []c.FileID{a, b}},
		{"not in one", []c.SequenceTerm{{Negated: true}}, []c.FileID{cc, f, g}},
		{"a name not there", []c.SequenceTerm{{Name: "dragon"}}, nil},
	}
	for _, tc := range cases {
		testkit.Same(t, tc.name, query(t, l, c.Query{Sequences: tc.terms, Order: order}), tc.want)
	}
}

func testConfirmedSequencesAreListed(t *testing.T, l Store) {
	a, b, cc := fill(t, l)
	d := scanOne(t, l, "/lib/b", "d.png", 5, "")
	e := scanOne(t, l, "/lib/b", "e.png", 6, "")
	mine := makeSeq(t, l, "mine", steps(a, b))
	gone := makeSeq(t, l, "gone", steps(cc, d))
	testkit.Must(t, l.SaveFoundSequences(ctx, nil, []c.Sequence{{Name: "found", FoundBy: "name", Confidence: 0.8, Steps: steps(e, scanOne(t, l, "/lib/b", "f.png", 7, ""))}}))
	testkit.Must(t, l.MarkMissing(ctx, []c.FileID{d}))
	got, err := l.ConfirmedSequences(ctx)
	testkit.Must(t, err)
	if len(got) != 1 || got[0].ID != mine || !reflect.DeepEqual(seqFiles(got[0]), []c.FileID{a, b}) {
		t.Errorf("confirmed %+v; want only %d, not %d with a step off disk or the suggestion", got, mine, gone)
	}
}

func testConfirmedSequencesFoldIntoTheirFirst(t *testing.T, l Store) {
	a, b, cc := fill(t, l)
	d := scanOne(t, l, "/lib/b", "d.png", 5, "")
	e := scanOne(t, l, "/lib/b", "e.png", 6, "")
	f := scanOne(t, l, "/lib/b", "f.png", 7, "")
	makeSeq(t, l, "knight", steps(b, a, cc))
	testkit.Must(t, l.SaveFoundSequences(ctx, nil, []c.Sequence{{Name: "tree", FoundBy: "name", Confidence: 0.8, Steps: steps(d, e)}}))
	order := []c.SortBy{{Key: c.SortName, Ascending: true}}
	testkit.Same(t, "folded", query(t, l, c.Query{FoldSequences: true, Order: order}), []c.FileID{b, d, e, f})
	testkit.Must(t, l.MarkMissing(ctx, []c.FileID{b}))
	testkit.Same(t, "the first step off disk", query(t, l, c.Query{FoldSequences: true, Order: order}), []c.FileID{a, d, e, f})
	testkit.Same(t, "not folded", query(t, l, c.Query{Order: order}), []c.FileID{a, cc, d, e, f})
}

// A sequence left with one step by a row folded away (a file that took
// back its row) is not read, and holds its last file from no sequence
// found next: the file is found again with the rest.
func testAStepLeftAloneIsFoundAgain(t *testing.T, l Store) {
	a := scanOne(t, l, "/lib/s", "a.png", 1, "")
	b := scanOne(t, l, "/lib/s", "b.png", 2, "")
	old := scanOne(t, l, "/lib/s", "c.png", 3, "m3")
	gone(t, l, old)
	moved := scanOne(t, l, "/lib/s", "d.png", 3, "m3")
	testkit.Must(t, l.SaveFoundSequences(ctx, nil, []c.Sequence{{Name: "s", Steps: steps(a, moved)}}))
	testkit.Must(t, l.AttachFile(ctx, moved, old))
	if s, ok := seqOf(t, l, a); ok {
		t.Fatalf("a sequence of one step is read: %+v", s)
	}
	testkit.Must(t, l.SaveFoundSequences(ctx, nil, []c.Sequence{{Name: "again", Steps: steps(a, old, b)}}))
	s, ok := seqOf(t, l, a)
	if !ok || !reflect.DeepEqual(seqFiles(s), []c.FileID{a, old, b}) {
		t.Errorf("found again: %+v %v; want the steps %v", s, ok, []c.FileID{a, old, b})
	}
}

// A sequence: term is its name in any case, letters beyond ASCII too.
func testSequencesAreSearchedInAnyCase(t *testing.T, l Store) {
	f := libFiles(t, l, 3)
	makeSeq(t, l, "Šaty Červené", steps(f[0], f[1]))
	for _, name := range []string{"Šaty Červené", "šaty červené", "ŠATY ČERVENÉ"} {
		q := c.Query{WholeLibrary: true, Sequences: []c.SequenceTerm{{Name: name}}, Order: []c.SortBy{{Key: c.SortName, Ascending: true}}}
		testkit.Same(t, name, query(t, l, q), f[:2])
	}
	q := c.Query{WholeLibrary: true, Sequences: []c.SequenceTerm{{Name: "šaty"}}}
	testkit.Same(t, "a part of a name", query(t, l, q), nil)
}

func testSequenceNotsAreListedAndAdded(t *testing.T, l Store) {
	a, b, cc := fill(t, l)
	all := func() []c.DuplicatePair {
		t.Helper()
		got, err := l.SequenceNotPairs(ctx)
		testkit.Must(t, err)
		return got
	}
	if got := all(); len(got) != 0 {
		t.Fatalf("pairs at first: %v", got)
	}
	testkit.Must(t, l.AddSequenceNots(ctx, 0, []c.DuplicatePair{{A: cc, B: a}, {A: a, B: a}, {A: b, B: cc}}))
	want := []c.DuplicatePair{c.PairOf(a, cc), c.PairOf(b, cc)}
	if got := all(); !reflect.DeepEqual(got, want) {
		t.Errorf("after adding: %v; want %v", got, want)
	}
	testkit.Must(t, l.AddSequenceNots(ctx, 0, []c.DuplicatePair{{A: a, B: cc}})) // kept already: once
	if err := l.AddSequenceNots(ctx, 0, []c.DuplicatePair{{A: a, B: b}, {A: a, B: 999}}); !errors.Is(err, c.ErrNoRow) {
		t.Errorf("a file not known: %v; want ErrNoRow", err)
	}
	if got := all(); !reflect.DeepEqual(got, want) {
		t.Errorf("after a refused add: %v; want %v", got, want)
	}
	nots, err := l.SequenceNots(ctx, []c.FileID{a, cc})
	testkit.Must(t, err)
	if !reflect.DeepEqual(nots, []c.DuplicatePair{c.PairOf(a, cc)}) {
		t.Errorf("read as the finder reads them: %v", nots)
	}
	step, err := l.NewStep(ctx, c.StepInfo{Action: "import"})
	testkit.Must(t, err)
	testkit.Must(t, l.AddSequenceNots(ctx, step, []c.DuplicatePair{{A: a, B: b}}))
	res, err := l.UndoStep(ctx, step)
	testkit.Must(t, err)
	if res.State != c.StepUndone {
		t.Fatalf("undo: %+v", res)
	}
	if got := all(); !reflect.DeepEqual(got, want) {
		t.Errorf("after the undo: %v; want %v", got, want)
	}
}

// SequencesIn lists, by ID, the sequences with a step right in the folder:
// one across two folders is in both, a folder above them has none.
func testSequencesInAFolderAreThoseWithAStep(t *testing.T, l Store) {
	a, b, cc := fill(t, l)
	d := scanOne(t, l, "/other", "d.png", 1, "")
	across := makeSeq(t, l, "across", steps(a, cc))
	out := makeSeq(t, l, "out", steps(d, b))
	for path, want := range map[string][]c.SequenceID{
		"/lib/a": {across, out}, "/lib/a/deep": {across}, "/other": {out}, "/lib": nil,
	} {
		dir, err := l.DirByPath(ctx, p(path))
		testkit.Must(t, err)
		got, err := l.SequencesIn(ctx, dir.ID)
		testkit.Must(t, err)
		ids := make([]c.SequenceID, 0, len(got))
		for _, s := range got {
			ids = append(ids, s.ID)
			if len(s.Steps) != 2 {
				t.Errorf("%s: sequence %d has the steps %+v, want both", path, s.ID, s.Steps)
			}
		}
		if !slices.Equal(ids, want) {
			t.Errorf("sequences in %s: %v, want %v", path, ids, want)
		}
	}
}
