package app

import (
	"context"
	"errors"
	"log"
	"sync"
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
	mu     sync.Mutex
	now    api.Exchange
	cancel context.CancelFunc
	emit   Emit
	revs   sequence
	sent   throttle
	// unmatched is the file of the lines the last import did not match.
	unmatched string
}

// errExchangeBusy says an export or an import runs.
func errExchangeBusy() error {
	return fail(api.APIBusy, api.ReasonExchangeBusy, "An export or an import is running", nil)
}

// startExchange runs a job of the kind on the core's background work,
// unless one runs. run reports what it did through the state it is given.
func (k *Core) startExchange(asked context.Context, kind, path string, run func(ctx context.Context) error) error {
	x := &k.exch
	x.mu.Lock()
	if x.cancel != nil {
		x.mu.Unlock()
		return errExchangeBusy()
	}
	ctx, cancel := context.WithCancel(context.WithoutCancel(asked)) // the actor of the action that asked
	x.cancel = cancel
	x.now = api.Exchange{ID: x.now.ID + 1, Kind: kind, Path: path, StartedMs: time.Now().UnixMilli()}
	started := x.now
	x.mu.Unlock()
	k.exchangeLine(started, true)
	ok := k.life.Go(func(life context.Context) {
		stop := context.AfterFunc(life, cancel)
		defer stop()
		k.endExchange(run(ctx), ctx.Err() != nil)
	})
	if !ok {
		k.endExchange(errors.New("the app is stopping"), true)
	}
	k.exchanged(true)
	return nil
}

// endExchange records how a job ended.
func (k *Core) endExchange(err error, stopped bool) {
	x := &k.exch
	x.mu.Lock()
	x.cancel = nil
	x.now.Held = ""
	switch {
	case stopped:
		x.now.State = api.ExchangeStopped
	case err != nil:
		log.Printf("%s: %v", x.now.Kind, err)
		x.now.State = api.ExchangeFailed
		x.now.Failure = apiErrorOf(err)
	default:
		x.now.State = api.ExchangeDone
	}
	ended := x.now
	x.mu.Unlock()
	k.exchangeEnded(ended)
	k.exchanged(true)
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
	k.exch.mu.Lock()
	change(&k.exch.now)
	x, running := k.exch.now, k.exch.cancel != nil
	k.exch.mu.Unlock()
	k.exchangeLine(x, running)
	k.exchanged(now)
}

// exchanged sends exchange.progress.
func (k *Core) exchanged(now bool) {
	x := &k.exch
	if x.emit == nil || !x.sent.due(now) {
		return
	}
	x.revs.send(x.emit, api.EvExchange, func(rev api.Rev) (any, bool) {
		x.mu.Lock()
		defer x.mu.Unlock()
		e := x.now
		e.Rev = rev
		return e, true
	})
}

// exchangeNow is the job that runs or ran last.
func (k *Core) exchangeNow() api.Exchange {
	rev := k.exch.revs.last()
	k.exch.mu.Lock()
	defer k.exch.mu.Unlock()
	e := k.exch.now
	e.Rev = rev
	return e
}

// stopExchange stops the job that runs, between two chunks.
func (k *Core) stopExchange() {
	k.exch.mu.Lock()
	cancel := k.exch.cancel
	k.exch.mu.Unlock()
	if cancel != nil {
		cancel()
	}
}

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
			k.exchanged(true)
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
	k.exch.mu.Lock()
	export := k.exch.now.Kind == api.ExchangeExport
	k.exch.mu.Unlock()
	return export && k.Integrity != nil && k.Integrity.Health().Damaged
}
