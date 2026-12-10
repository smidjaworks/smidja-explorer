package loopback

import (
	"context"
	"errors"
	"net"
	"testing"
)

// fakeResolver answers from a table, never from the network.
type fakeResolver map[string][]string

func (f fakeResolver) LookupIPAddr(_ context.Context, host string) ([]net.IPAddr, error) {
	addrs, ok := f[host]
	if !ok {
		return nil, &net.DNSError{Err: "no such host", Name: host, IsNotFound: true}
	}
	out := make([]net.IPAddr, 0, len(addrs))
	for _, a := range addrs {
		out = append(out, net.IPAddr{IP: net.ParseIP(a)})
	}
	return out, nil
}

var names = fakeResolver{
	"localhost":  {"::1", "127.0.0.1"},
	"ext.test":   {"127.0.0.1"},
	"far.test":   {"93.184.216.34"},
	"mixed.test": {"127.0.0.1", "10.0.0.7"},
	"any.test":   {"0.0.0.0"},
	"none.test":  {},
}

func TestHostTakesOnlyThisComputerWithoutResolving(t *testing.T) {
	t.Parallel()
	for _, h := range []string{"localhost", "LocalHost", "127.0.0.1", "127.9.8.7", "::1", "[::1]", "::ffff:127.0.0.1"} {
		if !Host(h) {
			t.Errorf("%s refused", h)
		}
	}
	for _, h := range []string{"", "0.0.0.0", "::", "[::]", "192.168.1.5", "::ffff:10.0.0.1", "ext.test", "localhost.example.com"} {
		if Host(h) {
			t.Errorf("%s taken", h)
		}
	}
}

func TestResolveTakesLoopbackAddressesAndNames(t *testing.T) {
	t.Parallel()
	for _, h := range []string{"127.0.0.1", "::1", "[::1]", "::ffff:127.0.0.1", "localhost", "ext.test"} {
		ips, err := Resolve(context.Background(), names, h)
		if err != nil || len(ips) == 0 {
			t.Errorf("%s: %v, %v", h, ips, err)
		}
	}
}

func TestResolveRefusesWhatIsElsewhere(t *testing.T) {
	t.Parallel()
	for _, h := range []string{"", "0.0.0.0", "::", "192.168.1.5", "::ffff:10.0.0.1", "far.test", "mixed.test", "any.test", "none.test"} {
		if _, err := Resolve(context.Background(), names, h); !errors.Is(err, ErrNotLoopback) {
			t.Errorf("%s: %v, want ErrNotLoopback", h, err)
		}
	}
	if _, err := Resolve(context.Background(), names, "unknown.test"); err == nil {
		t.Error("a name that does not resolve taken")
	}
}
