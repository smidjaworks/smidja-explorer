package datafolder

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"reflib/internal/mcp"
)

// The call log turns past its limit, keeps ten files, and gives the
// latest calls newest first, also after it is opened again.
func TestTheCallLogTurnsAndKeepsTheLatest(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	l, err := OpenCalls(dir)
	must(t, err)
	l.limit = 200
	at := time.Date(2026, 12, 3, 14, 0, 0, 0, time.UTC)
	const calls = callsShown + 4 // more than are shown, and enough to turn over more files than are kept
	for i := range calls {
		must(t, l.Write(mcp.Call{At: at.Add(time.Duration(i) * time.Second), Client: "c", Tool: "search", Result: "ok"}))
	}
	if got := l.Latest(); len(got) != callsShown || !got[0].At.Equal(at.Add((calls-1)*time.Second)) {
		t.Fatalf("latest %d, first %v", len(got), got[0].At)
	}
	must(t, l.Close())
	names, err := filepath.Glob(filepath.Join(dir, "mcp*.jsonl"))
	must(t, err)
	if len(names) != callsKept {
		t.Errorf("%d files kept, want %d", len(names), callsKept)
	}
	if _, err := os.Stat(filepath.Join(dir, "mcp.9.jsonl")); err != nil {
		t.Error(err)
	}
	again, err := OpenCalls(dir)
	must(t, err)
	defer func() { _ = again.Close() }()
	if got := again.Latest(); len(got) == 0 || !got[0].At.Equal(at.Add((calls-1)*time.Second)) {
		t.Errorf("read back %+v", got)
	}
}
