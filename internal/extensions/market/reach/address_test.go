package reach

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"reflib/internal/extensions/market"
	"reflib/internal/models/fetch"
	"reflib/internal/platform/platformtest"
)

// answers is a server on the internet, faked: each address it knows is
// redirected to another ("" for none, the file); asked is what it was sent.
type answers struct {
	to    map[string]string
	asked []string
}

func (a *answers) RoundTrip(r *http.Request) (*http.Response, error) {
	a.asked = append(a.asked, r.URL.String())
	w := httptest.NewRecorder()
	if to := a.to[r.URL.String()]; to != "" {
		w.Header().Set("Location", to)
		w.WriteHeader(http.StatusFound)
	}
	_, _ = w.WriteString("x")
	resp := w.Result()
	resp.Request = r
	return resp, nil
}

// readme is what a version whose README is at address got: the code of the
// failure, a README of another SHA-256 for one that was fetched.
func readme(c *Client, src market.Source, index, address string) string {
	_, err := c.Readme(context.Background(), src, index, market.Version{ReadmeURL: address, ReadmeSize: 1, ReadmeSHA256: "other"})
	return FailureCode(err)
}

// A source on the internet has its files' hosts redirect to other hosts by
// https, and to nothing else.
func TestARedirectOfASourceStaysOnHTTPS(t *testing.T) {
	src := market.Source{ID: "online", Base: "https://source.example.org/"}
	const file = "https://source.example.org/readme.md"
	for to, want := range map[string]string{
		"https://cdn.example.org/readme.md": FailedCheck, // fetched, and of another SHA-256
		"http://cdn.example.org/readme.md":  FailedStatus,
		"http://127.0.0.1:8080/act":         FailedStatus,
	} {
		srv := &answers{to: map[string]string{file: to}}
		c := &Client{Public: &http.Client{Transport: srv}}
		if got := readme(c, src, src.Base+"index.json", "readme.md"); got != want {
			t.Errorf("to %s: %s, want %s", to, got, want)
		}
		if want == FailedStatus && len(srv.asked) != 1 {
			t.Errorf("to %s: asked %v", to, srv.asked)
		}
	}
}

// A source on the internet cannot send the app to this computer by an
// address in its documents; a source set to a local address may name one.
func TestOnlyALocalSourceReachesThisComputer(t *testing.T) {
	var asked atomic.Int32
	count := func(w http.ResponseWriter, _ *http.Request) { asked.Add(1); _, _ = w.Write([]byte("x")) }
	plain, secure := httptest.NewServer(http.HandlerFunc(count)), httptest.NewTLSServer(http.HandlerFunc(count))
	t.Cleanup(plain.Close)
	t.Cleanup(secure.Close)
	plat := platformtest.NewFake()
	c := &Client{HTTP: fetch.ExternalClient(plat), Public: fetch.PublicClient(plat)}
	online := market.Source{ID: "online", Base: "https://source.example.org/"}
	for _, address := range []string{plain.URL, secure.URL, strings.Replace(secure.URL, "127.0.0.1", "localhost", 1), "https://192.168.1.1/act"} {
		if got := readme(c, online, online.Base+"index.json", address); got != FailedStatus {
			t.Errorf("%s: %s", address, got)
		}
	}
	if asked.Load() != 0 {
		t.Errorf("this computer was asked %d times", asked.Load())
	}
	own := market.Source{ID: "own", Base: plain.URL + "/"}
	if got := readme(c, own, own.Base+"index.json", "readme.md"); got != FailedCheck || asked.Load() != 1 {
		t.Errorf("a local source: %s, asked %d times", got, asked.Load())
	}
}

// A source on the internet is not read through the other client when there
// is none for it.
func TestASourceWithoutItsClientIsNotRead(t *testing.T) {
	srv := &answers{}
	c := &Client{HTTP: &http.Client{Transport: srv}}
	src := market.Source{ID: "online", Base: "https://source.example.org/"}
	if got := readme(c, src, src.Base+"index.json", "readme.md"); got != FailedUnreachable || len(srv.asked) != 0 {
		t.Errorf("%s, asked %v", got, srv.asked)
	}
}
