package call

import (
	"context"
	"errors"
	"fmt"
	"net"
	"strings"
	"time"

	"reflib/internal/extensions"
	"reflib/internal/loopback"
)

// Kind is how a call failed, a code the app logs and the screens name.
type Kind string

// The kinds of failure (docs/design/extensions.md §13).
const (
	// KindRefused: not reachable; the connection was refused or the address
	// is not on this computer.
	KindRefused Kind = "refused"
	// KindDropped: the connection closed before a reply.
	KindDropped Kind = "dropped"
	// KindTimedOut: the hook point's time ran out.
	KindTimedOut Kind = "timed_out"
	// KindCancelled: the caller gave up (Cancel, leaving the place, the app
	// quitting).
	KindCancelled Kind = "cancelled"
	// KindTooLarge: a reply past its limit.
	KindTooLarge Kind = "too_large"
	// KindNotJSON: a reply that is not JSON.
	KindNotJSON Kind = "not_json"
	// KindInvalid: a reply the schema refuses, another status than 200 (or
	// 204 for an event), a redirect, a stream with no reply.
	KindInvalid Kind = "invalid"
	// KindError: the tool answered an error; Code says which.
	KindError Kind = "error"
	// KindRequest: the app built a request the schema refuses; never sent.
	KindRequest Kind = "request"
	// KindRequestTooLarge: the app's request is past MaxRequest; never
	// sent, and not the tool's fault.
	KindRequestTooLarge Kind = "request_too_large"
	// KindOtherApp: the handshake answered a manifest for another app.
	KindOtherApp Kind = "other_app"
	// KindNeedsNewerApp: the tool serves only versions newer than the app's.
	KindNeedsNewerApp Kind = "needs_newer_app"
	// KindTooOld: the tool serves only versions older than the app's.
	KindTooOld Kind = "too_old"
)

// Failure is a failed call: its kind, and what the tool said or what was
// wrong. It never holds the caller's key.
type Failure struct {
	Kind Kind
	// Code, Message, RetryAfter and Needs are the tool's error (KindError).
	Code       extensions.ErrorCode
	Message    string
	RetryAfter time.Duration
	Needs      []extensions.Need
	// Status is the HTTP status of a reply other than 200 or 204.
	Status int
	// Problems are where the reply, or the app's request, fails the schema.
	Problems []extensions.Problem
	// Err is the error underneath, from the network or the context.
	Err error
	// Went says a request of the call went out, on this attempt or on one
	// before it, so the tool may hold what it gave.
	Went bool
}

// leaves says whether an attempt that ended so sent its request: any but
// one the app refused to send and one whose connection was refused.
func (f *Failure) leaves() bool {
	return f.Kind != KindRequest && f.Kind != KindRequestTooLarge && f.Kind != KindRefused
}

// Error says the kind and what is known of it.
func (f *Failure) Error() string {
	var b strings.Builder
	b.WriteString("extension call: " + string(f.Kind))
	if f.Code != "" {
		b.WriteString(" " + string(f.Code))
	}
	if f.Status != 0 {
		fmt.Fprintf(&b, ", status %d", f.Status)
	}
	if f.Message != "" {
		b.WriteString(": " + f.Message)
	}
	for _, p := range f.Problems {
		b.WriteString("; " + p.String())
	}
	if f.Err != nil {
		b.WriteString(": " + f.Err.Error())
	}
	return b.String()
}

// Unwrap is the error underneath.
func (f *Failure) Unwrap() error { return f.Err }

// AsFailure is err's Failure, or nil when it holds none.
func AsFailure(err error) *Failure {
	if f, ok := errors.AsType[*Failure](err); ok {
		return f
	}
	return nil
}

// errTimedOut is the cause of a context ended by a hook point's time.
var errTimedOut = errors.New("the hook point's time ran out")

// classify names a failed exchange made under ctx.
func classify(ctx context.Context, err error) *Failure {
	if f := AsFailure(err); f != nil {
		return f
	}
	switch {
	case errors.Is(context.Cause(ctx), errTimedOut):
		return &Failure{Kind: KindTimedOut, Err: errTimedOut}
	case ctx.Err() != nil:
		return &Failure{Kind: KindCancelled, Err: context.Cause(ctx)}
	case errors.Is(err, loopback.ErrRedirect):
		return &Failure{Kind: KindInvalid, Err: loopback.ErrRedirect}
	case errors.Is(err, loopback.ErrNotLoopback), isDial(err):
		return &Failure{Kind: KindRefused, Err: err}
	default:
		return &Failure{Kind: KindDropped, Err: err}
	}
}

// isDial says whether err is a failure to connect.
func isDial(err error) bool {
	var op *net.OpError
	return errors.As(err, &op) && op.Op == "dial"
}

// replyFailure is the tool's error as a Failure.
func replyFailure(e *extensions.Error) *Failure {
	return &Failure{
		Kind:       KindError,
		Code:       e.Code,
		Message:    e.Message,
		RetryAfter: min(time.Duration(e.RetryAfter)*time.Second, time.Hour),
		Needs:      e.Needs,
	}
}
