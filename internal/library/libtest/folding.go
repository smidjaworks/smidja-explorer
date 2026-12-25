package libtest

import (
	"errors"
	"testing"

	"reflib/internal/testkit"

	c "reflib/internal/contracts"
)

// What a row keeps and drops when another file's row is folded into it:
// by an attach of a moved file, or by the removal of a duplicate.
var foldingTests = map[string]func(*testing.T, Store){
	"AttachKeepsTheFoundFilesAnswers":    testAttachKeepsTheFoundFilesAnswers,
	"AttachLeavesABatchOfTheOldFolder":   testAttachLeavesABatchOfTheOldFolder,
	"MergeHasTheKeptFileReadAgain":       testMergeHasTheKeptFileReadAgain,
	"MergeKeepsTheAnswersWithOthers":     testMergeKeepsTheAnswersWithOthers,
	"MergeGivesTheStepOfASequence":       testMergeGivesTheStepOfASequence,
	"MergeOfAStepIsUndone":               testMergeOfAStepIsUndone,
	"SaveBatchesRecountsWhatItTakesFrom": testSaveBatchesRecountsWhatItTakesFrom,
	"IdentityChoiceOfAnUnknownCandidate": testIdentityChoiceOfAnUnknownCandidate,
}

// The duplicate answers of a moved file go with it onto its row; the row's
// own answer for a pair wins, and an answer between the two goes.
func testAttachKeepsTheFoundFilesAnswers(t *testing.T, l Store) {
	old := scanOne(t, l, "/lib/old", "a.png", 10, "m1")
	x := scanOne(t, l, "/lib/old", "x.png", 10, "m1")
	y := scanOne(t, l, "/lib/old", "y.png", 10, "m1")
	testkit.Must(t, l.AnswerDuplicates(ctx, 0, []c.FileID{old, y}, c.AnswerNotSame))
	gone(t, l, old)
	moved := scanOne(t, l, "/lib/new", "a.png", 10, "m1")
	testkit.Must(t, l.AnswerDuplicates(ctx, 0, []c.FileID{moved, x, y}, c.AnswerKeepAll))
	testkit.Must(t, l.AnswerDuplicates(ctx, 0, []c.FileID{moved, old}, c.AnswerKeepAll))

	testkit.Must(t, l.AttachFile(ctx, moved, old))
	want := map[c.DuplicatePair]c.DuplicateAnswer{
		c.PairOf(old, x): c.AnswerKeepAll, c.PairOf(old, y): c.AnswerNotSame, c.PairOf(x, y): c.AnswerKeepAll,
	}
	if got := answers(t, l); !mapsEqual(got, want) {
		t.Errorf("answers %v, want %v", got, want)
	}
}

// A row that takes a moved file's place leaves an unlabelled batch of its
// old folder, which goes once empty; a labelled batch keeps it.
func testAttachLeavesABatchOfTheOldFolder(t *testing.T, l Store) {
	a := scanOne(t, l, "/lib/old", "a.png", 10, "m1")
	b := scanOne(t, l, "/lib/old", "b.png", 20, "m2")
	d, err := l.DirByPath(ctx, p("/lib/old"))
	testkit.Must(t, err)
	testkit.Must(t, l.SaveBatches(ctx, nil, []c.BatchGroup{group(0, d.ID, a)}))
	labelled, err := l.CreateBatch(ctx, c.Batch{Site: "pixiv", Dir: d.ID, Label: "trip"}, []c.FileID{b})
	testkit.Must(t, err)
	gone(t, l, a, b)
	testkit.Must(t, l.AttachFile(ctx, scanOne(t, l, "/lib/new", "a.png", 10, "m1"), a))
	testkit.Must(t, l.AttachFile(ctx, scanOne(t, l, "/lib/new", "b.png", 20, "m2"), b))
	all, err := l.Batches(ctx)
	testkit.Must(t, err)
	if len(all) != 1 || all[0].ID != labelled || all[0].FileCount != 1 {
		t.Errorf("batches %+v: only the labelled one, with its file", all)
	}
}

// The copy kept is read again, now that it holds the removed copy's
// sources; the removed copy's read goes, and the kept file leaves a batch
// of the removed copy's folder.
func testMergeHasTheKeptFileReadAgain(t *testing.T, l Store) {
	kept := scanOne(t, l, "/lib/a", "a.png", 10, "m1")
	removed := scanOne(t, l, "/lib/b", "a.png", 10, "m1")
	read(t, l, kept, "v1", "", "")
	read(t, l, removed, "v1", "pixiv", "https://pixiv.net/1")
	d, err := l.DirByPath(ctx, p("/lib/b"))
	testkit.Must(t, err)
	testkit.Must(t, l.SaveBatches(ctx, nil, []c.BatchGroup{group(0, d.ID, removed)}))
	testkit.Must(t, l.MarkDeleted(ctx, []c.FileID{removed}, t0))

	testkit.Must(t, l.MergeDuplicate(ctx, 0, removed, kept))
	unread, err := l.SourcesUnread(ctx, "v1", []c.FileID{kept, removed})
	testkit.Must(t, err)
	if len(unread) != 2 {
		t.Errorf("unread %v: the kept file to read again, the removed one with no read", unread)
	}
	if _, ok, err := l.SiteOf(ctx, removed); err != nil || ok {
		t.Errorf("the removed copy's read: %v %v", ok, err)
	}
	if all, err := l.Batches(ctx); err != nil || len(all) != 0 {
		t.Errorf("batches %+v %v: the kept file left the other folder's", all, err)
	}
}

// What the owner said of the removed copy and other files holds for the
// copy kept: not a duplicate, not alike, not in one sequence. An answer of
// the kept one stays, one between the two goes, and none names the removed.
func testMergeKeepsTheAnswersWithOthers(t *testing.T, l Store) {
	kept, removed := scanOne(t, l, "/lib", "a.png", 10, "m1"), scanOne(t, l, "/lib", "b.png", 10, "m1")
	x, y := scanOne(t, l, "/lib", "x.png", 11, "m2"), scanOne(t, l, "/lib", "y.png", 12, "m3")
	testkit.Must(t, l.AnswerDuplicates(ctx, 0, []c.FileID{removed, x}, c.AnswerNotSame))
	testkit.Must(t, l.AnswerDuplicates(ctx, 0, []c.FileID{removed, y}, c.AnswerNotSame))
	testkit.Must(t, l.AnswerDuplicates(ctx, 0, []c.FileID{kept, y}, c.AnswerKeepAll))
	testkit.Must(t, l.AnswerDuplicates(ctx, 0, []c.FileID{kept, removed}, c.AnswerKeepAll))
	testkit.Must(t, l.AddSequenceNots(ctx, 0, []c.DuplicatePair{c.PairOf(removed, x), c.PairOf(kept, removed), c.PairOf(kept, y), c.PairOf(removed, y)}))
	testkit.Must(t, l.DismissLookalikes(ctx, 0, x, []c.FileID{removed, kept}))
	testkit.Must(t, l.DismissLookalikes(ctx, 0, removed, []c.FileID{y, kept}))

	testkit.Must(t, l.MergeDuplicate(ctx, 0, removed, kept))
	want := map[c.DuplicatePair]c.DuplicateAnswer{c.PairOf(kept, x): c.AnswerNotSame, c.PairOf(kept, y): c.AnswerKeepAll}
	if got := answers(t, l); !mapsEqual(got, want) {
		t.Errorf("duplicate answers %v, want %v", got, want)
	}
	nots, err := l.SequenceNotPairs(ctx)
	testkit.Must(t, err)
	testkit.Same(t, "not in one sequence", nots, []c.DuplicatePair{c.PairOf(kept, x), c.PairOf(kept, y)})
	alike, err := l.LookalikeDismissed(ctx, nil)
	testkit.Must(t, err)
	testkit.Same(t, "not alike", alike, []c.LookalikePair{{File: kept, Anchor: x}, {File: y, Anchor: kept}})
}

// A removed copy's step of a sequence is the kept file's, in its place and
// with its role, unless the kept file is a step the owner confirmed; a
// sequence left with one picture goes.
func testMergeGivesTheStepOfASequence(t *testing.T, l Store) {
	f := libFiles(t, l, 8)
	roled := func(file c.FileID, role c.StepRole) c.SequenceStep { return c.SequenceStep{File: file, Role: role} }
	makeSeq(t, l, "knight", []c.SequenceStep{roled(f[0], c.RoleSketch), roled(f[1], c.RoleLines), roled(f[2], c.RoleFinal)})
	testkit.Must(t, l.MergeDuplicate(ctx, 0, f[1], f[3]))
	got, _ := seqOf(t, l, f[3])
	testkit.Same(t, "in the copy's place", seqFiles(got), []c.FileID{f[0], f[3], f[2]})
	if len(got.Steps) == 3 && got.Steps[1].Role != c.RoleLines {
		t.Errorf("the role is %q", got.Steps[1].Role)
	}
	if _, in := seqOf(t, l, f[1]); in {
		t.Error("the removed copy is still a step")
	}

	makeSeq(t, l, "dragon", steps(f[4], f[5], f[6]))
	testkit.Must(t, l.MergeDuplicate(ctx, 0, f[4], f[0])) // a step of its own already
	if own, _ := seqOf(t, l, f[0]); own.Name != "knight" {
		t.Errorf("the kept file's own sequence: %q", own.Name)
	}
	rest, _ := seqOf(t, l, f[5])
	testkit.Same(t, "without the copy", seqFiles(rest), []c.FileID{f[5], f[6]})
	testkit.Must(t, l.MergeDuplicate(ctx, 0, f[5], f[6]))
	if s, in := seqOf(t, l, f[6]); in {
		t.Errorf("a sequence of one picture: %+v", s)
	}
}

// The answers and the step go back to the copy with the undo of its
// removal.
func testMergeOfAStepIsUndone(t *testing.T, l Store) {
	f := libFiles(t, l, 5)
	makeSeq(t, l, "knight", steps(f[0], f[1], f[2]))
	testkit.Must(t, l.AnswerDuplicates(ctx, 0, []c.FileID{f[1], f[4]}, c.AnswerNotSame))
	testkit.Must(t, l.AddSequenceNots(ctx, 0, []c.DuplicatePair{c.PairOf(f[1], f[4])}))
	roundTrip(t, l, f, "dupes.remove", func(s c.StepID) error { return l.MergeDuplicate(ctx, s, f[1], f[3]) })
	roundTrip(t, l, f, "dupes.remove", func(s c.StepID) error { return l.MergeDuplicate(ctx, s, f[0], f[2]) })
}

// A grouping that takes files from a batch outside its scope recounts that
// batch, and deletes it once it has none.
func testSaveBatchesRecountsWhatItTakesFrom(t *testing.T, l Store) {
	markLibrary(t, l, "/lib")
	f, d := timed(t, l, "pixiv", 0, 1, 2)
	testkit.Must(t, l.SaveBatches(ctx, nil, []c.BatchGroup{group(0, d, f[0], f[1]), group(0, d, f[2])}))
	first, second := batchOf(t, l, f[0]).ID, batchOf(t, l, f[2]).ID
	testkit.Must(t, l.SaveBatches(ctx, []c.BatchID{second}, []c.BatchGroup{group(second, d, f[1], f[2])}))
	counts := func() map[c.BatchID]int {
		all, err := l.Batches(ctx)
		testkit.Must(t, err)
		out := map[c.BatchID]int{}
		for _, b := range all {
			out[b.ID] = b.FileCount
		}
		return out
	}
	if got, want := counts(), map[c.BatchID]int{first: 1, second: 2}; !mapsEqual(got, want) {
		t.Errorf("counts %v, want %v", got, want)
	}
	testkit.Must(t, l.SaveBatches(ctx, []c.BatchID{second}, []c.BatchGroup{group(second, d, f...)}))
	if got, want := counts(), map[c.BatchID]int{second: 3}; !mapsEqual(got, want) {
		t.Errorf("counts %v, want %v: the emptied batch goes", got, want)
	}
}

// A tie with a candidate that has no row is refused, as a tie of an
// unknown file is.
func testIdentityChoiceOfAnUnknownCandidate(t *testing.T, l Store) {
	a := scanOne(t, l, "/lib/one", "a.png", 10, "m1")
	gone(t, l, a)
	found := scanOne(t, l, "/lib/new", "a.png", 10, "m1")
	if err := l.AddIdentityChoice(ctx, found, []c.FileID{a, 9999}); !errors.Is(err, c.ErrNoRow) {
		t.Errorf("an unknown candidate: %v", err)
	}
	checkChoices(t, l, nil)
}
