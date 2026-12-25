package apierr

import (
	"testing"

	"reflib/internal/api"
	"reflib/internal/models/fetch"
)

func TestTheSentListNamesWhatADownloadGot(t *testing.T) {
	t.Parallel()
	cases := []struct {
		got  fetch.Outcome
		want string
	}{
		{fetch.OutcomeFile, "model.onnx"},
		{fetch.OutcomeStopped, api.SentStopped},
		{fetch.OutcomeDisk, api.SentStopped},
		{fetch.OutcomeBadReply, api.UpdateBadReply},
		{fetch.OutcomeUnreachable, api.UpdateUnreachable},
	}
	for _, tc := range cases {
		if got := SentGot("model.onnx", tc.got); got != tc.want {
			t.Errorf("%d: %q, want %q", tc.got, got, tc.want)
		}
	}
}
