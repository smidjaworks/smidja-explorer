package app

import (
	"context"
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
	state runState[api.Exchange, *api.Exchange] // exchange.progress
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
	started := k.exch.state.start(context.WithoutCancel(asked), &k.life, runStart[api.Exchange]{ // the actor of the action that asked
		reset: func(now *api.Exchange) {
			*now = api.Exchange{ID: now.ID + 1, Kind: kind, Path: path, StartedMs: time.Now().UnixMilli()}
		},
		begun: func(now api.Exchange) { k.exchangeLine(now, true) },
		work:  run,
		ended: k.endExchange,
	})
	if !started {
		return errExchangeBusy()
	}
	return nil
}

// endExchange records how a job ended.
func (k *Core) endExchange(err error, stopped bool) {
	x := &k.exch
	ended := x.state.Update(func(now *api.Exchange) {
		now.Held = ""
		switch {
		case stopped:
			now.State = api.ExchangeStopped
		case err != nil:
			log.Printf("%s: %v", now.Kind, err)
			now.State, now.Failure = api.ExchangeFailed, api.AsAPIError(err)
		default:
			now.State = api.ExchangeDone
		}
	})
	x.state.run.end()
	k.exchangeEnded(ended)
	x.state.Send(true)
}

// setExchange changes the state of the job that runs and says so, at most
// every exchangeEvery unless now.
func (k *Core) setExchange(now bool, change func(x *api.Exchange)) {
	x := k.exch.state.Update(change)
	k.exchangeLine(x, k.exch.state.run.running())
	k.exch.state.Send(now)
}

// exchangeNow is the job that runs or ran last.
func (k *Core) exchangeNow() api.Exchange { return k.exch.state.Snapshot() }

// stopExchange stops the job that runs, between two chunks.
func (k *Core) stopExchange() { k.exch.state.run.stop() }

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
			k.exch.state.Send(true)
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
	export := k.exch.state.Get().Kind == api.ExchangeExport
	return export && k.Integrity != nil && k.Integrity.Health().Damaged
}
