package exchanges

import (
	"context"
	"errors"
	"time"

	"reflib/internal/api"
	"reflib/internal/app/apierr"
	"reflib/internal/app/base"
	"reflib/internal/app/event"
	"reflib/internal/app/job"

	c "reflib/internal/contracts"
)

// The export and the import (ADR 0046 §4, §5) run as jobs of the app, one
// at a time: exchange.progress says how far, the pause and the governor
// hold them between two chunks, and Stop ends them there.

// exchangeEvery is how often exchange.progress is sent while one runs.
const exchangeEvery = 250 * time.Millisecond

// Exchanges is the export and the import of the library (ADR 0046 §4,
// §5): the one that runs or ran last, the file of the lines the last import
// did not match, and the run slot the metadata files share (ADR 0061 §5).
type Exchanges struct {
	*base.Base
	state job.RunState[api.Exchange, *api.Exchange] // exchange.progress
	// unmatched is the file of the lines the last import did not match.
	restFile event.Guarded[string]

	// Hold is why the background work is held, "" while it runs (the
	// backlog's); nil holds nothing.
	Hold func() string
	// Damaged says library.db is damaged (the health check's); nil says it
	// is not.
	Damaged func() bool
	// TakeImport is the export the start-up window chose to fill a new
	// library from, once (the data folder's); nil gives none.
	TakeImport func() string
	// AddLibrary makes a folder a library folder (browse's).
	AddLibrary func(ctx context.Context, path string) error
	// VocabularyChanged tells the merge that the tags, aliases and ignored
	// names changed and has it run (review's); nil tells no one.
	VocabularyChanged func()
	// Described tells the descriptions' tab, the viewer and the text model
	// that the owner's own descriptions of the files were written (the
	// assembly's); nil tells no one.
	Described func(files ...c.FileID)
	// AddPins pins the targets the sidebar has no pin for yet, after those it
	// has, and says how many it added and how many of those cannot be
	// reached now (browse's).
	AddPins func(ctx context.Context, pins []c.Pin) (added, away int, err error)
	// HashLimit is the largest file the hasher reads ahead of a move (the
	// thumbnails' work's); the import waits for the MD5s of those.
	HashLimit int64
}

// NewExchanges is the export and the import over the base; the assembly
// hands it the rest.
func NewExchanges(b *base.Base) *Exchanges { return &Exchanges{Base: b} }

// UseEvents has exchange.progress sent through emit.
func (k *Exchanges) UseEvents(emit event.Emit) { k.state.Use(api.EvExchange, emit, exchangeEvery) }

// errExchangeBusy says an export or an import runs.
func errExchangeBusy() error {
	return apierr.New(api.APIBusy, api.ReasonExchangeBusy, "An export or an import is running", nil)
}

// Start runs a job of the kind on the core's background work,
// unless one runs. run reports what it did through the state it is given.
func (k *Exchanges) Start(asked context.Context, kind, path string, run func(ctx context.Context) error) error {
	started := k.state.Start(context.WithoutCancel(asked), &k.Life, job.RunStart[api.Exchange]{ // the actor of the action that asked
		Reset: func(now *api.Exchange) {
			*now = api.Exchange{ID: now.ID + 1, Kind: kind, Path: path, StartedMs: time.Now().UnixMilli()}
		},
		Begun: func(now api.Exchange) { k.exchangeLine(now, true) },
		Work:  run,
		Ended: k.endExchange,
	})
	if !started {
		return errExchangeBusy()
	}
	return nil
}

// endExchange records how a job ended.
func (k *Exchanges) endExchange(err error, stopped bool) {
	ended := k.state.Update(func(now *api.Exchange) {
		now.Held = ""
		switch {
		case stopped:
			now.State = api.ExchangeStopped
		case err != nil:
			logger.Error("exchange failed", "kind", now.Kind, "err", err)
			now.State, now.Failure = api.ExchangeFailed, api.AsAPIError(err)
		default:
			now.State = api.ExchangeDone
		}
	})
	k.state.Run.End()
	k.exchangeEnded(ended)
	k.state.Send(true)
}

// Set changes the state of the job that runs and says so, at most
// every exchangeEvery unless now.
func (k *Exchanges) Set(now bool, change func(x *api.Exchange)) {
	x := k.state.Update(change)
	k.exchangeLine(x, k.state.Run.Running())
	k.state.Send(now)
}

// Running says whether a job runs.
func (k *Exchanges) Running() bool { return k.state.Run.Running() }

// Now is the job that runs or ran last.
func (k *Exchanges) Now() api.Exchange { return k.state.Snapshot() }

// StopExchange stops the job that runs, between two chunks.
func (k *Exchanges) StopExchange() { k.state.Run.Stop() }

// HeldReason is why background work is held, or "" while it runs. An
// export of a damaged library is not held: it is the owner's way to save
// their work before choosing what to do (board 44).
func (k *Exchanges) HeldReason() string {
	if k.Hold == nil || k.rescuing() {
		return ""
	}
	return k.Hold()
}

// Turn waits while background work is held, saying why; false once
// ctx ends.
func (k *Exchanges) Turn(ctx context.Context) bool {
	for {
		reason := k.HeldReason()
		changed := false
		k.Set(false, func(x *api.Exchange) { changed, x.Held = x.Held != reason, reason })
		if changed {
			k.state.Send(true)
		}
		if reason == "" {
			return ctx.Err() == nil
		}
		if !job.Sleep(ctx, job.Idle) {
			return false
		}
	}
}

// rescuing says the job that runs is an export of a damaged library.
func (k *Exchanges) rescuing() bool {
	export := k.state.Get().Kind == api.ExchangeExport
	return export && k.Damaged != nil && k.Damaged()
}

// errExchangeFailed ends a line as failed; the export's and the import's
// own screens say why.
var errExchangeFailed = errors.New("the export or import failed")

// exchangeLine follows an export or an import: it works while it runs,
// with what it has done of what it has to do.
func (k *Exchanges) exchangeLine(x api.Exchange, running bool) {
	l := k.Jobs.Line(x.Kind, "")
	if !running {
		return
	}
	l.Start(0)
	l.Progress(x.Done, x.Total)
	l.Doing(api.NowFile, x.Path, 0)
}

// exchangeEnded ends the line of an export or an import as it ended.
func (k *Exchanges) exchangeEnded(x api.Exchange) {
	l := k.Jobs.Line(x.Kind, "")
	switch x.State {
	case api.ExchangeStopped:
		l.End(context.Canceled)
	case api.ExchangeFailed:
		l.End(errExchangeFailed)
	default:
		l.End(nil)
	}
}
