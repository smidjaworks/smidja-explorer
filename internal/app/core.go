package app

import (
	"context"
	"net/http"
	"sync"
	"sync/atomic"
	"time"

	"reflib/internal/api"
	"reflib/internal/app/base"
	"reflib/internal/app/feature/browse"
	"reflib/internal/app/feature/datafolder"
	"reflib/internal/app/feature/duplicates"
	"reflib/internal/app/feature/exchanges"
	"reflib/internal/app/feature/extensionmarket"
	"reflib/internal/app/feature/extensions"
	"reflib/internal/app/feature/folderimport"
	"reflib/internal/app/feature/layouts"
	"reflib/internal/app/feature/lookalikes"
	"reflib/internal/app/feature/metafiles"
	"reflib/internal/app/feature/origins"
	"reflib/internal/app/feature/outside"
	"reflib/internal/app/feature/palettes"
	"reflib/internal/app/feature/sequencing"
	"reflib/internal/app/feature/thumbwork"
	"reflib/internal/app/feature/undo"
	"reflib/internal/app/feature/updates"
	appwindow "reflib/internal/app/feature/window"
	"reflib/internal/index"
	"reflib/internal/vectors"

	c "reflib/internal/contracts"
)

// Core is what the services work on. The shell builds one and hands it to
// each service; tests build one from the in-memory library and the fake
// platform.
type Core struct {
	// Base is what every feature is given (ADR 0069 §2): the stores, the
	// machine, the events and the jobs. Its fields read as the core's.
	*base.Base
	// Window is the tray, the closing and quitting, and starting with the
	// system (ADR 0069 step 12); its fields and methods read as the core's.
	*appwindow.Window
	// Data is the data folder, its copies and checks, and Settings ›
	// Storage (ADR 0069 step 17); its fields and methods read as the core's.
	*datafolder.Data
	// Sequencing is the sequences of a folder's pictures (ADR 0069 step
	// 16); its fields and methods read as the core's.
	*sequencing.Sequencing
	// Undoing is the undo and the file log (ADR 0069 step 18); its fields
	// and methods read as the core's.
	*undo.Undoing
	// Thumbwork is the thumbnails, their backlog and the work beside it
	// (ADR 0069 step 24); its fields and methods read as the core's.
	*thumbwork.Thumbwork

	// Browser is the browse of the library (ADR 0069 step 25); its
	// fields and methods read as the core's.
	*browse.Browser

	// Clip puts text on the clipboard and reports whether it worked. The shell
	// passes the one of the window system; nil means there is no clipboard.
	Clip func(text string) bool
	// Texts are the descriptions' vectors by the text model,
	// textvectors.db, and TextHeld those held in memory for search by a
	// sentence (ADR 0059 §4); nil without them.
	Texts    c.VectorStore
	TextHeld *vectors.Loader
	// Sentences is the search by a sentence (ADR 0059 §4) and by a size.
	Sentences *outside.Sentences
	// Lookalikes builds and keeps the look-alike groups (ADR 0047 §7).
	// nil means there are none.
	Lookalikes *lookalikes.Lookalikes
	// DescriptionGroups builds and keeps the groups of descriptions alike
	// (ADR 0080), the look-alikes' method over textvectors.db. nil means
	// there are none.
	DescriptionGroups *lookalikes.Lookalikes
	// RestartWorker starts the worker again after it gave up. The shell sets
	// it; nil means there is no worker to start.
	RestartWorker func()

	// Governor holds the background work for a full-screen program or the
	// battery, as the settings say. nil means there is none.
	Governor *Governor

	// textsRead is told the files the text model wrote description
	// vectors for, and facesRead those whose faces were found or read, by
	// the scheduler (Describe).
	textsRead hooks[[]c.FileID]
	facesRead hooks[[]c.FileID]
	// heldPicture is the file on disk a tag's picture is being cut from
	// (board 231).
	heldPicture pictureHolder
	// VideoDir is the folder of the ffmpeg the app fetched, its files checked,
	// "" while there is none (ADR 0082); nil for an app that fetches none.
	// The shell sets it. videoLook is held while ffmpeg is looked for.
	VideoDir  func(ctx context.Context) string
	videoLook sync.Mutex
	// edits keeps each read, change and write of a stored setting whole:
	// the UI's calls run at once, and two quick changes must both stay.
	edits sync.Mutex
	// Work is the files each process has in hand and has processed in
	// this run (board 95).
	Work *WorkLog

	// Exchanges is the export and the import (ADR 0046 §4, §5); UseEvents
	// gives it the emitter.
	Exchanges *exchanges.Exchanges
	// Metafiles is the writing of the metadata files beside the pictures
	// (ADR 0061 §5), in the exchanges' run slot.
	Metafiles *metafiles.Metafiles
	// Duplicates is the duplicate groups and the answers of their copies
	// (ADR 0043).
	Duplicates *duplicates.Duplicates
	// Origins is where the library's files came from: the sources read in
	// the background (Origins.Sources, nil until UseSources), the sites
	// and batches, the missing files.
	Origins *origins.Origins
	// Merge merges the evidence of the library's files into suggestions and
	// review items, in the background. nil means it does not run: set it
	// with UseMerge.
	Merge *Merge
	// Palettes makes the images' colour palettes (ADR 0057). nil means
	// none are made: set it with UsePalettes.
	Palettes *palettes.Palettes
	// Layouts keeps the images' layouts (ADR 0077). nil means none are
	// kept: set it with UseLayouts.
	Layouts *layouts.Layouts
	// Models holds the models in their roles (ADR 0047 §15); Describe runs
	// them over the library's files; Census counts the taggers' names for
	// the gate of New names. nil means none: set them with UseModels.
	Models   *ModelRoles
	Describe *Describe
	Census   *Census
	// Servers are the model servers the description model runs on (ADR
	// 0059 §2). nil means none: set it with UseServers.
	Servers *ModelServers
	// serverRevs orders the server.changed events.
	serverRevs sequence
	// Comparison compares the active tagger with another on the owner's
	// answers (ADR 0047 §3); nil until UseComparison.
	Comparison *Comparison
	// Updates finds and installs a newer release of the app (ADR 0058);
	// nil, or one without a source, is off: set it with UseUpdates.
	Updates *updates.Updates
	// Classifier fits the tags' rules and scores the vectors (ADR 0044);
	// nil means none: set it with UseClassifier.
	Classifier *Classifier
	// FaceMatch is the match by face, run by the classifier (ADR 0065
	// §7); nil without vectors.db or the classifier.
	FaceMatch *FaceMatch
	// FaceGroups keeps the groups of the faces no one is named for (ADR
	// 0070 §5); nil without vectors.db.
	FaceGroups *FaceGroups
	// faceLeft keeps the count of the pictures the face models have still
	// to read, for the tag's panel.
	faceLeft faceLeftCache
	// CaptionMatch matches the tags against the pictures' descriptions
	// (board 111); nil means none: set it with UseCaptionMatch.
	CaptionMatch *CaptionMatch
	// Outside holds the images from outside the library searched with
	// (ADR 0055); nil means none: set it with UseOutside.
	Outside *outside.Outside
	// WebClient fetches a picture a web browser drags in as its address
	// only (board 136), through the system's proxy; nil fetches none.
	WebClient *http.Client
	// DragTaken is whether the place under the pointer takes the files
	// dragged in from Explorer now, as the page last said (FileDragTaken).
	DragTaken atomic.Bool
	// About is what the shell found at the start, for the diagnostics page.
	About About
	// ThumbsReady sends thumbs.ready. Set it with UseEvents; nil sends
	// nothing.
	ThumbsReady *IDHub
	// Described sends descriptions.changed: the files a description was
	// written of (board 83).
	Described *IDHub
	// Assistants is the MCP server's state for Settings › Assistants (ADR
	// 0028); the shell sets its fields.
	Assistants Assistants

	// Importing is the import from a folder that runs or ran last, and
	// the look through a folder before a copy from its subfolders.
	Importing *folderimport.Importing

	// Extensions are the extensions the owner added (ADR 0072); nil until
	// UseExtensions.
	Extensions *extensions.Extensions
	// Market is the marketplace's sources the extensions are installed
	// from (ADR 0076); nil until UseExtensions.
	Market *extensionmarket.Market
	// CanvasTokens is the design system's token stylesheet, which the
	// extensions put first in a canvas component's document (stage 6);
	// set by the shell before UseExtensions, "" for none.
	CanvasTokens string
	// ShownLanguage is the language the window shows (en, cs), which each
	// call of an extension says; set by the shell before UseExtensions, nil
	// for English.
	ShownLanguage func() string
}

// Stop cancels the core's own background work and waits for it: the
// counts and what the owner started on the core, the runner's StopCore
// stage, which the app's end stops in its place.
func (k *Core) Stop() { k.Runner.Stop(StopCore, nil) }

// holds are the backlog's hold of a kind and the governor that hold the
// jobs now, nil for none: the runner asks at each look, so neither has to
// be made first.
func (k *Core) holds() (heldFor func(kind string) func() bool, governor c.Governor) {
	if k.Governor != nil {
		governor = k.Governor // nil, not a nil *Governor, when there is none
	}
	if k.Backlog != nil {
		heldFor = k.Backlog.HeldFor
	}
	return heldFor, governor
}

// UseGovernor hands the core the governor, which holds the background
// work as the settings say, and has the runner run its looks. The parts
// made before it take it here, and those made after in their own setters
// (UseServers, UseModels, UseComparison): either order is the same.
func (k *Core) UseGovernor(g *Governor) {
	k.Governor = g
	k.Runner.Add(g)
	if k.Servers != nil {
		k.Servers.UseGovernor(g)
		k.Servers.CanLoad = g.CanLoad
	}
	if k.Describe != nil {
		k.Describe.UseGovernor(g)
	}
	if k.Comparison != nil {
		k.Comparison.Governor = g
	}
}

// UseIntegrity hands the core the health of library.db and has the runner
// run its check, on its line of the Queue.
func (k *Core) UseIntegrity(g *datafolder.Integrity) {
	k.Integrity = g
	g.Problems = k.Problems
	g.Line = k.Jobs.Line(api.JobCheck, "")
	k.Runner.Add(g)
}

// UseSweeps has the runner run the clearing out of the records of files
// deleted and of folders long not opened.
func (k *Core) UseSweeps() {
	line := k.Jobs.Line(api.JobPrune, "")
	k.Runner.Add(browse.NewPruner(k.Prune, line))
	k.Runner.Add(browse.NewPurger(k.Purge, line))
}

// UseVectorRepair has the runner run the repair of vectors.db, and of
// textvectors.db when there is one (nil for none), at the start (ADR
// 0047 §17).
func (k *Core) UseVectorRepair(vectors, texts *thumbwork.VectorRepair) {
	k.Runner.Add(vectors)
	if texts != nil {
		k.Runner.Add(texts.ForTexts())
	}
}

func NewCore(lib c.Library, plat c.Platform, files c.Files, run *c.Run) *Core {
	scan := &index.Scanner{Store: lib, Files: files}
	scans := NewScans(scan, files, run)
	problems := NewProblems()
	scans.Problems = problems
	k := &Core{
		Base: &base.Base{
			Lib: lib, Plat: plat, Files: files, Run: run, Scan: scan, Scans: scans,
			Problems: problems, Jobs: NewJobBoard(lib), Counts: NewCounts(lib), Sent: NewSentList(lib, nil),
		},
		About: About{Started: time.Now()},
		Work:  NewWorkLog(lib),
	}
	k.Window = &appwindow.Window{Base: k.Base}
	k.useBrowser()
	k.useDuplicates() // before the data folder, which is handed its groups
	k.useData()
	k.Sequencing = sequencing.NewSequencing(k.Base)
	k.useSentences()
	k.useImporting()
	k.useMetafiles() // before the undo, which is handed its turn
	k.useUndo()
	k.Thumbwork = thumbwork.NewThumbwork(k.Base)
	k.ModelsPause = k.PauseModels
	k.Origins = origins.NewOrigins(k.Base)
	k.Origins.Claiming, k.Origins.ClaimSettled = k.claiming, k.claimSettled
	k.Origins.DropStored = k.DropStored
	k.Origins.Reclaimed = k.FolderDue
	k.useExchanges()
	k.ThumbVersion = func(f c.File) string { return k.Thumbs.Version(f) }
	k.Drawn = func(f c.File) (by, undrawn string) { return k.Thumbs.Drawn(f) }
	k.Counts.Hidden, k.Counts.Nsfw = k.ShowsHidden, k.Nsfw
	k.Jobs.Hides, k.Work.Hidden, scans.Hides = k.hidesPath, k.hiddenIDs, k.hidesPath
	k.Runner = newJobRunner(k.Jobs, k.holds)
	k.Runner.Add(k.Counts)
	k.Runner.Add(newOwnerRuns(jobOwnerRuns, &k.Life, nil))
	scans.Line = k.Jobs.Line(api.JobScan, "")
	scan.Seen, scan.Marked = k.Saw, func() { k.NsfwChanged.Send() }
	return k
}

// UseEvents makes the hubs of the events that name files, gives the pins
// their event, has the thumbnails say when one is stored, and matches each
// new file against the missing ones once it is read. Call it after Thumbs
// is set, and before the UseX of the background jobs, which send their
// events through emit too.
func (k *Core) UseEvents(emit Emit) {
	k.Emit = emit
	k.ThumbsReady = NewIDHub(api.EvThumbsReady, emit)
	k.TagsChanged = NewIDHub(api.EvTagsChanged, emit)
	k.SourcesChanged = NewIDHub(api.EvSourcesChanged, emit)
	k.Described = NewIDHub(api.EvDescriptions, emit)
	k.SequencesChanged = NewIDHub(api.EvSequencesChanged, emit)
	k.UsePins(emit)
	k.Counts.Emit = emit
	k.Undo = changeEvent{Name: api.EvUndoChanged, Emit: emit}
	k.Views = changeEvent{Name: api.EvViewsChanged, Emit: emit}
	k.Colls = changeEvent{Name: api.EvCollectionsChanged, Emit: emit}
	k.NsfwChanged = changeEvent{Name: api.EvNsfwChanged, Emit: emit}
	k.UseEmit(emit)
	k.Exchanges.UseEvents(emit)
	k.Importing.UseEmit(emit)
	k.Jobs.UseEmit(emit)
	k.Work.UseEmit(emit)
	k.VideosChanged = k.ThumbsReady.Reset
	if k.Thumbs != nil && k.ThumbsReady != nil {
		k.Thumbs.Stored = func(id c.FileID) { k.ThumbsReady.Add(int64(id)) }
	}
	if k.Thumbs != nil {
		k.Thumbs.Probed = k.Origins.Probed
	}
}

// UseBacklog hands the backlog what the scans find and the emitter.
func (k *Core) UseBacklog(b *thumbwork.Backlog) {
	k.Backlog = b
	k.Runner.Add(b)
	b.Emit = k.Send
	b.Problems = k.Problems
	b.Line = k.Jobs.Line(api.JobThumbnail, "")
	b.Work = k.Work
	if k.Thumbs != nil {
		k.Thumbs.Shown = b.Shown
	}
	b.Line.Fill(b.FillLine)
	k.Jobs.UseState(b.Background)
	b.Skip = func(name string) bool { return k.Scan.Rules().SkipsName(name) }
	b.ShowHidden = k.ShowsHidden
	b.RefillDone = k.RefillDone
	b.Keep = k.KeepPause
	k.Scans.OnFound(func(ctx context.Context, root string, dirs []c.DirID) {
		if err := b.Queue(ctx, root, dirs); err != nil && ctx.Err() == nil {
			logger.Error("backlog of a found folder", "root", root, "err", err)
		}
	})
}
