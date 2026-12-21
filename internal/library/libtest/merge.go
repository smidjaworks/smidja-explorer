package libtest

import (
	"errors"
	"math"
	"reflect"
	"slices"
	"testing"

	"reflib/internal/testkit"

	c "reflib/internal/contracts"
)

// mergeTests are the tests of the merge's store methods and the review
// screen's (ADR 0045); Run runs them with the rest.
var mergeTests = map[string]func(*testing.T, Store){
	"EvidenceWritesMarkFilesDue":          testEvidenceWritesMarkFilesDue,
	"EvidenceIsRewrittenForManyFiles":     testEvidenceIsRewrittenForManyFiles,
	"MergeDueTakesLibraryFilesFrontFirst": testMergeDueTakesLibraryFilesFrontFirst,
	"ALaterMarkOutlivesTheMerge":          testALaterMarkOutlivesTheMerge,
	"IsMergeDueSaysWhatWaits":             testIsMergeDueSaysWhatWaits,
	"CountMergeDueCountsWhatWaits":        testCountMergeDueCountsWhatWaits,
	"SaveMergesReplacesOnlyItsOwn":        testSaveMergesReplacesOnlyItsOwn,
	"MergeInputsReadEvidenceAndDecided":   testMergeInputsReadEvidenceAndDecided,
	"ReviewIsCountedAndGrouped":           testReviewIsCountedAndGrouped,
	"SettleTagsAnswersEveryFileAtOnce":    testSettleTagsAnswersEveryFileAtOnce,
	"AVocabularyChangeMarksWhatItTouches": testAVocabularyChangeMarksWhatItTouches,
	"IgnoredNamesAreKept":                 testIgnoredNamesAreKept,
	"AConfirmInReviewIsFoundByTag":        testAConfirmInReviewIsFoundByTag,
	"ReviewGroupsCarryScoreSiteProducers": testReviewGroupsCarryScoreSiteProducers,
}

// libFiles makes n files in the library folder /lib, a.png, b.png, ...
func libFiles(t *testing.T, l Store, n int) []c.FileID {
	t.Helper()
	markLibrary(t, l, "/lib")
	out := make([]c.FileID, n)
	for i := range n {
		out[i] = scanOne(t, l, "/lib", string(rune('a'+i))+".png", int64(i+1), "")
	}
	return out
}

// due lists the files due, in the order of the take.
func mergeDueFiles(t *testing.T, l Store) []c.FileID {
	t.Helper()
	tickets, err := l.MergeDue(ctx, 100)
	testkit.Must(t, err)
	out := []c.FileID{}
	for _, tk := range tickets {
		out = append(out, tk.File)
	}
	return out
}

// mergeAll saves an empty merge for every file due: none is due after.
func mergeAll(t *testing.T, l Store) {
	t.Helper()
	tickets, err := l.MergeDue(ctx, 100)
	testkit.Must(t, err)
	out := make([]c.MergeOutput, len(tickets))
	for i, tk := range tickets {
		out[i] = c.MergeOutput{File: tk.File, Mark: tk.Mark}
	}
	_, err = l.SaveMerges(ctx, out)
	testkit.Must(t, err)
}

func rawRow(file c.FileID, producer string) c.Evidence {
	return c.Evidence{File: file, Producer: producer, Kind: c.EvidenceRawTags, Payload: []byte(`[]`)}
}

func testEvidenceWritesMarkFilesDue(t *testing.T, l Store) {
	ids := libFiles(t, l, 4)
	mergeAll(t, l)
	testkit.Same(t, "nothing written", mergeDueFiles(t, l), []c.FileID{})
	testkit.Must(t, l.PutEvidence(ctx, []c.Evidence{rawRow(ids[0], c.ProducerMetadata)}))
	testkit.Must(t, l.SaveSourceRead(ctx, c.SourceRead{File: ids[1], Version: "v1"}))
	testkit.Same(t, "after evidence and a read", mergeDueFiles(t, l), ids[:2])
	mergeAll(t, l)
	testkit.Must(t, l.UpsertScan(ctx, p("/lib"), []c.ScanEntry{entry("c.png", 99, t0)})) // its content changed
	testkit.Same(t, "after a change of content", mergeDueFiles(t, l), ids[2:3])
	mergeAll(t, l)
	testkit.Must(t, l.MergeDuplicate(ctx, 0, ids[3], ids[0]))
	testkit.Same(t, "after a duplicate's fold", mergeDueFiles(t, l), ids[:1])
}

// RewriteEvidence drops and puts the evidence of many files at once,
// marks them for the merge, and passes over unknown files; EvidenceOf
// reads one producer's evidence of many files.
func testEvidenceIsRewrittenForManyFiles(t *testing.T, l Store) {
	ids := libFiles(t, l, 4)
	row := func(file c.FileID, model string) c.Evidence {
		return c.Evidence{File: file, Producer: c.ProducerClassifier, Model: model, Kind: c.EvidenceTagScores, Payload: []byte(`{"tags":[1],"scores":[500]}`)}
	}
	testkit.Must(t, l.PutEvidence(ctx, []c.Evidence{
		row(ids[0], "a"), row(ids[0], "b"), row(ids[1], "a"), rawRow(ids[1], c.ProducerSidecar),
	}))
	mergeAll(t, l)
	testkit.Must(t, l.RewriteEvidence(ctx,
		[]c.Evidence{row(ids[2], "a"), row(9999, "a")},
		[]c.EvidenceDrop{{File: ids[0], Producer: c.ProducerClassifier, Model: "a"}, {File: 9999, Producer: c.ProducerClassifier, Model: "a"}},
	))
	testkit.Same(t, "marked for the merge", mergeDueFiles(t, l), []c.FileID{ids[0], ids[2]})
	got, err := l.EvidenceOf(ctx, c.ProducerClassifier, []c.FileID{ids[0], ids[1], ids[2], ids[3], 9999})
	testkit.Must(t, err)
	models := map[c.FileID][]string{}
	for f, rows := range got {
		for _, e := range rows {
			if e.File != f || e.Producer != c.ProducerClassifier {
				t.Errorf("file %d read a row of file %d by %s", f, e.File, e.Producer)
			}
			models[f] = append(models[f], e.Model)
		}
	}
	want := map[c.FileID][]string{ids[0]: {"b"}, ids[1]: {"a"}, ids[2]: {"a"}}
	if !reflect.DeepEqual(models, want) {
		t.Errorf("classifier evidence after the rewrite %v, want %v", models, want)
	}
	if one, err := l.EvidenceFor(ctx, ids[1]); err != nil || len(one) != 2 {
		t.Errorf("another producer's row was touched: %v %v", one, err)
	}
}

func testMergeDueTakesLibraryFilesFrontFirst(t *testing.T, l Store) {
	ids := libFiles(t, l, 3)
	outside := scanOne(t, l, "/elsewhere", "o.png", 1, "")
	mergeAll(t, l)
	testkit.Must(t, l.MarkMergeDue(ctx, []c.FileID{ids[0], outside, ids[1]}, false))
	testkit.Must(t, l.MarkMergeDue(ctx, []c.FileID{ids[2]}, true))
	testkit.Must(t, l.MarkMergeDue(ctx, []c.FileID{999}, true)) // unknown: left out
	testkit.Same(t, "front first, outside dropped", mergeDueFiles(t, l), []c.FileID{ids[2], ids[0], ids[1]})
	testkit.Must(t, l.MarkMergeDue(ctx, []c.FileID{ids[2]}, false))
	testkit.Same(t, "front is kept", mergeDueFiles(t, l)[:1], ids[2:3])
	mergeAll(t, l)
	testkit.Must(t, l.MarkAllMergeDue(ctx))
	testkit.Same(t, "every library file", mergeDueFiles(t, l), ids)
	mergeAll(t, l)
	testkit.Must(t, l.MarkMergeDue(ctx, []c.FileID{ids[2], ids[0], ids[1]}, false))
	testkit.Same(t, "one call, by ID", mergeDueFiles(t, l), ids)
}

func testALaterMarkOutlivesTheMerge(t *testing.T, l Store) {
	ids := libFiles(t, l, 1)
	testkit.Must(t, l.MarkMergeDue(ctx, ids, false))
	tickets, err := l.MergeDue(ctx, 10)
	testkit.Must(t, err)
	testkit.Must(t, l.MarkMergeDue(ctx, ids, false)) // new evidence while it merged
	_, err = l.SaveMerges(ctx, []c.MergeOutput{{File: ids[0], Mark: tickets[0].Mark}})
	testkit.Must(t, err)
	testkit.Same(t, "marked again meanwhile", mergeDueFiles(t, l), ids)
	mergeAll(t, l)
	testkit.Same(t, "merged with the new mark", mergeDueFiles(t, l), []c.FileID{})
}

// isDue says whether a file waits for the merge.
func isDue(t *testing.T, l Store, file c.FileID) bool {
	t.Helper()
	due, err := l.IsMergeDue(ctx, file)
	testkit.Must(t, err)
	return due
}

func testIsMergeDueSaysWhatWaits(t *testing.T, l Store) {
	ids := libFiles(t, l, 2)
	outside := scanOne(t, l, "/elsewhere", "o.png", 1, "")
	testkit.Must(t, l.MarkMergeDue(ctx, ids, false))
	if !isDue(t, l, ids[0]) {
		t.Error("a marked library file is not due")
	}
	mergeAll(t, l)
	if isDue(t, l, ids[0]) || isDue(t, l, ids[1]) {
		t.Error("a merged file is due")
	}
	testkit.Must(t, l.MarkMergeDue(ctx, []c.FileID{ids[1], outside}, false))
	if !isDue(t, l, ids[1]) || isDue(t, l, ids[0]) {
		t.Error("only the file marked is due")
	}
	if isDue(t, l, outside) || isDue(t, l, 999) {
		t.Error("a file outside the library, or an unknown one, is due")
	}
	testkit.Same(t, "asking drops no mark", mergeDueFiles(t, l), ids[1:2])
}

func testCountMergeDueCountsWhatWaits(t *testing.T, l Store) {
	ids := libFiles(t, l, 3)
	outside := scanOne(t, l, "/elsewhere", "o.png", 1, "")
	mergeAll(t, l)
	count := func() int {
		t.Helper()
		n, err := l.CountMergeDue(ctx)
		testkit.Must(t, err)
		return n
	}
	if n := count(); n != 0 {
		t.Errorf("due after the merge: %d, want 0", n)
	}
	testkit.Must(t, l.MarkMergeDue(ctx, []c.FileID{ids[0], ids[2], outside}, false))
	if n := count(); n != 2 {
		t.Errorf("due: %d, want the 2 library files marked", n)
	}
	testkit.Same(t, "counting drops no mark", mergeDueFiles(t, l), []c.FileID{ids[0], ids[2]})
}

// suggestion is a merge's suggestion of a tag.
func suggestion(tag c.TagID, conf float32) c.TagAssignment {
	return c.TagAssignment{Tag: tag, Confidence: conf, Producers: []string{c.ProducerSidecar}}
}

func testSaveMergesReplacesOnlyItsOwn(t *testing.T, l Store) {
	ids := libFiles(t, l, 2)
	tags := makeTags(t, l, "kept", "rejected", "old", "new")
	testkit.Must(t, l.SetState(ctx, 0, ids[:1], tags[0], c.TagConfirmed))
	testkit.Must(t, l.SetState(ctx, 0, ids[:1], tags[1], c.TagRejected))
	first := c.MergeResult{
		Assignments: []c.TagAssignment{suggestion(tags[2], 0.8)},
		Review:      []c.ReviewItem{{Kind: c.ReviewUnresolved, Key: "neko", Score: 0.8}},
	}
	changed, err := l.SaveMerges(ctx, []c.MergeOutput{{File: ids[0], Result: first}, {File: ids[1], Result: first}})
	testkit.Must(t, err)
	testkit.Same(t, "first merge", changed, ids)
	changed, err = l.SaveMerges(ctx, []c.MergeOutput{{File: ids[0], Result: first}, {File: 999, Result: first}})
	testkit.Must(t, err)
	testkit.Same(t, "the same again", changed, []c.FileID{})
	stated := first
	stated.Review = []c.ReviewItem{{Kind: c.ReviewUnresolved, Key: "neko", Score: 0.8, KindSource: c.KindStated}}
	changed, err = l.SaveMerges(ctx, []c.MergeOutput{{File: ids[0], Result: stated}})
	testkit.Must(t, err)
	testkit.Same(t, "only where the kind comes from", changed, ids[:1])
	second := c.MergeResult{Assignments: []c.TagAssignment{
		suggestion(tags[0], 0.9), suggestion(tags[1], 0.9), suggestion(tags[3], 0.7),
	}}
	changed, err = l.SaveMerges(ctx, []c.MergeOutput{{File: ids[0], Result: second}})
	testkit.Must(t, err)
	testkit.Same(t, "second merge", changed, ids[:1])
	got, err := l.Assignments(ctx, ids[0])
	testkit.Must(t, err)
	states := map[c.TagID]c.TagState{}
	for _, a := range got {
		states[a.Tag] = a.State
	}
	want := map[c.TagID]c.TagState{tags[0]: c.TagConfirmed, tags[1]: c.TagRejected, tags[3]: c.TagSuggested}
	if !reflect.DeepEqual(states, want) {
		t.Errorf("states %v, want %v", states, want)
	}
	if items, _ := l.ReviewOf(ctx, ids[0]); len(items) != 0 {
		t.Errorf("the old items stayed: %v", items)
	}
}

func testMergeInputsReadEvidenceAndDecided(t *testing.T, l Store) {
	ids := libFiles(t, l, 2)
	tags := makeTags(t, l, "kept", "maybe")
	testkit.Must(t, l.SetState(ctx, 0, ids[:1], tags[0], c.TagConfirmed))
	_, err := l.SaveMerges(ctx, []c.MergeOutput{{File: ids[0], Result: c.MergeResult{Assignments: []c.TagAssignment{suggestion(tags[1], 0.7)}}}})
	testkit.Must(t, err)
	testkit.Must(t, l.PutEvidence(ctx, []c.Evidence{rawRow(ids[0], c.ProducerSidecar), rawRow(ids[0], c.ProducerMetadata)}))
	in, err := l.MergeInputs(ctx, []c.FileID{ids[1], 999, ids[0]})
	testkit.Must(t, err)
	if len(in) != 2 || in[0].File != ids[1] || in[1].File != ids[0] {
		t.Fatalf("inputs %+v", in)
	}
	if len(in[0].Evidence) != 0 || len(in[0].Decided) != 0 {
		t.Errorf("an empty file has %+v", in[0])
	}
	if len(in[1].Evidence) != 2 || len(in[1].Decided) != 1 || in[1].Decided[0].Tag != tags[0] {
		t.Errorf("the file read %+v", in[1])
	}
}

// reviewFixture gives three library files suggestions, an unsure item, a
// conflict and new names, and one file outside the library the same.
func reviewFixture(t *testing.T, l Store) ([]c.FileID, []c.TagID) {
	t.Helper()
	ids := libFiles(t, l, 3)
	outside := scanOne(t, l, "/elsewhere", "o.png", 1, "")
	tags := makeTags(t, l, "portrait", "hands", "alpha", "beta")
	conflict := c.ReviewItem{
		Kind: c.ReviewConflict, Type: c.TagArtist, Key: c.ReviewKey(tags[2:4]), Score: 0.8,
		Candidates: []c.TagAssignment{suggestion(tags[2], 0.8), suggestion(tags[3], 0.8)},
	}
	unsure := c.ReviewItem{
		Kind: c.ReviewUnsure, Type: c.TagGeneral, Key: c.ReviewKey(tags[1:2]), Score: 0.5,
		Candidates: []c.TagAssignment{suggestion(tags[1], 0.5)},
	}
	name := func(key string, score float32) c.ReviewItem {
		return c.ReviewItem{Kind: c.ReviewUnresolved, Type: c.TagGeneral, Key: key, Score: score, Proposed: &c.Tag{Type: c.TagGeneral, Name: key}}
	}
	out := []c.MergeOutput{
		{File: ids[0], Result: c.MergeResult{Assignments: []c.TagAssignment{suggestion(tags[0], 0.9)}, Review: []c.ReviewItem{conflict, name("neko", 0.8)}}},
		{File: ids[1], Result: c.MergeResult{Assignments: []c.TagAssignment{suggestion(tags[0], 0.7)}, Review: []c.ReviewItem{unsure, name("neko", 0.6)}}},
		{File: ids[2], Result: c.MergeResult{Review: []c.ReviewItem{conflict, name("inu", 0.8)}}},
		{File: outside, Result: c.MergeResult{Assignments: []c.TagAssignment{suggestion(tags[0], 0.9)}, Review: []c.ReviewItem{conflict, unsure}}},
	}
	_, err := l.SaveMerges(ctx, out)
	testkit.Must(t, err)
	return ids, tags
}

func testReviewIsCountedAndGrouped(t *testing.T, l Store) {
	ids, tags := reviewFixture(t, l)
	counts, err := l.ReviewCounts(ctx, c.NsfwAll)
	testkit.Must(t, err)
	if want := (c.ReviewCounts{Suggested: 2, Unsure: 1, Conflicts: 2, NewNames: 2, Files: 3}); counts != want {
		t.Errorf("counts %+v, want %+v", counts, want)
	}
	groups, total, err := l.ReviewGroups(ctx, c.ReviewUnresolved, c.ReviewFilter{}, 0, 10)
	testkit.Must(t, err)
	want := []c.ReviewGroup{
		{Kind: c.ReviewUnresolved, Key: "neko", Type: c.TagGeneral, Name: "neko", Files: 2, Score: 0.7, Sample: ids[0]},
		{Kind: c.ReviewUnresolved, Key: "inu", Type: c.TagGeneral, Name: "inu", Files: 1, Score: 0.8, Sample: ids[2]},
	}
	for i := range groups {
		groups[i].Score = float32(math.Round(float64(groups[i].Score)*1000) / 1000)
	}
	if total != 2 || !reflect.DeepEqual(groups, want) {
		t.Errorf("new names %+v (%d), want %+v", groups, total, want)
	}
	groups, total, err = l.ReviewGroups(ctx, c.ReviewSuggested, c.ReviewFilter{}, 0, 1)
	testkit.Must(t, err)
	if total != 1 || len(groups) != 1 || groups[0].Key != c.ReviewKey(tags[:1]) || groups[0].Files != 2 || groups[0].Type != c.TagGeneral {
		t.Errorf("suggestions %+v (%d)", groups, total)
	}
	files, err := l.ReviewGroupFiles(ctx, c.ReviewSuggested, c.ReviewKey(tags[:1]))
	testkit.Must(t, err)
	if len(files) != 2 || files[0].File != ids[0] || files[0].Score != 0.9 || files[1].File != ids[1] {
		t.Errorf("the files of a suggestion %+v", files)
	}
	files, err = l.ReviewGroupFiles(ctx, c.ReviewConflict, c.ReviewKey(tags[2:4]))
	testkit.Must(t, err)
	if len(files) != 2 || files[0].File != ids[0] || files[1].File != ids[2] || files[0].Item == 0 {
		t.Errorf("the files of a conflict %+v", files)
	}
	items, err := l.ReviewOf(ctx, ids[1])
	testkit.Must(t, err)
	if len(items) != 2 || items[0].Kind != c.ReviewUnsure || items[0].Key != c.ReviewKey(tags[1:2]) || items[0].Score != 0.5 {
		t.Errorf("the items of a file %+v", items)
	}
}

func testSettleTagsAnswersEveryFileAtOnce(t *testing.T, l Store) {
	ids, tags := reviewFixture(t, l)
	// Confirm the suggestion on both files and the unsure tag on its file.
	testkit.Must(t, l.SettleTags(ctx, 0, ids[:2], []c.TagDecision{{Tag: tags[0], State: c.TagConfirmed}, {Tag: tags[1], State: c.TagConfirmed}}))
	// The conflict: it is alpha.
	testkit.Must(t, l.SettleTags(ctx, 0, []c.FileID{ids[0], ids[2], 999}, []c.TagDecision{
		{Tag: tags[2], State: c.TagConfirmed}, {Tag: tags[3], State: c.TagRejected},
	}))
	if err := l.SettleTags(ctx, 0, ids, []c.TagDecision{{Tag: 999, State: c.TagConfirmed}}); !errors.Is(err, c.ErrNoRow) {
		t.Errorf("an unknown tag: %v", err)
	}
	a, err := l.Assignments(ctx, ids[1])
	testkit.Must(t, err)
	if len(a) != 2 || a[0].State != c.TagConfirmed || a[0].Confidence != 0.7 ||
		!slices.Equal(a[0].Producers, []string{c.ProducerSidecar, c.ProducerManual}) ||
		a[1].Tag != tags[1] || a[1].State != c.TagConfirmed || a[1].Confidence != 0.5 {
		t.Errorf("file 2 after the answers: %+v", a)
	}
	a, err = l.Assignments(ctx, ids[2])
	testkit.Must(t, err)
	if len(a) != 2 || a[0].Tag != tags[2] || a[0].State != c.TagConfirmed || a[1].State != c.TagRejected ||
		!slices.Equal(a[1].Producers, []string{c.ProducerSidecar}) {
		t.Errorf("file 3 after the conflict: %+v", a)
	}
	counts, err := l.ReviewCounts(ctx, c.NsfwAll)
	testkit.Must(t, err)
	if want := (c.ReviewCounts{NewNames: 2, Files: 3}); counts != want {
		t.Errorf("counts after the answers %+v, want %+v", counts, want)
	}
	testkit.Same(t, "answered files are due at once", slices.Sorted(slices.Values(mergeDueFiles(t, l))), ids)
}

func testAVocabularyChangeMarksWhatItTouches(t *testing.T, l Store) {
	ids, tags := reviewFixture(t, l)
	testkit.Must(t, l.MarkMergeDueFor(ctx, []c.TagID{tags[3]}, nil))
	testkit.Same(t, "a conflict's candidate", mergeDueFiles(t, l), []c.FileID{ids[0], ids[2]})
	clearDue(t, l)
	testkit.Must(t, l.MarkMergeDueFor(ctx, []c.TagID{tags[0]}, []string{"inu"}))
	testkit.Same(t, "a suggestion and a new name", mergeDueFiles(t, l), ids)
	clearDue(t, l)
	testkit.Must(t, l.MarkMergeDueFor(ctx, []c.TagID{tags[1]}, nil))
	testkit.Same(t, "an unsure tag", mergeDueFiles(t, l), ids[1:2])
}

func testIgnoredNamesAreKept(t *testing.T, l Store) {
	testkit.Must(t, l.SetIgnored(ctx, 0, "highres", false))
	testkit.Must(t, l.SetIgnored(ctx, 0, "watermark", true))
	testkit.Must(t, l.SetIgnored(ctx, 0, "highres", true))
	got, err := l.IgnoredNames(ctx)
	testkit.Must(t, err)
	if len(got) != 2 || got[0].Key != "highres" || !got[0].Ignored || got[1].Key != "watermark" || !got[1].Ignored {
		t.Errorf("ignored names %+v", got)
	}
	testkit.Must(t, l.SetIgnored(ctx, 0, "watermark", false))
	got, err = l.IgnoredNames(ctx)
	testkit.Must(t, err)
	if len(got) != 2 || got[1].Ignored {
		t.Errorf("stop ignoring: %+v", got)
	}
}

// clearDue takes every file due and saves what it holds now as its merge:
// the marks go, the suggestions and items stay.
func clearDue(t *testing.T, l Store) {
	t.Helper()
	tickets, err := l.MergeDue(ctx, 100)
	testkit.Must(t, err)
	out := make([]c.MergeOutput, len(tickets))
	for i, tk := range tickets {
		out[i] = c.MergeOutput{File: tk.File, Mark: tk.Mark}
		on, err := l.Assignments(ctx, tk.File)
		testkit.Must(t, err)
		for _, a := range on {
			if a.State == c.TagSuggested {
				out[i].Result.Assignments = append(out[i].Result.Assignments, a)
			}
		}
		items, err := l.ReviewOf(ctx, tk.File)
		testkit.Must(t, err)
		for _, item := range items {
			item.ID, item.File = 0, 0
			out[i].Result.Review = append(out[i].Result.Review, item)
		}
	}
	_, err = l.SaveMerges(ctx, out)
	testkit.Must(t, err)
	testkit.Same(t, "nothing due after", mergeDueFiles(t, l), []c.FileID{})
}

// A tag confirmed in review is indexed: found by tag: and by its name once
// the indexer has run, and a rejected one is not.
func testAConfirmInReviewIsFoundByTag(t *testing.T, l Store) {
	a, b, _ := library(t, l)
	rim, err := l.PutTag(ctx, 0, c.Tag{Type: c.TagGeneral, Name: "rim light"})
	testkit.Must(t, err)
	_, err = l.SaveMerges(ctx, []c.MergeOutput{
		{File: a, Result: c.MergeResult{Assignments: []c.TagAssignment{{Tag: rim, Confidence: 0.9, Producers: []string{"sidecar"}}}}},
		{File: b, Result: c.MergeResult{Assignments: []c.TagAssignment{{Tag: rim, Confidence: 0.9, Producers: []string{"sidecar"}}}}},
	})
	testkit.Must(t, err)
	indexAll(t, l)
	testkit.Same(t, "a suggestion is not found", found(t, l, "rim"), nil)

	testkit.Must(t, l.SettleTags(ctx, 0, []c.FileID{a}, []c.TagDecision{{Tag: rim, State: c.TagConfirmed}}))
	testkit.Must(t, l.SettleTags(ctx, 0, []c.FileID{b}, []c.TagDecision{{Tag: rim, State: c.TagRejected}}))
	testkit.Same(t, "the confirm marks its file for the index", due(t, l), []c.FileID{a})
	indexAll(t, l)
	testkit.Same(t, "tag:", query(t, l, c.Query{TagSets: [][]c.TagID{{rim}}, WholeLibrary: true}), []c.FileID{a})
	testkit.Same(t, "the tag's name", found(t, l, "rim"), []c.FileID{a})
}

func testReviewGroupsCarryScoreSiteProducers(t *testing.T, l Store) {
	ids, tags := reviewFixture(t, l)
	testkit.Must(t, l.SaveSourceRead(ctx, c.SourceRead{File: ids[0], Version: "v1", Site: "danbooru"}))
	testkit.Must(t, l.SaveSourceRead(ctx, c.SourceRead{File: ids[1], Version: "v1", Site: c.SiteUnknown}))
	testkit.Must(t, l.SaveSourceRead(ctx, c.SourceRead{File: ids[2], Version: "v1", Site: "pixiv"}))
	groups, _, err := l.ReviewGroups(ctx, c.ReviewUnresolved, c.ReviewFilter{}, 0, 10)
	testkit.Must(t, err)
	if len(groups) != 2 || groups[0].Site != "danbooru" || groups[1].Site != "pixiv" {
		t.Errorf("the sites of new names %+v", groups)
	}
	groups, _, err = l.ReviewGroups(ctx, c.ReviewConflict, c.ReviewFilter{}, 0, 10)
	testkit.Must(t, err)
	if len(groups) != 1 || groups[0].Site != "danbooru" || groups[0].Score != 0.8 {
		t.Errorf("a tie of sites takes the first by ID: %+v", groups)
	}
	groups, _, err = l.ReviewGroups(ctx, c.ReviewSuggested, c.ReviewFilter{}, 0, 10)
	testkit.Must(t, err)
	if len(groups) != 1 || groups[0].Site != "" || math.Abs(float64(groups[0].Score)-0.8) > 1e-6 {
		t.Errorf("a suggestion's mean and no site: %+v", groups)
	}
	files, err := l.ReviewGroupFiles(ctx, c.ReviewSuggested, c.ReviewKey(tags[:1]))
	testkit.Must(t, err)
	if len(files) != 2 || !slices.Equal(files[0].Producers, []string{c.ProducerSidecar}) {
		t.Errorf("a suggestion's producers %+v", files)
	}
	files, err = l.ReviewGroupFiles(ctx, c.ReviewConflict, c.ReviewKey(tags[2:4]))
	testkit.Must(t, err)
	if len(files) != 2 || !slices.Equal(files[0].Producers, []string{c.ProducerSidecar}) {
		t.Errorf("an item's producers %+v", files)
	}
}
