package apierr

import (
	"reflib/internal/api"
	"reflib/internal/models/fetch"
)

// SentGot is what a request of a download got, as Privacy's list of the
// requests names it, the same for a model's file and for the app's own
// update: the file's name, api.SentStopped for one stopped before its end
// (a pause, the app closing, a drive that could not be written),
// api.UpdateBadReply for an answer that was not the file, or
// api.UpdateUnreachable.
func SentGot(name string, got fetch.Outcome) string {
	switch got {
	case fetch.OutcomeFile:
		return name
	case fetch.OutcomeStopped, fetch.OutcomeDisk:
		return api.SentStopped
	case fetch.OutcomeBadReply:
		return api.UpdateBadReply
	}
	return api.UpdateUnreachable
}
