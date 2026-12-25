package libtest

import (
	"testing"
	"time"

	"reflib/internal/testkit"

	c "reflib/internal/contracts"
)

// Undo beside the finder of sequences, which writes its suggestions and the
// steps it offers outside the log (ADR 0046 §3, 0061).
var foundUndoTests = map[string]func(*testing.T, Store){
	"MergeLeavesASuggestedStepToTheFinder":  testMergeLeavesASuggestedStepToTheFinder,
	"MergeIsUndoneAfterTheFinderWroteAgain": testMergeIsUndoneAfterTheFinderWroteAgain,
	"MergesInOneStepAreUndoneAfterAFinding": testMergesInOneStepAreUndoneAfterAFinding,
	"UndoBringsBackASequenceOfTheTwo":       testUndoBringsBackASequenceOfTheTwo,
	"UndoLeavesWhatTheOwnerConfirmedSince":  testUndoLeavesWhatTheOwnerConfirmedSince,
	"UndoLeavesASequenceConfirmedWithout":   testUndoLeavesASequenceConfirmedWithout,
	"UndoOfAMergeGivesBackAnOfferedStep":    testUndoOfAMergeGivesBackAnOfferedStep,
	"ANoIsSaidAgainAfterAFinding":           testANoIsSaidAgainAfterAFinding,
	"AYesOfASuggestionGoneIsNotDoneAgain":   testAYesOfASuggestionGoneIsNotDoneAgain,
	"ASuggestionOfDeletedFilesFreesTheRest": testASuggestionOfDeletedFilesFreesTheRest,
}

// finderSaves saves what the finder found, a sequence for each list of files, in
// place of the suggested sequences those files are in.
func finderSaves(t *testing.T, l Store, lists ...[]c.FileID) {
	t.Helper()
	var drop []c.SequenceID
	var add []c.Sequence
	for _, files := range lists {
		for _, f := range files {
			if s, ok := seqOf(t, l, f); ok && s.State == c.SequenceSuggested {
				drop = append(drop, s.ID)
			}
		}
		add = append(add, c.Sequence{Name: "found", Steps: steps(files...)})
	}
	testkit.Must(t, l.SaveFoundSequences(ctx, drop, add))
}

// inSeq checks the files of the sequence a file is in, and its state.
func inSeq(t *testing.T, l Store, what string, file c.FileID, state c.SequenceState, want ...c.FileID) {
	t.Helper()
	s, ok := seqOf(t, l, file)
	if !ok {
		t.Errorf("%s: file %d is in no sequence", what, file)
		return
	}
	testkit.Same(t, what, seqFiles(s), want)
	if s.State != state {
		t.Errorf("%s: the state is %q, want %q", what, s.State, state)
	}
}

// inNoSeq checks a file is in no sequence.
func inNoSeq(t *testing.T, l Store, what string, file c.FileID) {
	t.Helper()
	if s, ok := seqOf(t, l, file); ok {
		t.Errorf("%s: file %d is in %+v", what, file, s)
	}
}

// turned undoes (back) a step or does it again, which must not be blocked.
func turned(t *testing.T, l Store, step c.StepID, back bool) {
	t.Helper()
	turn, want := l.RedoStep, c.StepDone
	if back {
		turn, want = l.UndoStep, c.StepUndone
	}
	res, err := turn(ctx, step)
	testkit.Must(t, err)
	if res.State != want {
		t.Fatalf("the turn: %+v, want %s", res, want)
	}
}

// removeCopy deletes a file and folds it into the one kept, in the step.
func removeCopy(t *testing.T, l Store, step c.StepID, removed, kept c.FileID) {
	t.Helper()
	testkit.Must(t, l.MarkDeleted(ctx, []c.FileID{removed}, t0))
	testkit.Must(t, l.MergeDuplicate(ctx, step, removed, kept))
}

// A suggested step of a removed copy is no step of the kept file's, so a
// finding after the removal does not stand in the way of its undo.
func testMergeLeavesASuggestedStepToTheFinder(t *testing.T, l Store) {
	f := libFiles(t, l, 3)
	kept, removed, x := f[0], f[1], f[2]
	finderSaves(t, l, []c.FileID{removed, x})
	testkit.Must(t, l.SetNote(ctx, 0, removed, "hands"))
	s := newStep(t, l, "dupes.remove")
	removeCopy(t, l, s, removed, kept)
	inNoSeq(t, l, "the kept file, before the finder looks again", kept)
	finderSaves(t, l, []c.FileID{kept, x})
	inSeq(t, l, "found again", kept, c.SequenceSuggested, kept, x)
	turned(t, l, s, true)
	if n := fileOf(t, l, removed).Note; n != "hands" {
		t.Errorf("the note after the undo: %q", n)
	}
	turned(t, l, s, false)
}

// The kept file left a suggestion for the copy's confirmed step, and the
// finder used what was left of it: the undo gives the confirmed step back
// and the suggestion with it, and the redo takes both again.
func testMergeIsUndoneAfterTheFinderWroteAgain(t *testing.T, l Store) {
	f := libFiles(t, l, 5)
	kept, removed, other, x, y := f[0], f[1], f[2], f[3], f[4]
	makeSeq(t, l, "knight", steps(removed, other))
	finderSaves(t, l, []c.FileID{kept, x})
	s := newStep(t, l, "dupes.remove")
	testkit.Must(t, l.MergeDuplicate(ctx, s, removed, kept))
	inSeq(t, l, "the copy's place", kept, c.SequenceConfirmed, kept, other)
	finderSaves(t, l, []c.FileID{x, y})

	turned(t, l, s, true)
	inSeq(t, l, "the copy's step back", removed, c.SequenceConfirmed, removed, other)
	inSeq(t, l, "the suggestion back", kept, c.SequenceSuggested, kept, x)
	inNoSeq(t, l, "the one left alone", y)

	finderSaves(t, l, []c.FileID{kept, x, y})
	turned(t, l, s, false)
	inSeq(t, l, "done again", kept, c.SequenceConfirmed, kept, other)
}

// One copy whose suggestion the finder wrote again does not keep the
// others of its step from their undo.
func testMergesInOneStepAreUndoneAfterAFinding(t *testing.T, l Store) {
	f := libFiles(t, l, 8)
	makeSeq(t, l, "knight", steps(f[1], f[2]))
	finderSaves(t, l, []c.FileID{f[0], f[3], f[4]}, []c.FileID{f[6], f[7]})
	testkit.Must(t, l.SetNote(ctx, 0, f[6], "hands"))
	s := newStep(t, l, "dupes.keep_suggested")
	testkit.Must(t, l.MergeDuplicate(ctx, s, f[1], f[0]))
	testkit.Must(t, l.MergeDuplicate(ctx, s, f[6], f[5]))
	finderSaves(t, l, []c.FileID{f[3], f[4], f[7]})
	turned(t, l, s, true)
	if back, given := fileOf(t, l, f[6]).Note, fileOf(t, l, f[5]).Note; back != "hands" || given != "" {
		t.Errorf("the notes after the undo: %q, %q", back, given)
	}
	inSeq(t, l, "the step back", f[1], c.SequenceConfirmed, f[1], f[2])
	inSeq(t, l, "the finder's own", f[3], c.SequenceSuggested, f[3], f[4], f[7])
}

// A confirmed sequence of the two copies went with the removal; one the
// finder made after it is not taken for it.
func testUndoBringsBackASequenceOfTheTwo(t *testing.T, l Store) {
	f := libFiles(t, l, 3)
	kept, removed, x := f[0], f[1], f[2]
	pair := makeSeq(t, l, "knight", steps(kept, removed))
	s := newStep(t, l, "dupes.remove")
	testkit.Must(t, l.MergeDuplicate(ctx, s, removed, kept))
	inNoSeq(t, l, "a sequence of one", kept)
	finderSaves(t, l, []c.FileID{kept, x})
	if id := sequenceID(t, l, x); id == pair {
		t.Errorf("the new sequence has the ID %d of the one gone", id)
	}
	turned(t, l, s, true)
	inSeq(t, l, "the pair back", kept, c.SequenceConfirmed, kept, removed)
	inNoSeq(t, l, "the one left alone", x)
}

// What the finder made of the files left, and the owner confirmed, stays
// as it is; the rest of the step is undone.
func testUndoLeavesWhatTheOwnerConfirmedSince(t *testing.T, l Store) {
	f := libFiles(t, l, 5)
	kept, removed, other, x, y := f[0], f[1], f[2], f[3], f[4]
	makeSeq(t, l, "knight", steps(removed, other))
	finderSaves(t, l, []c.FileID{kept, x})
	s := newStep(t, l, "dupes.remove")
	testkit.Must(t, l.MergeDuplicate(ctx, s, removed, kept))
	finderSaves(t, l, []c.FileID{x, y})
	testkit.Must(t, l.ConfirmSequence(ctx, 0, sequenceID(t, l, x)))
	turned(t, l, s, true)
	inSeq(t, l, "the copy's step back", removed, c.SequenceConfirmed, removed, other)
	inSeq(t, l, "the owner's since", x, c.SequenceConfirmed, x, y)
	inNoSeq(t, l, "a suggestion of one", kept)
}

// A suggestion the owner confirmed after the kept file left it is not
// given that file back.
func testUndoLeavesASequenceConfirmedWithout(t *testing.T, l Store) {
	f := libFiles(t, l, 5)
	kept, removed, other, x, y := f[0], f[1], f[2], f[3], f[4]
	makeSeq(t, l, "knight", steps(removed, other))
	finderSaves(t, l, []c.FileID{kept, x, y})
	s := newStep(t, l, "dupes.remove")
	testkit.Must(t, l.MergeDuplicate(ctx, s, removed, kept))
	testkit.Must(t, l.ConfirmSequence(ctx, 0, sequenceID(t, l, x)))
	turned(t, l, s, true)
	inSeq(t, l, "the copy's step back", removed, c.SequenceConfirmed, removed, other)
	inSeq(t, l, "the owner's since", x, c.SequenceConfirmed, x, y)
	inNoSeq(t, l, "the kept file", kept)
}

// A step offered to a confirmed sequence is the finder's too: one of the
// kept file gives way and comes back, whatever was offered since.
func testUndoOfAMergeGivesBackAnOfferedStep(t *testing.T, l Store) {
	f := libFiles(t, l, 6)
	kept, removed, other := f[0], f[1], f[2]
	makeSeq(t, l, "knight", steps(removed, other))
	dragon := makeSeq(t, l, "dragon", steps(f[3], f[4]))
	offer := func(files ...c.FileID) {
		testkit.Must(t, l.SaveFoundSequences(ctx, []c.SequenceID{dragon}, []c.Sequence{{ID: dragon, Steps: steps(files...)}}))
	}
	offer(kept)
	s := newStep(t, l, "dupes.remove")
	testkit.Must(t, l.MergeDuplicate(ctx, s, removed, kept))
	inSeq(t, l, "the copy's place", kept, c.SequenceConfirmed, kept, other)
	offer(f[5])
	turned(t, l, s, true)
	inSeq(t, l, "the copy's step back", removed, c.SequenceConfirmed, removed, other)
	if got, ok := seqOf(t, l, kept); !ok || got.ID != dragon || len(got.Steps) != 4 {
		t.Errorf("the offered step: %+v, %v", got, ok)
	}
}

// A No undone is said again though the finder suggested the files anew:
// the suggestion made since goes.
func testANoIsSaidAgainAfterAFinding(t *testing.T, l Store) {
	f := libFiles(t, l, 3)
	finderSaves(t, l, f[:2])
	s := newStep(t, l, "sequence.reject")
	testkit.Must(t, l.RejectSequence(ctx, s, sequenceID(t, l, f[0])))
	finderSaves(t, l, f[1:])
	turned(t, l, s, true)
	inSeq(t, l, "suggested again", f[0], c.SequenceSuggested, f[0], f[1])
	finderSaves(t, l, f[:2])
	turned(t, l, s, false)
	inNoSeq(t, l, "after the No", f[0])
	nots, err := l.SequenceNotPairs(ctx)
	testkit.Must(t, err)
	testkit.Same(t, "not in one sequence", nots, []c.DuplicatePair{c.PairOf(f[0], f[1])})
}

// A Yes to a suggestion the finder dropped since is refused: done again it
// would be a sequence of the owner's with no steps.
func testAYesOfASuggestionGoneIsNotDoneAgain(t *testing.T, l Store) {
	f := libFiles(t, l, 2)
	finderSaves(t, l, f)
	s := newStep(t, l, "sequence.confirm")
	testkit.Must(t, l.ConfirmSequence(ctx, s, sequenceID(t, l, f[0])))
	turned(t, l, s, true)
	finderSaves(t, l, f)
	res, err := l.RedoStep(ctx, s)
	testkit.Must(t, err)
	if res.State != c.StepBlocked {
		t.Errorf("done again: %+v", res)
	}
	inSeq(t, l, "the finder's own", f[0], c.SequenceSuggested, f...)
}

// A suggestion left with one file not deleted goes at the next finding, so
// that file can be found with others; a confirmed sequence waits for its
// deleted file to come back.
func testASuggestionOfDeletedFilesFreesTheRest(t *testing.T, l Store) {
	f := libFiles(t, l, 5)
	finderSaves(t, l, f[:2])
	makeSeq(t, l, "knight", steps(f[3], f[4]))
	testkit.Must(t, l.MarkDeleted(ctx, []c.FileID{f[0], f[3]}, t0.Add(time.Hour)))
	testkit.Must(t, l.SaveFoundSequences(ctx, nil, []c.Sequence{{Name: "again", Steps: steps(f[1], f[2])}, {Name: "no", Steps: steps(f[4], f[2])}}))
	inSeq(t, l, "found with another", f[1], c.SequenceSuggested, f[1], f[2])
	inNoSeq(t, l, "the confirmed one's last", f[4])
}
