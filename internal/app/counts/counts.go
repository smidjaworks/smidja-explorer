package counts

import (
	"context"
	"sync"
	"time"

	"reflib/internal/api"
	"reflib/internal/app/event"
	"reflib/internal/app/job"

	c "reflib/internal/contracts"
)

// The count service (ADR 0051 §3): it holds the last value of each count
// and returns it at once. The library tells the areas each write changed;
// the counts read from them are counted again once, in the background,
// when no mark has come for countsSettle and at the latest countsLatest
// after the first mark of a burst, one count after another in the order
// of §5, and the UI gets what changed in one counts.changed. Counts are
// always counted by the store, never worked out from the marks.

const (
	countsSettle = 200 * time.Millisecond
	countsLatest = time.Second
)

// countClock is the time the service waits by; tests give their own.
type countClock interface {
	Now() time.Time
	After(d time.Duration) <-chan time.Time
}

// wallClock is the real time.
type wallClock struct{}

func (wallClock) Now() time.Time                         { return time.Now() }
func (wallClock) After(d time.Duration) <-chan time.Time { return time.After(d) }

// counter is a held count as the loop sees it; held is the one kind.
type counter interface {
	mark(areas c.Area) bool
	urgent() bool
	recount(ctx context.Context, asOf uint64)
}

// shown is which files a count takes: those the settings show.
type shown struct {
	hidden bool // hidden and system files too
	nsfw   c.NsfwChoice
}

// countStores are the stores the counts read, and the one that tells
// them what changed.
type countStores interface {
	c.ChangeStore
	c.MergeStore
	c.SettingsStore
	c.SourceReadStore
	c.TagStore
}

// Counts is the count service. Make it with NewCounts; it starts on its
// first read or at Start.
type Counts struct {
	lib   countStores
	clock countClock

	mu          sync.Mutex
	seq         uint64    // the last write the library told
	first, last time.Time // the first and last mark of the burst; zero when none waits
	promised    uint64    // an answer's sequence the review screen holds its own number for
	sent        *api.ReviewCount
	review      *heldCount[c.NsfwChoice, c.ReviewCounts]
	sites       *heldCount[c.NsfwChoice, []c.SiteCount]
	tagUses     *heldCount[shown, map[c.TagID]int]
	inView      *heldCount[viewKey, map[c.TagID]c.TagUse]
	suggested   *heldCount[c.NsfwChoice, map[c.TagID]int]
	Hidden      func() bool         // whether hidden files are shown: the tag uses the start counts
	Nsfw        func() c.NsfwChoice // whether files marked NSFW are counted (ADR 0079), asked at each read
	order       []counter           // in the order of §5

	job.Loop
	stopped chan struct{}
	Emit    event.Emit
	events  event.Sequence
}

// NewCounts makes the service over the library and has the library tell it
// of every write.
func NewCounts(lib countStores) *Counts {
	k := &Counts{lib: lib, clock: wallClock{}, stopped: make(chan struct{})}
	k.Loop = job.NewLoop(job.KindCounts, k.loop)
	k.hold(lib)
	lib.OnChange(k.told)
	return k
}

// hold makes the held counts, in the order of §5.
func (k *Counts) hold(lib countStores) {
	k.review = newHeldCount(k, "the review", 1, func(c.NsfwChoice) c.Area { return c.ReviewCountAreas }, lib.ReviewCounts)
	k.sites = newHeldCount(k, "the sites", 1, func(c.NsfwChoice) c.Area { return c.SiteCountAreas }, lib.SiteCounts)
	k.tagUses = newHeldCount(k, "the tag uses", 2, func(shown) c.Area { return c.TagUseAreas },
		func(ctx context.Context, key shown) (map[c.TagID]int, error) {
			return lib.CountTagsIn(ctx, c.Query{ShowHidden: key.hidden, Nsfw: key.nsfw})
		})
	k.inView = newHeldCount(k, "the tags in view", 4, func(v viewKey) c.Area { return v.areas }, countView(lib))
	k.suggested = newHeldCount(k, "the suggested uses", 1, func(c.NsfwChoice) c.Area { return c.SuggestedAreas }, lib.SuggestedCounts)
	k.Hidden = func() bool { return false }
	k.Nsfw = func() c.NsfwChoice { return c.NsfwAll }
	k.order = []counter{k.review, k.sites, k.tagUses, k.inView, k.suggested}
}

// Start counts every held count once, in the background: the screens read
// as they did, and a read before the first value waits for it. Whether
// hidden files are shown is asked before the lock is taken: the scanner
// answers under its own lock, and it writes, which tells the counts, under
// it too.
func (k *Counts) Start() {
	k.wantShown()
	k.run()
}

// Switched counts every held count again at once, for the files the
// settings show now: files marked NSFW were shown or hidden. A count is
// held by what it was counted for, so none of before is ever read after.
func (k *Counts) Switched() {
	k.wantShown()
	k.Kick()
}

// wantShown has every held count counted at once over the files shown.
func (k *Counts) wantShown() {
	hidden, nsfw := k.Hidden(), k.Nsfw()
	k.mu.Lock()
	defer k.mu.Unlock()
	k.review.want(nsfw)
	k.sites.want(nsfw)
	k.tagUses.want(shown{hidden, nsfw})
	k.suggested.want(nsfw)
}

// run starts the loop, once, and wakes it.
func (k *Counts) run() {
	k.Loop.Start()
	k.Kick()
}

// Stop cancels a recount running and waits for the loop; nothing is sent
// after, and a read waiting for a first value returns.
func (k *Counts) Stop() {
	k.mu.Lock()
	select {
	case <-k.stopped:
	default:
		close(k.stopped)
	}
	k.mu.Unlock()
	k.Loop.Stop()
}

// told is the library telling one committed write: the counts read from
// its areas are due. It runs on the writer's goroutine and never blocks.
func (k *Counts) told(ch c.Change) {
	k.mu.Lock()
	defer k.mu.Unlock()
	k.seq = max(k.seq, ch.Seq)
	due := false
	for _, h := range k.order {
		due = h.mark(ch.Areas) || due
	}
	if !due {
		return
	}
	now := k.clock.Now()
	if k.first.IsZero() {
		k.first = now
	}
	k.last = now
	k.Kick()
}

// Seq is the sequence of the last write the library told.
func (k *Counts) Seq() uint64 {
	k.mu.Lock()
	defer k.mu.Unlock()
	return k.seq
}

// Answered is the sequence of an answer in the review screen, just stored:
// the screen keeps its own number until counts.changed brings the review
// counts as of it, so the first recount past it sends them even when they
// are the ones sent last (ADR 0051 §4).
func (k *Counts) Answered() int64 {
	k.mu.Lock()
	defer k.mu.Unlock()
	k.promised = k.seq
	return int64(k.seq)
}

// loop counts again what is due, a round at a time, until ctx ends. It is
// the job's own, not passes or polls: besides a kick it wakes by a timer
// of its own, set by the burst of writes (settled, or waited long enough)
// and at once when a read waits.
func (k *Counts) loop(ctx context.Context) {
	for {
		select {
		case <-ctx.Done():
			return
		case <-k.Wake:
		case <-k.timer():
		}
		k.tick(ctx)
	}
}

// tick runs a round when one is due.
func (k *Counts) tick(ctx context.Context) {
	if asOf, ok := k.startRound(); ok {
		k.round(ctx, asOf)
	}
}

// timer fires when the burst has settled or waited long enough, at once
// when a read waits; nil when nothing is due.
func (k *Counts) timer() <-chan time.Time {
	k.mu.Lock()
	defer k.mu.Unlock()
	switch {
	case k.urgent():
		return k.clock.After(0)
	case k.first.IsZero():
		return nil
	default:
		return k.clock.After(k.deadline().Sub(k.clock.Now()))
	}
}

// deadline is when the burst is counted. The caller holds the lock.
func (k *Counts) deadline() time.Time {
	settled, latest := k.last.Add(countsSettle), k.first.Add(countsLatest)
	if latest.Before(settled) {
		return latest
	}
	return settled
}

// urgent says whether a count is wanted at once. The caller holds the lock.
func (k *Counts) urgent() bool {
	for _, h := range k.order {
		if h.urgent() {
			return true
		}
	}
	return false
}

// startRound says whether a round is due now, and if so ends the burst and
// gives the sequence the round's counts are as of.
func (k *Counts) startRound() (uint64, bool) {
	k.mu.Lock()
	defer k.mu.Unlock()
	if !k.urgent() && (k.first.IsZero() || k.clock.Now().Before(k.deadline())) {
		return 0, false
	}
	k.first, k.last = time.Time{}, time.Time{}
	return k.seq, true
}

// round counts every due count again, in order, and sends what changed.
func (k *Counts) round(ctx context.Context, asOf uint64) {
	for _, h := range k.order {
		if ctx.Err() != nil {
			return
		}
		h.recount(ctx, asOf)
	}
	if ctx.Err() == nil {
		k.send(ctx, asOf)
	}
}

// send sends counts.changed with what changed in the round, if anything did.
func (k *Counts) send(ctx context.Context, asOf uint64) {
	waiting := k.waitingNames(ctx)
	k.mu.Lock()
	ev := api.CountsChanged{AsOf: int64(asOf)}
	changed := k.reviewChanged(&ev, waiting, asOf)
	if k.sites.takeMoved() {
		sites, _, _ := k.sites.last()
		ev.Sites, changed = SiteCounts(sites), true
	}
	ev.TagUses, ev.InView, ev.Suggested = k.tagUses.takeMoved(), k.inView.takeMoved(), k.suggested.takeMoved()
	changed = changed || ev.TagUses || ev.InView || ev.Suggested
	k.mu.Unlock()
	if changed {
		k.sendEvent(ev)
	}
}

// Sites is the files of each site held, at once; the first read waits for
// the first count.
func (k *Counts) Sites(ctx context.Context) ([]c.SiteCount, error) {
	v, _, err := k.sites.get(ctx, k.Nsfw())
	return v, err
}

// TagUses is the uses of each tag over the files shown, with hidden the
// hidden and system files too, held, at once. The map is shared: it is not to be changed.
func (k *Counts) TagUses(ctx context.Context, hidden bool) (map[c.TagID]int, error) {
	v, _, err := k.tagUses.get(ctx, shown{hidden, k.Nsfw()})
	return v, err
}

// sendEvent sends one counts.changed with the next revision.
func (k *Counts) sendEvent(ev api.CountsChanged) {
	k.events.Send(k.Emit, api.EvCountsChanged, func(rev api.Rev) (any, bool) {
		ev.Rev = rev
		return ev, true
	})
}

// waitingNames reads the names waiting for the census; a failure counts none.
func (k *Counts) waitingNames(ctx context.Context) int {
	n, err := WaitingNames(ctx, k.lib)
	if err != nil && ctx.Err() == nil {
		logger.Error("review counts: the names waiting", "err", err)
	}
	return n
}
