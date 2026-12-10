package call

import (
	"context"
	"encoding/json"
	"net/http"
	"sync"
	"testing"
	"time"

	"reflib/internal/extensions"
	"reflib/internal/extensions/exttest"
)

// stream answers lines as ndjson, a []byte as it is.
func stream(lines ...any) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/x-ndjson")
		enc := json.NewEncoder(w)
		for _, l := range lines {
			if raw, ok := l.([]byte); ok {
				_, _ = w.Write(append(raw, '\n'))
			} else {
				_ = enc.Encode(l)
			}
			http.NewResponseController(w).Flush()
		}
	}
}

// progress is a progress line.
func progress(done int) map[string]any {
	return map[string]any{"progress": map[string]any{"done": done, "total": 5}}
}

// command calls files.command on c, collecting the progress passed on.
func command(c *Client) ([]extensions.ProgressState, error) {
	var mu sync.Mutex
	var got []extensions.ProgressState
	in := Call[map[string]any]{
		Hook: "files.command", Data: map[string]any{"command": "count", "scope": "app"},
		Progress: func(p extensions.ProgressState) {
			mu.Lock()
			defer mu.Unlock()
			got = append(got, p)
		},
	}
	_, err := Do[map[string]any, json.RawMessage](context.Background(), c, in)
	return got, err
}

func TestProgressLinesThenTheReplyAreRead(t *testing.T) {
	t.Parallel()
	lines := []any{progress(1), progress(2), progress(3), exttest.OK(map[string]any{"toast": map[string]any{"text": "Done."}})}
	every := server(t, stream(lines...), Options{ProgressEvery: -1})
	got, err := command(every)
	if err != nil || len(got) != 3 || got[2].Done != 3 || got[2].Total != 5 {
		t.Fatalf("%+v, %v", got, err)
	}
	seldom := server(t, stream(lines...), Options{ProgressEvery: time.Hour})
	got, err = command(seldom)
	if err != nil || len(got) != 1 || got[0].Done != 1 {
		t.Fatalf("passed on at most once an hour: %+v, %v", got, err)
	}
}

func TestABadStreamFails(t *testing.T) {
	t.Parallel()
	cases := map[string]struct {
		lines []any
		want  Kind
	}{
		"no reply":                {[]any{progress(1)}, KindInvalid},
		"a bad progress line":     {[]any{map[string]any{"progress": map[string]any{"done": -1}}}, KindInvalid},
		"a bad reply":             {[]any{progress(1), map[string]any{"protocol": 1}}, KindInvalid},
		"a line that is not JSON": {[]any{progress(1), []byte("nope")}, KindNotJSON},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			c := server(t, stream(tc.lines...), Options{})
			_, err := command(c)
			wantKind(t, err, tc.want)
		})
	}
}
