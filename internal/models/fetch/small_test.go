package fetch

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"testing/synctest"
	"time"
)

func TestASmallFileIsReadWithinItsLimit(t *testing.T) {
	var agent, accept string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/asked":
			http.Redirect(w, r, "/file", http.StatusFound)
		case "/file":
			agent, accept = r.UserAgent(), r.Header.Get("Accept")
			_, _ = w.Write([]byte("ten bytes!"))
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(srv.Close)
	read := func(path string, limit int64) (Got, error) {
		return ReadSmall(context.Background(), srv.Client(), Small{Address: srv.URL + path, Limit: limit, Within: time.Minute, Accept: "text/plain"})
	}
	got, err := read("/asked", 10)
	if err != nil || string(got.Body) != "ten bytes!" || got.Answered != srv.URL+"/file" {
		t.Fatalf("%q answered by %q: %v", got.Body, got.Answered, err)
	}
	if agent != UserAgent || accept != "text/plain" {
		t.Errorf("the request said %q, %q", agent, accept)
	}
	if got, err := read("/file", 9); !errors.Is(err, ErrTooLong) || got.Body != nil || got.Answered == "" {
		t.Errorf("a byte too many: %+v, %v", got, err)
	}
	var status *StatusError
	if got, err := read("/none", 10); !errors.As(err, &status) || status.Code != http.StatusNotFound || got.Answered != srv.URL+"/none" {
		t.Errorf("no such file: %+v, %v", got, err)
	}
	if _, err := ReadSmall(context.Background(), srv.Client(), Small{Address: srv.URL + "/file", Limit: 10}); !errors.Is(err, errNoTimeLimit) {
		t.Errorf("a read without a time limit: %v", err)
	}
}

// answerFunc is a server that answers without a network, so its time is the
// bubble's.
type answerFunc func(r *http.Request) *http.Response

func (f answerFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r), nil }

type readFunc func(b []byte) (int, error)

func (f readFunc) Read(b []byte) (int, error) { return f(b) }

// A server that sends a byte a second never stalls, and is let go once the
// read's time has passed.
func TestATricklingSmallFileEndsAtItsTime(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		client := &http.Client{Transport: answerFunc(func(r *http.Request) *http.Response {
			trickle := readFunc(func(b []byte) (int, error) {
				select {
				case <-r.Context().Done():
					return 0, r.Context().Err()
				case <-time.After(time.Second):
					return copy(b, "x"), nil
				}
			})
			return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(trickle), Request: r}
		})}
		start := time.Now()
		got, err := ReadSmall(context.Background(), client, Small{Address: "https://small.test/file", Limit: 1 << 20, Within: 30 * time.Second})
		if !errors.Is(err, context.DeadlineExceeded) || got.Answered != "https://small.test/file" {
			t.Fatalf("%+v, %v", got, err)
		}
		if took := time.Since(start); took != 30*time.Second {
			t.Errorf("the read took %v", took)
		}
	})
}
