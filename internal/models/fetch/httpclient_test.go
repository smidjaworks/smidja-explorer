package fetch

import (
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"net/url"
	"strings"
	"sync/atomic"
	"testing"

	"reflib/internal/platform/platformtest"
)

// redirecting answers each address with a redirect to the next of its hops,
// and the last with "the file"; asked is every address it was sent.
type redirecting struct {
	hops  []string
	asked []string
}

func (r *redirecting) RoundTrip(req *http.Request) (*http.Response, error) {
	r.asked = append(r.asked, req.URL.String())
	resp := &http.Response{StatusCode: http.StatusOK, Header: http.Header{}, Body: io.NopCloser(strings.NewReader("the file")), Request: req}
	if n := len(r.asked); n < len(r.hops) {
		resp.StatusCode = http.StatusFound
		resp.Header.Set("Location", r.hops[n])
	}
	return resp, nil
}

// The app's clients follow a redirect to another host, as the file hosts
// send one, never from https to http, and ask at most ten times in all.
func TestARedirectNeverLeavesHTTPS(t *testing.T) {
	many := make([]string, 12)
	for i := range many {
		many[i] = "https://hub.test/" + strings.Repeat("x", i)
	}
	cases := []struct {
		name  string
		hops  []string
		asked int
		ok    bool
	}{
		{"to another host", []string{"https://hub.test/a", "https://cdn.test/a"}, 2, true},
		{"from http up to https", []string{"http://hub.test/a", "https://hub.test/a"}, 2, true},
		{"down to http", []string{"https://hub.test/a", "http://hub.test/a"}, 1, false},
		{"down to http later", []string{"https://hub.test/a", "https://cdn.test/a", "http://cdn.test/a"}, 2, false},
		{"ten requests", many[:10], 10, true},
		{"more", many, 10, false},
	}
	for name, client := range map[string]*http.Client{
		"external": ExternalClient(platformtest.NewFake()), "public": PublicClient(platformtest.NewFake()),
	} {
		for _, tc := range cases {
			srv := &redirecting{hops: tc.hops}
			client.Transport = srv
			resp, err := client.Get(tc.hops[0])
			if err == nil {
				_ = resp.Body.Close()
			}
			if (err == nil) != tc.ok || (!tc.ok && !errors.Is(err, ErrRedirect)) || len(srv.asked) != tc.asked {
				t.Errorf("%s, %s: %v, %d requests", name, tc.name, err, len(srv.asked))
			}
		}
	}
}

func TestLocalAddresses(t *testing.T) {
	for at, want := range map[string]bool{
		"127.0.0.1": true, "127.9.9.9": true, "::1": true, "::ffff:127.0.0.1": true, "::ffff:192.168.1.1": true,
		"10.0.0.1": true, "172.16.0.1": true, "172.31.255.255": true, "192.168.1.1": true, "fd00::1": true,
		"169.254.169.254": true, "fe80::1": true, "fe80::1%eth0": true, "0.0.0.0": true, "0.1.2.3": true, "::": true,
		"100.64.0.1": true, "224.0.0.1": true, "ff02::1": true, "255.255.255.255": true, "fec0::1": true,
		"::127.0.0.1": true, "64:ff9b::7f00:1": true, "64:ff9b::c0a8:101": true, "2002:7f00:1::": true, "64:ff9b:1::1": true,
		"140.82.121.4": false, "::ffff:140.82.121.4": false, "2606:50c0:8000::153": false, "172.32.0.1": false,
		"100.128.0.1": false, "64:ff9b::8c52:7904": false, "2002:8c52:7904::1": false, "198.18.0.7": false,
	} {
		if got := LocalAddr(netip.MustParseAddr(at)); got != want {
			t.Errorf("%s: local %v", at, got)
		}
		if got := LocalHost(at); got != want {
			t.Errorf("the host %s: local %v", at, got)
		}
	}
	for host, want := range map[string]bool{
		"localhost": true, "LOCALHOST.": true, "a.localhost": true, "nas": true, "nas.local": true, "nas.lan": true,
		"git.home.arpa": true, "db.internal": true, "127.1": true, "2130706433": true, "0x7f000001": true, "0x7f.0x1": true, "": true,
		"smidjaworks.github.io": false, "market.smidja.app": false, "local.example.org": false, "mylan.org": false,
	} {
		if got := LocalHost(host); got != want {
			t.Errorf("the host %q: local %v", host, got)
		}
	}
}

// counted is a server on loopback and how often it was asked.
func counted(t *testing.T) (*httptest.Server, *atomic.Int32) {
	t.Helper()
	var n atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		n.Add(1)
		_, _ = io.WriteString(w, "the file")
	}))
	t.Cleanup(srv.Close)
	return srv, &n
}

// The public client reaches nothing on this computer: not by its address,
// not by a redirect, and not by a name that resolves here, which is found
// out as the connection is made.
func TestThePublicClientReachesNoLocalAddress(t *testing.T) {
	srv, asked := counted(t)
	client := PublicClient(platformtest.NewFake())
	port := srv.URL[strings.LastIndex(srv.URL, ":"):]
	for _, address := range []string{srv.URL, "http://localhost" + port, "http://[::ffff:127.0.0.1]" + port} {
		resp, err := client.Get(address)
		if err == nil {
			_ = resp.Body.Close()
		}
		if !errors.Is(err, ErrLocal) {
			t.Errorf("%s: %v", address, err)
		}
	}
	// "localhost" stands for any name that resolves here: past the look at
	// the host, straight to the connections.
	req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, "http://localhost"+port, nil)
	if err != nil {
		t.Fatal(err)
	}
	resp, err := client.Transport.(*public).direct.RoundTrip(req)
	if err == nil {
		_ = resp.Body.Close()
	}
	if !errors.Is(err, ErrLocal) || asked.Load() != 0 {
		t.Errorf("a name that resolves here: %v, asked %d times", err, asked.Load())
	}
}

// A system's proxy on this computer or its network goes on serving the
// public client; a local address is not asked of it either.
func TestThePublicClientGoesThroughALocalProxy(t *testing.T) {
	proxy, asked := counted(t)
	plat := platformtest.NewFake()
	plat.ProxyAddr = proxy.URL
	client := PublicClient(plat)
	resp, err := client.Get("http://source.example.org/file")
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(resp.Body)
	_ = resp.Body.Close()
	if string(body) != "the file" || asked.Load() != 1 {
		t.Errorf("through the proxy: %q, asked %d times", body, asked.Load())
	}
	resp, err = client.Get("http://192.168.1.1/")
	if err == nil {
		_ = resp.Body.Close()
	}
	if !errors.Is(err, ErrLocal) || asked.Load() != 1 {
		t.Errorf("a local address: %v, asked %d times", err, asked.Load())
	}
}

// A proxy that cannot be told sends nothing past it.
func TestThePublicClientStopsWithoutItsProxysAnswer(t *testing.T) {
	broken := errors.New("no answer")
	client := &http.Client{Transport: &public{proxy: func(*url.URL) (*url.URL, error) { return nil, broken }}}
	resp, err := client.Get("https://source.example.org/file")
	if err == nil {
		_ = resp.Body.Close()
	}
	if !errors.Is(err, broken) {
		t.Errorf("%v", err)
	}
}
