package fetch

import (
	"context"
	"errors"
	"io"
	"net/http"
	"time"
)

// A small file read whole into memory: the models' catalogue, what the
// app's own update reads of a release (internal/update) and a picture
// dragged from a browser. ExternalClient limits only the wait for the
// headers, so each read names the longest all of it may take. A market
// source's files, which go on from an earlier try and tell their progress,
// are read by internal/extensions/market/reach.

// Small is one read of a small file.
type Small struct {
	Address string
	Limit   int64         // the most bytes it may have
	Within  time.Duration // the longest all of it may take; never zero
	Accept  string        // the Accept header; "" sends none
}

// Got is what a small file's read gave. Answered, the address the answer
// came from after redirects, is also set beside an error of the answer; it
// is "" when none came.
type Got struct {
	Body     []byte
	Answered string
}

// StatusError is an answer other than the file.
type StatusError struct {
	Code   int
	Status string // "404 Not Found"
	Header http.Header
}

func (e *StatusError) Error() string { return "the server answered " + e.Status }

// ErrTooLong is a file with more bytes than its read allows.
var ErrTooLong = errors.New("more bytes than allowed")

// errNoTimeLimit is a read that names no limit of its time.
var errNoTimeLimit = errors.New("a small file is read within a time limit")

// ReadSmall reads the file at s.Address through client, saying the app's
// name and nothing else. An answer other than 200 is a StatusError, a file
// over the limit ErrTooLong; a server that sends too slowly, or nothing
// more, ends with context.DeadlineExceeded once s.Within has passed.
func ReadSmall(ctx context.Context, client *http.Client, s Small) (Got, error) {
	if s.Within <= 0 {
		return Got{}, errNoTimeLimit
	}
	ctx, cancel := context.WithTimeout(ctx, s.Within)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, s.Address, nil)
	if err != nil {
		return Got{}, err
	}
	req.Header.Set("User-Agent", UserAgent)
	if s.Accept != "" {
		req.Header.Set("Accept", s.Accept)
	}
	resp, err := client.Do(req)
	if err != nil {
		return Got{}, err
	}
	defer func() { _ = resp.Body.Close() }()
	got := Got{Answered: resp.Request.URL.String()}
	if resp.StatusCode != http.StatusOK {
		return got, &StatusError{Code: resp.StatusCode, Status: resp.Status, Header: resp.Header}
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, s.Limit+1))
	if err != nil {
		return got, err
	}
	if int64(len(body)) > s.Limit {
		return got, ErrTooLong
	}
	got.Body = body
	return got, nil
}
