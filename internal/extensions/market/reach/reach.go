// Package reach fetches a market source's documents and packages (ADR
// 0076, formats.md §4): the catalogue and its signature, then the index of
// extensions and its signature, verified with that source's pinned key
// (internal/extensions/market); a package downloaded and checked against
// its index's size and SHA-256. Through the app's clients of the internet
// (internal/models/fetch's ExternalClient and PublicClient, handed in),
// every request told to Record, which keeps it in Privacy › Sent with the
// source's name. A request names nothing of the library or of what is
// installed; a reply is read as bytes within a cap, never by its
// Content-Type.
//
// A package's download tells its bytes as they come (Progress) and stops
// when its context is cancelled. A body of any request that brings nothing
// for a minute ends it as unreachable (the models' downloads' stall watch);
// every file but a package also has a limit of its whole time, as a server
// that sends a byte now and then would hold the read for good.
// A package whose source stopped answering keeps
// what it got (Error.Got), and the next try goes on from there by a Range
// request; a source that answers with the whole file again is read whole.
// A version's README is fetched alone, for the item's page, and checked
// against its index (market.CheckReadme); so is an item's own picture, for
// its card, checked as an installed extension's is
// (extensions.CheckIconPicture).
//
// What a source's documents and redirects may lead to is decided by the
// source's own address (Client.over): one on the internet never sends the
// app to this computer or its network, one the owner set to a local address
// may.
//
// Files: reach.go, Client and its requests; read.go, a source read whole.
package reach

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"path"
	"strings"
	"time"

	"reflib/internal/applog"
	"reflib/internal/extensions"
	"reflib/internal/extensions/market"
	"reflib/internal/extensions/pack"
	"reflib/internal/models/fetch"
)

var logger = applog.For("extensions")

// What each request fetched, for Privacy › Sent (api.SentMarket...).
const (
	WhatCatalogue = "market_catalogue"
	WhatIndex     = "market_index"
	WhatSignature = "market_signature"
	WhatPackage   = "market_package"
	WhatReadme    = "market_readme"
	WhatIcon      = "market_icon"
)

// The caps of what a request reads: a document larger is refused.
const (
	maxCatalog   = 1 << 20
	maxIndex     = 32 << 20
	maxSignature = 4 << 10
)

// documentWithin is the longest a request other than a package's may take,
// all of it: the largest index within it is about 1 Mbit/s.
const documentWithin = 5 * time.Minute

// The codes of a request that failed (Error.Code), as Sent words them.
const (
	FailedUnreachable = "unreachable"  // no answer, or the connection broke
	FailedStatus      = "bad_reply"    // an answer other than the file
	FailedTooLarge    = "too_large"    // more bytes than the cap or the index's size
	FailedCheck       = "check_failed" // a package whose size or SHA-256 is not the index's
)

// Error is a request that failed: its code, and what went wrong. Got is
// what the request read before it broke (FailedUnreachable), for a
// package's next try to go on from; nil otherwise.
type Error struct {
	Code string
	Err  error
	Got  []byte
}

func (e *Error) Error() string { return e.Code + ": " + e.Err.Error() }
func (e *Error) Unwrap() error { return e.Err }

// FailureCode is err's code: a request's (Error), a document's refusal
// (market.Refusal), or FailedUnreachable.
func FailureCode(err error) string {
	if e, ok := errors.AsType[*Error](err); ok {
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

// Client reaches the sources. HTTP is the app's client of the
// internet, used for a source whose own address is local; Public the one
// that reaches no local address, used for every other, which is not read
// without it; Record keeps each request (nil keeps none); Now is the
// documents' clock (time.Now when nil); StallTimer times a body that
// brings nothing (time.AfterFunc when nil).
type Client struct {
	HTTP       *http.Client
	Public     *http.Client
	Record     func(Request)
	Now        func() time.Time
	StallTimer fetch.AfterFunc
}

func (c *Client) now() time.Time {
	if c.Now == nil {
		return time.Now()
	}
	return c.Now()
}

// Progress is told the bytes of a download come so far.
type Progress func(got int64)

// download is one request: the file at address, at most limit bytes;
// have what an earlier try of the same file got, asked to go on from; and
// progress, when not nil, told the bytes as they come.
type download struct {
	address  string
	limit    int64
	have     []byte
	progress Progress
}

// over is the client src is read with: Public, or HTTP for a source whose
// own address is on this computer or its network, as the owner set it. Each
// redirect is held to what market.Resolve allows a document's reference.
func (c *Client) over(src market.Source) (*http.Client, error) {
	from := c.Public
	if u, err := url.Parse(src.Base); err == nil && fetch.LocalHost(u.Hostname()) {
		from = c.HTTP
	}
	if from == nil {
		return nil, errNoClient
	}
	over := *from
	over.CheckRedirect = follow
	return &over, nil
}

// errNoClient is a source the client was given no HTTP client for.
var errNoClient = errors.New("no client for a source at this address")

// follow is the CheckRedirect of the sources' requests.
func follow(req *http.Request, via []*http.Request) error {
	if err := fetch.Follow(req, via); err != nil {
		return err
	}
	_, err := market.Resolve(via[len(via)-1].URL.String(), req.URL.String())
	return err
}

// get reads the file of d, recorded as what of src.
func (c *Client) get(ctx context.Context, src market.Source, what string, d download) ([]byte, error) {
	if what != WhatPackage {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, documentWithin)
		defer cancel()
	}
	r := Request{What: what, Source: src.ID, Asked: d.address, Got: path.Base(d.address)}
	body, answered, err := c.fetch(ctx, src, d)
	r.Answered = answered
	if err != nil {
		r.Got = FailureCode(err)
		logger.Warn("a market source's request failed", "source", src.ID, "what", what, "err", err)
	}
	if c.Record != nil {
		c.Record(r)
	}
	return body, err
}

// fetch is the body of d and the address that answered; a body that brings
// nothing for fetch.StallAfter ends it, what came kept.
func (c *Client) fetch(ctx context.Context, src market.Source, d download) ([]byte, string, error) {
	ctx, cancel := context.WithCancelCause(ctx)
	defer cancel(nil)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, d.address, nil)
	if err != nil {
		return nil, "", &Error{Code: FailedUnreachable, Err: err}
	}
	req.Header.Set("User-Agent", fetch.UserAgent)
	if len(d.have) > 0 {
		req.Header.Set("Range", fmt.Sprintf("bytes=%d-", len(d.have)))
	}
	client, err := c.over(src)
	if err != nil {
		return nil, "", &Error{Code: FailedUnreachable, Err: err}
	}
	resp, err := client.Do(req)
	if refusedAddress(err) {
		return nil, "", &Error{Code: FailedStatus, Err: err}
	}
	if err != nil {
		return nil, "", &Error{Code: FailedUnreachable, Err: err, Got: d.have}
	}
	defer func() { _ = resp.Body.Close() }()
	answered := resp.Request.URL.String()
	have, err := resumed(resp, d)
	if err != nil {
		return nil, answered, err
	}
	watch := fetch.NewStallWatch(c.StallTimer, fetch.StallAfter, func() { cancel(fetch.ErrStalled) })
	defer watch.Stop()
	body, err := readBody(ctx, watch.Reader(resp.Body), d.limit, have, d.progress)
	if err != nil {
		return nil, answered, err
	}
	return body, answered, nil
}

// refusedAddress says whether a request ended as it led to an address the
// source may not send the app to: the source answers, but not with a file.
func refusedAddress(err error) bool {
	return errors.Is(err, fetch.ErrRedirect) || errors.Is(err, fetch.ErrLocal) || errors.Is(err, market.ErrAddress)
}

// resumed is what of d.have the answer goes on from: d.have for a partial
// answer that starts where it ends, nil for the whole file.
func resumed(resp *http.Response, d download) ([]byte, error) {
	switch {
	case resp.StatusCode == http.StatusOK:
		return nil, nil
	case resp.StatusCode == http.StatusPartialContent && len(d.have) > 0 &&
		strings.HasPrefix(resp.Header.Get("Content-Range"), fmt.Sprintf("bytes %d-", len(d.have))):
		return d.have, nil
	}
	return nil, &Error{Code: FailedStatus, Err: fmt.Errorf("%s answered %s", d.address, resp.Status)}
}

// readBody reads r after have, at most limit bytes in all; one cut short
// keeps what it read in its Error.
func readBody(ctx context.Context, r io.Reader, limit int64, have []byte, progress Progress) ([]byte, error) {
	from := io.LimitReader(r, limit-int64(len(have))+1)
	if progress != nil {
		from = &counting{r: from, got: int64(len(have)), told: progress}
	}
	buf := bytes.NewBuffer(have)
	_, err := buf.ReadFrom(from)
	body := buf.Bytes()
	switch {
	case ctx.Err() != nil:
		return nil, &Error{Code: FailedUnreachable, Err: context.Cause(ctx), Got: body}
	case err != nil:
		return nil, &Error{Code: FailedUnreachable, Err: err, Got: body}
	case int64(len(body)) > limit:
		return nil, &Error{Code: FailedTooLarge, Err: fmt.Errorf("more than %d bytes", limit)}
	}
	return body, nil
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

// Package downloads the package of v, listed by the index at indexURL in
// src, and checks its size and SHA-256 against the index. The package
// check and the review are the caller's, as for a file. have is what an
// earlier try got (Error.Got), nil for none; progress, when not nil, is
// told the bytes as they come, have's among them.
func (c *Client) Package(ctx context.Context, src market.Source, indexURL string, v market.Version, have []byte, progress Progress) ([]byte, error) {
	address, err := market.Resolve(indexURL, v.URL)
	if err != nil {
		return nil, &Error{Code: FailedStatus, Err: err}
	}
	if v.Size <= 0 || v.Size > pack.DefaultLimits.MaxSize {
		return nil, &Error{Code: FailedTooLarge, Err: fmt.Errorf("a package of %d bytes", v.Size)}
	}
	if int64(len(have)) >= v.Size {
		have = nil
	}
	body, err := c.get(ctx, src, WhatPackage, download{address: address, limit: v.Size, have: have, progress: progress})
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
// src, and checks it against the index: its size, its SHA-256, UTF-8.
func (c *Client) Readme(ctx context.Context, src market.Source, indexURL string, v market.Version) (string, error) {
	address, err := market.Resolve(indexURL, v.ReadmeURL)
	if err != nil || v.ReadmeURL == "" {
		return "", &Error{Code: FailedStatus, Err: fmt.Errorf("the README's address %q: %w", v.ReadmeURL, err)}
	}
	if v.ReadmeSize <= 0 || v.ReadmeSize > market.MaxReadme {
		return "", &Error{Code: FailedTooLarge, Err: fmt.Errorf("a README of %d bytes", v.ReadmeSize)}
	}
	body, err := c.get(ctx, src, WhatReadme, download{address: address, limit: v.ReadmeSize})
	if err != nil {
		return "", err
	}
	if err := market.CheckReadme(v, body); err != nil {
		return "", &Error{Code: FailedCheck, Err: fmt.Errorf("%s: %w", address, err)}
	}
	return string(body), nil
}

// Icon downloads the own picture of v, listed by the index at indexURL in
// src, and checks it: at most extensions.MaxIconPicture, its SHA-256 the
// index's, and a picture an extension may have (extensions.CheckIconPicture).
func (c *Client) Icon(ctx context.Context, src market.Source, indexURL string, v market.Version) (extensions.IconPicture, error) {
	address, err := market.Resolve(indexURL, v.IconURL)
	if err != nil || !v.HasIcon() {
		return extensions.IconPicture{}, &Error{Code: FailedStatus, Err: fmt.Errorf("the picture's address %q: %w", v.IconURL, err)}
	}
	body, err := c.get(ctx, src, WhatIcon, download{address: address, limit: extensions.MaxIconPicture})
	if err != nil {
		return extensions.IconPicture{}, err
	}
	sum := sha256.Sum256(body)
	if hex.EncodeToString(sum[:]) != v.IconSHA256 {
		return extensions.IconPicture{}, &Error{Code: FailedCheck, Err: fmt.Errorf("%s is not the picture the index lists", address)}
	}
	pic, why := extensions.CheckIconPicture(v.IconURL, body)
	if why != "" {
		return extensions.IconPicture{}, &Error{Code: FailedCheck, Err: fmt.Errorf("%s: %s", address, why)}
	}
	return pic, nil
}
