package serve

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"time"

	c "reflib/internal/contracts"
	"reflib/internal/models"
)

// The OpenAI-style requests the server runners make (ADR 0059 §2), and how
// their errors split: a server that cannot be reached, or whose answer
// speaks of the server (aboutServer: not ready, the key, the model not
// there), ends the batch; any other answer that is not 200 is the input's
// own (coded refused), as is an answer that cannot be read (coded
// unreadable) or was cut at the token limit (coded cut), and a request
// past its limit on a server that still says it is healthy.

// requestLimit is the longest one request may take: a description of one
// image takes seconds; past this the image is given up, or the server is
// taken as hung when it does not answer its health check either.
const requestLimit = 3 * time.Minute

// endpoint is where a server's requests go: its API's address, and the
// key they carry.
type endpoint struct{ base, key string }

// endpointOf is srv's endpoint now.
func endpointOf(srv c.ModelServer) endpoint { return endpoint{base: srv.BaseURL(), key: srv.APIKey()} }

// post sends req to the path under the endpoint as JSON and reads the
// answer into reply.
func (at endpoint) post(ctx context.Context, hc *http.Client, path string, req, reply any) error {
	return postJSON(ctx, hc, at.base+path, at.key, req, reply)
}

// withKey puts the API key on a request as a bearer token; "" puts none.
func withKey(hr *http.Request, key string) {
	if key != "" {
		hr.Header.Set("Authorization", "Bearer "+key)
	}
}

// postJSON sends req to url as JSON with the key and reads the answer
// into reply.
func postJSON(ctx context.Context, hc *http.Client, url, key string, req, reply any) error {
	body, err := json.Marshal(req)
	if err != nil {
		return err
	}
	hr, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return err
	}
	hr.Header.Set("Content-Type", "application/json")
	withKey(hr, key)
	resp, err := hc.Do(hr)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(io.LimitReader(resp.Body, maxAnswer))
	if err != nil {
		return err
	}
	switch {
	case aboutServer(resp.StatusCode):
		return fmt.Errorf("the model server answers no input: %d %s", resp.StatusCode, short(data))
	case resp.StatusCode != http.StatusOK:
		return &c.WorkerError{Code: c.ErrRefused, Message: fmt.Sprintf("the model server: %d %s", resp.StatusCode, short(data))}
	}
	if err := json.Unmarshal(data, reply); err != nil {
		return models.AnswerError("an answer that is not JSON: %v", err)
	}
	return nil
}

// aboutServer says whether a status speaks of the server and never of the
// input sent: the key it wants, the address or the model it does not have,
// too many requests, not ready. A 500 may be one input's doing, and a batch
// tried without end for it, so it stays the input's.
func aboutServer(status int) bool {
	switch status {
	case http.StatusUnauthorized, http.StatusForbidden, http.StatusNotFound,
		http.StatusTooManyRequests, http.StatusServiceUnavailable:
		return true
	}
	return false
}

// getOK asks url with the key and says whether it answered 200.
func getOK(ctx context.Context, hc *http.Client, url, key string) error {
	hr, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return err
	}
	withKey(hr, key)
	resp, err := hc.Do(hr)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, maxProbe))
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("%s: %d", url, resp.StatusCode)
	}
	return nil
}

// short is the start of a body, for an error.
func short(b []byte) string {
	const most = 200
	if len(b) > most {
		return string(b[:most]) + "…"
	}
	return string(b)
}

// answeredKey keys the context's OnAnswer.
type answeredKey struct{}

// OnAnswer is ctx with fn told of each input a server runner answered, by
// its place in the batch, and how long its own request took: the runners
// answer a batch one input at a time (board 95).
func OnAnswer(ctx context.Context, fn func(i int, took time.Duration)) context.Context {
	return context.WithValue(ctx, answeredKey{}, fn)
}

// answered tells ctx's OnAnswer, if any, of an input answered.
func answered(ctx context.Context, i int, took time.Duration) {
	if fn, ok := ctx.Value(answeredKey{}).(func(int, time.Duration)); ok {
		fn(i, took)
	}
}

// BatchEnded is the error of the inputs a server runner did not get an
// answer for once the batch ended early, with the answers made before it:
// the server went away, not one input's fault.
type BatchEnded struct{ Err error }

func (e *BatchEnded) Error() string { return "the batch ended before this input: " + e.Err.Error() }
func (e *BatchEnded) Unwrap() error { return e.Err }

// timedOut says a request ran into the client's limit.
func timedOut(err error) bool {
	var n net.Error
	return errors.Is(err, context.DeadlineExceeded) || (errors.As(err, &n) && n.Timeout())
}

// ownError says an input's error is its own: coded so, or a request past
// its limit while the server still answers its health check. A second in
// a row past it is the server's: it answers its health, and nothing else.
func ownError(ctx context.Context, srv c.ModelServer, err, before error) bool {
	if models.OwnError(err) {
		return true
	}
	return timedOut(err) && !timedOut(before) && srv.Health(ctx) == nil
}

// runServer answers a batch on a server: the server started (a no-op when
// it runs), then one request per input, in order, one at a time, as the
// server's one slot takes them. An input's own error stays with it
// (ownError); any other ends the batch: with nothing answered yet it is
// the batch's error, else the inputs left have it as BatchEnded and the
// answers made stand. Once ctx ended nothing is returned.
func runServer[I, V any](ctx context.Context, srv c.ModelServer, in []I,
	one func(ctx context.Context, at endpoint, in I) (V, error),
) ([]V, []error, error) {
	if ok, err := models.ReadyBatch(ctx, in, srv.Start); !ok {
		return nil, nil, err
	}
	at := endpointOf(srv)
	out, errs := make([]V, len(in)), make([]error, len(in))
	var before error
	for i, input := range in {
		began := time.Now()
		out[i], errs[i] = one(ctx, at, input)
		answered(ctx, i, time.Since(began))
		if errs[i] == nil {
			before = nil
			continue
		}
		if err := ctx.Err(); err != nil && !models.OwnError(errs[i]) {
			return nil, nil, err
		}
		if ownError(ctx, srv, errs[i], before) {
			before = errs[i]
			continue
		}
		if i == 0 {
			return nil, nil, errs[i]
		}
		ended := &BatchEnded{Err: errs[i]}
		for j := i; j < len(in); j++ {
			errs[j] = ended
		}
		break
	}
	return out, errs, nil
}
