package call

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"maps"
	"mime"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"

	"reflib/internal/extensions"
	"reflib/internal/loopback"
)

// ErrAddress is an extension's address the client does not call: not
// http://, without a port, with a user, a query or a fragment.
var ErrAddress = errors.New("call: not an extension's address")

// The default retries of a background call and how often progress is
// passed on (docs/design/extensions.md §5.6, hooks §6).
var (
	defaultBackoff = []time.Duration{2 * time.Second, 10 * time.Second, 60 * time.Second}
	defaultEvery   = 250 * time.Millisecond
)

// Options are what a Client is made from.
type Options struct {
	// Address is the extension's base: http://127.0.0.1:<port>, [::1] or
	// localhost, with an optional path prefix.
	Address string
	// Key is the caller's key, sent as X-Smidja-Key; never logged.
	Key string
	// AppVersion is the app's version, in the envelope and the headers.
	AppVersion string
	// Resolver resolves a name at each call; nil is net.DefaultResolver.
	Resolver loopback.Resolver
	// Timeouts replace a hook point's time, by its name, or the handshake's
	// (extensions.Handshake): for the conformance check and tests.
	Timeouts map[string]time.Duration
	// Backoff are the waits before a background call's retries; nil is 2 s,
	// 10 s and 60 s. A tool's retryAfter replaces the wait it falls on.
	Backoff []time.Duration
	// Wait waits d or until ctx ends; nil is a timer. Tests pass one that
	// records the waits.
	Wait func(ctx context.Context, d time.Duration) error
	// ProgressEvery is the least time between two progress lines passed on;
	// zero is 250 ms, below zero every line is passed on.
	ProgressEvery time.Duration
	// Strict holds a view, and a patch's blocks, whole to the schema: for
	// the conformance check, which tells an author what is wrong. Without
	// it only their frame is, and the caller checks the rest with
	// internal/extensions/blocks (ADR 0072).
	Strict bool
}

// Client calls one extension. It is safe for use by several goroutines.
type Client struct {
	base     *url.URL
	key      string
	version  string
	hc       *http.Client
	timeouts map[string]time.Duration
	backoff  []time.Duration
	wait     func(ctx context.Context, d time.Duration) error
	every    time.Duration
	strict   bool
}

// New is a client of the extension at o.Address, which must be http:// on
// this computer (loopback.Host) with a port.
func New(o Options) (*Client, error) {
	base, err := parseAddress(o.Address)
	if err != nil {
		return nil, err
	}
	r := o.Resolver
	if r == nil {
		r = net.DefaultResolver
	}
	hc := loopback.Client(0, r)
	// A name gets a connection per call: it is resolved and checked each
	// time. A literal loopback address cannot change, so its connections
	// are kept: each new one is still checked when it is dialled, and no
	// redirect is followed.
	if !literalLoopback(base.Hostname()) {
		hc.Transport.(*http.Transport).DisableKeepAlives = true
	}
	c := &Client{
		base: base, key: o.Key, version: o.AppVersion, hc: hc,
		timeouts: maps.Clone(o.Timeouts), backoff: o.Backoff, wait: o.Wait, every: o.ProgressEvery,
		strict: o.Strict,
	}
	if c.backoff == nil {
		c.backoff = defaultBackoff
	}
	if c.wait == nil {
		c.wait = sleep
	}
	if c.every == 0 {
		c.every = defaultEvery
	}
	return c, nil
}

// literalLoopback says whether host is a loopback IP address, not a name.
func literalLoopback(host string) bool {
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}

// parseAddress checks an extension's address and drops a trailing slash.
func parseAddress(address string) (*url.URL, error) {
	u, err := url.Parse(address)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrAddress, err)
	}
	switch {
	case u.Scheme != "http":
		return nil, fmt.Errorf("%w: %q is not http://", ErrAddress, address)
	case u.User != nil, u.RawQuery != "", u.Fragment != "", u.Opaque != "":
		return nil, fmt.Errorf("%w: %q has more than a host, a port and a path", ErrAddress, address)
	case u.Port() == "":
		return nil, fmt.Errorf("%w: %q has no port", ErrAddress, address)
	case !loopback.Host(u.Hostname()):
		return nil, fmt.Errorf("%w: %w: %s", ErrAddress, loopback.ErrNotLoopback, u.Hostname())
	}
	u.Path = strings.TrimSuffix(u.Path, "/")
	u.RawPath = ""
	return u, nil
}

// sleep waits d or until ctx ends.
func sleep(ctx context.Context, d time.Duration) error {
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-t.C:
		return nil
	case <-ctx.Done():
		return context.Cause(ctx)
	}
}

// timeout is hook's time: the options' or the spec's.
func (c *Client) timeout(hook string, s hookSpec) time.Duration {
	if d, ok := c.timeouts[hook]; ok && d > 0 {
		return d
	}
	return s.timeout
}

// request is a request to the extension's path with the protocol's
// headers; callID is "" on the handshake.
func (c *Client) request(ctx context.Context, method, path string, body []byte, callID string) (*http.Request, error) {
	u := *c.base
	u.Path += path
	var rd io.Reader
	if body != nil {
		rd = bytes.NewReader(body)
	}
	req, err := http.NewRequestWithContext(ctx, method, u.String(), rd)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "smidja-explorer/"+c.version)
	req.Header.Set("Accept", "application/json, application/x-ndjson")
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if c.key != "" {
		req.Header.Set("X-Smidja-Key", c.key)
	}
	if callID != "" {
		req.Header.Set("X-Smidja-Call", callID)
	}
	return req, nil
}

// exchange sends req and reads its reply within s's limit: the reply's
// body, or nil for an event's 204.
func (c *Client) exchange(req *http.Request, s hookSpec, progress func(extensions.ProgressState)) ([]byte, error) {
	resp, err := c.hc.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	switch {
	case resp.StatusCode == http.StatusNoContent && s.event:
		return nil, nil
	case resp.StatusCode != http.StatusOK:
		return nil, &Failure{Kind: KindInvalid, Status: resp.StatusCode}
	}
	ct, _, _ := mime.ParseMediaType(resp.Header.Get("Content-Type"))
	if ct == "application/x-ndjson" {
		t := throttle{every: c.every, report: progress}
		return readStream(resp.Body, s.limit, &t)
	}
	return readAll(resp.Body, s.limit)
}

// CloseIdle closes the client's connections kept for a next call: for a
// client used once, then dropped.
func (c *Client) CloseIdle() { c.hc.CloseIdleConnections() }
