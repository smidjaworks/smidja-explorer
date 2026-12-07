package serve

import (
	"context"
	"os"
	"testing"
	"time"

	"reflib/internal/models/modeltest"
)

// TestMain lets the test binary stand in for llama-server (modeltest.LlamaExe).
func TestMain(m *testing.M) {
	if modeltest.LlamaMain() {
		return
	}
	os.Exit(m.Run())
}

// The helpers the tests of internal/models use too, copied here when the
// servers moved (ADR 0071 §3).

func ctxFor(t *testing.T) context.Context {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	t.Cleanup(cancel)
	return ctx
}

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func waitFor(t *testing.T, ok func() bool) {
	t.Helper()
	for end := time.Now().Add(10 * time.Second); time.Now().Before(end); time.Sleep(5 * time.Millisecond) {
		if ok() {
			return
		}
	}
	t.Fatal("timed out")
}
