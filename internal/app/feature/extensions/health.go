package extensions

import (
	"context"
	"errors"
	"time"

	"reflib/internal/api"
	"reflib/internal/extensions"
	"reflib/internal/extensions/call"

	c "reflib/internal/contracts"
)

// The switch-off (docs/design/extensions.md §13): three failures within a
// minute switch an extension off.
const (
	failuresAllowed = 3
	failureWindow   = time.Minute
)

// Do makes a hook call to the extension id, on and reachable, and logs
// it: files is how many files it gives. A failure that counts (a time
// out, a reply that breaks the protocol, the error invalid or internal)
// is one towards the switch-off; one not reachable is not, nor a call
// dropped because its tool exited (the exit is counted), which is told
// apart without holding the caller (settle). A background
// call's retry asks for the client again: a tool started again listens
// elsewhere. A request past the app's own limit is the app's: it is not in
// the call log and counts for nothing. Every call says the app's language.
// Refusals before the call are the UI's errors.
func Do[Req, Rep any](ctx context.Context, x *Extensions, id string, in call.Call[Req], files int) (Rep, error) {
	var zero Rep
	client, err := x.ready(ctx, id)
	if err != nil {
		return zero, err
	}
	if in.ID == "" {
		in.ID = call.NewID()
	}
	in.Language = x.language()
	in.Resolve = func(ctx context.Context) (*call.Client, error) { return x.ready(ctx, id) }
	r := x.toolOf(id)
	x.calls.begin(id)
	x.touch(id)
	start := x.now()
	done := x.underway(in.ID, id)
	rep, sizes, err := call.DoSized[Req, Rep](ctx, client, in)
	done()
	x.touch(id)
	x.calls.end(id)
	if f := call.AsFailure(err); f != nil && f.Kind == call.KindRequestTooLarge {
		logger.Info("a request too large was not sent", "extension", id, "hook", in.Hook, "files", files)
		return rep, err
	}
	x.logCall(Call{
		At: start, Extension: id, Hook: in.Hook, ID: in.ID, Files: files, Result: result(err),
		Ms: x.now().Sub(start).Milliseconds(), Sent: sizes.Sent, Got: sizes.Got,
	})
	x.settle(ctx, id, r, err)
	return rep, err
}

// language is the app's language as the tools are told it: en unless the
// assembly says cs.
func (x *Extensions) language() string {
	if x.Language != nil && x.Language() == api.LanguageCzech {
		return api.LanguageCzech
	}
	return api.LanguageEnglish
}

// exitNoticed is how long after a dropped call the tool's exit is looked
// for (settle).
const exitNoticed = 2 * time.Second

// settle notes how a call of id to the tool r ended (answered). A call
// whose connection dropped as the tool exited is the exit's, counted once
// as an exit (lost), not again as the call's failure; an exit not seen
// yet is waited for a while in the background, so the caller and its
// retries go on at once.
func (x *Extensions) settle(ctx context.Context, id string, r *tool, err error) {
	f := call.AsFailure(err)
	if r == nil || f == nil || f.Kind != call.KindDropped {
		x.answered(ctx, id, err)
		return
	}
	select {
	case <-r.proc.Done():
		return
	default:
	}
	ctx = context.WithoutCancel(ctx)
	go func() {
		select {
		case <-r.proc.Done():
		case <-time.After(exitNoticed):
			x.answered(ctx, id, err)
		}
	}()
}

// ready is the client of the extension id when it may be called: the
// switch for all on, it on, and an address to call.
func (x *Extensions) ready(ctx context.Context, id string) (*call.Client, error) {
	e, err := x.callable(ctx, id)
	if err != nil {
		return nil, err
	}
	address, err := x.address(ctx, e)
	if err != nil {
		return nil, err
	}
	return x.client(id, address, e.CallKey)
}

// callable is the extension id's row when it may be called: the switch
// for all on and it on.
func (x *Extensions) callable(ctx context.Context, id string) (c.Extension, error) {
	all, err := x.AllOn(ctx)
	if err != nil {
		return c.Extension{}, storeError(err)
	}
	if !all {
		return c.Extension{}, errAllOff()
	}
	e, err := x.store.Extension(ctx, id)
	if err != nil {
		return c.Extension{}, storeError(err)
	}
	if !e.On {
		return c.Extension{}, errOff(id)
	}
	return e, nil
}

// address is where the extension listens: its row's, or its tool started
// (Tools.Launch, step 2.2).
func (x *Extensions) address(ctx context.Context, e c.Extension) (string, error) {
	if e.Address != "" {
		return e.Address, nil
	}
	if x.tools == nil {
		x.with(e.ID, func(h *held) { h.reach = api.ExtensionNotStarted })
		return "", errNoAddress(e.ID)
	}
	return x.tools.Launch(ctx, e)
}

// touch notes a call of id's tool now, for its idle time.
func (x *Extensions) touch(id string) {
	if x.tools != nil {
		x.tools.touch(id)
	}
}

// client is the client of id at address, made once per address.
func (x *Extensions) client(id, address, key string) (*call.Client, error) {
	x.mu.Lock()
	defer x.mu.Unlock()
	h := x.heldOf(id)
	if h.client != nil && h.clientFor == address {
		return h.client, nil
	}
	cl, err := call.New(call.Options{Address: address, Key: key, AppVersion: x.b.Version, Timeouts: x.Timeouts, Backoff: x.Backoff})
	if err != nil {
		return nil, errAddress(address)
	}
	h.client, h.clientFor = cl, address
	return cl, nil
}

// answered notes how a call of id ended: one that worked makes it
// reachable; one that failed is noted, and counted when it counts. The UI
// is told when what it shows changed: a failing extension that answers
// again recovers in its list.
func (x *Extensions) answered(ctx context.Context, id string, err error) {
	if err == nil {
		recovered := false
		x.with(id, func(h *held) {
			recovered = h.reach != api.ExtensionReachable || h.failure != "" || h.code != ""
			h.reach, h.failure, h.code = api.ExtensionReachable, "", ""
		})
		if recovered {
			x.changed(nil)
		}
		return
	}
	f := call.AsFailure(err)
	if f == nil || f.Kind == call.KindCancelled || f.Kind == call.KindRequest {
		return
	}
	off, shown := false, false
	x.with(id, func(h *held) {
		was := [3]string{h.reach, h.failure, h.code}
		defer func() { shown = was != [3]string{h.reach, h.failure, h.code} }()
		h.failure, h.code = string(f.Kind), string(f.Code)
		if f.Kind == call.KindRefused {
			h.reach = api.ExtensionNotReachable
			return
		}
		if !counts(f) {
			return
		}
		h.reach = api.ExtensionFailing
		off = h.count(x.now())
	})
	if off {
		x.switchedOff(ctx, id)
		return
	}
	if shown {
		x.changed(nil)
	}
}

// counts says whether a failure counts towards the switch-off: a time out,
// a reply that breaks the protocol, the error invalid or internal.
func counts(f *call.Failure) bool {
	switch f.Kind {
	case call.KindTimedOut, call.KindDropped, call.KindTooLarge, call.KindNotJSON, call.KindInvalid:
		return true
	case call.KindError:
		return f.Code == extensions.CodeInvalid || f.Code == extensions.CodeInternal
	}
	return false
}

// count adds a failure at now; true when it is the third within a minute,
// which switches the extension off.
func (h *held) count(now time.Time) bool {
	kept := h.failures[:0]
	for _, at := range h.failures {
		if now.Sub(at) < failureWindow {
			kept = append(kept, at)
		}
	}
	h.failures = append(kept, now)
	if len(h.failures) < failuresAllowed {
		return false
	}
	h.failures, h.failedOff = nil, true
	return true
}

// switchedOff switches id off after its failures and tells the UI, with
// the notice.
func (x *Extensions) switchedOff(ctx context.Context, id string) {
	if err := x.turnOff(ctx, id); err != nil && !errors.Is(err, c.ErrNoRow) {
		logger.Error("switch an extension off after its failures", "extension", id, "err", err)
	}
	logger.Warn("an extension was switched off after failing three times within a minute", "extension", id)
	x.changed(&api.ExtensionNotice{Code: api.ExtensionNoticeSwitchedOff, Extension: id})
}
