package fetch

import (
	"errors"
	"fmt"
	"net/http"
	"net/url"

	c "reflib/internal/contracts"
)

// The client of the internet, made here alone: what the downloads, the
// catalogue's updates, the app's own updates, a picture a browser drags in
// and the market's sources fetch, through the system's proxy, with the user
// agent they send. A model server's client is internal/loopback's; the
// client of a source that is on the internet is PublicClient's (public.go).

// ExternalClient is the client of the internet, through the system's
// proxy: a server that sends no answer for StallAfter stops the request.
// It has no limit on the whole request: a download takes as long as it
// takes, and its stall watch ends one that stops sending. Its redirects are
// those Follow lets through.
func ExternalClient(plat c.SystemInfo) *http.Client {
	tr := baseTransport()
	tr.Proxy = func(r *http.Request) (*url.URL, error) { return plat.Proxy(r.URL) }
	return &http.Client{Transport: tr, CheckRedirect: Follow}
}

// baseTransport is Go's own transport with the wait for an answer limited.
func baseTransport() *http.Transport {
	tr := http.DefaultTransport.(*http.Transport).Clone()
	tr.ResponseHeaderTimeout = StallAfter
	return tr
}

// maxRedirects is where a request's redirects end, as Go's default, which a
// CheckRedirect of our own replaces: ten requests in all.
const maxRedirects = 10

// ErrRedirect is a redirect that was not followed.
var ErrRedirect = errors.New("a redirect not followed")

// Follow is the client's CheckRedirect: maxRedirects at most, and
// never from https to another scheme, where anyone on the way could read
// and change what comes.
func Follow(req *http.Request, via []*http.Request) error {
	if len(via) >= maxRedirects {
		return fmt.Errorf("%w: stopped after %d redirects", ErrRedirect, maxRedirects)
	}
	if len(via) > 0 && via[len(via)-1].URL.Scheme == "https" && req.URL.Scheme != "https" {
		return fmt.Errorf("%w: from https to %s, %s", ErrRedirect, req.URL.Scheme, req.URL.Host)
	}
	return nil
}

// UserAgent names no one: no version, no ID.
const UserAgent = "smidja-explorer"
