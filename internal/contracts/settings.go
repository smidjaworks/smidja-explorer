package contracts

import "time"

// Settings (ADR 0017)

type Settings struct {
	LibraryDirs []string // folders that get the background pipeline; any folder can be browsed
	DataDir     string   // library.db, thumbs.db and vectors.db; put this on an SSD
	ModelsDir   string   // downloaded models, the GPU pack and tools

	ThumbSize    int // longest side, pixels
	ThumbQuality int

	// Background work (ADR 0021).
	BackgroundMode string   // "auto", "scheduled" or "manual"
	QuietHours     [2]int   // scheduled mode: start and end hour, local time
	PauseFor       []string // program names that pause heavy work while running

	BatchGap time.Duration // downloads closer than this from one site form a batch

	Caption         ModelEndpoint
	Resolver        ModelEndpoint // may be the same server as Caption
	CaptionNewFiles bool          // caption new downloads automatically

	AllowRemote bool // master switch for remote producers

	// AllowDelete lets the owner move files to the recycle bin from the app.
	// Off until the owner turns it on; with it off the app removes nothing
	// (ADR 0033).
	AllowDelete bool

	// gallery-dl is an option (ADR 0032). Both are off until the owner turns
	// them on, and neither means anything before the program is downloaded.
	Downloader           bool // paste-a-URL capture and "fetch this post's details"
	DownloaderBackground bool // also enrich files with a known post URL on its own
	RemoteRules          []RemoteRule
}
