package main

import (
	"context"
	"errors"
	"net"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"reflib/internal/testkit"
)

// checkTimeout stands in for the checker's timeout per address.
const checkTimeout = 300 * time.Millisecond

// verdict asks an address as the dead-link checker does (linkcheck.probe):
// HEAD, a one-byte GET when HEAD is refused, redirects followed, and the
// answer classified (linkcheck.fromStatus, fromError).
func verdict(t *testing.T, client *http.Client, url string) (string, int) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), checkTimeout)
	defer cancel()
	status, err := ask(ctx, client, http.MethodHead, url)
	if err == nil && headRefused(status) {
		status, err = ask(ctx, client, http.MethodGet, url)
	}
	switch {
	case errors.Is(err, context.DeadlineExceeded):
		return CouldNotCheck, 0
	case err != nil:
		t.Fatalf("%s: %v", url, err)
	case status == http.StatusNotFound, status == http.StatusGone:
		return Dead, status
	case status >= 200 && status < 400:
		return Alive, status
	}
	return CouldNotCheck, status
}

func headRefused(status int) bool {
	switch status {
	case http.StatusForbidden, http.StatusMethodNotAllowed, http.StatusNotImplemented, http.StatusBadRequest:
		return true
	}
	return false
}

func ask(ctx context.Context, client *http.Client, method, url string) (int, error) {
	req, err := http.NewRequestWithContext(ctx, method, url, http.NoBody)
	if err != nil {
		return 0, err
	}
	res, err := client.Do(req)
	if err != nil {
		return 0, err
	}
	_ = res.Body.Close()
	return res.StatusCode, nil
}

func TestEveryKindGetsItsVerdict(t *testing.T) {
	srv := httptest.NewServer(Sites(5 * time.Second))
	t.Cleanup(srv.Close)
	for _, k := range Kinds {
		got, status := verdict(t, srv.Client(), srv.URL+"/"+k.Name+"/p0001-1")
		if got != k.Verdict {
			t.Errorf("%s answered %d: %s, want %s", k.Name, status, got, k.Verdict)
		}
	}
}

func TestAnswers(t *testing.T) {
	srv := httptest.NewServer(Sites(time.Second))
	t.Cleanup(srv.Close)
	noRedirects := &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	cases := []struct {
		method, path string
		status       int
		location     string
	}{
		{http.MethodHead, "/ok/a", 200, ""},
		{http.MethodHead, "/404/a", 404, ""},
		{http.MethodHead, "/410/a", 410, ""},
		{http.MethodGet, "/500/a", 500, ""},
		{http.MethodHead, "/redirect-404/x/y", 302, "/404/x/y"},
		{http.MethodHead, "/redirect-ok/x", 302, "/ok/x"},
		{http.MethodHead, "/head-refused/a", 405, ""},
		{http.MethodGet, "/head-refused/a", 200, ""},
		{http.MethodGet, "/elsewhere", 404, ""},
	}
	for _, c := range cases {
		req, _ := http.NewRequest(c.method, srv.URL+c.path, http.NoBody)
		res, err := noRedirects.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		_ = res.Body.Close()
		if res.StatusCode != c.status || res.Header.Get("Location") != c.location {
			t.Errorf("%s %s: %d to %q, want %d to %q", c.method, c.path, res.StatusCode, res.Header.Get("Location"), c.status, c.location)
		}
	}
}

func TestSlowAnswersAfterItsTime(t *testing.T) {
	srv := httptest.NewServer(Sites(50 * time.Millisecond))
	t.Cleanup(srv.Close)
	start := time.Now()
	status, err := ask(context.Background(), srv.Client(), http.MethodHead, srv.URL+"/slow/a")
	if err != nil || status != http.StatusOK || time.Since(start) < 50*time.Millisecond {
		t.Errorf("slow answered %d, %v after %s", status, err, time.Since(start))
	}
}

func TestServeStopsWithTheContext(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	addr := freeAddr(t)
	go func() { done <- run(ctx, []string{"serve", "-addr", addr}) }()
	testkit.Eventually(t, "serve answers", func() bool {
		status, err := ask(ctx, http.DefaultClient, http.MethodHead, "http://"+addr+"/ok/a")
		return err == nil && status == http.StatusOK
	})
	cancel()
	select {
	case err := <-done:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(testkit.Patience):
		t.Fatal("serve did not stop")
	}
}

// freeAddr is a loopback address no one listens on just now.
func freeAddr(t *testing.T) string {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	addr := ln.Addr().String()
	if err := ln.Close(); err != nil {
		t.Fatal(err)
	}
	return addr
}

func TestUsage(t *testing.T) {
	for _, args := range [][]string{nil, {"other"}, {"write"}, {"write", "-out", t.TempDir(), "-n", "0"}} {
		if run(context.Background(), args) == nil {
			t.Errorf("%q was taken", args)
		}
	}
}
