package app

import (
	"slices"
	"testing"

	"reflib/internal/api"
	"reflib/internal/library/memlib"
	"reflib/internal/platform"
	"reflib/internal/thumbs"

	c "reflib/internal/contracts"
)

// The owner's pause across a restart (ADR 0021): what the status pill, the
// Queue or the tray paused is paused again at the next start, before any
// job runs; Resume is kept too.

// startedOn is a core with a backlog over lib, as the app has at a start,
// with the stored pauses loaded.
func startedOn(t *testing.T, lib c.Library) *Core {
	t.Helper()
	core := NewCore(lib, platform.NewFake(), platform.NewFake())
	core.Thumbs = NewThumbs(thumbs.NewMemory(), &fakeMaker{}, lib, core.Files)
	core.UseBacklog(NewBacklog(lib, core.Thumbs, func() bool { return true }))
	must(t, core.LoadPauses(tctx))
	return core
}

func TestThePauseOfAllWorkIsKeptAcrossARestart(t *testing.T) {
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
	lib := memlib.New()
	first := startedOn(t, lib)
	must(t, NewJobService(first).Pause(api.JobDescribe))
	again := startedOn(t, lib)
	if got := again.Backlog.PausedKinds(); !slices.Equal(got, []string{api.JobDescribe}) {
		t.Errorf("paused after a restart: %v", got)
	}
	if again.Backlog.HeldFor(api.JobThumbnail)() {
		t.Error("another kind is held")
	}
}

func TestTheTraysPauseIsKept(t *testing.T) {
	lib := memlib.New()
	first := startedOn(t, lib)
	first.Backlog.Pause(true) // the tray's Pause calls the backlog itself
	if again := startedOn(t, lib); !again.Backlog.OwnerPause().All {
		t.Error("the tray's pause is lost at a restart")
	}
}

func TestAPauseOfAnUnknownKindIsNotRestored(t *testing.T) {
	lib := memlib.New()
	must(t, writeSetting(tctx, lib, keyOwnerPause, OwnerPause{Kinds: []string{"gone", api.JobHash}}))
	if got := startedOn(t, lib).Backlog.PausedKinds(); !slices.Equal(got, []string{api.JobHash}) {
		t.Errorf("restored %v", got)
	}
}
