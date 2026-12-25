package call

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"slices"
	"strconv"
	"time"

	"reflib/internal/extensions"
	"reflib/internal/loopback"
)

// Hello is what the handshake gave: the manifest as served and checked,
// its bytes, and the versions both sides serve.
type Hello struct {
	Manifest extensions.Manifest
	Raw      []byte
	Protocol int
	Profile  int
}

// handshakeTries are the tries the handshake's time is split into.
const handshakeTries = 3

// errTryTimedOut is the cause of a handshake's try ended by its own share
// of the time: the next try is made.
var errTryTimedOut = errors.New("the handshake's try ran out of time")

// Handshake reads the extension's manifest (GET /extension) within 3 s:
// checked against the schema, made for this app, and sharing a protocol
// and a profile version with it. A tool that cannot work answers an error
// (unavailable, with what it needs): a Failure of KindError.
//
// The time is split into handshakeTries tries (1 s each by default), each
// on a connection of its own, closed after: a loopback filter (an
// antivirus's was seen to) may hold a connection after it is made, and
// nothing else ends a request written but never answered. A try that runs
// out of its share, or whose connection drops, is made again while time
// is left; the GET changes nothing, so a second one is safe.
func (c *Client) Handshake(ctx context.Context) (Hello, error) {
	total := c.timeout(extensions.Handshake, handshakeSpec)
	ctx, cancel := context.WithTimeoutCause(ctx, total, errTimedOut)
	defer cancel()
	share := total / handshakeTries
	for try := 1; ; try++ {
		b, err := c.handshakeTry(ctx, share, try == handshakeTries)
		if err == nil {
			return readManifest(b)
		}
		if f := classify(ctx, err); try == handshakeTries || ctx.Err() != nil || !againAfter(err) {
			return Hello{}, f
		}
	}
}

// handshakeTry is one try of the handshake under ctx, ending past share
// unless it is the last: the answer's body.
func (c *Client) handshakeTry(ctx context.Context, share time.Duration, last bool) ([]byte, error) {
	if !last {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeoutCause(ctx, share, errTryTimedOut)
		defer cancel()
	}
	req, err := c.request(ctx, http.MethodGet, "/extension", nil, "")
	if err != nil {
		return nil, &Failure{Kind: KindInvalid, Err: err}
	}
	req.Header.Set("X-Smidja-App", extensions.AppID+"; profile="+strconv.Itoa(extensions.Profile)+"; version="+c.version)
	req.Close = true
	b, err := c.exchange(req, handshakeSpec, nil)
	if err != nil && errors.Is(context.Cause(ctx), errTryTimedOut) {
		return nil, errTryTimedOut
	}
	return b, err
}

// againAfter says whether a handshake's try that failed with err is made
// again: its share of the time ran out, or its connection dropped.
func againAfter(err error) bool {
	if errors.Is(err, errTryTimedOut) {
		return true
	}
	return AsFailure(err) == nil && !isDial(err) && !errors.Is(err, loopback.ErrNotLoopback) && !errors.Is(err, loopback.ErrRedirect)
}

// served is the top of a handshake's answer: enough to tell a manifest
// from an error, and another app's manifest from a bad one.
type served struct {
	App   *string         `json:"app"`
	Error json.RawMessage `json:"error"`
}

// readManifest reads a handshake's answer.
func readManifest(b []byte) (Hello, error) {
	var top served
	if json.Unmarshal(b, &top) != nil {
		return Hello{}, &Failure{Kind: KindNotJSON}
	}
	if top.Error != nil {
		_, err := decodeReply[json.RawMessage]("", b, true)
		return Hello{}, err
	}
	if top.App != nil && *top.App != extensions.AppID {
		return Hello{}, &Failure{Kind: KindOtherApp}
	}
	m, ps := extensions.Decode[extensions.Manifest]("manifest", b)
	if len(ps) > 0 {
		return Hello{}, &Failure{Kind: KindInvalid, Problems: ps}
	}
	h := Hello{Manifest: m, Raw: b}
	var f *Failure
	if h.Protocol, f = shared(extensions.Protocol, m.Protocol); f != nil {
		return Hello{}, f
	}
	if h.Profile, f = shared(extensions.Profile, m.Profile); f != nil {
		return Hello{}, f
	}
	return h, nil
}

// shared is the highest version of ours the tool serves too, or the
// failure saying which side is behind.
func shared(ours int, theirs []int) (int, *Failure) {
	if v, ok := extensions.Highest([]int{ours}, theirs); ok {
		return v, nil
	}
	if slices.Min(theirs) > ours {
		return 0, &Failure{Kind: KindNeedsNewerApp}
	}
	return 0, &Failure{Kind: KindTooOld}
}
