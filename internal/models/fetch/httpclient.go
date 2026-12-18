package fetch

import (
	"net/http"
	"net/url"

	c "reflib/internal/contracts"
)

// The client of the internet, made here alone: what the downloads and the
// catalogue's updates fetch, through the system's proxy, with the user
// agent they send. A model server's client is internal/loopback's.

// ExternalClient is the client of the internet, through the system's
// proxy: a server that sends no answer for stallAfter stops the request.
// It has no limit on the whole request: a download takes as long as it
// takes, and its stall watch ends one that stops sending.
func ExternalClient(plat c.SystemInfo) *http.Client {
	tr := http.DefaultTransport.(*http.Transport).Clone()
	tr.Proxy = func(r *http.Request) (*url.URL, error) { return plat.Proxy(r.URL) }
	tr.ResponseHeaderTimeout = stallAfter
	return &http.Client{Transport: tr}
}

// UserAgent names no one: no version, no ID.
const UserAgent = "smidja-explorer"
