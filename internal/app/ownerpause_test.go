package app

import (
	"slices"
	"testing"

	"reflib/internal/api"
	"reflib/internal/app/feature/thumbwork"
	"reflib/internal/library/memlib"
	"reflib/internal/platform/platformtest"

	c "reflib/internal/contracts"
)

// The owner's pause across a restart (ADR 0021): what the status pill, the
// Queue or the tray paused is paused again at the next start, before any
// job runs; Resume is kept too.

// startedOn is a core with a backlog and a governor over lib, as the app
// has at a start, with the stored pauses loaded.
func startedOn(t *testing.T, lib c.Library) *Core {
	t.Helper()
	core := NewCore(lib, platformtest.NewFake(), platformtest.NewFake(), aRun())
	memThumbs(core, &fakeMaker{})
	core.Governor = NewGovernor(platformtest.NewFake(), nil, nil)
	backlog := thumbwork.NewBacklog(lib, core.Thumbs, func() bool { return true }, aRun())
	backlog.Heavy = core.Governor.Fill
	core.UseBacklog(backlog)
	must(t, core.LoadPauses(tctx))
	return core
}

func TestThePauseOfAllWorkIsKeptAcrossARestart(t *testing.T) {
	t.Parallel()
	lib := memlib.New()
	first := startedOn(t, lib)
	must(t, NewJobService(first).Pause(""))
	again := startedOn(t, lib)
	if !again.Backlog.HeldFor(api.JobDescribe)() {
		t.Fatal("after a restart the description model may run while paused")
	}
	if st := again.Background(); st.Reason != api.ReasonUserPause {
		t.Errorf("the background state after a restart: %+v", st)
	}
	must(t, NewJobService(again).Resume(""))
	if third := startedOn(t, lib); third.Backlog.HeldFor(api.JobDescribe)() {
		t.Error("resumed, the work is still paused after a restart")
	}
}

func TestAKindsPauseIsKeptAcrossARestart(t *testing.T) {
	t.Parallel()
	lib := memlib.New()
	first := startedOn(t, lib)
	must(t, NewJobService(first).Pause(api.JobHash))
	again := startedOn(t, lib)
	if got := again.Backlog.PausedKinds(); !slices.Equal(got, []string{api.JobHash}) {
		t.Errorf("paused after a restart: %v", got)
	}
	if again.Backlog.HeldFor(api.JobThumbnail)() {
		t.Error("another kind is held")
	}
}

// The models' one pause is the mode "Only when I say" (board 135): the
// Queue's Pause the models stores it, the background state shows the
// models paused, and Resume puts back the mode before.
func TestPausingTheModelsIsOnlyWhenISay(t *testing.T) {
	t.Parallel()
	lib := memlib.New()
	core := startedOn(t, lib)
	must(t, core.PutBackgroundRules(tctx, BackgroundRules{Mode: ModeScheduled, Hours: [2]int{1, 7}}))
	jobs := NewJobService(core)
	must(t, jobs.Pause(api.JobDescribe))
	r, err := storedBackgroundRules(tctx, lib)
	must(t, err)
	if r.Mode != ModeManual || r.Before != ModeScheduled {
		t.Fatalf("paused: %+v, want Only when I say after set hours", r)
	}
	if got := core.Background().PausedKinds; !slices.Equal(got, []string{api.JobDescribe}) {
		t.Errorf("the background state shows %v paused, want the models", got)
	}
	if got := core.Backlog.PausedKinds(); len(got) != 0 {
		t.Errorf("the backlog keeps a pause of its own: %v", got)
	}
	must(t, jobs.Resume(api.JobDescribe))
	if r, _ = storedBackgroundRules(tctx, lib); r.Mode != ModeScheduled || r.Before != "" {
		t.Errorf("resumed: %+v, want set hours back", r)
	}
	if got := core.Background().PausedKinds; len(got) != 0 {
		t.Errorf("resumed, still paused: %v", got)
	}
}

func TestOnlyWhenISayInSettingsIsTheModelsPause(t *testing.T) {
	t.Parallel()
	lib := memlib.New()
	core := startedOn(t, lib)
	must(t, core.PutBackgroundRules(tctx, BackgroundRules{Mode: ModeManual}))
	if got := core.Background().PausedKinds; !slices.Equal(got, []string{api.JobDescribe}) {
		t.Errorf("Only when I say shows %v paused, want the models", got)
	}
	must(t, NewJobService(core).Resume(api.JobDescribe))
	if r, _ := storedBackgroundRules(tctx, lib); r.Mode != ModeAuto {
		t.Errorf("resumed: %+v, want Automatic", r)
	}
}

// A change of another setting leaves the models paused, or resumed: the
// window's copy of the mode may be from before the pause.
func TestAChangeOfASettingLeavesTheModelsPause(t *testing.T) {
	t.Parallel()
	core := startedOn(t, memlib.New())
	set, jobs := NewSettingsService(core), NewJobService(core)
	must(t, core.PutBackgroundRules(tctx, BackgroundRules{Mode: ModeScheduled, Hours: [2]int{1, 7}}))
	must(t, jobs.Pause(api.JobDescribe))
	if got := core.Background().Mode; got != api.BackgroundManual {
		t.Errorf("paused, the background state says %q", got)
	}
	must(t, set.Change(map[string]any{"theme": "graphite"}))
	must(t, set.Change(map[string]any{"backgroundPrograms": []string{"obs64"}})) // of the same part
	if got, _ := set.get(); got.BackgroundMode != api.BackgroundManual {
		t.Fatalf("after two changes the mode is %q, want the pause", got.BackgroundMode)
	}
	must(t, jobs.Resume(api.JobDescribe))
	must(t, set.Change(map[string]any{"theme": "paper"}))
	if got, _ := set.get(); got.BackgroundMode != api.BackgroundScheduled || core.Background().Mode != api.BackgroundScheduled {
		t.Errorf("resumed, the mode is %q, want set hours back", got.BackgroundMode)
	}
}

func TestAModelsPauseKeptByAnEarlierVersionBecomesTheMode(t *testing.T) {
	t.Parallel()
	lib := memlib.New()
	must(t, writeSetting(tctx, lib, "background.ownerPause", thumbwork.OwnerPause{Kinds: []string{api.JobDescribe, api.JobHash}}))
	core := startedOn(t, lib)
	if r, _ := storedBackgroundRules(tctx, lib); r.Mode != ModeManual || r.Before != ModeAuto {
		t.Errorf("rules after the start: %+v, want Only when I say after Automatic", r)
	}
	if got := core.Backlog.PausedKinds(); !slices.Equal(got, []string{api.JobHash}) {
		t.Errorf("the backlog's pauses: %v, want the hashes' alone", got)
	}
	must(t, NewJobService(core).Resume(api.JobDescribe))
	if again := startedOn(t, lib); slices.Contains(again.Background().PausedKinds, api.JobDescribe) {
		t.Error("resumed, the models are paused again at the next start")
	}
}

func TestTheTraysPauseIsKept(t *testing.T) {
	t.Parallel()
	lib := memlib.New()
	first := startedOn(t, lib)
	first.Backlog.Pause(true) // the tray's Pause calls the backlog itself
	if again := startedOn(t, lib); !again.Backlog.OwnerPause().All {
		t.Error("the tray's pause is lost at a restart")
	}
}

func TestAPauseOfAnUnknownKindIsNotRestored(t *testing.T) {
	t.Parallel()
	lib := memlib.New()
	must(t, writeSetting(tctx, lib, "background.ownerPause", thumbwork.OwnerPause{Kinds: []string{"gone", api.JobHash}}))
	if got := startedOn(t, lib).Backlog.PausedKinds(); !slices.Equal(got, []string{api.JobHash}) {
		t.Errorf("restored %v", got)
	}
}
