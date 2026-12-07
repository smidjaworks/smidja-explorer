package worker

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	c "reflib/internal/contracts"
	"reflib/internal/worker/workertest"
)

// The Go client against the golden transcripts (docs/design/protocol/golden):
// each request of every transcript whose requests are valid is decoded into
// its Go params and sent through the client to the fake in golden mode,
// which answers only when the client wrote the transcript's request (the
// same params as JSON values) and then with the transcript's response. The
// client must return that response's error code, or a result that, encoded
// again, holds every field of the transcript's: nothing lost in decoding.

func TestTheClientSpeaksTheGoldenTranscripts(t *testing.T) {
	var m struct {
		Transcripts []struct {
			File          string `json:"file"`
			Raw           bool   `json:"raw"`
			RequestsValid *bool  `json:"requests_valid"`
		} `json:"transcripts"`
	}
	if err := json.Unmarshal(readGolden(t, "manifest.json"), &m); err != nil {
		t.Fatal(err)
	}
	sent := 0
	for _, tr := range m.Transcripts {
		if tr.Raw || tr.RequestsValid != nil && !*tr.RequestsValid {
			continue // lines the client never writes
		}
		t.Run(strings.TrimSuffix(tr.File, ".jsonl"), func(t *testing.T) {
			sent += speakTranscript(t, tr.File)
		})
	}
	if sent == 0 {
		t.Fatal("no request was sent")
	}
}

// speakTranscript sends each request of one transcript through a client of
// its own and returns how many it sent.
func speakTranscript(t *testing.T, file string) int {
	path, err := filepath.Abs(filepath.Join(goldenDir, file))
	if err != nil {
		t.Fatal(err)
	}
	pairs, err := workertest.Pairs(path)
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv(workertest.GoldenEnv, path)
	cl, err := Start(fake(t, workertest.ModeGolden), io.Discard, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = cl.Close() }()
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	sent := 0
	for _, p := range pairs {
		if !goTypesHold(p.Request) {
			continue
		}
		sent++
		got, err := callAs(ctx, cl, p.Request)
		if problem := compareToGolden(p.Response, got, err); problem != "" {
			t.Errorf("id %d (%s): %s", p.Request.ID, p.Request.Method, problem)
		}
	}
	return sent
}

// goTypesHold is false for a request the app never sends: an input of a
// kind the Go types have no fields for (an audio clip), which the
// transcripts hold to test the worker.
func goTypesHold(req c.Request) bool {
	var p struct {
		Input *c.InputParams `json:"input"`
	}
	_ = json.Unmarshal(req.Params, &p)
	return p.Input == nil || slices.Contains([]c.InputKind{c.InputImage, c.InputTokens, c.InputWarp}, p.Input.Kind)
}

// callAs decodes a transcript's request into its Go params and makes the
// client's call with them.
func callAs(ctx context.Context, cl *Client, req c.Request) (any, error) {
	switch req.Method {
	case c.MethodHello:
		return call(ctx, req, cl.Hello)
	case c.MethodThumbnail:
		return call(ctx, req, cl.Thumbnail)
	case c.MethodHeader:
		return call(ctx, req, cl.Header)
	case c.MethodLoadRuntime:
		return call(ctx, req, cl.LoadRuntime)
	case c.MethodLoadModel:
		return call(ctx, req, func(ctx context.Context, p c.LoadModelParams) (struct{}, error) {
			return struct{}{}, cl.LoadModel(ctx, p)
		})
	case c.MethodUnloadModel:
		return call(ctx, req, func(ctx context.Context, p struct{ Model string }) (struct{}, error) {
			return struct{}{}, cl.UnloadModel(ctx, p.Model)
		})
	case c.MethodEmbed:
		return call(ctx, req, cl.Embed)
	case c.MethodTag:
		return call(ctx, req, cl.Tag)
	case c.MethodDetect:
		return call(ctx, req, cl.Detect)
	}
	return nil, errors.New("no client call for " + req.Method)
}

func call[P, R any](ctx context.Context, req c.Request, fn func(context.Context, P) (R, error)) (any, error) {
	var p P
	if err := json.Unmarshal(req.Params, &p); err != nil {
		return nil, err
	}
	return fn(ctx, p)
}

// compareToGolden says how the client's answer differs from the
// transcript's response, or "".
func compareToGolden(want c.Response, got any, err error) string {
	if want.Error != nil {
		if !isCode(err, want.Error.Code) {
			return "got " + errText(err) + ", want error " + want.Error.Code
		}
		return ""
	}
	if err != nil {
		return "got " + err.Error() + ", want a result"
	}
	b, err := json.Marshal(got)
	if err != nil {
		return err.Error()
	}
	var w, g any
	_ = json.Unmarshal(want.Result, &w)
	_ = json.Unmarshal(b, &g)
	if !holds(g, w) {
		return "the result decoded to " + string(b) + ", want every field of " + string(want.Result)
	}
	return ""
}

func errText(err error) string {
	if err == nil {
		return "a result"
	}
	return err.Error()
}

// holds reports whether got holds every field of want with the same value;
// fields the Go type adds (a null map) do not matter.
func holds(got, want any) bool {
	switch w := want.(type) {
	case map[string]any:
		g, ok := got.(map[string]any)
		if !ok {
			return false
		}
		for k, v := range w {
			if !holds(g[k], v) {
				return false
			}
		}
		return true
	case []any:
		g, ok := got.([]any)
		if !ok || len(g) != len(w) {
			return false
		}
		for i := range w {
			if !holds(g[i], w[i]) {
				return false
			}
		}
		return true
	default:
		gb, _ := json.Marshal(got)
		wb, _ := json.Marshal(want)
		return workertest.SameJSON(gb, wb)
	}
}
