package call

import (
	"context"
	"encoding/json"
	"net/http"
	"net/url"
	"time"
	"uuid"

	"reflib/internal/extensions"
)

// maxAttempt is the schema's highest call.attempt: the first and three
// retries.
const maxAttempt = 4

// Call is one hook call.
type Call[T any] struct {
	// Hook is the hook point, by the profile's name.
	Hook string
	// ID is the call's ID, the same on a retry; "" makes a new one.
	ID string
	// Attempt is the first attempt's number; 0 is 1. A caller retrying a
	// call itself passes the next one.
	Attempt int
	// At is when the call was first made; zero is now.
	At time.Time
	// Language is the app's language (en, cs); "" is en.
	Language string
	// Data is the hook point's request.
	Data T
	// Background retries a failed call after the backoff (events, the
	// background source.find line); a call the owner made is never retried.
	Background bool
	// Progress is passed a streamed reply's progress, at most every 250 ms.
	Progress func(extensions.ProgressState)
	// Resolve, when not nil, gives the client of each retry: a tool that
	// exited and was started again listens elsewhere. Its error ends the
	// retries with the last attempt's failure (the tool is gone or off).
	Resolve func(ctx context.Context) (*Client, error)
	// Still, when not nil, is asked before each retry whether what Data
	// holds may still be sent: a file may be held back, a permission or a
	// folder taken back while the retry waits. False ends the retries with
	// the last attempt's failure.
	Still func(ctx context.Context) bool
}

// Do makes the call: its request checked against the schema, sent, and the
// reply read and checked; it returns the reply's ok, or the zero T for an
// event's 204. A failure is a *Failure; the tool's error is one of
// KindError with its code.
func Do[Req, Rep any](ctx context.Context, c *Client, in Call[Req]) (Rep, error) {
	out, _, err := DoSized[Req, Rep](ctx, c, in)
	return out, err
}

// Sizes are the bytes of a call's last attempt: the request's body sent,
// and the reply's body read (0 for none).
type Sizes struct {
	Sent, Got int64
}

// DoSized is Do, with the bytes of its last attempt, as they went over
// the wire: what the call log keeps.
func DoSized[Req, Rep any](ctx context.Context, c *Client, in Call[Req]) (Rep, Sizes, error) {
	in = in.withDefaults()
	s := specOf(in.Hook)
	to, went := c, false
	for attempt := in.Attempt; ; attempt++ {
		out, sizes, err := attemptOnce[Req, Rep](ctx, to, s, in, attempt)
		if err == nil {
			return out, sizes, nil
		}
		if f := AsFailure(err); f != nil {
			went = went || f.leaves()
			f.Went = went
		}
		wait, again := c.retryAfter(in.Background, attempt-in.Attempt, attempt, err)
		if !again || c.wait(ctx, wait) != nil {
			return out, sizes, err
		}
		if to, again = in.next(ctx, to); !again {
			return out, sizes, err
		}
	}
}

// next is the client of the retry due now, to when none is resolved;
// false when the call is not made again.
func (in Call[T]) next(ctx context.Context, to *Client) (*Client, bool) {
	if in.Still != nil && !in.Still(ctx) {
		return to, false
	}
	if in.Resolve == nil {
		return to, true
	}
	next, err := in.Resolve(ctx)
	return next, err == nil
}

// withDefaults fills what the caller left out.
func (in Call[T]) withDefaults() Call[T] {
	if in.ID == "" {
		in.ID = NewID()
	}
	if in.Attempt < 1 {
		in.Attempt = 1
	}
	if in.At.IsZero() {
		in.At = time.Now()
	}
	if in.Language == "" {
		in.Language = "en"
	}
	return in
}

// attemptOnce builds the attempt's request, checks it and sends it.
func attemptOnce[Req, Rep any](ctx context.Context, c *Client, s hookSpec, in Call[Req], attempt int) (Rep, Sizes, error) {
	var zero Rep
	env := Envelope(c, in.Hook, in.ID, attempt, in.At, in.Language, in.Data)
	body, ps := extensions.Encode("request", env)
	if len(ps) > 0 {
		return zero, Sizes{}, &Failure{Kind: KindRequest, Problems: ps}
	}
	if len(body) > MaxRequest {
		return zero, Sizes{}, &Failure{Kind: KindRequestTooLarge}
	}
	b, err := c.post(ctx, s, in.Hook, in.ID, body, in.Progress)
	sizes := Sizes{Sent: int64(len(body)), Got: int64(len(b))}
	if err != nil || b == nil {
		return zero, sizes, err
	}
	out, err := decodeReply[Rep](s.reply, b, c.strict)
	if err == nil && s.check != nil {
		if ps := s.check(b); len(ps) > 0 {
			return zero, sizes, &Failure{Kind: KindInvalid, Problems: ps}
		}
	}
	return out, sizes, err
}

// retryAfter is the wait before the next attempt of a background call that
// failed with err, after n retries; again is false when it is not retried.
func (c *Client) retryAfter(background bool, n, attempt int, err error) (wait time.Duration, again bool) {
	f := AsFailure(err)
	if !background || f == nil || n >= len(c.backoff) || attempt >= maxAttempt || !retryable(f) {
		return 0, false
	}
	if f.RetryAfter > 0 {
		return f.RetryAfter, true
	}
	return c.backoff[n], true
}

// retryable says whether a failure may pass on its own: the tool not
// reachable or slow, its connection dropped, a server error, or its error
// unavailable, rate_limited or internal.
func retryable(f *Failure) bool {
	switch f.Kind {
	case KindRefused, KindDropped, KindTimedOut:
		return true
	case KindInvalid:
		return f.Status >= http.StatusInternalServerError
	case KindError:
		switch f.Code {
		case extensions.CodeUnavailable, extensions.CodeRateLimited, extensions.CodeInternal:
			return true
		}
	}
	return false
}

// post sends body to the hook point within its time: the reply's body, or
// nil for an event's 204.
func (c *Client) post(ctx context.Context, s hookSpec, hook, id string, body []byte, progress func(extensions.ProgressState)) ([]byte, error) {
	ctx, cancel := context.WithTimeoutCause(ctx, c.timeout(hook, s), errTimedOut)
	defer cancel()
	req, err := c.request(ctx, http.MethodPost, "/hooks/"+url.PathEscape(hook), body, id)
	if err != nil {
		return nil, classify(ctx, err)
	}
	b, err := c.exchange(req, s, progress)
	if err != nil {
		return nil, classify(ctx, err)
	}
	return b, nil
}

// decodeReply checks a reply against the schema, its ok against def ("" is
// any object): the ok, or the tool's error as a Failure. Of a view and a
// patch's blocks only the frame is checked, unless strict.
func decodeReply[T any](def string, b []byte, strict bool) (T, error) {
	var zero T
	var rep extensions.Reply[T]
	var ps []extensions.Problem
	switch {
	case def == "":
		rep, ps = extensions.Decode[extensions.Reply[T]]("reply", b)
	case strict:
		rep, ps = extensions.DecodeReply[T](def, b)
	default:
		rep, ps = extensions.DecodeReplyFrame[T](def, b)
	}
	switch {
	case len(ps) > 0:
		return zero, &Failure{Kind: KindInvalid, Problems: ps}
	case rep.Error != nil:
		return zero, replyFailure(rep.Error)
	case rep.OK == nil:
		return zero, &Failure{Kind: KindInvalid}
	}
	return *rep.OK, nil
}

// Raw sends body to hook as it is, unchecked, once: for the conformance
// check, which sends what the app never would. The reply is checked
// against the reply envelope only; its ok is returned as it came.
func Raw(ctx context.Context, c *Client, hook, id string, body []byte) (json.RawMessage, error) {
	s := specOf(hook)
	b, err := c.post(ctx, s, hook, id, body, nil)
	if err != nil || b == nil {
		return nil, err
	}
	return decodeReply[json.RawMessage]("", b, c.strict)
}

// Envelope is the request of a hook call from this client.
func Envelope[T any](c *Client, hook, id string, attempt int, at time.Time, language string, data T) extensions.Request[T] {
	return extensions.Request[T]{
		Protocol: extensions.Protocol,
		App: extensions.App{
			ID: extensions.AppID, Name: "smidja explorer",
			Version: c.version, Profile: extensions.Profile,
		},
		Call:     extensions.Call{ID: id, Hook: hook, Attempt: attempt, At: at.UTC().Truncate(time.Second)},
		Language: language,
		Data:     data,
	}
}

// NewID is a new call ID, a random UUID (version 4).
func NewID() string {
	return uuid.NewV4().String()
}
