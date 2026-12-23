package app

import (
	"maps"
	"testing"
	"time"

	"reflib/internal/app/feature/datafolder"
	"reflib/internal/mcp"
)

// Settings lists the assistants' calls, the newest first, each with values
// to word its line with, if only none; an empty list before the log is
// open.
func TestTheAssistantsCallsAreListedNewestFirst(t *testing.T) {
	t.Parallel()
	core := newBareCore(t)
	svc := NewAssistantService(core)
	if got, err := svc.Calls(); err != nil || got == nil || len(got) != 0 {
		t.Errorf("before the log is open: %+v, %v", got, err)
	}
	log, err := datafolder.OpenCalls(t.TempDir())
	must(t, err)
	t.Cleanup(func() { _ = log.Close() })
	core.Assistants.Calls = log
	at := time.UnixMilli(1_700_000_000_000)
	must(t, log.Write(mcp.Call{At: at, Client: "claude", Tool: "get_file", Result: "unknown_file"}))
	must(t, log.Write(mcp.Call{At: at.Add(time.Second), Client: "claude", Tool: "search", Files: 3, Result: "ok", Values: map[string]string{"total": "12"}}))
	got, err := svc.Calls()
	must(t, err)
	if len(got) != 2 {
		t.Fatalf("%d calls: %+v", len(got), got)
	}
	last, first := got[0], got[1]
	if last.AtMs != at.UnixMilli()+1000 || last.Client != "claude" || last.Tool != "search" || last.Files != 3 || last.Result != "ok" ||
		!maps.Equal(last.Values, map[string]string{"total": "12"}) {
		t.Errorf("the newest: %+v", last)
	}
	if first.Tool != "get_file" || first.Result != "unknown_file" || first.Values == nil {
		t.Errorf("the one before: %+v", first)
	}
}
