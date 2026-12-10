package loopback

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"strings"
	"time"
)

// maxRedirects is the most redirects SameHost follows, as Go's default.
const maxRedirects = 10

// The dialer's limits, as http.DefaultTransport's.
const (
	dialLimit = 30 * time.Second
	keepAlive = 30 * time.Second
)

// ErrRedirect is a redirect the client did not follow.
var ErrRedirect = errors.New("loopback: a redirect not followed")

// Client is the HTTP client of a server on this computer, each request
// ended after limit. It dials only an address that r resolves to loopback
// (Resolve), at the time of each connection; never through a proxy, which
// a loopback address must not reach; and it follows no redirect
// (NoRedirect). A caller that follows one to the same host sets
// CheckRedirect to SameHost.
func Client(limit time.Duration, r Resolver) *http.Client {
	tr := http.DefaultTransport.(*http.Transport).Clone()
	tr.Proxy = nil
	tr.DialContext = dialer{r: r, d: &net.Dialer{Timeout: dialLimit, KeepAlive: keepAlive}}.dial
	return &http.Client{Transport: tr, Timeout: limit, CheckRedirect: NoRedirect}
}

// NoRedirect is a client's CheckRedirect that follows no redirect.
func NoRedirect(req *http.Request, _ []*http.Request) error {
	return fmt.Errorf("%w: to %s", ErrRedirect, req.URL.Host)
}

// SameHost is a client's CheckRedirect that follows a redirect only to the
// host first asked: what was sent to a server (thumbnails, prompts) never
// goes to a host elsewhere.
func SameHost(req *http.Request, via []*http.Request) error {
	if len(via) >= maxRedirects {
		return fmt.Errorf("%w: stopped after %d redirects", ErrRedirect, maxRedirects)
	}
	if len(via) > 0 && !strings.EqualFold(req.URL.Host, via[0].URL.Host) {
		return fmt.Errorf("%w: to another host, %s", ErrRedirect, req.URL.Host)
	}
	return nil
}

// dialer connects only to the loopback addresses its resolver gives.
type dialer struct {
	r Resolver
	d *net.Dialer
}

// dial connects to addr's host at the first of its loopback addresses
// that answers.
func (d dialer) dial(ctx context.Context, network, addr string) (net.Conn, error) {
	host, port, err := net.SplitHostPort(addr)
	if err != nil {
		return nil, err
	}
	ips, err := Resolve(ctx, d.r, host)
	if err != nil {
		return nil, err
	}
	var last error
	for _, ip := range ips {
		conn, err := d.d.DialContext(ctx, network, net.JoinHostPort(ip.String(), port))
		if err == nil {
			return conn, nil
		}
		last = err
	}
	return nil, last
}
