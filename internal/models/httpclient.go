package models

import (
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"

	c "reflib/internal/contracts"
)

// The HTTP clients of the models, made here alone: externalClient for
// what comes from the internet (the downloads, the catalogue), through
// the system's proxy; loopbackClient for a model server on this computer,
// never through a proxy, with a limit on each request.

// The most a server's body is read of: an answer of the OpenAI-style API,
// and a body only probed and dropped (a health check's).
const (
	maxAnswer = 16 << 20
	maxProbe  = 64 << 10
)

// maxRedirects is the most redirects a request follows, as Go's default.
const maxRedirects = 10

// healthLimit is the longest a model server's health or list of models
// may take to answer.
const healthLimit = 10 * time.Second

// externalClient is the client of the internet, through the system's
// proxy: a server that sends no answer for stallAfter stops the request.
// It has no limit on the whole request: a download takes as long as it
// takes, and its stall watch ends one that stops sending.
func externalClient(plat c.Platform) *http.Client {
	tr := http.DefaultTransport.(*http.Transport).Clone()
	tr.Proxy = func(r *http.Request) (*url.URL, error) { return plat.Proxy(r.URL) }
	tr.ResponseHeaderTimeout = stallAfter
	return &http.Client{Transport: tr}
}

// loopbackClient is the client of a model server on this computer, each
// request ended after limit: never through a proxy, which a loopback
// address must not reach, and never redirected to another host.
func loopbackClient(limit time.Duration) *http.Client {
	tr := http.DefaultTransport.(*http.Transport).Clone()
	tr.Proxy = nil
	return &http.Client{Transport: tr, Timeout: limit, CheckRedirect: SameHost}
}

// ServerClient is the client of a model server the owner names, each
// request ended after limit; as loopbackClient.
func ServerClient(limit time.Duration) *http.Client { return loopbackClient(limit) }

// errOtherHost refuses a redirect away from the server asked.
var errOtherHost = errors.New("a model server's redirect to another host")

// SameHost is a client's CheckRedirect that follows a redirect only to
// the host first asked: a model server's answer never sends what was asked
// of it (thumbnails, prompts) to a host elsewhere.
func SameHost(req *http.Request, via []*http.Request) error {
	if len(via) >= maxRedirects {
		return errors.New("stopped after 10 redirects")
	}
	if len(via) > 0 && !strings.EqualFold(req.URL.Host, via[0].URL.Host) {
		return fmt.Errorf("%w: %s", errOtherHost, req.URL.Host)
	}
	return nil
}
