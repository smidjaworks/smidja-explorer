package browse

import (
	"context"
	"time"

	"reflib/internal/api"
	"reflib/internal/app/event"
	"reflib/internal/app/job"
	"reflib/internal/app/setting"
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

// searchIndexStores are the stores the indexer reads and writes: what the
// documents are made from, the index, and the version it was made with.
type searchIndexStores interface {
	search.Index
	c.SearchStore
	c.SettingsStore
}

// SearchIndexer keeps the search index in step. The zero value is not
// usable; call NewSearchIndexer.
type SearchIndexer struct {
	lib searchIndexStores
	// Emit sends search.index; nil sends nothing. Set it before Start.
	Emit event.Emit

	job.Parts
	job.Loop

	revs     event.Sequence // of search.index
	reported event.Throttle
	remade   bool // the index is made again for a new search.Version; only the loop reads it
}

func NewSearchIndexer(lib searchIndexStores) *SearchIndexer {
	x := &SearchIndexer{lib: lib, reported: event.Throttle{Every: indexReport}}
	x.Loop = job.NewLoop(api.JobSearch, x.loop)
	return x
}

// loop makes the index again if it was made with another version, then
// writes what is due and waits for more.
func (x *SearchIndexer) loop(ctx context.Context) {
	if err := x.ensureVersion(ctx); err != nil && ctx.Err() == nil {
		logger.Error("search index failed", "err", err)
	}
	x.Polls(ctx, "search index", x.Line, indexPoll, job.Retry, x.pass)
}

// ensureVersion empties the index and marks every file when the index was
// made with another search.Version, or never.
func (x *SearchIndexer) ensureVersion(ctx context.Context) error {
	if same, err := setting.VersionIs(ctx, x.lib, settingIndexed, search.Version); err != nil || same {
		return err
	}
	if err := x.lib.ResetSearch(ctx); err != nil {
		return err
	}
	logger.Info("search index made again", "version", search.Version)
	x.remade = true
	return setting.Write(ctx, x.lib, settingIndexed, search.Version)
}

// pass writes chunks until nothing is due, waiting while the work is
// held, and says how far it is.
func (x *SearchIndexer) pass(ctx context.Context) error {
	wrote := false
	for job.Turn(ctx, x.Held) {
		n, err := search.IndexChunk(ctx, x.lib, indexChunk)
		if err != nil {
			return err
		}
		if n == 0 {
			break
		}
		x.Line.Start(0)
		if x.remade {
			x.Line.Doing(api.NowRemade, "", 0)
		}
		x.Line.Add(n)
		wrote = true
		x.report(ctx, false)
	}
	if wrote {
		x.report(ctx, true)
	}
	if ctx.Err() == nil {
		x.remade = false
	}
	return ctx.Err()
}

// report sends search.index: at most once per indexReport while it works,
// always at the end of a pass. The coverage is read under the sequence's
// lock, so a newer revision never says an older coverage.
func (x *SearchIndexer) report(ctx context.Context, last bool) {
	if !x.reported.Due(last) || x.Emit == nil {
		return
	}
	x.revs.Send(x.Emit, api.EvSearchIndex, func(rev api.Rev) (any, bool) {
		status, err := x.status(ctx, rev)
		if err != nil {
			logger.Error("read the search index status", "err", err)
			return nil, false
		}
		x.due(max(status.Files-status.Indexed, 0))
		return status, true
	})
}

// due says what is left to index: with a total for a long pass, none for
// the short passes that keep up with the writes of other work, which
// count only what they wrote (board 94).
func (x *SearchIndexer) due(n int) {
	if n > 0 {
		x.Line.Remaining(n)
		return
	}
	x.Line.Set(func(st *api.JobStatus) { st.Pending, st.Total = 0, 0 })
}

// Status is how much of the library the index covers, with the revision
// of the last search.index: the coverage is read after it, so it is at
// least as new as that event's.
func (x *SearchIndexer) Status(ctx context.Context) (api.SearchIndex, error) {
	return x.status(ctx, x.revs.Last())
}

// status is the coverage read now, with rev.
func (x *SearchIndexer) status(ctx context.Context, rev api.Rev) (api.SearchIndex, error) {
	cover, err := x.lib.SearchCoverage(ctx)
	return api.SearchIndex{Rev: rev, Files: cover.Files, Indexed: cover.Indexed}, err
}

// UseSearchIndex has the search index kept in the background: held with
// the backlog, kicked by what the scans find, saying search.index as it
// goes.
func (k *Browser) UseSearchIndex(x *SearchIndexer) {
	k.Index = x
	x.Emit = k.Send
	k.Runner.Add(x)
	k.Scans.OnFound(func(context.Context, string, []c.DirID) { x.Kick() })
}

// IndexChanged wakes the indexer after a write of indexed text the owner
// made: the store marked the file, and the owner expects to find it soon.
func (k *Browser) IndexChanged() {
	if k.Index != nil {
		k.Index.Kick()
	}
}
