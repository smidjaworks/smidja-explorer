package fetch

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"slices"
	"strings"
	"syscall"
	"time"

	c "reflib/internal/contracts"
)

// The client of a server on the internet that names further addresses to
// ask, by its documents or its redirects (a market source, ADR 0076): none
// of them may lead to this computer or the network it is on.

// ErrLocal is an address on this computer or its network, asked for where
// only one on the internet may be.
var ErrLocal = errors.New("an address on this computer or its network")

// PublicClient is ExternalClient for the internet alone: a request to a
// local address is ErrLocal, a redirect's too. A host that is local by its
// look (LocalHost) is refused before anything is asked. What any other name
// resolves to is checked as each connection is made, so a name cannot
// answer otherwise in between. Through a proxy the connection is the
// proxy's, which may well be local and is not checked, and the proxy looks
// the name up: a name that resolves to a local address is not seen then.
func PublicClient(plat c.SystemInfo) *http.Client {
	direct, proxied := baseTransport(), baseTransport()
	direct.Proxy = nil
	// As Go's own transport dials, with the check added.
	direct.DialContext = (&net.Dialer{Timeout: 30 * time.Second, KeepAlive: 30 * time.Second, Control: dialPublic}).DialContext
	proxied.Proxy = func(r *http.Request) (*url.URL, error) {
		proxy, _ := r.Context().Value(proxyKey{}).(*url.URL)
		return proxy, nil
	}
	return &http.Client{Transport: &public{proxy: plat.Proxy, direct: direct, proxied: proxied}, CheckRedirect: Follow}
}

// public sends a request by direct, whose connections are checked, or by
// proxied when the system has a proxy for it: they are apart, so that a
// connection of the one never serves the other.
type public struct {
	proxy           func(*url.URL) (*url.URL, error)
	direct, proxied http.RoundTripper
}

// proxyKey is the proxy found for a request, in its context: it is asked
// for once, so the proxied transport never goes without one.
type proxyKey struct{}

func (p *public) RoundTrip(r *http.Request) (*http.Response, error) {
	if LocalHost(r.URL.Hostname()) {
		return nil, refuse(r, fmt.Errorf("%w: %s", ErrLocal, r.URL.Host))
	}
	proxy, err := p.proxy(r.URL)
	if err != nil {
		return nil, refuse(r, err)
	}
	if proxy == nil {
		return p.direct.RoundTrip(r)
	}
	return p.proxied.RoundTrip(r.WithContext(context.WithValue(r.Context(), proxyKey{}, proxy)))
}

// refuse is err for a request that is not sent, its body closed as a
// http.RoundTripper must.
func refuse(r *http.Request, err error) error {
	if r.Body != nil {
		_ = r.Body.Close()
	}
	return err
}

// dialPublic refuses a connection to a local address: address is the one
// the name resolved to.
func dialPublic(_, address string, _ syscall.RawConn) error {
	at, err := netip.ParseAddrPort(address)
	if err != nil {
		return fmt.Errorf("%w: %s", ErrLocal, address)
	}
	if LocalAddr(at.Addr()) {
		return fmt.Errorf("%w: %s", ErrLocal, at.Addr())
	}
	return nil
}

// localNames are the endings of names that are only ever given within a
// network: reserved for it (RFC 6761, 6762 and 8375, and ICANN's internal)
// or never given out on the internet and widely used by routers and offices.
var localNames = []string{"localhost", "local", "internal", "home.arpa", "localdomain", "lan", "home", "corp", "intranet"}

// LocalHost says whether a host of a URL is on this computer or its network
// by its look alone, nothing asked: a local address, a name without a dot,
// or one that ends as a local network's names do. So is an address written
// in a short or numeric way ("127.1", "0x7f000001"), which some systems and
// proxies read as an address.
func LocalHost(host string) bool {
	host = strings.ToLower(strings.TrimSuffix(host, "."))
	if at, err := netip.ParseAddr(host); err == nil {
		return LocalAddr(at)
	}
	last := host[strings.LastIndex(host, ".")+1:]
	if last == host || numeric(last) {
		return true
	}
	return slices.ContainsFunc(localNames, func(end string) bool { return strings.HasSuffix(host, "."+end) })
}

// numeric says whether a name's last part is a number, which no name on
// the internet ends in.
func numeric(part string) bool {
	return strings.HasPrefix(part, "0x") || strings.Trim(part, "0123456789") == ""
}

// localNets are the networks that are local beside those netip.Addr knows:
// "this" network, a provider's or a private overlay's shared addresses, the
// protocol assignments, the reserved addresses with the broadcast, and
// IPv6's old site-local and its translation prefix for local use. The
// benchmark network 198.18.0.0/15 is not among them: some VPN and proxy
// programs answer every name with an address of it.
var localNets = []netip.Prefix{
	netip.MustParsePrefix("0.0.0.0/8"),
	netip.MustParsePrefix("100.64.0.0/10"),
	netip.MustParsePrefix("192.0.0.0/24"),
	netip.MustParsePrefix("240.0.0.0/4"),
	netip.MustParsePrefix("fec0::/10"),
	netip.MustParsePrefix("64:ff9b:1::/48"),
}

// carriers are the IPv6 networks whose addresses carry an IPv4 one, at the
// byte it starts: IPv4-compatible, NAT64 and 6to4.
var carriers = []struct {
	net netip.Prefix
	at  int
}{
	{netip.MustParsePrefix("::/96"), 12},
	{netip.MustParsePrefix("64:ff9b::/96"), 12},
	{netip.MustParsePrefix("2002::/16"), 2},
}

// LocalAddr says whether an address is on this computer or its network, or
// is no address of one server: loopback, private, link-local, multicast,
// unspecified or in localNets, also when an IPv6 address carries it.
func LocalAddr(at netip.Addr) bool {
	at = at.Unmap().WithZone("")
	if at.IsLoopback() || at.IsPrivate() || at.IsLinkLocalUnicast() || at.IsMulticast() || at.IsUnspecified() {
		return true
	}
	if slices.ContainsFunc(localNets, func(n netip.Prefix) bool { return n.Contains(at) }) {
		return true
	}
	for _, in := range carriers {
		if in.net.Contains(at) {
			b := at.As16()
			return LocalAddr(netip.AddrFrom4([4]byte(b[in.at : in.at+4])))
		}
	}
	return false
}
