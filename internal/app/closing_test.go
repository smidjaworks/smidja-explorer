package app

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"reflib/internal/api"

	c "reflib/internal/contracts"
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

func TestTheFirstCloseAsksAndKeepRunningWithDontAskHidesFromThenOn(t *testing.T) {
	t.Parallel()
	ctx := tctx
	core := newBareCore(t)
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

func TestQuitInsteadEndsTheAppAndStoresQuitOnlyWithDontAskAgain(t *testing.T) {
	t.Parallel()
	ctx := tctx
	core := newBareCore(t)
	var life lifeLog
	life.use(core)
	asked := requestsTo(core)
	if err := NewAppService("", nil, core).AnswerClose(false, false); err != nil {
		t.Fatal(err)
	}
	if got := life.take(); !slices.Equal(got, []string{"end"}) {
		t.Fatalf("quit instead: %v", got)
	}
	got, err := NewSettingsService(core).get()
	if err != nil || got.CloseAction == api.CloseQuits {
		t.Fatalf("the setting after quit instead, this once: %q, %v", got.CloseAction, err)
	}
	core.WindowClosing(ctx)
	if len(*asked) != 1 {
		t.Fatalf("a close after quit instead, this once, asks again: %v", *asked)
	}
	if err := NewAppService("", nil, core).AnswerClose(false, true); err != nil {
		t.Fatal(err)
	}
	life.take()
	got, err = NewSettingsService(core).get()
	if err != nil || got.CloseAction != api.CloseQuits {
		t.Fatalf("the setting after quit instead with don't ask again: %q, %v", got.CloseAction, err)
	}
	core.WindowClosing(ctx)
	if got := life.take(); !slices.Equal(got, []string{"end"}) {
		t.Fatalf("a close with the setting on Quit: %v", got)
	}
}

func TestACloseWithNoUIListeningHidesTheWindow(t *testing.T) {
	t.Parallel()
	core := newBareCore(t)
	var life lifeLog
	life.use(core)
	core.WindowClosing(tctx)
	if got := life.take(); !slices.Equal(got, []string{"hide"}) {
		t.Fatalf("no UI: %v", got)
	}
}

func TestQuitAsksWhileACopyRunsAndNotOtherwise(t *testing.T) {
	t.Parallel()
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
	if got := r.core.TakeRequests(); !slices.Equal(got, []string{api.AskQuit}) {
		t.Fatalf("the question kept for Boot: %v", got)
	}
	if err := svc.QuitNow(); err != nil {
		t.Fatal(err)
	}
	if got := life.take(); !slices.Equal(got, []string{"end"}) {
		t.Fatalf("quit now: %v", got)
	}
}

func TestQuitAsksWhileAnExportOrAnAdditionFromOneRuns(t *testing.T) {
	t.Parallel()
	core := newBareCore(t)
	var life lifeLog
	life.use(core)
	if core.Exchanging == nil || core.Exchanging() {
		t.Fatal("the window is not handed the exchanges' run, or one runs at the start")
	}
	core.Exchanging = func() bool { return true }
	if err := NewAppService("", nil, core).Quit(); err != nil {
		t.Fatal(err)
	}
	if got := life.take(); !slices.Equal(got, []string{"show"}) {
		t.Fatalf("while an export runs: %v", got)
	}
	if got := core.TakeRequests(); !slices.Equal(got, []string{api.AskQuit}) {
		t.Fatalf("the question kept for Boot: %v", got)
	}
}

func TestEveryWayOutAsksForATextNotSaved(t *testing.T) {
	t.Parallel()
	core := newBareCore(t)
	var life lifeLog
	life.use(core)
	asked := requestsTo(core)
	svc := NewAppService("", nil, core)
	if err := svc.SetUnsaved(true); err != nil {
		t.Fatal(err)
	}
	for _, way := range []struct {
		name string
		take func()
	}{
		{"quit", func() { _ = svc.Quit() }},
		{"quit instead", func() { _ = svc.AnswerClose(false, true) }}, // closing quits from here on
		{"the close", func() { core.WindowClosing(tctx) }},
		{"a restart", func() { core.Leave(core.Lifetime.EndApp) }},
	} {
		way.take()
		if got := life.take(); !slices.Equal(got, []string{"show"}) || !slices.Equal(*asked, []string{api.AskUnsaved}) {
			t.Fatalf("%s: did %v, asked %v", way.name, got, *asked)
		}
		*asked = nil
	}
	if err := svc.LeaveNow(); err != nil {
		t.Fatal(err)
	}
	_ = svc.LeaveNow() // nothing waits any more
	if got := life.take(); !slices.Equal(got, []string{"end"}) {
		t.Fatalf("answered: %v", got)
	}
}

func TestTheLastWayOutGoesOnAndRunningWorkIsAskedAboutAfterTheText(t *testing.T) {
	t.Parallel()
	core := newBareCore(t)
	var life lifeLog
	life.use(core)
	asked := requestsTo(core)
	core.Exchanging = func() bool { return true }
	core.SetUnsaved(true)
	restarted := false
	core.Leave(func() { restarted = true }) // the owner stayed
	core.RequestQuit()
	core.LeaveNow()
	if want := []string{api.AskUnsaved, api.AskUnsaved, api.AskQuit}; restarted || !slices.Equal(*asked, want) {
		t.Fatalf("restarted %v, asked %v", restarted, *asked)
	}
	if got := life.take(); slices.Contains(got, "end") {
		t.Fatalf("ended while an export runs: %v", got)
	}
}

func TestAPageThatIsGoneOrStartsAgainHoldsNoText(t *testing.T) {
	t.Parallel()
	core := newBareCore(t)
	var life lifeLog
	life.use(core)
	core.SetUnsaved(true)
	core.RequestQuit() // no page listens: nothing could answer
	if got := life.take(); !slices.Equal(got, []string{"end"}) {
		t.Fatalf("without a page: %v", got)
	}
	core.Gate = NewGate(func(string, any) {})
	if _, err := NewAppService("t", NewWorkerHost(nil, nil), core).Boot(); err != nil {
		t.Fatal(err)
	}
	if core.Unsaved() {
		t.Fatal("the page started again still holds a text")
	}
}

func TestShowWhatFailedOpensTheWindowOnTheQueueOnceBooted(t *testing.T) {
	t.Parallel()
	core := newBareCore(t)
	var life lifeLog
	life.use(core)
	core.ShowQueue()
	core.ShowQueue() // asked twice before the UI listened: kept once
	if got := life.take(); !slices.Equal(got, []string{"show", "show"}) {
		t.Fatalf("shown: %v", got)
	}
	core.Gate = NewGate(func(string, any) {})
	core.About.System = "linux"
	info, err := NewAppService("t", NewWorkerHost(nil, nil), core).Boot()
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(info.Requests, []string{api.ShowQueue}) {
		t.Fatalf("Boot: %v", info.Requests)
	}
	if info.PathSep != string(filepath.Separator) || info.NamesFoldCase != c.NamesFoldCase() {
		t.Fatalf("Boot's path rule: %q, fold %v", info.PathSep, info.NamesFoldCase)
	}
	if info.System != "linux" {
		t.Fatalf("Boot's system: %q", info.System)
	}
	if got := core.TakeRequests(); len(got) != 0 {
		t.Fatalf("handed over twice: %v", got)
	}
}

func TestStartWithWindowsIsReadFromWindowsAndChangedByItsOwnCall(t *testing.T) {
	t.Parallel()
	core := newBareCore(t)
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
	got, err := set.get()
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
	if back, _ := set.get(); !back.StartWithWindows {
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
	t.Parallel()
	core := newBareCore(t)
	set := NewSettingsService(core)
	got, err := set.get()
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct{ asked, kept string }{{api.CloseQuits, api.CloseQuits}, {"vanish", api.CloseToTray}} {
		got.CloseAction = c.asked
		if err := set.Set(got); err != nil {
			t.Fatal(err)
		}
		if back, _ := set.get(); back.CloseAction != c.kept {
			t.Errorf("asked %q: kept %q", c.asked, back.CloseAction)
		}
	}
}
