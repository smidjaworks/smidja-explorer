package window

import (
	"testing"

	"reflib/internal/api"
	"reflib/internal/app/apptest"
	"reflib/internal/app/base"
	"reflib/internal/library/memlib"
)

// englishTray is the text the UI sends in English.
var englishTray = api.TrayText{
	Locale: "en", Title: "smidja explorer",
	Open: "Open smidja explorer", ShowFailed: "Show what failed",
	Pause: "Pause background work", Resume: "Resume background work", Quit: "Quit",
	Lines: map[string]map[string]string{
		api.TrayIdle:            {"other": "Up to date"},
		api.TrayThumbnails:      {"one": "Making thumbnails · {count} left", "other": "Making thumbnails · {count} left"},
		api.TrayPaused:          {"other": "Paused by you"},
		api.TrayHeldGame:        {"other": "Paused while a full-screen program is in front"},
		api.TrayFailed:          {"one": "{count} file failed", "other": "{count} files failed"},
		api.TrayStoppedDiskFull: {"other": "Stopped: the data drive is full"},
	},
}

func backlogAt(pending, failed int) api.JobsProgress {
	return api.JobsProgress{Jobs: []api.JobStatus{{Kind: "thumbnail", Pending: pending, Failed: failed}}}
}

func TestTheTrayLineFollowsTheStatusPill(t *testing.T) {
	t.Parallel()
	thumbs := func(pending, failed int) *api.JobStatus {
		return &api.JobStatus{Kind: "thumbnail", Pending: pending, Failed: failed}
	}
	for _, c := range []struct {
		facts trayFacts
		code  string
		count int
		icon  string
	}{
		{trayFacts{}, api.TrayIdle, 0, TrayIconIdle},
		{trayFacts{thumbs: thumbs(0, 0)}, api.TrayIdle, 0, TrayIconIdle},
		{trayFacts{thumbs: thumbs(1204, 0)}, api.TrayThumbnails, 1204, TrayIconWorking},
		{trayFacts{thumbs: thumbs(10, 0), reason: api.ReasonUserPause}, api.TrayPaused, 0, TrayIconPaused},
		{trayFacts{thumbs: thumbs(0, 0), reason: api.ReasonUserPause}, api.TrayPaused, 0, TrayIconPaused},
		{trayFacts{thumbs: thumbs(10, 0), reason: api.ReasonGame}, api.TrayHeldGame, 0, TrayIconPaused},
		{trayFacts{thumbs: thumbs(0, 0), reason: api.ReasonGame}, api.TrayIdle, 0, TrayIconIdle}, // nothing held
		{trayFacts{thumbs: thumbs(10, 0), reason: api.ReasonBattery}, api.TrayHeldBattery, 0, TrayIconPaused},
		{trayFacts{thumbs: thumbs(0, 3)}, api.TrayFailed, 3, TrayIconFailed},
		{trayFacts{thumbs: thumbs(0, 3), seen: 3}, api.TrayFailed, 3, TrayIconIdle}, // the queue was opened
		{trayFacts{thumbs: thumbs(5, 3)}, api.TrayThumbnails, 5, TrayIconWorking},
		{trayFacts{reason: api.ReasonDiskFull}, api.TrayStoppedDiskFull, 0, TrayIconFailed},
		{trayFacts{reason: api.ReasonWriteFailed}, api.TrayStoppedWriteFailed, 0, TrayIconFailed},
		{trayFacts{reason: api.ReasonLibraryDamaged}, api.TrayStoppedDamaged, 0, TrayIconFailed},
		{trayFacts{thumbs: thumbs(5, 0), worker: "failed"}, api.TrayStoppedWorker, 0, TrayIconFailed},
	} {
		code, count := trayLine(c.facts)
		if code != c.code || count != c.count {
			t.Errorf("%+v: %s %d, want %s %d", c.facts, code, count, c.code, c.count)
		}
		if icon := trayIcon(code, count, c.facts.seen); icon != c.icon {
			t.Errorf("%+v: icon %s, want %s", c.facts, icon, c.icon)
		}
	}
}

func TestTheTrayLineTakesThePluralFormAndTheDigitsOfTheLanguage(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		code  string
		count int
		want  string
	}{
		{api.TrayThumbnails, 1204, "Making thumbnails · 1,204 left"},
		{api.TrayFailed, 1, "1 file failed"},
		{api.TrayFailed, 3, "3 files failed"},
		{api.TrayIdle, 0, "Up to date"},
	} {
		if got := lineText(englishTray, c.code, c.count); got != c.want {
			t.Errorf("%s %d: %q, want %q", c.code, c.count, got, c.want)
		}
	}
	// A language with a "few" form, and the digits it groups with.
	czech := api.TrayText{Locale: "cs", Lines: map[string]map[string]string{
		api.TrayFailed: {"one": "{count} soubor", "few": "{count} soubory", "other": "{count} souborů"},
	}}
	for count, want := range map[int]string{1: "1 soubor", 3: "3 soubory", 5: "5 souborů", 2000: "2 000 souborů"} {
		if got := lineText(czech, api.TrayFailed, count); got != want {
			t.Errorf("cs %d: %q, want %q", count, got, want)
		}
	}
	if got := lineText(api.TrayText{Locale: "??"}, api.TrayIdle, 0); got != "" {
		t.Errorf("no text: %q", got)
	}
}

func TestTheTrayFollowsTheEventsAndForgetsFailuresOnceTheQueueIsSeen(t *testing.T) {
	t.Parallel()
	tray := &Tray{}
	changes := 0
	tray.Changed = func() { changes++ }
	if tray.View().Ready {
		t.Fatal("ready before the UI sent its text")
	}
	tray.SetText(englishTray)
	tray.Note(api.EvJobsProgress, backlogAt(1204, 0))
	v := tray.View()
	if !v.Ready || v.Icon != TrayIconWorking || v.Tooltip != "smidja explorer\nMaking thumbnails · 1,204 left" || v.ShowFailed || v.Paused {
		t.Fatalf("working: %+v", v)
	}
	tray.Note(api.EvBackgroundState, api.BackgroundState{Reason: api.ReasonUserPause})
	if v := tray.View(); !v.Paused || v.Line != "Paused by you" || v.Icon != TrayIconPaused {
		t.Fatalf("paused: %+v", v)
	}
	tray.Note(api.EvWorkerState, api.WorkerState{State: "failed"})
	if v := tray.View(); !v.Paused || v.Line != "" || v.Icon != TrayIconFailed || !v.ShowFailed {
		t.Fatalf("paused under a stop, whose line this text lacks: %+v", v)
	}
	tray.Note(api.EvWorkerState, api.WorkerState{State: "ready"})
	tray.Note(api.EvBackgroundState, api.BackgroundState{})
	tray.Note(api.EvJobsProgress, backlogAt(0, 3))
	if v := tray.View(); v.Icon != TrayIconFailed || !v.ShowFailed || v.Line != "3 files failed" {
		t.Fatalf("failed: %+v", v)
	}
	tray.Seen()
	if v := tray.View(); v.Icon != TrayIconIdle || v.Line != "3 files failed" {
		t.Fatalf("after the queue was seen: %+v", v)
	}
	tray.Note(api.EvJobsProgress, backlogAt(0, 0)) // tried again
	tray.Note(api.EvJobsProgress, backlogAt(0, 1)) // a new failure asks again
	if v := tray.View(); v.Icon != TrayIconFailed {
		t.Fatalf("a failure after the retry: %+v", v)
	}
	tray.Note(api.EvFilesChanged, api.FilesChanged{})
	if changes != 10 {
		t.Errorf("changes told: %d, want 10 (other events are not)", changes)
	}
}

func TestTheTrayTextIsKeptForTheNextStart(t *testing.T) {
	t.Parallel()
	ctx := apptest.Ctx
	w := &Window{Base: &base.Base{Lib: memlib.New()}, Tray: &Tray{}}
	if err := w.SetTray(ctx, api.TrayText{Title: "smidja explorer"}); apptest.Reason(err) != api.ReasonTrayText {
		t.Fatalf("no menu: %v", err)
	}
	if err := w.SetTray(ctx, englishTray); err != nil {
		t.Fatal(err)
	}
	next := &Tray{}
	w.Tray = next
	if err := w.LoadTrayText(ctx); err != nil {
		t.Fatal(err)
	}
	if v := next.View(); !v.Ready || v.Line != "Up to date" || v.Text.Quit != "Quit" {
		t.Fatalf("the next start: %+v", v)
	}
}
