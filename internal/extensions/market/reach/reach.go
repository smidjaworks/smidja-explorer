// Package reach fetches a market source's documents and packages (ADR
// 0076, formats.md §4): the catalogue and its signature, then the index of
// extensions and its signature, verified with that source's pinned key
// (internal/extensions/market); a package downloaded and checked against
// its index's size and SHA-256. Through the app's client of the internet
// (internal/models/fetch's ExternalClient, handed in), every request told
// to Record, which keeps it in Privacy › Sent with the source's name. A
// request names nothing of the library or of what is installed; a reply is
// read as bytes within a cap, never by its Content-Type.
//
// A package's download tells its bytes as they come (Progress) and stops
// when its context is cancelled. A version's README is fetched alone, for
// the item's page, and checked against its index (market.CheckReadme).
//
// Files: reach.go, Client and its requests; read.go, a source read whole.
package reach

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"path"
	"time"

	"reflib/internal/applog"
	"reflib/internal/extensions/market"
	"reflib/internal/extensions/pack"
)

var logger = applog.For("extensions")

// What each request fetched, for Privacy › Sent (api.SentMarket...).
const (
	WhatCatalogue = "market_catalogue"
	WhatIndex     = "market_index"
	WhatSignature = "market_signature"
	WhatPackage   = "market_package"
	WhatReadme    = "market_readme"
)

// The caps of what a request reads: a document larger is refused.
const (
	maxCatalog   = 1 << 20
	maxIndex     = 32 << 20
	maxSignature = 4 << 10
)

// The codes of a request that failed (Error.Code), as Sent words them.
const (
	FailedUnreachable = "unreachable"  // no answer, or the connection broke
	FailedStatus      = "bad_reply"    // an answer other than the file
	FailedTooLarge    = "too_large"    // more bytes than the cap or the index's size
	FailedCheck       = "check_failed" // a package whose size or SHA-256 is not the index's
)

// Error is a request that failed: its code, and what went wrong.
type Error struct {
	Code string
	Err  error
}

func (e *Error) Error() string { return e.Code + ": " + e.Err.Error() }
func (e *Error) Unwrap() error { return e.Err }

// FailureCode is err's code: a request's (Error), a document's refusal
// (market.Refusal), or FailedUnreachable.
func FailureCode(err error) string {
	var e *Error
	if errors.As(err, &e) {
		return e.Code
	}
	if c := market.RefusalCode(err); c != "" {
		return c
	}
	return FailedUnreachable
}

// Request is one request as Sent lists it: what it fetched, from which
// source, the address asked and the one that answered after redirects,
// and what it got (a file's name, or a failure's code).
type Request struct {
	What, Source, Asked, Answered, Got string
}

// Client reaches the sources. Its HTTP client is the app's of the
// internet; Record keeps each request (nil keeps none); Now is the
// documents' clock (time.Now when nil).
type Client struct {
	HTTP   *http.Client
	Record func(Request)
	Now    func() time.Time
}

func (c *Client) now() time.Time {
	if c.Now == nil {
		return time.Now()
	}
	return c.Now()
}

// Progress is told the bytes of a download come so far.
type Progress func(got int64)

// get reads the file at address, at most limit bytes, recorded as what of
// source; progress, when not nil, is told the bytes as they come.
func (c *Client) get(ctx context.Context, source, what, address string, limit int64, progress Progress) ([]byte, error) {
	r := Request{What: what, Source: source, Asked: address, Got: path.Base(address)}
	body, answered, err := c.fetch(ctx, address, limit, progress)
	r.Answered = answered
	if err != nil {
		r.Got = FailureCode(err)
		logger.Warn("a market source's request failed", "source", source, "what", what, "err", err)
	}
	if c.Record != nil {
		c.Record(r)
	}
	return body, err
}

// fetch is the body at address and the address that answered.
func (c *Client) fetch(ctx context.Context, address string, limit int64, progress Progress) ([]byte, string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, address, nil)
	if err != nil {
		return nil, "", &Error{Code: FailedUnreachable, Err: err}
	}
	req.Header.Set("User-Agent", userAgent)
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return nil, "", &Error{Code: FailedUnreachable, Err: err}
	}
	defer func() { _ = resp.Body.Close() }()
	answered := resp.Request.URL.String()
	if resp.StatusCode != http.StatusOK {
		return nil, answered, &Error{Code: FailedStatus, Err: fmt.Errorf("%s answered %s", address, resp.Status)}
	}
	from := io.LimitReader(resp.Body, limit+1)
	if progress != nil {
		from = &counting{r: from, told: progress}
	}
	body, err := io.ReadAll(from)
	switch {
	case ctx.Err() != nil:
		return nil, answered, &Error{Code: FailedUnreachable, Err: context.Cause(ctx)}
	case err != nil:
		return nil, answered, &Error{Code: FailedUnreachable, Err: err}
	case int64(len(body)) > limit:
		return nil, answered, &Error{Code: FailedTooLarge, Err: fmt.Errorf("%s is larger than %d bytes", address, limit)}
	}
	return body, answered, nil
}

// counting tells told the bytes read so far through r.
type counting struct {
	r    io.Reader
	got  int64
	told Progress
}

func (c *counting) Read(p []byte) (int, error) {
	n, err := c.r.Read(p)
	if n > 0 {
		c.got += int64(n)
		c.told(c.got)
	}
	return n, err
}

// userAgent names no one: no version, no ID (as fetch.UserAgent).
const userAgent = "smidja-explorer"

// Package downloads the package of v, listed by the index at indexURL in
// source, and checks its size and SHA-256 against the index. The package
// check and the review are the caller's, as for a file. progress, when not
// nil, is told the bytes as they come.
func (c *Client) Package(ctx context.Context, source, indexURL string, v market.Version, progress Progress) ([]byte, error) {
	address, err := market.Resolve(indexURL, v.URL)
	if err != nil {
		return nil, &Error{Code: FailedStatus, Err: err}
	}
	if v.Size <= 0 || v.Size > pack.DefaultLimits.MaxSize {
		return nil, &Error{Code: FailedTooLarge, Err: fmt.Errorf("a package of %d bytes", v.Size)}
	}
	body, err := c.get(ctx, source, WhatPackage, address, v.Size, progress)
	if err != nil {
		return nil, err
	}
	sum := sha256.Sum256(body)
	if int64(len(body)) != v.Size || hex.EncodeToString(sum[:]) != v.SHA256 {
		return nil, &Error{Code: FailedCheck, Err: fmt.Errorf("%s: %d bytes, SHA-256 %x; the index says %d, %s", address, len(body), sum, v.Size, v.SHA256)}
	}
	return body, nil
}

// Readme downloads the README of v, listed by the index at indexURL in
// source, and checks it against the index: its size, its SHA-256, UTF-8.
func (c *Client) Readme(ctx context.Context, source, indexURL string, v market.Version) (string, error) {
	address, err := market.Resolve(indexURL, v.ReadmeURL)
	if err != nil || v.ReadmeURL == "" {
		return "", &Error{Code: FailedStatus, Err: fmt.Errorf("the README's address %q: %w", v.ReadmeURL, err)}
	}
	if v.ReadmeSize <= 0 || v.ReadmeSize > market.MaxReadme {
		return "", &Error{Code: FailedTooLarge, Err: fmt.Errorf("a README of %d bytes", v.ReadmeSize)}
	}
	body, err := c.get(ctx, source, WhatReadme, address, v.ReadmeSize, nil)
	if err != nil {
		return "", err
	}
	if err := market.CheckReadme(v, body); err != nil {
		return "", &Error{Code: FailedCheck, Err: fmt.Errorf("%s: %w", address, err)}
	}
	return string(body), nil
}
