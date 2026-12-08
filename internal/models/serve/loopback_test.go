package serve

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// A model server's redirect to another host is not followed, so what was
// asked of it is never sent elsewhere; one to its own host is
// (review 2026-12-04, B16).
func TestTheServerClientFollowsNoRedirectToAnotherHost(t *testing.T) {
	t.Parallel()
	var reached bool
	elsewhere := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		reached = true
		_, _ = io.Copy(io.Discard, r.Body)
	}))
	defer elsewhere.Close()
	var self *httptest.Server
	self = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/away":
			http.Redirect(w, r, strings.Replace(elsewhere.URL, "127.0.0.1", "localhost", 1)+"/x", http.StatusTemporaryRedirect)
		case "/here":
			http.Redirect(w, r, self.URL+"/ok", http.StatusTemporaryRedirect)
		default:
			_, _ = w.Write([]byte("ok"))
		}
	}))
	defer self.Close()
	client := ServerClient(5 * time.Second)
	if resp, err := client.Post(self.URL+"/away", "text/plain", strings.NewReader("a thumbnail")); err == nil {
		resp.Body.Close()
		t.Fatal("followed a redirect to another host")
	}
	if reached {
		t.Fatal("the other host got the request")
	}
	resp, err := client.Post(self.URL+"/here", "text/plain", strings.NewReader("a prompt"))
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
}
