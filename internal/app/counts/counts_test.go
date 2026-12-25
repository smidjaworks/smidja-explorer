package counts

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"reflib/internal/api"
	"reflib/internal/library/memlib"
	"reflib/internal/testkit"

	c "reflib/internal/contracts"
)

// The count service (ADR 0051 §6): bursts, one recount at a time, the
// first read shared, never stale after a recount, events only for what
// changed, and the stop. The rounds are run by hand on a clock of the
// test's, but where the loop itself is under test.

// testClock is a clock the test moves; its timers never fire, so only the
// test runs rounds (tick).
type testClock struct {
	mu  sync.Mutex
	now time.Time
}

func (k *testClock) Now() time.Time {
	k.mu.Lock()
	defer k.mu.Unlock()
	return k.now
}

func (k *testClock) After(time.Duration) <-chan time.Time { return nil }

func (k *testClock) advance(d time.Duration) {
	k.mu.Lock()
	defer k.mu.Unlock()
	k.now = k.now.Add(d)
}

// reviewSpy counts the reads of the review counts, and holds each until
// the test lets it go when hold is set.
type reviewSpy struct {
	c.Library
	mu      sync.Mutex
	calls   int
	hold    chan struct{} // nil: no read waits
	entered chan struct{} // told when a read starts, if set
	cancels int           // reads that ended by their context
}

func (l *reviewSpy) ReviewCounts(ctx context.Context, nsfw c.NsfwChoice) (c.ReviewCounts, error) {
	l.mu.Lock()
	l.calls++
	hold, entered := l.hold, l.entered
	l.mu.Unlock()
	if entered != nil {
		entered <- struct{}{}
	}
	if hold != nil {
		select {
		case <-hold:
		case <-ctx.Done():
			l.mu.Lock()
			l.cancels++
			l.mu.Unlock()
			return c.ReviewCounts{}, ctx.Err()
		}
	}
	return l.Library.ReviewCounts(ctx, nsfw)
}

func (l *reviewSpy) count() int {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.calls
}

// countRig is a service over memlib with the test's clock and events.
type countRig struct {
	lib   *reviewSpy
	mem   *memlib.Library
	k     *Counts
	clock *testClock
	ev    *testkit.Events
}

func newCountRig(t *testing.T) *countRig {
	t.Helper()
	mem := memlib.New()
	r := &countRig{lib: &reviewSpy{Library: mem}, mem: mem, clock: &testClock{now: time.Unix(1000, 0)}, ev: &testkit.Events{}}
	r.k = NewCounts(r.lib)
	r.k.clock, r.k.Emit = r.clock, r.ev.Add
	t.Cleanup(r.k.Stop)
	return r
}

// first counts every count once, as the start does, by hand.
func (r *countRig) first(t *testing.T) {
	t.Helper()
	r.k.wantShown()
	r.k.tick(testkit.Ctx)
	if n := r.lib.count(); n != 1 {
		t.Fatalf("%d reads at the start", n)
	}
}

// mark is a write that changed the review's areas.
func (r *countRig) mark(seq uint64) {
	r.k.told(c.Change{Seq: seq, Areas: c.AreaReview})
}

// A burst of a hundred marks in 50 ms is counted once, 200 ms after its
// last mark.
func TestABurstIsCountedOnce(t *testing.T) {
	t.Parallel()
	r := newCountRig(t)
	r.first(t)
	for i := range 100 {
		r.mark(uint64(i + 1))
		r.clock.advance(time.Millisecond / 2)
		r.k.tick(testkit.Ctx)
	}
	r.clock.advance(countsSettle - time.Millisecond)
	r.k.tick(testkit.Ctx)
	if n := r.lib.count(); n != 1 {
		t.Fatalf("counted %d times before the burst settled", n-1)
	}
	r.clock.advance(time.Millisecond)
	r.k.tick(testkit.Ctx)
	r.clock.advance(time.Hour)
	r.k.tick(testkit.Ctx)
	if n := r.lib.count(); n != 2 {
		t.Errorf("the burst was counted %d times, want once", n-1)
	}
}

// A merge that marks every 100 ms for 5 s has its counts once a second.
func TestAMergeIsCountedOnceASecond(t *testing.T) {
	t.Parallel()
	r := newCountRig(t)
	r.first(t)
	var at []time.Duration
	start := r.clock.Now()
	for i := range 50 {
		r.mark(uint64(i + 1))
		r.clock.advance(100 * time.Millisecond)
		before := r.lib.count()
		r.k.tick(testkit.Ctx)
		if r.lib.count() > before {
			at = append(at, r.clock.Now().Sub(start))
		}
	}
	if len(at) != 5 {
		t.Fatalf("counted at %v over 5 s of marks, want once a second", at)
	}
	for i := 1; i < len(at); i++ {
		if gap := at[i] - at[i-1]; gap < countsLatest {
			t.Errorf("counted %v apart: %v", gap, at)
		}
	}
}

// A mark during a recount has it counted once more, after it, never two at
// once.
func TestAMarkDuringARecountCountsOnceMore(t *testing.T) {
	t.Parallel()
	r := newCountRig(t)
	r.first(t)
	r.lib.mu.Lock()
	r.lib.hold, r.lib.entered = make(chan struct{}), make(chan struct{}, 1)
	r.lib.mu.Unlock()
	r.mark(1)
	r.clock.advance(countsSettle)
	done := make(chan struct{})
	go func() {
		r.k.tick(testkit.Ctx)
		close(done)
	}()
	<-r.lib.entered
	r.mark(2) // while the store counts
	r.k.tick(testkit.Ctx)
	if n := r.lib.count(); n != 2 {
		t.Fatalf("%d reads while one runs", n)
	}
	close(r.lib.hold)
	<-done
	r.clock.advance(countsSettle)
	r.k.tick(testkit.Ctx)
	r.k.tick(testkit.Ctx)
	if n := r.lib.count(); n != 3 {
		t.Errorf("%d reads after the mark during the recount, want 3", n)
	}
}

// Ten reads before the first value make one store call; all get its value.
func TestTheFirstReadIsShared(t *testing.T) {
	t.Parallel()
	mem := memlib.New()
	lib := &reviewSpy{Library: mem, hold: make(chan struct{}), entered: make(chan struct{}, 1)}
	k := NewCounts(lib)
	t.Cleanup(k.Stop)
	got, started := make(chan api.ReviewCount, 10), make(chan struct{}, 10)
	for range 10 {
		go func() {
			started <- struct{}{}
			v, err := k.Review(testkit.Ctx)
			if err != nil {
				t.Error(err)
			}
			got <- v
		}()
	}
	<-lib.entered
	for range 10 {
		<-started
	}
	time.Sleep(20 * time.Millisecond) // the reads come while the store counts; one that came after would find the value held anyway
	close(lib.hold)
	for range 10 {
		<-got
	}
	if n := lib.count(); n != 1 {
		t.Errorf("ten first reads made %d store calls", n)
	}
}

// After a write with sequence S and a recount that started after it, every
// read returns a value as of S or later, the store's own.
func TestACountIsNeverStaleAfterItsRecount(t *testing.T) {
	t.Parallel()
	r := newCountRig(t)
	ids, tags := reviewLibrary(t, r.mem)
	r.first(t)
	for i, id := range ids {
		testkit.Must(t, r.mem.SettleTags(testkit.Ctx, 0, []c.FileID{id}, []c.TagDecision{{Tag: tags[0], State: c.TagConfirmed}}))
		seq := r.k.Seq()
		if i%2 == 0 {
			r.clock.advance(countsSettle)
			r.k.tick(testkit.Ctx)
		} else {
			r.clock.advance(countsLatest)
			r.k.tick(testkit.Ctx)
		}
		got, err := r.k.Review(testkit.Ctx)
		testkit.Must(t, err)
		want, err := r.mem.ReviewCounts(testkit.Ctx, c.NsfwAll)
		testkit.Must(t, err)
		if uint64(got.AsOf) < seq || !sameCounts(got, withWaiting(reviewCount(want), got.Waiting)) {
			t.Fatalf("after write %d (seq %d): %+v, the store says %+v", i, seq, got, want)
		}
	}
}

func withWaiting(r api.ReviewCount, waiting int) api.ReviewCount {
	r.Waiting = waiting
	return r
}

// reviewLibrary is three library files with a suggestion each.
func reviewLibrary(t *testing.T, lib *memlib.Library) ([]c.FileID, []c.TagID) {
	t.Helper()
	d, err := lib.EnsureDir(testkit.Ctx, "/lib")
	testkit.Must(t, err)
	testkit.Must(t, lib.SetLibrary(testkit.Ctx, d.ID, true))
	testkit.Must(t, lib.UpsertScan(testkit.Ctx, "/lib", []c.ScanEntry{{Name: "a.png", Size: 1}, {Name: "b.png", Size: 2}, {Name: "c.png", Size: 3}}))
	ids, err := lib.QueryIDs(testkit.Ctx, c.Query{})
	testkit.Must(t, err)
	tag, err := lib.PutTag(testkit.Ctx, 0, c.Tag{Type: c.TagGeneral, Name: "hands"})
	testkit.Must(t, err)
	out := make([]c.MergeOutput, len(ids))
	for i, id := range ids {
		out[i] = c.MergeOutput{File: id, Result: c.MergeResult{Assignments: []c.TagAssignment{
			{Tag: tag, Confidence: 0.8, Producers: []string{c.ProducerSidecar}},
		}}}
	}
	_, err = lib.SaveMerges(testkit.Ctx, out)
	testkit.Must(t, err)
	return ids, []c.TagID{tag}
}

// An unchanged value sends nothing; a changed one sends one event with
// only what changed.
func TestOnlyWhatChangedIsSent(t *testing.T) {
	t.Parallel()
	r := newCountRig(t)
	ids, tags := reviewLibrary(t, r.mem)
	r.first(t)
	if n := r.ev.Count(api.EvCountsChanged); n != 1 {
		t.Fatalf("%d events after the first count", n)
	}
	r.mark(99) // nothing changed in the store
	r.clock.advance(countsSettle)
	r.k.tick(testkit.Ctx)
	if n := r.ev.Count(api.EvCountsChanged); n != 1 {
		t.Errorf("an unchanged count sent %d events", n-1)
	}
	testkit.Must(t, r.mem.SettleTags(testkit.Ctx, 0, ids[:1], []c.TagDecision{{Tag: tags[0], State: c.TagRejected}}))
	r.clock.advance(countsSettle)
	r.k.tick(testkit.Ctx)
	ev, ok := r.ev.Last(api.EvCountsChanged).(api.CountsChanged)
	if !ok || r.ev.Count(api.EvCountsChanged) != 2 || ev.Review == nil || ev.Review.Suggested != 2 {
		t.Fatalf("the change sent %+v", r.ev.Last(api.EvCountsChanged))
	}
	// the suggestion rejected changed the tag manager's suggested uses too
	if ev.Sites != nil || ev.TagUses || !ev.Suggested || ev.InView || ev.AsOf != ev.Review.AsOf {
		t.Errorf("the event says more than what changed: %+v", ev)
	}
}

// An answer's counts are sent once the recount is as of it, even when they
// are the ones sent last: the review screen waits for them.
func TestAnAnswerHasItsCountsSent(t *testing.T) {
	t.Parallel()
	r := newCountRig(t)
	r.first(t)
	r.mark(1)
	seq := r.k.Answered()
	r.clock.advance(countsSettle)
	r.k.tick(testkit.Ctx)
	ev, ok := r.ev.Last(api.EvCountsChanged).(api.CountsChanged)
	if !ok || r.ev.Count(api.EvCountsChanged) != 2 || ev.Review == nil || ev.Review.AsOf < seq {
		t.Fatalf("after the answer %d: %d events, the last %+v", seq, r.ev.Count(api.EvCountsChanged), ev)
	}
}

// Stopping cancels the recount that runs, and nothing is sent after.
func TestStoppingCancelsTheRecount(t *testing.T) {
	t.Parallel()
	r := newCountRig(t)
	r.lib.hold, r.lib.entered = make(chan struct{}), make(chan struct{}, 1)
	r.k.clock = wallClock{}
	r.k.Start()
	<-r.lib.entered
	returnsWithin(t, testkit.Patience, "Counts.Stop", r.k.Stop)
	r.lib.mu.Lock()
	cancels := r.lib.cancels
	r.lib.mu.Unlock()
	if cancels != 1 {
		t.Errorf("%d reads cancelled", cancels)
	}
	if n := r.ev.Count(api.EvCountsChanged); n != 0 {
		t.Errorf("%d events after the stop", n)
	}
	if _, err := r.k.Review(testkit.Ctx); !errors.Is(err, errCountsStopped) {
		t.Errorf("a read after the stop: %v", err)
	}
}

// The sites come with their values and the tag uses are named, each only
// when a recount changed the value held (ADR 0051 §4, step 3).
func TestSitesAndTagUsesAreSentWhenTheyChange(t *testing.T) {
	t.Parallel()
	r := newCountRig(t)
	ids, tags := reviewLibrary(t, r.mem)
	r.first(t)
	first, ok := r.ev.Last(api.EvCountsChanged).(api.CountsChanged)
	if !ok || first.Sites != nil || first.TagUses || first.Suggested { // a first value is no change: the screens read it
		t.Fatalf("the first round sent %+v", first)
	}
	testkit.Must(t, r.mem.SettleTags(testkit.Ctx, 0, ids[:1], []c.TagDecision{{Tag: tags[0], State: c.TagConfirmed}}))
	r.clock.advance(countsSettle)
	r.k.tick(testkit.Ctx)
	ev, _ := r.ev.Last(api.EvCountsChanged).(api.CountsChanged)
	if !ev.TagUses || ev.Sites != nil {
		t.Errorf("a tag confirmed sent %+v", ev)
	}
	if uses, err := r.k.TagUses(testkit.Ctx, false); err != nil || uses[tags[0]] != 1 {
		t.Errorf("uses held %v, %v", uses, err)
	}
	testkit.Must(t, r.mem.SaveSourceRead(testkit.Ctx, c.SourceRead{File: ids[1], Version: "v1", Site: "pixiv", Confidence: 0.9}))
	r.clock.advance(countsSettle)
	r.k.tick(testkit.Ctx)
	ev, _ = r.ev.Last(api.EvCountsChanged).(api.CountsChanged)
	if ev.TagUses || len(ev.Sites) == 0 || ev.Sites[0].Site != "pixiv" || ev.Sites[0].Files != 1 {
		t.Errorf("a site read sent %+v", ev)
	}
}

// Tags in this view are held for the plain views read last: on a mark the
// view read last is counted again in the round, another is read stale once
// and counted behind the read; a view with a search is counted at each read
// (ADR 0051 §5, step 4).
func TestTagsInViewAreHeldForTheViewsReadLast(t *testing.T) {
	t.Parallel()
	r := newCountRig(t)
	ids, tags := reviewLibrary(t, r.mem)
	r.first(t)
	whole, lib := c.Query{WholeLibrary: true}, c.Query{WholeLibrary: true, ShowHidden: true}
	uses := func(q c.Query) c.TagUse {
		t.Helper()
		got, err := r.k.InView(testkit.Ctx, q)
		testkit.Must(t, err)
		return got[tags[0]]
	}
	if u := uses(lib); u.Suggested != 3 {
		t.Fatalf("first read of a view: %+v", u)
	}
	uses(whole) // read last
	// The first reads started the real loop, which would race the ticks
	// below for each round; from here only the test counts.
	r.k.Loop.Stop()
	testkit.Must(t, r.mem.SettleTags(testkit.Ctx, 0, ids[:1], []c.TagDecision{{Tag: tags[0], State: c.TagConfirmed}}))
	r.clock.advance(countsSettle)
	r.k.tick(testkit.Ctx)
	if ev, _ := r.ev.Last(api.EvCountsChanged).(api.CountsChanged); !ev.InView {
		t.Errorf("the view read last changed and the event says %+v", ev)
	}
	if u := uses(whole); u.Confirmed != 1 || u.Suggested != 2 {
		t.Errorf("the view read last after its recount: %+v", u)
	}
	if u := uses(lib); u.Confirmed != 0 {
		t.Errorf("the other view is read stale once, as held: %+v", u)
	}
	r.k.tick(testkit.Ctx) // the read asked for its recount
	if u := uses(lib); u.Confirmed != 1 {
		t.Errorf("the other view after the recount behind its read: %+v", u)
	}
	if _, held := heldView(c.Query{WholeLibrary: true, Words: []c.SearchWord{{Text: "a"}}}); held {
		t.Error("a view with a search is held")
	}
}

// A view is held only when it lists a place and no more: a search by
// colour, size or sequence is counted at each read, as no mark tells of a
// palette or a size read.
func TestOnlyAPlaceIsHeld(t *testing.T) {
	t.Parallel()
	for name, q := range map[string]c.Query{
		"the library": {WholeLibrary: true, FoldSequences: true, FoldGroups: true, Order: []c.SortBy{{Key: c.SortName}}},
		"a folder":    {Dirs: []c.DirID{1}, Recursive: true, InLibrary: true, ShowHidden: true},
		"a site":      {WholeLibrary: true, Site: "pixiv"},
		"a batch":     {WholeLibrary: true, Batch: 1},
	} {
		if _, held := heldView(q); !held {
			t.Errorf("%s is not held", name)
		}
	}
	for name, q := range map[string]c.Query{
		"a colour":         {WholeLibrary: true, Colours: make([]c.ColourTerm, 1)},
		"a size":           {WholeLibrary: true, Sizes: make([]c.SizeTerm, 1)},
		"no size known":    {WholeLibrary: true, Unsized: true},
		"a sequence":       {WholeLibrary: true, Sequences: []c.SequenceTerm{{Name: "a"}}},
		"a tag":            {WholeLibrary: true, AllTags: []c.TagID{1}},
		"a collection":     {Collection: 1},
		"folders left out": {WholeLibrary: true, NotUnder: []c.DirID{1}},
	} {
		if _, held := heldView(q); held {
			t.Errorf("a view of %s is held", name)
		}
	}
}

// The start asks whether hidden files are shown before it takes its lock:
// the scanner answers under its own lock, and a write it makes under that
// lock tells the counts, which takes theirs. Run it with -race too.
func TestTheStartAsksForHiddenFilesOutsideItsLock(t *testing.T) {
	t.Parallel()
	r := newCountRig(t)
	var scanMu sync.Mutex
	asked := make(chan struct{})
	r.k.Hidden = func() bool {
		close(asked)
		scanMu.Lock()
		defer scanMu.Unlock()
		return false
	}
	scanMu.Lock() // the scanner is writing
	started := make(chan struct{})
	go func() {
		r.k.Start()
		close(started)
	}()
	<-asked
	told := make(chan struct{})
	go func() {
		r.mark(1) // a write of the scanner's, its lock held
		close(told)
	}()
	select {
	case <-told:
	case <-time.After(testkit.Patience):
		t.Error("a write under the scanner's lock waited for the start")
	}
	scanMu.Unlock()
	<-told
	<-started
	if got := r.k.Seq(); got != 1 {
		t.Errorf("seq %d, want 1", got)
	}
}
