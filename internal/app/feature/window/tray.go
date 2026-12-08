package window

import (
	"context"
	"strings"
	"sync"

	"golang.org/x/text/feature/plural"
	"golang.org/x/text/language"
	"golang.org/x/text/message"

	"reflib/internal/api"
	"reflib/internal/app/apierr"
	"reflib/internal/app/setting"
	"reflib/internal/worker"

	c "reflib/internal/contracts"
)

// The icons of the tray (TrayView.Icon), one per state of board 33.
const (
	TrayIconIdle    = "idle"
	TrayIconWorking = "working"
	TrayIconPaused  = "paused"
	TrayIconFailed  = "failed" // needs attention
)

// TrayView is what the tray shows: its icon, its tooltip and its menu.
type TrayView struct {
	Ready      bool   // the UI has sent the text; until then the tray is not shown
	Icon       string // a TrayIcon constant
	Tooltip    string // the app's name, then the state line
	Line       string // the state line: the menu's disabled second item
	ShowFailed bool   // "Show what failed" is in the menu
	Paused     bool   // paused by the owner, even under a stop: the menu offers Resume, not Pause
	Assistants string // the assistants' line while they are on; "" while off
	Text       api.TrayText
}

// trayFacts is what the state line is made from: the background work as
// the status pill sees it (frontend/src/jobs.ts).
type trayFacts struct {
	thumbs *api.JobStatus // nil until the backlog has reported
	reason string         // why the background work is held (BackgroundState.Reason)
	worker string         // the worker's state
	seen   int            // the failed files counted when the queue was last opened
	// assistants is on while access is not off; client the program
	// connected, "" for none (board 106).
	assistants bool
	client     string
}

// trayLine is the state line's code, and its count, from the facts: the
// same order as the status pill. A stop comes first, then the owner's
// pause; the app's own hold shows only while there is work it holds.
func trayLine(f trayFacts) (string, int) {
	switch {
	case f.reason == api.ReasonLibraryDamaged:
		return api.TrayStoppedDamaged, 0
	case f.reason == api.ReasonDiskFull:
		return api.TrayStoppedDiskFull, 0
	case f.reason == api.ReasonWriteFailed:
		return api.TrayStoppedWriteFailed, 0
	case f.worker == worker.StateFailed:
		return api.TrayStoppedWorker, 0
	case f.reason == api.ReasonUserPause:
		return api.TrayPaused, 0
	case f.thumbs == nil:
		return api.TrayIdle, 0
	}
	left := f.thumbs.Pending + f.thumbs.Running
	switch {
	case left == 0 && f.thumbs.Failed > 0:
		return api.TrayFailed, f.thumbs.Failed
	case left == 0:
		return api.TrayIdle, 0
	case f.reason == api.ReasonGame:
		return api.TrayHeldGame, 0
	case f.reason == api.ReasonBattery:
		return api.TrayHeldBattery, 0
	}
	return api.TrayThumbnails, left
}

// trayIcon is the icon for a state line. Failed files ask for attention
// only until the queue is opened; a stop asks for it while it lasts.
func trayIcon(code string, count, seen int) string {
	switch code {
	case api.TrayThumbnails:
		return TrayIconWorking
	case api.TrayPaused, api.TrayHeldGame, api.TrayHeldBattery:
		return TrayIconPaused
	case api.TrayFailed:
		if count > seen {
			return TrayIconFailed
		}
		return TrayIconIdle
	case api.TrayStoppedDiskFull, api.TrayStoppedWriteFailed, api.TrayStoppedWorker, api.TrayStoppedDamaged:
		return TrayIconFailed
	}
	return TrayIconIdle
}

// formNames are the names the UI's catalogue gives the plural forms.
var formNames = map[plural.Form]string{
	plural.Other: "other", plural.Zero: "zero", plural.One: "one",
	plural.Two: "two", plural.Few: "few", plural.Many: "many",
}

// lineText is the state line in the UI's words: the plural form of the
// count in the language of the text, with the count in its digits.
func lineText(text api.TrayText, code string, count int) string {
	forms := text.Lines[code]
	tag, err := language.Parse(text.Locale)
	if err != nil {
		tag = language.English
	}
	form := formNames[plural.Cardinal.MatchPlural(tag, count, 0, 0, 0, 0)]
	sentence, ok := forms[form]
	if !ok {
		sentence = forms["other"]
	}
	digits := message.NewPrinter(tag).Sprint(count)
	return strings.ReplaceAll(sentence, "{count}", digits)
}

// Tray keeps what the tray icon shows: the text the UI sent and the state
// of the background work, which it reads from the events the core sends.
// Safe for concurrent use.
type Tray struct {
	// Changed is called after anything the tray shows may have changed,
	// outside the lock. The shell sets it before the events flow.
	Changed func()

	mu    sync.Mutex
	text  api.TrayText
	facts trayFacts
}

// Note takes the events that change the state line; others are ignored.
func (t *Tray) Note(name string, data any) {
	switch name {
	case api.EvJobsProgress, api.EvBackgroundState, api.EvWorkerState:
	default:
		return
	}
	t.change(func(f *trayFacts) { noteFact(f, data) })
}

// noteFact puts one event's state in the facts.
func noteFact(f *trayFacts, data any) {
	switch d := data.(type) {
	case api.JobsProgress:
		f.thumbs = thumbnailsOf(d.Jobs)
	case api.BackgroundState:
		f.reason = d.Reason
	case api.WorkerState:
		f.worker = d.State
	}
	if f.thumbs != nil && f.thumbs.Failed < f.seen {
		f.seen = f.thumbs.Failed // failed ones tried again: a new failure asks again
	}
}

// thumbnailsOf is the thumbnail backlog among the jobs, or nil.
func thumbnailsOf(jobs []api.JobStatus) *api.JobStatus {
	for _, j := range jobs {
		if j.Kind == string(c.JobThumbnail) {
			return &j
		}
	}
	return nil
}

// Start takes the state the core has before any event: the jobs, the
// background work and the worker's state.
func (t *Tray) Start(jobs []api.JobStatus, bg api.BackgroundState, workerState string) {
	t.change(func(f *trayFacts) {
		f.thumbs = thumbnailsOf(jobs)
		f.reason = bg.Reason
		f.worker = workerState
	})
}

// SetText takes the text the UI sent.
func (t *Tray) SetText(text api.TrayText) {
	t.mu.Lock()
	t.text = text
	t.mu.Unlock()
	t.changed()
}

// Seen says the queue was opened: the files failed so far no longer ask
// for attention.
func (t *Tray) Seen() {
	t.change(func(f *trayFacts) {
		if f.thumbs != nil {
			f.seen = f.thumbs.Failed
		}
	})
}

func (t *Tray) change(fn func(f *trayFacts)) {
	t.mu.Lock()
	fn(&t.facts)
	t.mu.Unlock()
	t.changed()
}

func (t *Tray) changed() {
	if t.Changed != nil {
		t.Changed()
	}
}

// View is what the tray shows now.
func (t *Tray) View() TrayView {
	t.mu.Lock()
	text, f := t.text, t.facts
	t.mu.Unlock()
	code, count := trayLine(f)
	line := lineText(text, code, count)
	return TrayView{
		Ready:      text.Open != "",
		Icon:       trayIcon(code, count, f.seen),
		Tooltip:    strings.TrimSpace(text.Title + "\n" + line),
		Line:       line,
		ShowFailed: strings.HasPrefix(code, "stopped.") || code == api.TrayFailed,
		Paused:     f.reason == api.ReasonUserPause,
		Assistants: assistantsLine(text, f),
		Text:       text,
	}
}

// Assistants takes whether assistants are on and the program connected.
func (t *Tray) Assistants(on bool, client string) {
	t.change(func(f *trayFacts) { f.assistants, f.client = on, client })
}

// assistantsLine is the menu's assistants line: who is connected, or that
// they are on; "" while off.
func assistantsLine(text api.TrayText, f trayFacts) string {
	switch {
	case !f.assistants:
		return ""
	case f.client != "":
		return strings.ReplaceAll(text.AssistantsConnected, "{client}", f.client)
	}
	return text.AssistantsOn
}

// keyTrayText keeps the last text the UI sent, so a start in the tray
// has its menu before any window is built.
const keyTrayText = "trayText"

// LoadTrayText hands the tray the text stored at the last Boot.
func (k *Window) LoadTrayText(ctx context.Context) error {
	text, err := setting.Read[api.TrayText](ctx, k.Lib, keyTrayText)
	if err == nil && k.Tray != nil && text.Open != "" {
		k.Tray.SetText(text)
	}
	return err
}

// SetTray takes the text the UI sent and keeps it for the next start.
func (k *Window) SetTray(ctx context.Context, text api.TrayText) error {
	if text.Open == "" || text.Quit == "" {
		return apierr.New(api.APIInvalid, api.ReasonTrayText, "The tray needs the text of its menu", nil)
	}
	if k.Tray != nil {
		k.Tray.SetText(text)
	}
	return k.Put(ctx, keyTrayText, text)
}
