package shell

import (
	"bytes"
	"log/slog"
	"strings"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"
)

// A part that does not stop holds the app's end only for the limit.
func TestWithinGivesUpOnAPartThatHangs(t *testing.T) {
	t.Parallel()
	release := make(chan struct{})
	defer close(release)
	began := time.Now()
	if within(50*time.Millisecond, func() { <-release }) {
		t.Error("a part that hangs was reported stopped")
	}
	if took := time.Since(began); took > 2*time.Second {
		t.Errorf("within took %s for a limit of 50ms", took)
	}
	var ran atomic.Bool
	if !within(time.Second, func() { ran.Store(true) }) || !ran.Load() {
		t.Error("a part that stops at once was not waited for")
	}
}

// A slow stop is named in the log, a quick one is not. The log is the
// test's own: the process's is shared with the tests running beside it.
// The slow part sleeps on the clock of a bubble (testing/synctest).
func TestTimedNamesASlowStop(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		var buf bytes.Buffer
		log := slog.New(slog.NewTextHandler(&buf, nil)).With("area", "shell")
		timedTo(log, "the quick part", func() {})
		timedTo(log, "the slow part", func() { time.Sleep(slowStop + 50*time.Millisecond) })
		out := buf.String()
		if strings.Contains(out, "the quick part") || !strings.Contains(out, `msg="slow stop" area=shell part="the slow part"`) {
			t.Errorf("the log says %q", out)
		}
	})
}
