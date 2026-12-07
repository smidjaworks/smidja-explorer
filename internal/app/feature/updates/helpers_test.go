package updates

import (
	"testing"
	"time"

	"reflib/internal/api"
	"reflib/internal/app/apptest"
)

var reason = apptest.Reason

// onePausedLine says the lines have one line of the kind, and it is paused.
func onePausedLine(lines []api.JobStatus, kind string) bool {
	n, paused := 0, false
	for _, st := range lines {
		if st.Kind == kind {
			n++
			paused = st.State == api.JobPaused
		}
	}
	return n == 1 && paused
}

// waitFor waits until ok, for as long as the test may run: no time of its
// own that a busy machine could pass. It fails with what says shortly
// before go test's own time-out would end the run without it.
func waitFor(t *testing.T, ok func() bool, what func() string) {
	t.Helper()
	end, bounded := t.Deadline()
	end = end.Add(-5 * time.Second)
	for !ok() {
		if bounded && time.Now().After(end) {
			t.Fatal(what())
		}
		time.Sleep(5 * time.Millisecond)
	}
}
