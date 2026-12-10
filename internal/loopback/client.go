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

// The dialer's limits. A connection to this computer opens at once or has
// stalled: a filter on some machines (an antivirus's) drops one connect in
// many under load, which then waits seconds for the system's retry. So an
// attempt gets connectLimit and is made again, at most connectTries times;
// a refused connection is not tried again.
const (
	connectLimit = 500 * time.Millisecond
	connectTries = 6
	keepAlive    = 30 * time.Second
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
	nd := &net.Dialer{Timeout: connectLimit, KeepAlive: keepAlive}
	tr.DialContext = dialer{r: r, connect: nd.DialContext}.dial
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
	r       Resolver
	connect func(ctx context.Context, network, addr string) (net.Conn, error)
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
		conn, err := d.tries(ctx, network, net.JoinHostPort(ip.String(), port))
		if err == nil {
			return conn, nil
		}
		last = err
	}
	return nil, last
}

// tries connects to addr, again after an attempt that timed out, until
// connectTries attempts or ctx ends.
func (d dialer) tries(ctx context.Context, network, addr string) (net.Conn, error) {
	var err error
	for range connectTries {
		var conn net.Conn
		conn, err = d.connect(ctx, network, addr)
		if err == nil {
			return conn, nil
		}
		if ctx.Err() != nil || !timedOut(err) {
			return nil, err
		}
	}
	return nil, err
}

// timedOut reports whether err is a connect that ran out of time.
func timedOut(err error) bool {
	var ne net.Error
	return errors.As(err, &ne) && ne.Timeout()
}
