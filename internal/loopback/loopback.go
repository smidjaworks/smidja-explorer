// Package loopback holds the check that a server is on this computer (ADR
// 0016, ADR 0059 §2), shared by the model servers (internal/models/serve)
// and the extensions' client: loopback.go, the address check (Host without
// resolving, Resolve after it, FreePort for a server started there); client.go, the HTTP client that dials only
// a loopback address, never through a proxy, and follows no redirect, or
// with SameHost one to the host first asked only.
package loopback

import (
	"context"
	"errors"
	"fmt"
	"net"
	"strings"
)

// ErrNotLoopback is an address, or a name resolving to one, not on this
// computer.
var ErrNotLoopback = errors.New("loopback: not an address on this computer")

// Resolver gives the addresses of a name; *net.Resolver is one, a test's
// fake another.
type Resolver interface {
	LookupIPAddr(ctx context.Context, host string) ([]net.IPAddr, error)
}

// Host says, without resolving, whether host is this computer: "localhost"
// or a loopback address, IPv4 (127.0.0.0/8) or IPv6 (::1, an IPv4-mapped
// ::ffff:127.0.0.1), in brackets or not. 0.0.0.0 and :: are not.
func Host(host string) bool {
	if strings.EqualFold(host, "localhost") {
		return true
	}
	ip := literal(host)
	return ip != nil && ip.IsLoopback()
}

// Resolve is the addresses host stands for, every one a loopback address:
// an address as it is, a name through r. An address elsewhere, the
// unspecified 0.0.0.0 or ::, or a name with any address elsewhere is
// ErrNotLoopback.
func Resolve(ctx context.Context, r Resolver, host string) ([]net.IP, error) {
	if ip := literal(host); ip != nil {
		if !ip.IsLoopback() {
			return nil, fmt.Errorf("%w: %s", ErrNotLoopback, host)
		}
		return []net.IP{ip}, nil
	}
	if host == "" {
		return nil, fmt.Errorf("%w: no host", ErrNotLoopback)
	}
	addrs, err := r.LookupIPAddr(ctx, host)
	if err != nil {
		return nil, fmt.Errorf("loopback: resolving %s: %w", host, err)
	}
	return allLoopback(host, addrs)
}

// allLoopback is addrs, the addresses of host, when there is one and
// every one is loopback.
func allLoopback(host string, addrs []net.IPAddr) ([]net.IP, error) {
	if len(addrs) == 0 {
		return nil, fmt.Errorf("%w: %s has no address", ErrNotLoopback, host)
	}
	ips := make([]net.IP, 0, len(addrs))
	for _, a := range addrs {
		if !a.IP.IsLoopback() {
			return nil, fmt.Errorf("%w: %s is %s", ErrNotLoopback, host, a.IP)
		}
		ips = append(ips, a.IP)
	}
	return ips, nil
}

// literal is host as an address, its brackets dropped; nil for a name.
func literal(host string) net.IP {
	return net.ParseIP(strings.TrimSuffix(strings.TrimPrefix(host, "["), "]"))
}

// FreePort is a port free on 127.0.0.1 now, for a server the app starts
// there: a model server or an extension's tool.
func FreePort() (int, error) {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return 0, err
	}
	defer func() { _ = l.Close() }()
	addr, ok := l.Addr().(*net.TCPAddr)
	if !ok {
		return 0, fmt.Errorf("loopback: no port in %s", l.Addr())
	}
	return addr.Port, nil
}
