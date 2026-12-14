package window

import (
	"testing"

	"reflib/internal/api"
)

func TestTheCloseStepFollowsTheSettingAndTheQuestion(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		action      string
		asked, uiUp bool
		want        closeStep
	}{
		{api.CloseToTray, false, true, closeAsk},
		{api.CloseToTray, true, true, closeHide},
		{api.CloseToTray, false, false, closeHide}, // no UI to ask in
		{api.CloseQuits, false, true, closeQuit},
		{api.CloseQuits, true, false, closeQuit},
	} {
		if got := closeStepFor(c.action, c.asked, c.uiUp); got != c.want {
			t.Errorf("%+v: %v, want %v", c, got, c.want)
		}
	}
}
