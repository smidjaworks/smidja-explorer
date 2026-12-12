package api

// The app in the system tray (ADR 0040, board 33).

// TrayText is the text of the tray icon's tooltip and menu. The menu is
// drawn by Windows, so Go shows it, but the text is the UI's: the UI sends
// it from its catalogue at Boot and when the language changes (ADR 0030).
// Go only fills in a count, with the plural form and the digits of Locale.
type TrayText struct {
	Locale     string `json:"locale"` // a BCP 47 tag, such as "en"
	Title      string `json:"title"`  // the app's name: the tooltip's first line
	Open       string `json:"open"`
	ShowFailed string `json:"showFailed"`
	Pause      string `json:"pause"`
	Resume     string `json:"resume"`
	Quit       string `json:"quit"`
	// Lines is the state line for each Tray* code, as plural forms ("one",
	// "few", "other", ...) of a sentence that may hold {count}. A line
	// without a count has its sentence under "other" alone.
	Lines map[string]map[string]string `json:"lines"`
	// AssistantsOn is the menu's line while assistants are on and none is
	// connected; AssistantsConnected the line while one is, holding
	// {client} (board 106).
	AssistantsOn        string `json:"assistantsOn"`
	AssistantsConnected string `json:"assistantsConnected"`
}

// The state lines of the tray: the status pill in words.
const (
	TrayIdle               = "idle"                    // nothing waits, or only what is on screen
	TrayThumbnails         = "thumbnails"              // count: thumbnails left
	TrayPaused             = "paused"                  // by the owner
	TrayHeldGame           = "held.game"               // a full-screen program is in front
	TrayHeldBattery        = "held.battery"            // the machine runs on battery
	TrayFailed             = "failed"                  // count: files that failed
	TrayStoppedDiskFull    = "stopped.disk_full"       // the data drive is full
	TrayStoppedWriteFailed = "stopped.write_failed"    // the databases cannot be written
	TrayStoppedWorker      = "stopped.worker"          // the worker gave up after repeated crashes
	TrayStoppedDamaged     = "stopped.library_damaged" // library.db is damaged (board 44)
)

// TrayLines are every state line, in the order of the constants.
var TrayLines = []string{
	TrayIdle, TrayThumbnails, TrayPaused, TrayHeldGame, TrayHeldBattery,
	TrayFailed, TrayStoppedDiskFull, TrayStoppedWriteFailed, TrayStoppedWorker, TrayStoppedDamaged,
}

// EvAppRequest asks the UI to do something for the shell: a question
// before the window goes or the app ends, or a screen to show.
const EvAppRequest = "app.request" // AppRequest

// What the shell asks of the UI (AppRequest.Kind).
const (
	AskClose       = "ask_close"       // the first close: keep running in the tray, or quit
	AskQuit        = "ask_quit"        // quit while a copy or move runs?
	AskUnsaved     = "ask_unsaved"     // the app ends or starts again: save the text not saved?
	ShowQueue      = "show_queue"      // open the queue: "Show what failed" in the tray's menu
	ShowAssistants = "show_assistants" // open Settings › Assistants: the tray's assistants line
)

// AppRequest is the app.request event.
type AppRequest struct {
	Rev
	Kind string `json:"kind"`
}

// What closing the window does (Settings.CloseAction).
const (
	CloseToTray = "tray" // keep running in the tray: the default
	CloseQuits  = "quit"
)

// TrayAPI is the part of AppAPI the tray and the closing of the window
// add (ADR 0040).
type TrayAPI interface {
	// SetTray hands Go the text of the tray icon and its menu.
	SetTray(text TrayText) error
	// AnswerClose answers the first close: keep running in the tray, or quit
	// (which also makes Quit what closing does). With dontAsk the question
	// is not asked again.
	AnswerClose(keep, dontAsk bool) error
	// SetUnsaved says whether the UI holds a text the owner has not saved:
	// every way out of the app then asks first, with app.request
	// "ask_unsaved", and a hidden window keeps its page.
	SetUnsaved(unsaved bool) error
	// LeaveNow answers "ask_unsaved", the text saved or let go: what asked
	// (Quit, a restart, an update) goes on. Staying is answered by nothing.
	LeaveNow() error
	// Quit ends the app, as Quit in the tray's menu: with a text not saved
	// it asks first, and while a copy or move runs, with app.request
	// "ask_quit".
	Quit() error
	// QuitNow ends the app without asking: the answer Quit to "ask_quit".
	QuitNow() error
	// QueueSeen says the queue was opened: the tray stops asking for
	// attention for the files that failed so far.
	QueueSeen() error
}
