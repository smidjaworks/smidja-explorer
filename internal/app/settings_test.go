package app

import (
	"context"
	"encoding/json"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"reflib/internal/api"
	"reflib/internal/app/feature/browse"
	"reflib/internal/platform"
	"reflib/internal/platform/platformtest"
	"reflib/internal/testkit"
)

func TestTheThemeIsStoredAndAnUnknownOneFollowsTheSystem(t *testing.T) {
	t.Parallel()
	core := newBareCore(t)
	set := NewSettingsService(core)
	got, err := set.get()
	if err != nil || got.Theme != "system" {
		t.Fatalf("before any choice: %q, %v", got.Theme, err)
	}
	for _, c := range []struct{ asked, kept string }{{"graphite", "graphite"}, {"paper", "paper"}, {"neon", "system"}} {
		got.Theme = c.asked
		if err := set.Set(got); err != nil {
			t.Fatal(err)
		}
		back, err := set.get()
		if err != nil || back.Theme != c.kept {
			t.Errorf("asked %q: kept %q, %v", c.asked, back.Theme, err)
		}
	}
}

func TestTheSwitchForHiddenFilesShowsThemAndHidesThemAgain(t *testing.T) {
	testkit.Windows(t)
	t.Parallel()
	ctx := tctx
	core, _, root := newCore(t)
	for _, name := range []string{"a.png", "sub"} {
		if err := platform.MarkHidden(filepath.Join(root, name)); err != nil {
			t.Skipf("cannot hide files here: %v", err)
		}
	}
	nav, lib, set := browse.NewNavService(core.Browser), NewLibraryService(core), NewSettingsService(core)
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
		got, err := set.get()
		if err != nil {
			t.Fatal(err)
		}
		got.ShowHidden = on
		if err := set.Set(got); err != nil {
			t.Fatal(err)
		}
		if back, _ := set.get(); back.ShowHidden != on || core.Scan.ShowsHidden() != on {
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
	t.Parallel()
	ctx := tctx
	core := newBareCore(t)
	core.Governor = NewGovernor(platformtest.NewFake(), nil, nil)
	set := NewSettingsService(core)
	got, err := set.get()
	if err != nil || !got.PauseFullScreen || !got.PauseOnBattery || !got.PauseGPU {
		t.Fatalf("before any change: %+v, %v", got, err)
	}
	got.PauseOnBattery = false
	if err := set.Set(got); err != nil {
		t.Fatal(err)
	}
	if p := core.Governor.Switches(); p != (Pauses{FullScreen: true, GPU: true}) {
		t.Errorf("the governor has %+v", p)
	}
	back, err := set.get()
	if err != nil || !back.PauseFullScreen || back.PauseOnBattery {
		t.Errorf("read back: %+v, %v", back, err)
	}
	core.Governor = NewGovernor(platformtest.NewFake(), nil, nil) // as at the next start
	if err := core.LoadPauses(ctx); err != nil {
		t.Fatal(err)
	}
	if p := core.Governor.Switches(); p != (Pauses{FullScreen: true, GPU: true}) {
		t.Errorf("loaded at start: %+v", p)
	}
}

func TestStoredSwitchesThatDoNotParseAreTheDefaults(t *testing.T) {
	t.Parallel()
	ctx := tctx
	core := newBareCore(t)
	if err := core.Lib.PutSetting(ctx, keyPauses, "not json"); err != nil {
		t.Fatal(err)
	}
	p, err := storedPauses(ctx, core.Lib)
	if err != nil || p != DefaultPauses {
		t.Errorf("got %+v, %v", p, err)
	}
}

// A switch that is on until the owner turns it off keeps its off.
func TestSwitchesOnUntilTurnedOffAreKept(t *testing.T) {
	t.Parallel()
	for name, on := range map[string]func(s *api.Settings) *bool{
		"animations play":  func(s *api.Settings) *bool { return &s.PlayAnimations },
		"videos play":      func(s *api.Settings) *bool { return &s.PlayVideos },
		"date groups show": func(s *api.Settings) *bool { return &s.DateGroups },
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			core := newBareCore(t)
			set := NewSettingsService(core)
			got, err := set.get()
			if err != nil || !*on(&got) {
				t.Fatalf("before any change: %+v, %v", got, err)
			}
			*on(&got) = false
			if err := set.Set(got); err != nil {
				t.Fatal(err)
			}
			if back, err := NewSettingsService(core).get(); err != nil || *on(&back) {
				t.Errorf("read back: %+v, %v", back, err)
			}
		})
	}
}

// The level of the videos' sound is full until it is moved, silence is kept
// as any other, and one out of range is brought in.
func TestTheVolumeOfVideos(t *testing.T) {
	t.Parallel()
	set := NewSettingsService(newBareCore(t))
	got, err := set.get()
	if err != nil || got.VideoVolume != 100 {
		t.Fatalf("before any change: %d, %v", got.VideoVolume, err)
	}
	for asked, want := range map[int]int{0: 0, 40: 40, 400: 100, -3: 0} {
		got.VideoVolume = asked
		if err := set.Set(got); err != nil {
			t.Fatal(err)
		}
		if back, _ := set.get(); back.VideoVolume != want {
			t.Errorf("%d: read back %d, want %d", asked, back.VideoVolume, want)
		}
	}
}

func TestSwitchesStoredBeforeTheCardsKeepItOn(t *testing.T) {
	t.Parallel()
	ctx := tctx
	core := newBareCore(t)
	must(t, core.Lib.PutSetting(ctx, keyPauses, `{"fullScreen":false,"battery":true}`))
	p, err := storedPauses(ctx, core.Lib)
	if err != nil || p != (Pauses{Battery: true, GPU: true}) {
		t.Errorf("got %+v, %v", p, err)
	}
	got, err := NewSettingsService(core).get()
	if err != nil || !got.PauseGPU || got.PauseFullScreen {
		t.Errorf("the settings: %+v, %v", got, err)
	}
}

func TestTheHeavyWorksRulesRoundTripAndReachTheGovernor(t *testing.T) {
	testkit.Windows(t)
	t.Parallel()
	core := newBareCore(t)
	core.Governor = NewGovernor(platformtest.NewFake(), nil, nil)
	set := NewSettingsService(core)
	got, err := set.get()
	must(t, err)
	if got.BackgroundMode != api.BackgroundAuto || got.BackgroundFrom != 1 || got.BackgroundTo != 7 || got.BackgroundPrograms == nil {
		t.Fatalf("before any change: %+v", got)
	}
	got.BackgroundMode, got.BackgroundFrom, got.BackgroundTo = api.BackgroundScheduled, 22, 6
	got.BackgroundPrograms = []string{" blender.exe ", "Blender", "obs64.exe"}
	got.PauseGPU = false
	must(t, set.Set(got))
	back, err := set.get()
	must(t, err)
	if back.BackgroundMode != api.BackgroundScheduled || back.BackgroundFrom != 22 || back.BackgroundTo != 6 ||
		!slices.Equal(back.BackgroundPrograms, []string{"blender.exe", "obs64.exe"}) || back.PauseGPU {
		t.Errorf("read back: %+v", back)
	}
	if r := core.Governor.Rules(); r.Mode != ModeScheduled || r.Hours != [2]int{22, 6} || len(r.Programs) != 2 {
		t.Errorf("the governor has %+v", r)
	}
	if p := core.Governor.Switches(); p.GPU {
		t.Errorf("the card's switch: %+v", p)
	}
	back.BackgroundMode, back.BackgroundFrom = "sometimes", 30
	must(t, set.Set(back))
	if again, _ := set.get(); again.BackgroundMode != api.BackgroundAuto || again.BackgroundFrom != 1 || again.BackgroundTo != 7 {
		t.Errorf("an unknown mode and an hour outside a day: %+v", again)
	}
}

// Each list keeps its sort and filters under its name; saving one keeps
// the others (board 50).
func TestListsKeepTheirSortAndFilters(t *testing.T) {
	t.Parallel()
	core := newBareCore(t)
	s := NewSettingsService(core)
	must(t, s.SaveList("tags", api.ListView{Sort: "files", Desc: true, Filters: map[string]string{"files": "none"}}))
	must(t, s.SaveList("pairs", api.ListView{Sort: "name"}))
	got, err := s.get()
	must(t, err)
	if v := got.Lists["tags"]; v.Sort != "files" || !v.Desc || v.Filters["files"] != "none" {
		t.Errorf("tags: %+v", v)
	}
	if v := got.Lists["pairs"]; v.Sort != "name" || v.Desc || v.Filters == nil {
		t.Errorf("pairs: %+v", v)
	}
}

// A list saved while the saved lists cannot be read is refused: writing
// the one list then would drop all the others.
func TestAListIsNotSavedOverListsThatCannotBeRead(t *testing.T) {
	t.Parallel()
	core := newBareCore(t)
	lib, s := core.Lib, NewSettingsService(core)
	must(t, s.SaveList("tags", api.ListView{Sort: "files"}))
	core.Lib = newBrokenLib(lib, "Setting")
	if err := s.SaveList("pairs", api.ListView{Sort: "name"}); err == nil {
		t.Fatal("a list was saved over lists that could not be read")
	}
	core.Lib = lib
	if got, err := s.get(); err != nil || got.Lists["tags"].Sort != "files" {
		t.Errorf("the other list after the refusal: %+v, %v", got.Lists, err)
	}
}

// Which tags show where (ADR 0054): as before until changed, checked in
// Go, the pins kept apart from Set.
func TestWhichTagsShowWhereIsKeptAndChecked(t *testing.T) {
	t.Parallel()
	core, _, root := newCore(t)
	o := openRoot(t, core, root)
	set, tags := NewSettingsService(core), NewTagService(core)
	got, err := set.get()
	if err != nil {
		t.Fatal(err)
	}
	before := api.TagShow{Sidebar: "all", Tiles: "none", Viewer: "suggested"}
	metaBefore := api.TagShow{Sidebar: "off", Tiles: "none", Viewer: "suggested"}
	if len(got.TagDisplay) != 8 || got.TagDisplay["artist"] != before || got.TagDisplay["meta"] != metaBefore ||
		len(got.SidebarTags) != 0 || len(got.SidebarTagsOut) != 0 || got.SidebarTagsFill != api.FillTop {
		t.Fatalf("defaults: %+v, %v, %v, %q", got.TagDisplay, got.SidebarTags, got.SidebarTagsOut, got.SidebarTagsFill)
	}
	got.TagDisplay = map[string]api.TagShow{
		"artist":  {Sidebar: "off", Tiles: "confirmed", Viewer: "confirmed"},
		"general": {Sidebar: "all", Tiles: "none", Viewer: "confirmed"},
	}
	got.SidebarTagsFill = api.FillNone
	must(t, set.Set(got))
	back, _ := set.get()
	if back.TagDisplay["artist"] != got.TagDisplay["artist"] || back.TagDisplay["general"] != got.TagDisplay["general"] ||
		back.TagDisplay["meta"] != metaBefore || back.SidebarTagsFill != api.FillNone {
		t.Errorf("kept %+v, %q", back.TagDisplay, back.SidebarTagsFill)
	}
	back.TagDisplay = nil // left as it is
	must(t, set.Set(back))
	if again, _ := set.get(); again.TagDisplay["artist"].Tiles != "confirmed" {
		t.Errorf("nil changed it: %+v", again.TagDisplay)
	}
	for _, bad := range []struct {
		kind   string
		show   api.TagShow
		reason string
	}{
		{"colour", before, api.ReasonTagKindUnknown},
		{"artist", api.TagShow{Sidebar: "all", Tiles: "all", Viewer: "confirmed"}, api.ReasonTagDisplaySetting},
		{"artist", api.TagShow{Sidebar: "all", Tiles: "none", Viewer: "none"}, api.ReasonTagDisplaySetting},
		{"artist", api.TagShow{Sidebar: "", Tiles: "none", Viewer: "confirmed"}, api.ReasonTagDisplaySetting},
		{"artist", api.TagShow{Sidebar: "hidden", Tiles: "none", Viewer: "confirmed"}, api.ReasonTagDisplaySetting},
		{"artist", api.TagShow{Sidebar: "pinned", Tiles: "none", Viewer: "confirmed"}, api.ReasonTagDisplaySetting},
	} {
		back.TagDisplay = map[string]api.TagShow{bad.kind: bad.show}
		back.Theme = "graphite"
		if r := refusal(set.Set(back)); r != bad.reason {
			t.Errorf("%s %+v: %s, want %s", bad.kind, bad.show, r, bad.reason)
		}
		if again, _ := set.get(); again.Theme == "graphite" {
			t.Error("a refused call stored the theme")
		}
	}

	red, _ := tags.AddNew([]int64{o.rows[0].ID}, "red")
	blue, _ := tags.AddNew([]int64{o.rows[0].ID}, "blue")
	if r := refusal(set.SaveSidebarTags([]int64{red.ID, 999})); r != api.ReasonTagUnknown {
		t.Errorf("an unknown pinned tag: %s", r)
	}
	must(t, set.SaveSidebarTags([]int64{blue.ID, red.ID, blue.ID}))
	must(t, tags.Delete(red.ID))
	back, _ = set.get()
	if !slices.Equal(back.SidebarTags, []int64{blue.ID}) {
		t.Errorf("pins %v", back.SidebarTags)
	}
	must(t, set.SaveSidebarTagsOut([]int64{blue.ID}))
	back, _ = set.get()
	back.SidebarTagsFill = "some"
	must(t, set.Set(back))
	again, _ := set.get()
	if !slices.Equal(again.SidebarTags, []int64{blue.ID}) || !slices.Equal(again.SidebarTagsOut, []int64{blue.ID}) {
		t.Errorf("Set changed the chosen tags or those left out: %v, %v", again.SidebarTags, again.SidebarTagsOut)
	}
	if again.SidebarTagsFill != api.FillTop {
		t.Errorf("a fill not offered: %q, want the default", again.SidebarTagsFill)
	}
	if r := refusal(set.SaveSidebarTagsOut([]int64{999})); r != api.ReasonTagUnknown {
		t.Errorf("an unknown tag left out: %s", r)
	}
}

// The sidebar's choice was a switch, then three values (ADR 0054): a
// stored on reads as all, an off and pinned only as off; a value no
// setting offers reads as the default.
func TestStoredSidebarSwitchReadsAsAChoice(t *testing.T) {
	t.Parallel()
	core := newBareCore(t)
	stored := `{"artist":{"sidebar":true,"tiles":"confirmed","viewer":"confirmed"},` +
		`"general":{"sidebar":false,"tiles":"none","viewer":"confirmed"},` +
		`"meta":{"sidebar":"all","tiles":"none","viewer":"suggested"},` +
		`"person":{"sidebar":"pinned","tiles":"none","viewer":"suggested"},` +
		`"series":{"sidebar":"some","tiles":"none","viewer":"confirmed"},` +
		`"subject":{"sidebar":3,"tiles":"none","viewer":"confirmed"}}`
	must(t, core.Lib.PutSetting(context.Background(), keyTagDisplay, stored))
	got, err := NewSettingsService(core).get()
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]api.TagShow{
		"artist":  {Sidebar: "all", Tiles: "confirmed", Viewer: "confirmed"},
		"general": {Sidebar: "off", Tiles: "none", Viewer: "confirmed"},
		"meta":    {Sidebar: "all", Tiles: "none", Viewer: "suggested"},
		"person":  {Sidebar: "off", Tiles: "none", Viewer: "suggested"},
		"series":  defaultTagShow,
		"subject": defaultTagShow,
	}
	for kind, show := range want {
		if got.TagDisplay[kind] != show {
			t.Errorf("%s: %+v, want %+v", kind, got.TagDisplay[kind], show)
		}
	}
}

// get reads the settings as AppService.Boot hands them to the UI.
func (s *SettingsService) get() (api.Settings, error) {
	return s.core.settings(context.Background())
}

// Set changes every setting to what next holds: what a test that read the
// settings and changed some of them stores.
func (s *SettingsService) Set(next api.Settings) error {
	text, err := json.Marshal(next)
	if err != nil {
		return err
	}
	var change map[string]any
	if err := json.Unmarshal(text, &change); err != nil {
		return err
	}
	return s.Change(change)
}

// A change stores what it carries and nothing else: what the app or another
// change stored since the window read the settings stays.
func TestAChangeLeavesTheOtherSettings(t *testing.T) {
	t.Parallel()
	core := newBareCore(t)
	set := NewSettingsService(core)
	must(t, set.Change(map[string]any{"backgroundFrom": 22, "backgroundPrograms": []string{"obs64"}, "groupSubtitles": false}))
	must(t, set.Change(map[string]any{"theme": "graphite", "backgroundTo": 6, "groupRaws": true}))
	got, err := set.get()
	must(t, err)
	if got.Theme != "graphite" || got.BackgroundFrom != 22 || got.BackgroundTo != 6 ||
		!slices.Equal(got.BackgroundPrograms, []string{"obs64"}) || got.GroupSubtitles || !got.GroupRaws || !got.PlayVideos {
		t.Errorf("after two changes: %+v", got)
	}
	if err := set.Change(map[string]any{"theme": 3, "dateGroups": false}); err == nil {
		t.Error("a theme that is a number was taken")
	}
	if got, _ = set.get(); !got.DateGroups {
		t.Error("a refused change stored a part of it")
	}
}

// Every field of the settings is stored by Change or has a call of its own:
// one that is shown and never saved is in neither.
func TestEverySettingShownIsSaved(t *testing.T) {
	t.Parallel()
	saved := strings.Fields(`tabs panel folded sidebarOrder sidebarHidden notInLibraryHidden lists sidebarTags sidebarTagsOut
		tileSize gridSpacing descriptionsView recentColours itemOrders
		libraryDirs excludedDirs excludePatterns startWithWindows
		dataDir remoteOn`) // the last two are read only
	for _, p := range settingsParts() {
		saved = append(saved, p.fields...)
	}
	shown := []string{}
	for f := range reflect.TypeFor[api.Settings]().Fields() {
		shown = append(shown, f.Tag.Get("json"))
	}
	slices.Sort(saved)
	slices.Sort(shown)
	if !slices.Equal(saved, shown) {
		t.Errorf("saved %v\nshown %v", saved, shown)
	}
}
