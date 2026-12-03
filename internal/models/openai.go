package models

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	c "reflib/internal/contracts"
)

// The OpenAI-style requests the server runners make (ADR 0059 §2), and how
// their errors split: a server that cannot be reached, or says it is not
// ready, fails the whole batch; any other answer that is not 200 is the
// input's own (coded refused), as is an answer that cannot be read (coded
// unreadable) or was cut at the token limit (coded cut).

// requestLimit is the longest one request may take: a description of one
// image takes seconds; past this the server is taken as hung.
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
	case resp.StatusCode == http.StatusServiceUnavailable:
		return fmt.Errorf("the model server is not ready: %s", short(data))
	case resp.StatusCode != http.StatusOK:
		return &c.WorkerError{Code: c.ErrRefused, Message: fmt.Sprintf("the model server: %d %s", resp.StatusCode, short(data))}
	}
	if err := json.Unmarshal(data, reply); err != nil {
		return answerError("an answer that is not JSON: %v", err)
	}
	return nil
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

// answerError is an input's error for an answer that cannot be read.
func answerError(format string, args ...any) error {
	return &c.WorkerError{Code: c.ErrUnreadable, Message: fmt.Sprintf(format, args...)}
}

// vectorError is an input's error for a vector of got numbers where the
// entry says want: an answer that does not read, whichever runner had it.
func vectorError(got, want int) error {
	return answerError("an embedding of %d numbers, the entry says %d", got, want)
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

// runServer answers a batch on a server: the server started (a no-op when
// it runs), then one request per input, in order, one at a time, as the
// server's one slot takes them. An input's own error stays with it; any
// other ends the batch.
func runServer[I, V any](ctx context.Context, srv c.ModelServer, in []I,
	one func(ctx context.Context, at endpoint, in I) (V, error),
) ([]V, []error, error) {
	if ok, err := readyBatch(ctx, in, srv.Start); !ok {
		return nil, nil, err
	}
	at := endpointOf(srv)
	out, errs := make([]V, len(in)), make([]error, len(in))
	for i, input := range in {
		began := time.Now()
		out[i], errs[i] = one(ctx, at, input)
		answered(ctx, i, time.Since(began))
		if errs[i] != nil && !ownError(errs[i]) {
			if err := ctx.Err(); err != nil {
				return nil, nil, err
			}
			return nil, nil, errs[i]
		}
	}
	return out, errs, nil
}

// results are a batch's answers as results, one per input in order.
func results[I, V, R any](in []I, vals []V, errs []error, of func(I, V, error) R) []R {
	out := make([]R, len(in))
	for i, input := range in {
		out[i] = of(input, vals[i], errs[i])
	}
	return out
}
