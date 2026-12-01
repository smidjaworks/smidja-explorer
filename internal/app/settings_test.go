package app

import (
	"context"
	"path/filepath"
	"slices"
	"testing"

	"reflib/internal/api"
	"reflib/internal/platform"
)

func TestTheThemeIsStoredAndAnUnknownOneFollowsTheSystem(t *testing.T) {
	core, _, _ := newCore(t)
	set := NewSettingsService(core)
	got, err := set.Get()
	if err != nil || got.Theme != "system" {
		t.Fatalf("before any choice: %q, %v", got.Theme, err)
	}
	for _, c := range []struct{ asked, kept string }{{"graphite", "graphite"}, {"paper", "paper"}, {"neon", "system"}} {
		got.Theme = c.asked
		if err := set.Set(got); err != nil {
			t.Fatal(err)
		}
		back, err := set.Get()
		if err != nil || back.Theme != c.kept {
			t.Errorf("asked %q: kept %q, %v", c.asked, back.Theme, err)
		}
	}
}

func TestTheSwitchForHiddenFilesShowsThemAndHidesThemAgain(t *testing.T) {
	ctx := context.Background()
	core, _, root := newCore(t)
	for _, name := range []string{"a.png", "sub"} {
		if err := platform.MarkHidden(filepath.Join(root, name)); err != nil {
			t.Skipf("cannot hide files here: %v", err)
		}
	}
	nav, lib, set := NewNavService(core), NewLibraryService(core), NewSettingsService(core)
	look := func() (dirs, files int) {
		t.Helper()
		loc, err := nav.Open(ctx, root)
		if err != nil {
			t.Fatal(err)
		}
		res, err := lib.Query(ctx, api.Filter{Dirs: []int64{loc.Dir.ID}})
		if err != nil {
			t.Fatal(err)
		}
		return len(loc.Dirs), len(res.IDs)
	}
	if dirs, files := look(); dirs != 0 || files != 2 {
		t.Errorf("switch off: %d folders, %d files; want none and two", dirs, files)
	}
	toggle := func(on bool) {
		t.Helper()
		got, err := set.Get()
		if err != nil {
			t.Fatal(err)
		}
		got.ShowHidden = on
		if err := set.Set(got); err != nil {
			t.Fatal(err)
		}
		if back, _ := set.Get(); back.ShowHidden != on || core.Scan.ShowsHidden() != on {
			t.Errorf("the switch was not kept: %v", back.ShowHidden)
		}
	}
	toggle(true)
	if dirs, files := look(); dirs != 1 || files != 3 {
		t.Errorf("switch on: %d folders, %d files; want one and three", dirs, files)
	}
	toggle(false)
	if dirs, files := look(); dirs != 0 || files != 2 {
		t.Errorf("switch off again: %d folders, %d files", dirs, files)
	}
	if n, _ := lib.MissingCount(); n != 0 {
		t.Errorf("turning the switch off marked %d files missing", n)
	}
}

func TestTheSwitchesOfTheBackgroundWorkAreOnUntilTurnedOffAndReachTheGovernor(t *testing.T) {
	ctx := context.Background()
	core, _, _ := newCore(t)
	core.Governor = NewGovernor(platform.NewFake(), nil, nil)
	set := NewSettingsService(core)
	got, err := set.Get()
	if err != nil || !got.PauseFullScreen || !got.PauseOnBattery || !got.PauseGPU {
		t.Fatalf("before any change: %+v, %v", got, err)
	}
	got.PauseOnBattery = false
	if err := set.Set(got); err != nil {
		t.Fatal(err)
	}
	if p := core.Governor.switches(); p != (Pauses{FullScreen: true, GPU: true}) {
		t.Errorf("the governor has %+v", p)
	}
	back, err := set.Get()
	if err != nil || !back.PauseFullScreen || back.PauseOnBattery {
		t.Errorf("read back: %+v, %v", back, err)
	}
	core.Governor = NewGovernor(platform.NewFake(), nil, nil) // as at the next start
	if err := core.LoadPauses(ctx); err != nil {
		t.Fatal(err)
	}
	if p := core.Governor.switches(); p != (Pauses{FullScreen: true, GPU: true}) {
		t.Errorf("loaded at start: %+v", p)
	}
}

func TestStoredSwitchesThatDoNotParseAreTheDefaults(t *testing.T) {
	ctx := context.Background()
	core, _, _ := newCore(t)
	if err := core.Lib.PutSetting(ctx, keyPauses, "not json"); err != nil {
		t.Fatal(err)
	}
	p, err := storedPauses(ctx, core.Lib)
	if err != nil || p != DefaultPauses {
		t.Errorf("got %+v, %v", p, err)
	}
}

func TestTheDateGroupsAreOnUntilTurnedOffAndKept(t *testing.T) {
	core, _, _ := newCore(t)
	set := NewSettingsService(core)
	got, err := set.Get()
	if err != nil || !got.DateGroups {
		t.Fatalf("before any change: %+v, %v", got, err)
	}
	got.DateGroups = false
	if err := set.Set(got); err != nil {
		t.Fatal(err)
	}
	if back, err := NewSettingsService(core).Get(); err != nil || back.DateGroups {
		t.Errorf("read back: %+v, %v", back, err)
	}
}

func TestSwitchesStoredBeforeTheCardsKeepItOn(t *testing.T) {
	ctx := context.Background()
	core, _, _ := newCore(t)
	must(t, core.Lib.PutSetting(ctx, keyPauses, `{"fullScreen":false,"battery":true}`))
	p, err := storedPauses(ctx, core.Lib)
	if err != nil || p != (Pauses{Battery: true, GPU: true}) {
		t.Errorf("got %+v, %v", p, err)
	}
	got, err := NewSettingsService(core).Get()
	if err != nil || !got.PauseGPU || got.PauseFullScreen {
		t.Errorf("the settings: %+v, %v", got, err)
	}
}

func TestTheHeavyWorksRulesRoundTripAndReachTheGovernor(t *testing.T) {
	core, _, _ := newCore(t)
	core.Governor = NewGovernor(platform.NewFake(), nil, nil)
	set := NewSettingsService(core)
	got, err := set.Get()
	must(t, err)
	if got.BackgroundMode != api.BackgroundAuto || got.BackgroundFrom != 1 || got.BackgroundTo != 7 || got.BackgroundPrograms == nil {
		t.Fatalf("before any change: %+v", got)
	}
	got.BackgroundMode, got.BackgroundFrom, got.BackgroundTo = api.BackgroundScheduled, 22, 6
	got.BackgroundPrograms = []string{" blender.exe ", "Blender", "obs64.exe"}
	got.PauseGPU = false
	must(t, set.Set(got))
	back, err := set.Get()
	must(t, err)
	if back.BackgroundMode != api.BackgroundScheduled || back.BackgroundFrom != 22 || back.BackgroundTo != 6 ||
		!slices.Equal(back.BackgroundPrograms, []string{"blender.exe", "obs64.exe"}) || back.PauseGPU {
		t.Errorf("read back: %+v", back)
	}
	if r := core.Governor.heavyRules(); r.Mode != ModeScheduled || r.Hours != [2]int{22, 6} || len(r.Programs) != 2 {
		t.Errorf("the governor has %+v", r)
	}
	if p := core.Governor.switches(); p.GPU {
		t.Errorf("the card's switch: %+v", p)
	}
	back.BackgroundMode, back.BackgroundFrom = "sometimes", 30
	must(t, set.Set(back))
	if again, _ := set.Get(); again.BackgroundMode != api.BackgroundAuto || again.BackgroundFrom != 1 || again.BackgroundTo != 7 {
		t.Errorf("an unknown mode and an hour outside a day: %+v", again)
	}
}

// Each list keeps its sort and filters under its name; saving one keeps
// the others (board 50).
func TestListsKeepTheirSortAndFilters(t *testing.T) {
	core, _, _ := newCore(t)
	s := NewSettingsService(core)
	must(t, s.SaveList("tags", api.ListViewDTO{Sort: "files", Desc: true, Filters: map[string]string{"files": "none"}}))
	must(t, s.SaveList("pairs", api.ListViewDTO{Sort: "name"}))
	got, err := s.Get()
	must(t, err)
	if v := got.Lists["tags"]; v.Sort != "files" || !v.Desc || v.Filters["files"] != "none" {
		t.Errorf("tags: %+v", v)
	}
	if v := got.Lists["pairs"]; v.Sort != "name" || v.Desc || v.Filters == nil {
		t.Errorf("pairs: %+v", v)
	}
}
