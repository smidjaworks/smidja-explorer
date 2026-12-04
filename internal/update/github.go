package update

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"time"
)

// Source is where releases are found and their small files read: GitHub
// in the app, a test's server in the tests. The installer itself is
// downloaded with the models' part files (internal/models), resumed.
type Source interface {
	// Latest is the newest full release; ErrNoRelease when there is none.
	Latest(ctx context.Context) (Release, error)
	// Get reads a small file of a release, at most limit bytes.
	Get(ctx context.Context, address string, limit int64) ([]byte, error)
}

// The ways a request fails, besides ErrBadReply.
var (
	// ErrUnreachable is a server that could not be reached or did not
	// answer: no connection, a proxy that refused, a timeout.
	ErrUnreachable = errors.New("the server could not be reached")
	// ErrNoRelease is a repository with no full release yet.
	ErrNoRelease = errors.New("there is no release yet")
)

// WaitError is GitHub asking to wait (too many requests) until a time.
type WaitError struct{ Until time.Time }

func (e *WaitError) Error() string { return "asked to wait until " + e.Until.Format(time.RFC3339) }

// The most read of each answer.
const (
	maxRelease = 1 << 20
	MaxSums    = 64 << 10
	MaxSig     = 4 << 10
)

// GitHub is the GitHub Releases API at one address of the newest release
// (".../repos/<owner>/<repo>/releases/latest", which leaves out drafts and
// pre-releases). The client goes through the system's proxy.
type GitHub struct {
	Client  *http.Client
	Address string
}

var _ Source = (*GitHub)(nil)

// Latest asks for the newest release.
func (g *GitHub) Latest(ctx context.Context) (Release, error) {
	data, err := g.Get(ctx, g.Address, maxRelease)
	if err != nil {
		return Release{}, err
	}
	u, err := url.Parse(g.Address)
	if err != nil {
		return Release{}, err
	}
	return parseRelease(data, u.Scheme == "https")
}

// Get reads an address with the app's name as its User-Agent and nothing
// else about the app or the computer.
func (g *GitHub) Get(ctx context.Context, address string, limit int64) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, address, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", UserAgent)
	req.Header.Set("Accept", "application/vnd.github+json, application/octet-stream")
	resp, err := g.Client.Do(req)
	if err != nil {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		return nil, fmt.Errorf("%w: %w", ErrUnreachable, err)
	}
	defer resp.Body.Close()
	if err := statusError(resp); err != nil {
		return nil, err
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, limit+1))
	switch {
	case err != nil:
		return nil, fmt.Errorf("%w: %w", ErrUnreachable, err)
	case int64(len(data)) > limit:
		return nil, fmt.Errorf("%w: more than %d bytes", ErrBadReply, limit)
	}
	return data, nil
}

// statusError is what an answer's status says: nil for 200, ErrNoRelease
// for 404, a WaitError for too many requests, ErrBadReply otherwise.
func statusError(resp *http.Response) error {
	switch {
	case resp.StatusCode == http.StatusOK:
		return nil
	case resp.StatusCode == http.StatusNotFound:
		return ErrNoRelease
	case resp.StatusCode == http.StatusTooManyRequests,
		resp.StatusCode == http.StatusForbidden && resp.Header.Get("X-RateLimit-Remaining") == "0":
		return &WaitError{Until: waitUntil(resp.Header, time.Now())}
	}
	return fmt.Errorf("%w: %s", ErrBadReply, resp.Status)
}

// waitUntil is when GitHub says to ask again: Retry-After in seconds, or
// X-RateLimit-Reset in Unix seconds; an hour when it says neither.
func waitUntil(h http.Header, now time.Time) time.Time {
	if s, err := strconv.Atoi(h.Get("Retry-After")); err == nil && s > 0 {
		return now.Add(time.Duration(s) * time.Second)
	}
	if s, err := strconv.ParseInt(h.Get("X-RateLimit-Reset"), 10, 64); err == nil && s > now.Unix() {
		return time.Unix(s, 0)
	}
	return now.Add(time.Hour)
}
