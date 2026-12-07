package updates

import (
	"reflib/internal/api"
	"reflib/internal/app/apptest"
)

var (
	reason = apptest.Reason
	code   = apptest.Code
)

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
