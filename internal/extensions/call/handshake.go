package call

import (
	"context"
	"encoding/json"
	"net/http"
	"slices"
	"strconv"

	"reflib/internal/extensions"
)

// Hello is what the handshake gave: the manifest as served and checked,
// its bytes, and the versions both sides serve.
type Hello struct {
	Manifest extensions.Manifest
	Raw      []byte
	Protocol int
	Profile  int
}

// Handshake reads the extension's manifest (GET /extension) within 3 s:
// checked against the schema, made for this app, and sharing a protocol
// and a profile version with it. A tool that cannot work answers an error
// (unavailable, with what it needs): a Failure of KindError.
func (c *Client) Handshake(ctx context.Context) (Hello, error) {
	ctx, cancel := context.WithTimeoutCause(ctx, c.timeout(extensions.Handshake, handshakeSpec), errTimedOut)
	defer cancel()
	req, err := c.request(ctx, http.MethodGet, "/extension", nil, "")
	if err != nil {
		return Hello{}, classify(ctx, err)
	}
	req.Header.Set("X-Smidja-App", extensions.AppID+"; profile="+strconv.Itoa(extensions.Profile)+"; version="+c.version)
	// A connection of its own, closed after: a pooled keep-alive one may
	// have been stalled meanwhile (an antivirus's loopback filter was seen
	// to), and the handshake's short time has no room for that; only a new
	// dial is retried.
	req.Close = true
	b, err := c.exchange(req, handshakeSpec, nil)
	if err != nil {
		return Hello{}, classify(ctx, err)
	}
	return readManifest(b)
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
		_, err := decodeReply[json.RawMessage]("", b)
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
