package app

import (
	"context"
	"errors"
	"log"
	"time"

	"reflib/internal/api"
)

// The export and the import (ADR 0046 §4, §5) run as jobs of the core, one
// at a time: exchange.progress says how far, the pause and the governor
// hold them between two chunks, and Stop ends them there.

// exchangeEvery is how often exchange.progress is sent while one runs.
const exchangeEvery = 250 * time.Millisecond

// exchanges is the export or import that runs or ran last.
type exchanges struct {
	state published[api.Exchange, *api.Exchange] // exchange.progress
	run   oneRun
	// unmatched is the file of the lines the last import did not match.
	unmatched guarded[string]
}

// errExchangeBusy says an export or an import runs.
func errExchangeBusy() error {
	return fail(api.APIBusy, api.ReasonExchangeBusy, "An export or an import is running", nil)
}

// startExchange runs a job of the kind on the core's background work,
// unless one runs. run reports what it did through the state it is given.
func (k *Core) startExchange(asked context.Context, kind, path string, run func(ctx context.Context) error) error {
	x := &k.exch
	ctx, ok := x.run.begin(context.WithoutCancel(asked)) // the actor of the action that asked
	if !ok {
		return errExchangeBusy()
	}
	started := x.state.update(func(now *api.Exchange) {
		*now = api.Exchange{ID: now.ID + 1, Kind: kind, Path: path, StartedMs: time.Now().UnixMilli()}
	})
	k.exchangeLine(started, true)
	if !x.run.in(ctx, &k.life, func(ctx context.Context) { k.endExchange(run(ctx), ctx.Err() != nil) }) {
		k.endExchange(errors.New("the app is stopping"), true)
	}
	x.state.send(true)
	return nil
}

// endExchange records how a job ended.
func (k *Core) endExchange(err error, stopped bool) {
	x := &k.exch
	ended := x.state.update(func(now *api.Exchange) {
		now.Held = ""
		switch {
		case stopped:
			now.State = api.ExchangeStopped
		case err != nil:
			log.Printf("%s: %v", now.Kind, err)
			now.State, now.Failure = api.ExchangeFailed, apiErrorOf(err)
		default:
			now.State = api.ExchangeDone
		}
	})
	x.run.end()
	k.exchangeEnded(ended)
	x.state.send(true)
}

// apiErrorOf is the error the UI words: an *api.APIError as it is, any
// other as internal.
func apiErrorOf(err error) *api.APIError {
	var e *api.APIError
	if errors.As(err, &e) {
		return e
	}
	return &api.APIError{Code: api.APIInternal, Message: "internal error; see the log"}
}

// setExchange changes the state of the job that runs and says so, at most
// every exchangeEvery unless now.
func (k *Core) setExchange(now bool, change func(x *api.Exchange)) {
	x := k.exch.state.update(change)
	k.exchangeLine(x, k.exch.run.running())
	k.exch.state.send(now)
}

// exchangeNow is the job that runs or ran last.
func (k *Core) exchangeNow() api.Exchange { return k.exch.state.snapshot() }

// stopExchange stops the job that runs, between two chunks.
func (k *Core) stopExchange() { k.exch.run.stop() }

// heldReason is why background work is held, or "" while it runs. An
// export of a damaged library is not held: it is the owner's way to save
// their work before choosing what to do (board 44).
func (k *Core) heldReason() string {
	if k.Backlog == nil || !k.Backlog.Held() || k.rescuing() {
		return ""
	}
	if r := k.Backlog.Background().Reason; r != "" {
		return r
	}
	return api.ReasonUserPause
}

// exchangeTurn waits while background work is held, saying why; false once
// ctx ends.
func (k *Core) exchangeTurn(ctx context.Context) bool {
	for {
		reason := k.heldReason()
		changed := false
		k.setExchange(false, func(x *api.Exchange) { changed, x.Held = x.Held != reason, reason })
		if changed {
			k.exch.state.send(true)
		}
		if reason == "" {
			return ctx.Err() == nil
		}
		if !sleep(ctx, backlogIdle) {
			return false
		}
	}
}

// rescuing says the job that runs is an export of a damaged library.
func (k *Core) rescuing() bool {
	export := k.exch.state.get().Kind == api.ExchangeExport
	return export && k.Integrity != nil && k.Integrity.Health().Damaged
}
