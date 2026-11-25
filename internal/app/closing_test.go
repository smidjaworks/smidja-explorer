package app

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"reflib/internal/api"
)

// lifeLog records what the shell was asked to do with the window and the app.
type lifeLog struct{ did []string }

func (l *lifeLog) use(core *Core) {
	core.Lifetime.Hide = func() { l.did = append(l.did, "hide") }
	core.Lifetime.Show = func() { l.did = append(l.did, "show") }
	core.Lifetime.End = func() { l.did = append(l.did, "end") }
}

// take returns what was done since the last take.
func (l *lifeLog) take() []string {
	out := l.did
	l.did = nil
	return out
}

// requestsTo records the app.request events through an open gate.
func requestsTo(core *Core) *[]string {
	var got []string
	core.Gate = NewGate(func(name string, data any) {
		if r, ok := data.(api.AppRequest); ok && name == api.EvAppRequest {
			got = append(got, r.Kind)
		}
	})
	core.Gate.Open()
	return &got
}

func TestTheCloseStepFollowsTheSettingAndTheQuestion(t *testing.T) {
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

func TestTheFirstCloseAsksAndKeepRunningWithDontAskHidesFromThenOn(t *testing.T) {
	ctx := context.Background()
	core, _, _ := newCore(t)
	var life lifeLog
	life.use(core)
	asked := requestsTo(core)

	core.WindowClosing(ctx)
	if !slices.Equal(*asked, []string{api.AskClose}) || len(life.take()) != 0 {
		t.Fatalf("the first close: asked %v, did %v", *asked, life.did)
	}
	// Keep running without "Don't ask again": hidden, asked again next time.
	if err := NewAppService("", nil, core).AnswerClose(true, false); err != nil {
		t.Fatal(err)
	}
	core.WindowClosing(ctx)
	if got := life.take(); !slices.Equal(got, []string{"hide"}) || len(*asked) != 2 {
		t.Fatalf("keep running once: did %v, asked %v", got, *asked)
	}
	if err := NewAppService("", nil, core).AnswerClose(true, true); err != nil {
		t.Fatal(err)
	}
	life.take()
	core.WindowClosing(ctx)
	if got := life.take(); !slices.Equal(got, []string{"hide"}) || len(*asked) != 2 {
		t.Fatalf("after don't ask again: did %v, asked %v", got, *asked)
	}
}

func TestQuitInsteadStoresQuitAndEndsTheApp(t *testing.T) {
	ctx := context.Background()
	core, _, _ := newCore(t)
	var life lifeLog
	life.use(core)
	requestsTo(core)
	if err := NewAppService("", nil, core).AnswerClose(false, false); err != nil {
		t.Fatal(err)
	}
	if got := life.take(); !slices.Equal(got, []string{"end"}) {
		t.Fatalf("quit instead: %v", got)
	}
	got, err := NewSettingsService(core).Get()
	if err != nil || got.CloseAction != api.CloseQuits {
		t.Fatalf("the setting after quit instead: %q, %v", got.CloseAction, err)
	}
	core.WindowClosing(ctx)
	if got := life.take(); !slices.Equal(got, []string{"end"}) {
		t.Fatalf("a close with the setting on Quit: %v", got)
	}
}

func TestACloseWithNoUIListeningHidesTheWindow(t *testing.T) {
	core, _, _ := newCore(t)
	var life lifeLog
	life.use(core)
	core.WindowClosing(context.Background())
	if got := life.take(); !slices.Equal(got, []string{"hide"}) {
		t.Fatalf("no UI: %v", got)
	}
}

func TestQuitAsksWhileACopyRunsAndNotOtherwise(t *testing.T) {
	r, wait := newTransferRig(t)
	var life lifeLog
	life.use(r.core)
	svc := NewAppService("", nil, r.core)
	if err := svc.Quit(); err != nil {
		t.Fatal(err)
	}
	if got := life.take(); !slices.Equal(got, []string{"end"}) {
		t.Fatalf("nothing copied: %v", got)
	}
	// A copy that waits on a taken name has not ended.
	sub := r.dir(t, filepath.Join(r.root, "sub"))
	if err := os.WriteFile(filepath.Join(sub.Path, "a.png"), []byte("old"), 0o600); err != nil {
		t.Fatal(err)
	}
	id, err := r.ops.Copy([]int64{r.o.rows[0].ID}, nil, sub.ID)
	if err != nil {
		t.Fatal(err)
	}
	wait(id, "asking")
	if err := svc.Quit(); err != nil {
		t.Fatal(err)
	}
	if got := life.take(); !slices.Equal(got, []string{"show"}) {
		t.Fatalf("while a copy runs: %v", got)
	}
	// No UI listened: the question waits for the Boot of the window shown.
	if got := r.core.takeRequests(); !slices.Equal(got, []string{api.AskQuit}) {
		t.Fatalf("the question kept for Boot: %v", got)
	}
	if err := svc.QuitNow(); err != nil {
		t.Fatal(err)
	}
	if got := life.take(); !slices.Equal(got, []string{"end"}) {
		t.Fatalf("quit now: %v", got)
	}
}

func TestShowWhatFailedOpensTheWindowOnTheQueueOnceBooted(t *testing.T) {
	core, _, _ := newCore(t)
	var life lifeLog
	life.use(core)
	core.ShowQueue()
	core.ShowQueue() // asked twice before the UI listened: kept once
	if got := life.take(); !slices.Equal(got, []string{"show", "show"}) {
		t.Fatalf("shown: %v", got)
	}
	core.Gate = NewGate(func(string, any) {})
	info, err := NewAppService("t", NewWorkerHost(nil, nil), core).Boot()
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(info.Requests, []string{api.ShowQueue}) {
		t.Fatalf("Boot: %v", info.Requests)
	}
	if got := core.takeRequests(); len(got) != 0 {
		t.Fatalf("handed over twice: %v", got)
	}
}

func TestStartWithWindowsIsReadFromWindowsAndChangedByItsOwnCall(t *testing.T) {
	core, _, _ := newCore(t)
	set := NewSettingsService(core)
	if err := set.SetStartWithWindows(true); err == nil {
		t.Fatalf("with no autostart: %v", err)
	}
	on := false
	core.Autostart = Autostart{
		Enable:  func() error { on = true; return nil },
		Disable: func() error { on = false; return nil },
		Enabled: func() (bool, error) { return on, nil },
	}
	got, err := set.Get()
	if err != nil || got.StartWithWindows || got.CloseAction != api.CloseToTray {
		t.Fatalf("at first: %+v, %v", got, err)
	}
	if err := set.SetStartWithWindows(true); err != nil || !on {
		t.Fatalf("turned on: %v, %v", on, err)
	}
	// Set stores the other settings and leaves starting with Windows alone.
	got.StartWithWindows = false
	if err := set.Set(got); err != nil || !on {
		t.Fatalf("Set changed it: %v, %v", on, err)
	}
	if back, _ := set.Get(); !back.StartWithWindows {
		t.Fatal("not read back")
	}
	if err := set.SetStartWithWindows(false); err != nil || on {
		t.Fatalf("turned off: %v, %v", on, err)
	}
	core.Autostart.Enable = func() error { return errors.New("access denied") }
	if err := set.SetStartWithWindows(true); reason(err) != api.ReasonAutostartFailed {
		t.Fatalf("refused by Windows: %v", err)
	}
}

func TestAnUnknownCloseActionStoresTheDefault(t *testing.T) {
	core, _, _ := newCore(t)
	set := NewSettingsService(core)
	got, err := set.Get()
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct{ asked, kept string }{{api.CloseQuits, api.CloseQuits}, {"vanish", api.CloseToTray}} {
		got.CloseAction = c.asked
		if err := set.Set(got); err != nil {
			t.Fatal(err)
		}
		if back, _ := set.Get(); back.CloseAction != c.kept {
			t.Errorf("asked %q: kept %q", c.asked, back.CloseAction)
		}
	}
}
