package api

// HTTP routes (bytes, served by route services, never by a call)

const (
	RouteThumb   = "/thumb/"   // /thumb/<file id>?v=<thumb version>&s=<n or l>
	RouteFile    = "/file/"    // /file/<file id>            the original
	RoutePreview = "/preview/" // /preview/<file id>?v=<thumb version>  a large JPEG, for formats the webview cannot show
	RouteAnim    = "/anim/"    // /anim/<file id>?v=<thumb version>  the start of an animated image as an animated WebP (ADR 0068)
	RouteIcon    = "/icon/"    // /icon/<type>?s=<px>[&id=<file id>]  the system's icon of a type, or of a file that carries its own
	// RouteSubtitle gives a subtitle file as WebVTT (ADR 0083 §5):
	// /subtitle/<file id>[?lang=<the app's language>], which helps to read
	// an old file when neither its name nor its letters say the language.
	RouteSubtitle = "/subtitle/"
	// RouteExtension is what the app serves of an extension's:
	// /ext/<extension id>/image/<token>, a picture of a view it keeps,
	// /ext/<extension id>/icon, its own icon, and
	// /ext/<extension id>/component/<component>/… or /canvas/<token>/, its
	// own component for a closed frame (ADR 0072, stage 6).
	RouteExtension = "/ext/"
	// RouteMarketIcon is the own picture of an item a marketplace source
	// lists, /marketicon/<its SHA-256>, asked of the source on the first
	// request.
	RouteMarketIcon = "/marketicon/"
)

// Events (Go to UI). Payloads say what changed; the UI refetches. The one
// exception is counts.changed, which carries the small counts' values (ADR
// 0051).

const (
	EvFilesChanged    = "files.changed"     // FilesChanged
	EvThumbsReady     = "thumbs.ready"      // IDsChanged
	EvTagsChanged     = "tags.changed"      // IDsChanged: files whose tags changed
	EvCountsChanged   = "counts.changed"    // CountsChanged: the counts that changed, with their values (ADR 0051)
	EvJobsProgress    = "jobs.progress"     // JobsProgress
	EvJobsActivity    = "jobs.activity"     // Activity: a pass that ended
	EvWorkerState     = "worker.state"      // WorkerState
	EvBackgroundState = "background.state"  // BackgroundState
	EvLibraryScan     = "library.scan"      // ScanStatus
	EvTransfer        = "transfer.progress" // Transfer
	EvThumbsCleanup   = "thumbs.cleanup"    // ThumbCleanup
	EvVideoSupport    = "video.support"     // VideoSupport
)

// Every event payload embeds Rev. It goes up by one per emitted event of that
// name; a gap tells the UI it missed one and should refetch its current view.
// Three carry none, since a missed one leaves nothing to refetch:
// filelog.reading (how far a read the UI awaits has gone; the next says it
// again), jobs.activity (a pass that ended, added to the list JobAPI.Activity
// reads whole when the Queue opens) and similar.outside (a drop, answered
// once; one missed is a drop to make again).
type Rev struct {
	Rev int64 `json:"rev"`
}

// SetRev sets the revision of the payload that embeds it.
func (r *Rev) SetRev(rev Rev) { *r = rev }

type IDsChanged struct {
	Rev
	IDs []int64 `json:"ids"`
	// Reset says too many changed to name them: the UI reads again
	// everything it shows of that kind.
	Reset bool `json:"reset"`
}

// FilesChanged says the result of the current query may be different. Reset
// is set when too much changed to list (a first scan, a folder added).
type FilesChanged struct {
	Rev
	Added   []int64 `json:"added"`
	Removed []int64 `json:"removed"`
	Changed []int64 `json:"changed"`
	Reset   bool    `json:"reset"`
}

type WorkerState struct {
	Rev
	State    string `json:"state"`    // "starting", "ready", "restarting", "failed"
	Restarts int    `json:"restarts"` // since the app started
	// Stop is why the last worker went away: "hung", "exited",
	// "start_failed", "protocol", "not_found"; empty while none has.
	Stop string `json:"stop"`
	// Lowered says the worker runs below normal priority (ADR 0021).
	Lowered bool `json:"lowered"`
	// Runtime is the model runtime: "off" (none asked for, or the card was
	// freed), "loaded" or "failed"; Models are the models loaded, by ID.
	Runtime string   `json:"runtime"`
	Models  []string `json:"models"`
	// Disabled are the models that stopped the worker three times, by ID,
	// held out until the owner tries them again; never nil (board 110).
	Disabled []string `json:"disabled"`
	// RuntimeUntilMs is when model work may load the runtime again, in Unix
	// milliseconds, while Runtime is "failed": the rest after the worker
	// stopped three times with it; zero otherwise. RuntimeNextMs is the rest
	// after the next giving up, in milliseconds (board 184).
	RuntimeUntilMs int64 `json:"runtimeUntilMs"`
	RuntimeNextMs  int64 `json:"runtimeNextMs"`
}
