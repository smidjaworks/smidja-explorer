package workertest

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"strings"

	c "reflib/internal/contracts"
)

// golden answers from a transcript (docs/design/protocol/golden): a request
// must be one of the transcript's, the same method and the same params as
// JSON values, not answered yet; it is answered with that request's
// response under its own id. A request that is not is answered with
// bad_request.
func golden(path string) {
	pairs, err := Pairs(path)
	if err != nil {
		fmt.Fprintln(os.Stderr, "error", err)
		os.Exit(2)
	}
	used := make([]bool, len(pairs))
	serveLines(func(req c.Request, _ []byte) {
		for i, want := range pairs {
			if used[i] || req.Method != want.Request.Method || !SameJSON(req.Params, want.Request.Params) {
				continue
			}
			used[i] = true
			var resp map[string]json.RawMessage
			_ = json.Unmarshal(want.Line, &resp)
			resp["id"] = json.RawMessage(fmt.Sprint(req.ID))
			b, _ := json.Marshal(resp)
			_, _ = os.Stdout.Write(append(b, '\n'))
			return
		}
		reply(req.ID, nil, fail(c.ErrBadRequest, fmt.Sprintf("not in the transcript: %s %s", req.Method, req.Params)))
	})
}

// Pair is one request of a transcript and its response.
type Pair struct {
	Request  c.Request
	Response c.Response
	Line     []byte // the response as written
}

// Pairs reads a transcript of request and response lines.
func Pairs(path string) ([]Pair, error) {
	text, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	lines := strings.Split(strings.TrimSuffix(string(text), "\n"), "\n")
	if len(lines)%2 != 0 {
		return nil, fmt.Errorf("%s: %d lines, want pairs", path, len(lines))
	}
	pairs := make([]Pair, 0, len(lines)/2)
	for i := 0; i < len(lines); i += 2 {
		var p Pair
		if err := json.Unmarshal([]byte(lines[i]), &p.Request); err != nil {
			return nil, fmt.Errorf("%s:%d: %w", path, i+1, err)
		}
		if err := json.Unmarshal([]byte(lines[i+1]), &p.Response); err != nil {
			return nil, fmt.Errorf("%s:%d: %w", path, i+2, err)
		}
		p.Line = []byte(lines[i+1])
		pairs = append(pairs, p)
	}
	return pairs, nil
}

// SameJSON reports whether two JSON texts hold the same value: field order
// and number formatting aside, and numbers equal to float32 precision,
// since the Go types hold float32. An absent text is the same as null.
func SameJSON(a, b []byte) bool {
	va, errA := decode(a)
	vb, errB := decode(b)
	return errA == nil && errB == nil && same(va, vb)
}

func decode(b []byte) (any, error) {
	if len(bytes.TrimSpace(b)) == 0 {
		return nil, nil
	}
	var v any
	err := json.Unmarshal(b, &v)
	return v, err
}

func same(a, b any) bool {
	switch x := a.(type) {
	case map[string]any:
		y, ok := b.(map[string]any)
		return ok && sameMaps(x, y)
	case []any:
		y, ok := b.([]any)
		return ok && sameLists(x, y)
	case float64:
		y, ok := b.(float64)
		return ok && float32(x) == float32(y) || ok && math.Abs(x-y) <= 1e-7*math.Max(1, math.Abs(x))
	default:
		return a == b
	}
}

func sameMaps(x, y map[string]any) bool {
	if len(x) != len(y) {
		return false
	}
	for k, v := range x {
		w, ok := y[k]
		if !ok || !same(v, w) {
			return false
		}
	}
	return true
}

func sameLists(x, y []any) bool {
	if len(x) != len(y) {
		return false
	}
	for i := range x {
		if !same(x[i], y[i]) {
			return false
		}
	}
	return true
}
