package libtest

import (
	"reflect"
	"testing"
	"time"

	"reflib/internal/testkit"

	c "reflib/internal/contracts"
)

// The descriptions' list (board 96): the library pictures by where their
// descriptions stand, the owner's own words in place of the models', and
// the pending jobs an ask that is cancelled had left (board 97).
var descriptionTests = map[string]func(*testing.T, Store){
	"DescriptionsAreListedByState":         testDescriptionsAreListedByState,
	"DescriptionsAreCountedByState":        testDescriptionsAreCountedByState,
	"DescriptionsAreFilteredAndPaged":      testDescriptionsAreFilteredAndPaged,
	"DescriptionsAreSearchedByTheirWords":  testDescriptionsAreSearchedByTheirWords,
	"DescriptionsAreOrderedByTheNamesKey":  testDescriptionsAreOrderedByTheNamesKey,
	"AnOwnDescriptionIsSearchedInPlace":    testAnOwnDescriptionIsSearchedInPlace,
	"CancelJobsDropsOnlyThePendingOnes":    testCancelJobsDropsOnlyThePendingOnes,
	"CancelJobsBelowKeepsWhatWasAsked":     testCancelJobsBelowKeepsWhatWasAsked,
	"DescriptionsOfFilesOutsideAreLeftOut": testDescriptionsOfFilesOutsideAreLeftOut,
}

const (
	capNow = "cap-now"
	capOld = "cap-old"
)

func captionRow(file c.FileID, model, text string, at time.Time) c.Evidence {
	return c.Evidence{
		File: file, View: c.ViewRef{Kind: c.ViewImage}, Producer: c.ProducerCaptioner, Model: model,
		Kind: c.EvidenceCaption, Payload: []byte(`{"text":"` + text + `"}`), CreatedAt: at,
	}
}

func ownRow(file c.FileID, text string, at time.Time) c.Evidence {
	return c.Evidence{
		File: file, Producer: c.ProducerManual, Model: c.OwnCaptionModel, Kind: c.EvidenceOwnCaption,
		Payload: []byte(`{"text":"` + text + `"}`), CreatedAt: at,
	}
}

// describedLibrary is five settled pictures and a text file in /lib:
// a described by the model in use, b by an earlier one, c by an earlier
// one and in the owner's words, d failed by the model in use, e not
// described; the search index covers them.
func describedLibrary(t *testing.T, l Store) []c.FileID {
	t.Helper()
	files := settledFiles(t, l, 5)
	testkit.Must(t, l.UpsertScan(ctx, p("/lib"), []c.ScanEntry{{Name: "f.txt", Kind: c.KindText, Size: 9, CreatedAt: t0, ModifiedAt: t0}}))
	testkit.Must(t, l.PutEvidence(ctx, []c.Evidence{
		captionRow(files[0], capNow, "A red fox in the snow.", t0.Add(time.Minute)),
		captionRow(files[1], capOld, "A grey wolf on a hill.", t0.Add(2*time.Minute)),
		captionRow(files[2], capOld, "A fox asleep.", t0.Add(3*time.Minute)),
		ownRow(files[2], "My wolf study for the cover.", t0.Add(4*time.Minute)),
	}))
	testkit.Must(t, l.Ensure(ctx, []c.Job{describe(files[3], c.ProducerCaptioner, capNow, 0)}, false))
	taken, err := l.Take(ctx, []c.JobKind{c.JobDescribe}, 1)
	testkit.Must(t, err)
	testkit.Must(t, l.Fail(ctx, taken[0].ID, "unreadable"))
	indexAll(t, l)
	return files
}

func scanOf(t *testing.T, l Store, s c.DescriptionScan) c.DescriptionPage {
	t.Helper()
	if s.Limit == 0 {
		s.Limit = 100
	}
	got, err := l.Descriptions(ctx, s)
	testkit.Must(t, err)
	return got
}

func listed(t *testing.T, l Store, s c.DescriptionScan) []c.FileID {
	t.Helper()
	return scanOf(t, l, s).Files
}

func testDescriptionsAreListedByState(t *testing.T, l Store) {
	f := describedLibrary(t, l)
	now := c.DescriptionScan{State: c.DescribedNow, Model: capNow}
	testkit.Same(t, "described now, the newest first", listed(t, l, now), []c.FileID{f[2], f[0]})
	testkit.Same(t, "by an earlier model", listed(t, l, c.DescriptionScan{State: c.DescribedEarlier, Model: capNow}), []c.FileID{f[1]})
	testkit.Same(t, "could not be described", listed(t, l, c.DescriptionScan{State: c.DescribedFailed, Model: capNow}), []c.FileID{f[3]})
	none := c.DescriptionScan{State: c.DescribedNone, Model: capNow, Exts: []string{"png"}}
	testkit.Same(t, "not described yet", listed(t, l, none), []c.FileID{f[4]})
	none.Exts = nil
	testkit.Same(t, "no extension decoded", listed(t, l, none), []c.FileID{})
	testkit.Same(t, "without a model in use, the edited one only", listed(t, l, c.DescriptionScan{State: c.DescribedNow}), []c.FileID{f[2]})
}

func testDescriptionsAreCountedByState(t *testing.T, l Store) {
	describedLibrary(t, l)
	got, err := l.CountDescriptions(ctx, capNow, []string{"png"}, c.NsfwAll)
	testkit.Must(t, err)
	want := c.DescriptionCounts{
		Images: 5, Described: 2, Earlier: 1, Failed: 1, None: 1, Edited: 1,
		Models: map[string]int{capNow: 1, capOld: 2},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("counts %+v; want %+v", got, want)
	}
}

func testDescriptionsAreFilteredAndPaged(t *testing.T, l Store) {
	f := describedLibrary(t, l)
	now := c.DescriptionScan{State: c.DescribedNow, Model: capNow}
	by := now
	by.By = c.ByOwner
	testkit.Same(t, "edited by you", listed(t, l, by), []c.FileID{f[2]})
	by.By = capOld
	testkit.Same(t, "by a model", listed(t, l, by), []c.FileID{f[2]})
	since := now
	since.Since = t0.Add(3 * time.Minute)
	testkit.Same(t, "since a time", listed(t, l, since), []c.FileID{f[2]})
	only := now
	only.Only = []c.FileID{f[0], f[1]}
	testkit.Same(t, "only these", listed(t, l, only), []c.FileID{f[0]})
	only.Only = []c.FileID{}
	testkit.Same(t, "none of these", listed(t, l, only), []c.FileID{})
	lib, err := l.DirByPath(ctx, p("/lib"))
	testkit.Must(t, err)
	in := now
	in.Dir = lib.ID
	testkit.Same(t, "in a folder and below", listed(t, l, in), []c.FileID{f[2], f[0]})
	page := now
	page.Offset, page.Limit = 1, 1
	got := scanOf(t, l, page)
	testkit.Same(t, "the second page", got.Files, []c.FileID{f[0]})
	if got.Total != 2 {
		t.Errorf("total %d; want 2", got.Total)
	}
}

func testDescriptionsAreSearchedByTheirWords(t *testing.T, l Store) {
	f := describedLibrary(t, l)
	all := func(text string, state c.DescribedState) []c.FileID {
		return listed(t, l, c.DescriptionScan{State: state, Model: capNow, Words: words(text)})
	}
	testkit.Same(t, "a word", all("fox", c.DescribedNow), []c.FileID{f[0]})
	testkit.Same(t, "the owner's words", all("wolf", c.DescribedNow), []c.FileID{f[2]})
	testkit.Same(t, "every word", all("red snow", c.DescribedNow), []c.FileID{f[0]})
	testkit.Same(t, "a negated word", all("-cover", c.DescribedNow), []c.FileID{f[0]})
	testkit.Same(t, "the caption column only: not the name", all("a.png", c.DescribedNow), []c.FileID{})
	testkit.Same(t, "an earlier description", all("wolf", c.DescribedEarlier), []c.FileID{f[1]})
	best := c.DescriptionScan{State: c.DescribedNow, Model: capNow, Words: words("fox"), Order: c.OrderBest}
	testkit.Same(t, "best match", listed(t, l, best), []c.FileID{f[0]})
	byName := c.DescriptionScan{State: c.DescribedNow, Model: capNow, Order: c.OrderName}
	testkit.Same(t, "by name", listed(t, l, byName), []c.FileID{f[0], f[2]})
}

// By name is the order the grid has: by the name's key, which folds letters
// beyond ASCII where the system's names ignore case.
func testDescriptionsAreOrderedByTheNamesKey(t *testing.T, l Store) {
	names := []string{"šaty.png", "Špice.png", "SATY.png", "Šaty 2.png", "zebra.png"}
	for i, n := range names {
		file := scanOne(t, l, "/lib", n, int64(10+i), "")
		testkit.Must(t, l.PutEvidence(ctx, []c.Evidence{captionRow(file, capNow, "a dress", t0)}))
	}
	markLibrary(t, l, "/lib")
	got := listed(t, l, c.DescriptionScan{State: c.DescribedNow, Model: capNow, Order: c.OrderName})
	testkit.Same(t, "as the grid by name", got, query(t, l, c.Query{WholeLibrary: true, Order: []c.SortBy{{Key: c.SortName, Ascending: true}}}))
}

func testAnOwnDescriptionIsSearchedInPlace(t *testing.T, l Store) {
	f := describedLibrary(t, l)
	testkit.Same(t, "the owner's words are searched", found(t, l, "cover"), []c.FileID{f[2]})
	testkit.Same(t, "the model's are not", found(t, l, "asleep"), nil)
	testkit.Must(t, l.DeleteEvidence(ctx, f[2], c.ProducerManual, c.OwnCaptionModel))
	testkit.Same(t, "taken away, the file is due", due(t, l), []c.FileID{f[2]})
	indexAll(t, l)
	testkit.Same(t, "and the model's words are searched again", found(t, l, "asleep"), []c.FileID{f[2]})
}

func testCancelJobsDropsOnlyThePendingOnes(t *testing.T, l Store) {
	f := settledFiles(t, l, 4)
	testkit.Must(t, l.Ensure(ctx, []c.Job{
		describe(f[0], c.ProducerCaptioner, capNow, 0), describe(f[1], c.ProducerCaptioner, capNow, 0),
		describe(f[2], c.ProducerCaptioner, capNow, 0), describe(f[3], c.ProducerCaptioner, capOld, 0),
	}, false))
	taken, err := l.Take(ctx, []c.JobKind{c.JobDescribe}, 1)
	testkit.Must(t, err)
	n, err := l.CancelJobs(ctx, c.JobDescribe, c.ProducerCaptioner, capNow, []c.FileID{f[0], f[1], f[2], f[3]})
	testkit.Must(t, err)
	running := 0
	if taken[0].Model == capNow {
		running = 1
	}
	if n != 3-running {
		t.Errorf("%d cancelled; want %d", n, 3-running)
	}
	counts, err := l.CountModelJobs(ctx, c.ProducerCaptioner, capNow)
	testkit.Must(t, err)
	if counts != (c.JobCounts{Running: running}) {
		t.Errorf("left %+v; want the running one only", counts)
	}
	if old, _ := l.CountModelJobs(ctx, c.ProducerCaptioner, capOld); old.Pending+old.Running != 1 {
		t.Errorf("another model's job: %+v", old)
	}
}

func testCancelJobsBelowKeepsWhatWasAsked(t *testing.T, l Store) {
	f := settledFiles(t, l, 5)
	at := func(file c.FileID, model string, p c.Priority) c.Job {
		j := describe(file, c.ProducerCaptioner, model, 0)
		j.Priority = p
		return j
	}
	testkit.Must(t, l.Ensure(ctx, []c.Job{
		at(f[0], capNow, c.PriorityBacklog), at(f[1], capOld, c.PriorityNew), at(f[2], capNow, c.PriorityAsked),
		at(f[3], capNow, c.PrioritySelection), describe(f[4], c.ProducerTagger, "tagger", 0),
	}, false))
	n, err := l.CancelJobsBelow(ctx, c.JobDescribe, c.ProducerCaptioner, c.PriorityAsked)
	testkit.Must(t, err)
	if n != 2 {
		t.Errorf("%d cancelled; want the backlog's and the new file's", n)
	}
	now, err := l.CountModelJobs(ctx, c.ProducerCaptioner, capNow)
	testkit.Must(t, err)
	old, err := l.CountModelJobs(ctx, c.ProducerCaptioner, capOld)
	testkit.Must(t, err)
	tagger, err := l.CountModelJobs(ctx, c.ProducerTagger, "tagger")
	testkit.Must(t, err)
	if now.Pending != 2 || old.Pending != 0 || tagger.Pending != 1 {
		t.Errorf("left %+v, %+v, the tagger's %+v; want the asked two and the tagger's", now, old, tagger)
	}
}

func testDescriptionsOfFilesOutsideAreLeftOut(t *testing.T, l Store) {
	f := describedLibrary(t, l)
	outside := scanOne(t, l, "/elsewhere", "x.png", 30, "md5-x")
	claim(t, l, outside)
	testkit.Must(t, l.PutEvidence(ctx, []c.Evidence{captionRow(outside, capNow, "A fox.", t0)}))
	testkit.Must(t, l.MarkMissing(ctx, []c.FileID{f[0]}))
	testkit.Same(t, "a missing file and one outside the library are not listed",
		listed(t, l, c.DescriptionScan{State: c.DescribedNow, Model: capNow}), []c.FileID{f[2]})
}
