package conform

import (
	"encoding/json"
	"fmt"
	"slices"
	"time"

	"reflib/internal/extensions"
	"reflib/internal/extensions/call"
)

// The statuses that refuse a wrong key.
const (
	statusUnauthorized = 401
	statusForbidden    = 403
)

// events sends each event served a batch, a reset and a batch after a gap
// in seq: each answered 204 or ok.
func (r *run) events() []Result {
	var out []Result
	for _, ev := range r.eventNames() {
		out = append(out, r.event(ev))
	}
	return out
}

// eventNames are the events the manifest serves, as hook points or wanted.
func (r *run) eventNames() []string {
	var out []string
	for _, h := range slices.Concat(r.m.Hooks, r.m.Events) {
		if extensions.IsEvent(h) && !slices.Contains(out, h) {
			out = append(out, h)
		}
	}
	return out
}

// event checks one event.
func (r *run) event(ev string) Result {
	sends := []struct {
		what string
		data map[string]any
	}{{"a batch", batch(ev, 1)}, {"a reset", reset(ev, 2)}, {"a gap in seq", batch(ev, 5)}}
	for _, s := range sends {
		if _, err := call.Do[any, json.RawMessage](r.ctx, r.c, call.Call[any]{Hook: ev, Data: s.data}); err != nil {
			res := failed(CheckEvents, ev, err)
			res.Detail = s.what + ": " + res.Detail
			return res
		}
	}
	return Result{Check: CheckEvents, Hook: ev, Status: Pass}
}

// raw sends hook an envelope with data as it is.
func (r *run) raw(hook string, data any) error {
	env := call.Envelope(r.c, hook, call.NewID(), 1, time.Now(), "en", data)
	b, err := json.Marshal(env)
	if err != nil {
		return err
	}
	_, err = call.Raw(r.ctx, r.c, hook, env.Call.ID, b)
	return err
}

// badRequest sends the first hook point served a request without its
// data's fields: answered invalid.
func (r *run) badRequest() Result {
	if len(r.m.Hooks) == 0 {
		return Result{Check: CheckBadRequest, Status: Skip, Detail: "no hook point is served"}
	}
	return r.wantCode(CheckBadRequest, r.m.Hooks[0], extensions.CodeInvalid)
}

// unknown sends a hook point no profile has: answered unsupported.
func (r *run) unknown() Result {
	return r.wantCode(CheckUnknownHook, unknownHook, extensions.CodeUnsupported)
}

// wantCode sends hook empty data and wants the error code.
func (r *run) wantCode(check Name, hook string, code extensions.ErrorCode) Result {
	err := r.raw(hook, map[string]any{})
	f := call.AsFailure(err)
	switch {
	case err == nil:
		return Result{Check: check, Hook: hook, Status: Fail, Detail: fmt.Sprintf("answered ok, want the error %s", code)}
	case f != nil && f.Kind == call.KindError && f.Code == code:
		return Result{Check: check, Hook: hook, Status: Pass}
	}
	res := failed(check, hook, err)
	res.Detail = fmt.Sprintf("want the error %s: %s", code, res.Detail)
	return res
}

// key calls the first hook point with a wrong key, when the manifest says
// the tool checks it: refused with 401 or 403, or answered with an error
// the right key does not get. The same error to both is skipped: the
// generated data may fairly get one, so it does not tell whether the key was
// looked at.
func (r *run) key() Result {
	switch {
	case !r.m.ChecksKey:
		return Result{Check: CheckKey, Status: Skip, Detail: "the manifest does not say checksKey"}
	case len(r.m.Hooks) == 0:
		return Result{Check: CheckKey, Status: Skip, Detail: "no hook point is served"}
	}
	wrong, err := client(r.address, r.o, "wrong-"+call.NewID())
	if err != nil {
		return failed(CheckKey, "", err)
	}
	defer wrong.CloseIdle() // used once
	h := r.m.Hooks[0]
	d, err := data(r.m, h)
	if err != nil {
		return Result{Check: CheckKey, Hook: h, Status: Fail, Detail: err.Error()}
	}
	_, err = call.Do[any, json.RawMessage](r.ctx, wrong, call.Call[any]{Hook: h, Data: d})
	f := call.AsFailure(err)
	switch {
	case err == nil:
		return Result{Check: CheckKey, Hook: h, Status: Fail, Detail: "a wrong key was answered ok"}
	case f != nil && (f.Status == statusUnauthorized || f.Status == statusForbidden):
		return Result{Check: CheckKey, Hook: h, Status: Pass}
	}
	_, right := call.Do[any, json.RawMessage](r.ctx, r.c, call.Call[any]{Hook: h, Data: d})
	switch {
	case right != nil && sameAnswer(nil, nil, err, right):
		return Result{Check: CheckKey, Hook: h, Status: Skip, Detail: "could not tell: the right key gets the same error, " + right.Error()}
	case f != nil && f.Kind == call.KindError:
		return Result{Check: CheckKey, Hook: h, Status: Pass}
	}
	return failed(CheckKey, h, err)
}

// retry calls a background hook point twice with one call ID: the same
// answer.
func (r *run) retry() Result {
	h := r.backgroundHook()
	if h == "" {
		return Result{Check: CheckRetry, Status: Skip, Detail: "no hook point runs in the background"}
	}
	d, err := data(r.m, h)
	if err != nil {
		return Result{Check: CheckRetry, Hook: h, Status: Fail, Detail: err.Error()}
	}
	in := call.Call[any]{Hook: h, ID: call.NewID(), At: time.Now(), Data: d}
	first, err1 := call.Do[any, json.RawMessage](r.ctx, r.c, in)
	in.Attempt = 2
	second, err2 := call.Do[any, json.RawMessage](r.ctx, r.c, in)
	if !sameAnswer(first, second, err1, err2) {
		return Result{Check: CheckRetry, Hook: h, Status: Fail, Detail: fmt.Sprintf("answered %s, then %s", answer(first, err1), answer(second, err2))}
	}
	return Result{Check: CheckRetry, Hook: h, Status: Pass}
}

// backgroundHook is source.find when it runs in the background, else
// file.preview, else the first event served, else "".
func (r *run) backgroundHook() string {
	if sf := r.m.SourceFind; sf != nil && sf.Background && slices.Contains(r.m.Hooks, extensions.HookSourceFind) {
		return extensions.HookSourceFind
	}
	if slices.Contains(r.m.Hooks, extensions.HookFilePreview) {
		return extensions.HookFilePreview
	}
	if evs := r.eventNames(); len(evs) > 0 {
		return evs[0]
	}
	return ""
}

// sameAnswer says whether two answers are the same: equal JSON, or the
// same failure.
func sameAnswer(a, b json.RawMessage, errA, errB error) bool {
	fa, fb := call.AsFailure(errA), call.AsFailure(errB)
	if errA != nil || errB != nil {
		return fa != nil && fb != nil && fa.Kind == fb.Kind && fa.Code == fb.Code
	}
	return extensions.SameJSON(orNull(a), orNull(b))
}

// orNull is b, or null when empty (an event's 204).
func orNull(b json.RawMessage) json.RawMessage {
	if len(b) == 0 {
		return json.RawMessage("null")
	}
	return b
}

// answer is an answer as text.
func answer(b json.RawMessage, err error) string {
	if err != nil {
		return err.Error()
	}
	return string(orNull(b))
}
