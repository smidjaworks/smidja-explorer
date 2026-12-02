package app

import (
	"context"
	"encoding/json"
	"log"
	"time"

	"reflib/internal/api"
	"reflib/internal/search"

	c "reflib/internal/contracts"
)

// The search indexer (ADR 0045): the store marks a file due in the
// transaction that changes its indexed text; the indexer writes the rows
// of due library files a chunk at a time and drops the others. It is
// light work: it runs while the backlog may, and stops for the same pause
// and the governor. A new search.Version makes the whole index again.

// indexChunk is how many files are written between two looks at the pause.
const indexChunk = 64

// indexPoll is how often an idle indexer looks for due files; a kick
// wakes it at once.
const indexPoll = 3 * time.Second

// indexReport is how often, at most, the indexer says how far it is.
const indexReport = time.Second

// settingIndexed holds the search.Version the index was made with.
const settingIndexed = "search.version"

// SearchIndexer keeps the search index in step. The zero value is not
// usable; call NewSearchIndexer.
type SearchIndexer struct {
	lib c.Library
	// Held says whether background work is held; nil holds never. Set it before Start.
	Held func() bool
	// Emit sends search.index; nil sends nothing. Set it before Start.
	Emit Emit
	// Line is the search index's line of the Queue. nil reports to no one.
	Line *JobLine

	wake chan struct{}
	life group

	revs     sequence // of search.index
	reported throttle
}

func NewSearchIndexer(lib c.Library) *SearchIndexer {
	return &SearchIndexer{lib: lib, wake: make(chan struct{}, 1), reported: throttle{every: indexReport}}
}

// Start makes the index again if it was made with another version, then
// writes what is due and waits for more.
func (x *SearchIndexer) Start() { x.life.Go(x.loop) }

// Stop ends the loop between two chunks and waits for it.
func (x *SearchIndexer) Stop() { x.life.Stop() }

// Kick says that files may be due.
func (x *SearchIndexer) Kick() {
	select {
	case x.wake <- struct{}{}:
	default:
	}
}

func (x *SearchIndexer) loop(ctx context.Context) {
	if err := x.ensureVersion(ctx); err != nil && ctx.Err() == nil {
		log.Printf("search index: %v", err)
	}
	for {
		err := x.pass(ctx)
		x.Line.End(err)
		if err != nil && ctx.Err() == nil {
			log.Printf("search index: %v", err)
			if !x.wait(ctx, backlogRetry) {
				return
			}
			continue
		}
		if !x.wait(ctx, indexPoll) {
			return
		}
	}
}

// ensureVersion empties the index and marks every file when the index was
// made with another search.Version, or never.
func (x *SearchIndexer) ensureVersion(ctx context.Context) error {
	raw, ok, err := x.lib.Setting(ctx, settingIndexed)
	var stored string
	if err != nil || (ok && json.Unmarshal([]byte(raw), &stored) == nil && stored == search.Version) {
		return err
	}
	if err := x.lib.ResetSearch(ctx); err != nil {
		return err
	}
	value, _ := json.Marshal(search.Version)
	log.Printf("search index: made again for version %s", search.Version)
	return x.lib.PutSetting(ctx, settingIndexed, string(value))
}

// pass writes chunks until nothing is due, waiting while the work is
// held, and says how far it is.
func (x *SearchIndexer) pass(ctx context.Context) error {
	wrote := false
	for x.turn(ctx) {
		n, err := search.IndexChunk(ctx, x.lib, indexChunk)
		if err != nil {
			return err
		}
		if n == 0 {
			break
		}
		x.Line.Start(0)
		x.Line.Add(n)
		wrote = true
		x.report(ctx, false)
	}
	if wrote {
		x.report(ctx, true)
	}
	return ctx.Err()
}

// report sends search.index: at most once per indexReport while it works,
// always at the end of a pass. The coverage is read under the sequence's
// lock, so a newer revision never says an older coverage.
func (x *SearchIndexer) report(ctx context.Context, last bool) {
	if !x.reported.due(last) || x.Emit == nil {
		return
	}
	x.revs.send(x.Emit, api.EvSearchIndex, func(rev api.Rev) (any, bool) {
		status, err := x.status(ctx, rev)
		if err != nil {
			log.Printf("search index: %v", err)
			return nil, false
		}
		x.Line.Remaining(max(status.Files-status.Indexed, 0))
		return status, true
	})
}

// Status is how much of the library the index covers, with the revision
// of the last search.index: the coverage is read after it, so it is at
// least as new as that event's.
func (x *SearchIndexer) Status(ctx context.Context) (api.SearchIndex, error) {
	return x.status(ctx, x.revs.last())
}

// status is the coverage read now, with rev.
func (x *SearchIndexer) status(ctx context.Context, rev api.Rev) (api.SearchIndex, error) {
	cover, err := x.lib.SearchCoverage(ctx)
	return api.SearchIndex{Rev: rev, Files: cover.Files, Indexed: cover.Indexed}, err
}

// turn waits while the work is held; false once Stop was called.
func (x *SearchIndexer) turn(ctx context.Context) bool {
	for x.Held != nil && x.Held() {
		if !x.wait(ctx, backlogIdle) {
			return false
		}
	}
	return ctx.Err() == nil
}

// wait waits for d, a kick or Stop; false for Stop.
func (x *SearchIndexer) wait(ctx context.Context, d time.Duration) bool {
	timer := time.NewTimer(d)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return false
	case <-x.wake:
		return true
	case <-timer.C:
		return true
	}
}

// UseSearchIndex has the search index kept in the background: held with
// the backlog, kicked by what the scans find, saying search.index as it
// goes. Call it after UseBacklog.
func (k *Core) UseSearchIndex(x *SearchIndexer, emit Emit) {
	k.Index = x
	x.Emit = emit
	x.Line = k.Jobs.Line(api.JobSearch, "")
	if k.Backlog != nil {
		x.Held = k.Backlog.HeldFor(api.JobSearch)
	}
	k.Scans.OnFound(func(context.Context, string, []c.DirID) { x.Kick() })
}

// indexChanged wakes the indexer after a write of indexed text the owner
// made: the store marked the file, and the owner expects to find it soon.
func (k *Core) indexChanged() {
	if k.Index != nil {
		k.Index.Kick()
	}
}
