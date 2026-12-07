package app

import (
	"context"
	"log"
	"net/http"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"reflib/internal/api"
	"reflib/internal/conv"
	"reflib/internal/index"
	"reflib/internal/meaning"
	"reflib/internal/models"
	"reflib/internal/transfer"
	"reflib/internal/vectors"

	c "reflib/internal/contracts"
)

// Core is what the services work on. main.go builds one and hands it to
// each service; tests build one from the in-memory library and the fake
// platform.
type Core struct {
	Lib  c.Library
	Plat c.Platform
	// Files is the owner's files (ADR 0050): in the app the audited one,
	// in tests a fake.
	Files c.Files
	// Run is this run of the app: it gives the actions of the file log
	// their IDs (ADR 0050 §1).
	Run *c.Run
	// StepLine writes the file log's line that closes an action with its
	// undo step (ADR 0050 §3). main.go sets it; nil writes none.
	StepLine func(ctx context.Context, step int64) error
	// fileLog is the file log's row in the settings (UseFileLog); nil in
	// tests that do not need it.
	fileLog *fileLog
	Scan    *index.Scanner
	// appFiles says the browse lists the app's own metadata files
	// (settings' ShowAppFiles).
	appFiles atomic.Bool
	// foldSeq says the browse shows a confirmed sequence as its first step
	// (settings' FoldSequences).
	foldSeq atomic.Bool
	// Clip puts text on the clipboard and reports whether it worked. main.go
	// passes the one of the window system; nil means there is no clipboard.
	Clip func(text string) bool
	// Thumbs makes and keeps the thumbnails. nil means there are none: file
	// rows then carry no thumbnail address and the route answers 404.
	Thumbs *Thumbs
	// Vectors is vectors.db, the embeddings (ADR 0027). nil means there are
	// none: nothing is embedded or found by likeness.
	Vectors c.VectorStore
	// Held is the active model's vectors in memory, read on first use and
	// let go when the window has been hidden a while (ADR 0047 §5). nil
	// when Vectors is.
	Held *vectors.Loader
	// Texts are the descriptions' vectors by the text model,
	// textvectors.db, and TextHeld those held in memory for search by a
	// sentence (ADR 0059 §4); nil without them.
	Texts    c.VectorStore
	TextHeld *vectors.Loader
	// sentences keeps the last sentences searched, embedded (ADR 0059 §4).
	sentences meaning.Sentences
	// Lookalikes builds and keeps the look-alike groups (ADR 0047 §7).
	// nil means there are none.
	Lookalikes *Lookalikes
	// Scans walks the library folders in the background.
	Scans *Scans
	// Open watches the open folder when it is not in the library.
	Open *OpenWatch
	// Walks walks folders outside the library for their expanded view.
	Walks *Walks
	// RestartWorker starts the worker again after it gave up. main.go sets
	// it; nil means there is no worker to start.
	RestartWorker func()

	// Cleanup sweeps thumbs.db of the thumbnails of files the library no
	// longer has. nil means there is none.
	Cleanup *Cleanup
	// Copies makes the scheduled copies of library.db. nil means there are
	// none.
	Copies *Copies

	// Governor holds the background work for a full-screen program or the
	// battery, as the settings say. nil means there is none.
	Governor *Governor
	// Emit sends the events of the core and of the jobs it is handed
	// (UseEvents); nil sends none.
	Emit Emit

	// Jobs is every line of the Queue (board 6): each job reports to its
	// line, and the board sends them with jobs.progress.
	Jobs *JobBoard
	// Runner is the one handler of the background jobs: each registers
	// with it, and it starts, kicks and stops them (job/jobrunner.go).
	Runner *JobRunner
	// Embedded is told the files an embedder wrote vectors for, and
	// textsRead those the text model wrote description vectors for, by the
	// scheduler (Describe), and facesRead those whose faces were found or
	// read; rolesChanged the registry when the models in their roles
	// change. The core carries them, so a job follows them whether it is
	// made before the scheduler and the roles or after.
	Embedded     hooks[[]c.FileID]
	textsRead    hooks[[]c.FileID]
	facesRead    hooks[[]c.FileID]
	RolesChanged hooks[*models.Registry]
	// Work is the files each process has in hand and has processed in
	// this run (board 95).
	Work *WorkLog

	// Backlog makes the thumbnails of the library folders in the background.
	// nil means there is none: set it with UseBacklog.
	Backlog *Backlog
	// Sources reads where the library's files came from, in the
	// background. nil means it is not read: set it with UseSources.
	Sources *Sources
	// Merge merges the evidence of the library's files into suggestions and
	// review items, in the background. nil means it does not run: set it
	// with UseMerge.
	Merge *Merge
	// Index keeps the search index in step, in the background. nil means
	// it is not kept: set it with UseSearchIndex.
	Index *SearchIndexer
	// Palettes makes the images' colour palettes (ADR 0057). nil means
	// none are made: set it with UsePalettes.
	Palettes *Palettes
	// Sequences finds the sequences of each folder (ADR 0061). nil means
	// none are found: set it with UseSequences.
	Sequences *Sequences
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
	Updates *Updates
	// Sent is Privacy › Sent's list of the requests to the internet
	// (board 131): the updates' and the models'.
	Sent *SentList
	// Classifier fits the tags' rules and scores the vectors (ADR 0044);
	// nil means none: set it with UseClassifier.
	Classifier *Classifier
	// FaceMatch is the match by face, run by the classifier (ADR 0065
	// §7); nil without vectors.db or the classifier.
	FaceMatch *FaceMatch
	// faceLeft keeps the count of the pictures the face models have still
	// to read, for the tag's panel.
	faceLeft faceLeftCache
	// CaptionMatch matches the tags against the pictures' descriptions
	// (board 111); nil means none: set it with UseCaptionMatch.
	CaptionMatch *CaptionMatch
	// Outside holds the images from outside the library searched with
	// (ADR 0055); nil means none: set it with UseOutside.
	Outside *Outside
	// WebClient fetches a picture a web browser drags in as its address
	// only (board 136), through the system's proxy; nil fetches none.
	WebClient *http.Client
	// DragTaken is whether the place under the pointer takes the files
	// dragged in from Explorer now, as the page last said (FileDragTaken).
	DragTaken atomic.Bool
	// DataDir is where the app keeps its databases. A library folder may not
	// touch it. Empty means unknown: the check is then skipped.
	DataDir string
	// Folder is how the data folder was found: its bootstrap file, the old
	// copy a move kept, and how the last move went. Set it before the
	// services run; after that it is read with folder and changed with
	// changeFolder, since calls of the UI change it.
	Folder DataFolder
	// Restart ends the app and starts it again once its databases are
	// closed. main.go sets it; nil means the app cannot restart itself.
	Restart func()
	// Pick asks the owner for a folder with the dialog of the system; an
	// empty answer means cancelled. nil means there is no dialog.
	Pick func(title string) (string, error)
	// PickFile asks the owner for a file with the dialog of the system,
	// starting in the dialog's folder. An empty answer means cancelled; nil
	// means there is no dialog.
	PickFile func(d FileDialog) (string, error)
	// ModelsDir is the models folder as set, whatever its state, for
	// Settings › Storage. main.go sets it; nil means there is none.
	ModelsDir func() string
	// Version is the app's version, written in each export.
	Version string
	// Transfers copies and moves for the owner. Set it with UseTransfers.
	Transfers *transfer.Engine
	// Problems keeps the recent problems of the scans, the backlog and the
	// worker for the diagnostics page.
	Problems *Problems
	// Integrity is the health of library.db (board 44). nil in tests that
	// do not follow it.
	Integrity *Integrity
	// About is what main.go found at the start, for the diagnostics page.
	About About
	// Counts holds the counts and recounts them in the background (ADR
	// 0051); it sends counts.changed once UseEvents gives it the emitter.
	Counts *Counts
	// ThumbsReady sends thumbs.ready, TagsChanged tags.changed and
	// SourcesChanged sources.changed. Set them with UseEvents; nil sends
	// nothing.
	ThumbsReady    *IDHub
	TagsChanged    *IDHub
	SourcesChanged *IDHub
	// Described sends descriptions.changed: the files a description was
	// written of (board 83).
	Described *IDHub
	// SequencesChanged sends sequences.changed: the files whose step of a
	// sequence changed (ADR 0061).
	SequencesChanged *IDHub
	// Gate holds the events back until the UI calls Boot, which opens it.
	// main.go sets it; nil means the events are not held back.
	Gate *Gate
	// Tray keeps what the tray icon shows (ADR 0040). nil means there is
	// no tray.
	Tray *Tray
	// Lifetime hides, shows and ends the app for the decisions of closing
	// and quitting. main.go sets its functions.
	Lifetime Lifetime
	// Autostart starts the app with Windows, in the tray. main.go sets it.
	Autostart Autostart
	// Assistants is the MCP server's state for Settings › Assistants (ADR
	// 0028); main.go sets its fields.
	Assistants Assistants

	pins  pinEvents   // pins.changed; UseEvents gives it the emitter
	Undo  changeEvent // undo.changed; UseEvents gives it the emitter
	Views changeEvent // views.changed
	Colls changeEvent // collections.changed
	exch  exchanges   // the export or import that runs or ran last; UseEvents gives it the emitter
	look  looks       // the look through a folder before a copy, and the last plan made
	// folderImport is the import from a folder that runs or ran last.
	folderImport folderImports
	Life         group        // the core's own background work: refills being queued after the thumbnail settings changed
	icons        iconCache    // the system's icons the /icon/ route gave
	dupes        dupeFinder   // the duplicate groups kept between calls
	storage      storageMeter // Settings › Storage: the last measurement
	folderMu     sync.Mutex   // guards Folder once the services run
}

// folder is Folder as it is now.
func (k *Core) folder() DataFolder {
	k.folderMu.Lock()
	defer k.folderMu.Unlock()
	return k.Folder
}

// changeFolder hands change a copy of Folder, under the lock, and keeps the
// copy when change returns no error: one change at a time, none lost.
func (k *Core) changeFolder(change func(f *DataFolder) error) error {
	k.folderMu.Lock()
	defer k.folderMu.Unlock()
	f := k.Folder
	if err := change(&f); err != nil {
		return err
	}
	k.Folder = f
	return nil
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
func (k *Core) UseIntegrity(g *Integrity) {
	k.Integrity = g
	g.Problems = k.Problems
	g.Line = k.Jobs.Line(api.JobCheck, "")
	k.Runner.Add(g)
}

// UseSweeps has the runner run the clearing out of the records of files
// deleted and of folders long not opened.
func (k *Core) UseSweeps() {
	k.Runner.Add(NewPruner(k))
	k.Runner.Add(NewPurger(k))
}

// UseVectorRepair has the runner run the repair of vectors.db, and of
// textvectors.db when there is one (nil for none), at the start (ADR
// 0047 §17).
func (k *Core) UseVectorRepair(vectors, texts *VectorRepair) {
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
		Lib: lib, Plat: plat, Files: files, Run: run, Scan: scan, Scans: scans, Open: newOpenWatch(files, scan, scans),
		Problems: problems, About: About{Started: time.Now()}, Jobs: NewJobBoard(lib),
		Work: NewWorkLog(lib), Counts: NewCounts(lib), Sent: NewSentList(lib, nil),
	}
	k.Counts.Hidden = k.showsHidden
	k.Runner = newJobRunner(k.Jobs, k.holds)
	k.Runner.Add(k.Counts)
	k.Runner.Add(newOwnerRuns(jobOwnerRuns, &k.Life, nil))
	scans.Line = k.Jobs.Line(api.JobScan, "")
	k.Walks = newWalks(scan, k.walkSkips, run)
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
	k.pins.emit = emit
	k.Counts.Emit = emit
	k.Undo = changeEvent{Name: api.EvUndoChanged, Emit: emit}
	k.Views = changeEvent{Name: api.EvViewsChanged, Emit: emit}
	k.Colls = changeEvent{Name: api.EvCollectionsChanged, Emit: emit}
	k.storage.done = changeEvent{Name: api.EvStorageMeasured, Emit: emit}
	k.exch.state.Use(api.EvExchange, emit, exchangeEvery)
	k.look.emit = emit
	k.folderImport.state.Use(api.EvFolderImport, emit, exchangeEvery)
	k.Jobs.UseEmit(emit)
	k.Work.UseEmit(emit)
	if k.Thumbs != nil && k.ThumbsReady != nil {
		k.Thumbs.Stored = func(id c.FileID) { k.ThumbsReady.Add(int64(id)) }
	}
	if k.Thumbs != nil {
		k.Thumbs.Probed = k.probed
	}
}

// UseBacklog hands the backlog what the scans find and the emitter.
func (k *Core) UseBacklog(b *Backlog) {
	k.Backlog = b
	k.Runner.Add(b)
	b.Emit = k.Emit
	b.Problems = k.Problems
	b.Line = k.Jobs.Line(api.JobThumbnail, "")
	b.Work = k.Work
	b.Line.Fill(b.fillLine)
	k.Jobs.UseState(b.Background)
	b.Skip = func(name string) bool { return k.Scan.Rules().SkipsName(name) }
	b.ShowHidden = k.showsHidden
	b.RefillDone = k.refillDone
	b.Keep = k.keepPause
	k.Scans.OnFound(func(ctx context.Context, root string, dirs []c.DirID) {
		if err := b.Queue(ctx, root, dirs); err != nil && ctx.Err() == nil {
			log.Printf("backlog of %s: %v", root, err)
		}
	})
}

// ms is t in Unix milliseconds, as the DTOs carry times; 0 for the zero time.
func ms(t time.Time) int64 {
	if t.IsZero() {
		return 0
	}
	return t.UnixMilli()
}

// shownByWebview lists the image formats the webview draws by itself. Every
// other image needs a preview made by the worker.
var shownByWebview = map[string]bool{
	".jpg": true, ".jpeg": true, ".jpe": true, ".jfif": true, ".png": true, ".gif": true,
	".webp": true, ".bmp": true, ".avif": true, ".svg": true, ".ico": true,
}

func (k *Core) fileRow(f c.File) api.FileRow {
	return api.FileRow{
		Tags:       []int64{},
		Suggested:  []int64{},
		ID:         int64(f.ID),
		Name:       f.Name,
		Kind:       string(f.Kind),
		Width:      f.Width,
		Height:     f.Height,
		Size:       f.Size,
		CreatedMs:  ms(f.CreatedAt),
		ModifiedMs: ms(f.ModifiedAt),
		Missing:    f.Missing,
		Turn:       f.Turn,
		StandIn:    f.StandIn.Source,
		ThumbV:     k.Thumbs.Version(f),
		AnimMs:     animMs(f),
		Previewed:  f.Kind == c.KindImage && !shownByWebview[strings.ToLower(filepath.Ext(f.Name))],
	}
}

// animMs is how long an animated image plays; 0 for any other file.
func animMs(f c.File) int64 {
	if !f.Animated() {
		return 0
	}
	return f.DurationMs
}

// dir is the folder the UI names by its ID; one the library no longer
// knows is errFolderUnknown.
func (k *Core) dir(ctx context.Context, id int64) (c.Dir, error) {
	d, err := k.Lib.Dir(ctx, c.DirID(id))
	return d, storeError(err, errFolderUnknown())
}

// file is the row of a file the UI names; one the library no longer knows
// is errFileUnknown.
func (k *Core) file(ctx context.Context, id c.FileID) (c.File, error) {
	files, err := k.Lib.Files(ctx, []c.FileID{id})
	if err == nil && len(files) == 0 {
		err = c.ErrNoRow
	}
	if err != nil {
		return c.File{}, storeError(err, errFileUnknown())
	}
	return files[0], nil
}

// filePath is where a file the UI names is on disk.
func (k *Core) filePath(ctx context.Context, id int64) (string, error) {
	path, err := k.Lib.Path(ctx, c.FileID(id))
	return path, storeError(err, errFileUnknown())
}

// dirNode is one folder as the UI gets it.
func (k *Core) dirNode(ctx context.Context, d c.Dir) (api.DirNode, error) {
	nodes, err := k.dirNodes(ctx, []c.Dir{d})
	if err != nil {
		return api.DirNode{}, err
	}
	return nodes[0], nil
}

// listedIDs are the IDs of the folders listed at least once.
func listedIDs(dirs []c.Dir) []c.DirID {
	listed := []c.DirID{}
	for _, d := range dirs {
		if !d.ListedAt.IsZero() {
			listed = append(listed, d.ID)
		}
	}
	return listed
}

// dirNodes are folders as the UI gets them. Which of them have subfolders
// is one read for all of them, and the kind of drive is asked once per
// drive.
func (k *Core) dirNodes(ctx context.Context, dirs []c.Dir) ([]api.DirNode, error) {
	listed := listedIDs(dirs)
	kids, err := k.Lib.HasChildren(ctx, listed, k.showsHidden())
	if err != nil {
		return nil, err
	}
	fixed := map[string]bool{}
	return conv.Map(dirs, func(d c.Dir) api.DirNode {
			return api.DirNode{
				ID:           int64(d.ID),
				Parent:       int64(d.Parent),
				Name:         d.Name,
				Path:         d.Path,
				Library:      d.Library,
				Excluded:     d.Excluded != "",
				Denied:       d.Denied,
				CanBeLibrary: k.onFixedDrive(fixed, d.Path),
				HasChildren:  d.ListedAt.IsZero() || kids[d.ID],
			}
		}),

		nil
}

// onFixedDrive says whether path is on a fixed drive, asking the platform
// once per drive; seen keeps the answers of one batch.
func (k *Core) onFixedDrive(seen map[string]bool, path string) bool {
	vol := filepath.VolumeName(path)
	if vol == "" {
		vol = path // no drive in the path: asked for each
	}
	fixed, ok := seen[vol]
	if !ok {
		kind, err := k.Plat.DriveKind(path)
		fixed = err == nil && kind == "fixed"
		seen[vol] = fixed
	}
	return fixed
}

// shown reports whether the UI shows a folder: it is on disk, and it is not
// hidden unless the settings show hidden files.
func (k *Core) shown(d c.Dir) bool {
	return !d.Missing && (!d.Hidden || k.showsHidden())
}

// showsHidden reports whether the settings show hidden and system files.
func (k *Core) showsHidden() bool { return k.Scan.ShowsHidden() }

// childDirs returns the subfolders the UI shows: those on disk, without the
// hidden ones unless the settings show them.
func (k *Core) childDirs(ctx context.Context, parent c.DirID) ([]api.DirNode, error) {
	kids, err := k.shownChildren(ctx, parent)
	if err != nil {
		return nil, err
	}
	return k.dirNodes(ctx, kids)
}

// shownChildren are the subfolders the UI shows, as the store has them.
func (k *Core) shownChildren(ctx context.Context, parent c.DirID) ([]c.Dir, error) {
	kids, err := k.Lib.ChildDirs(ctx, parent)
	if err != nil {
		return nil, err
	}
	shown := kids[:0:0]
	for _, d := range kids {
		if k.shown(d) {
			shown = append(shown, d)
		}
	}
	return shown, nil
}

// folderTiles are the subfolders as tiles: each with the number of files
// directly in it, counted in one read for all of them. A folder never
// listed has no count, since the store does not know what it holds.
func (k *Core) folderTiles(ctx context.Context, parent c.DirID) ([]api.DirNode, error) {
	kids, err := k.shownChildren(ctx, parent)
	if err != nil {
		return nil, err
	}
	listed := listedIDs(kids)
	counts, err := k.Lib.FileCounts(ctx, listed, k.showsHidden())
	if err != nil {
		return nil, err
	}
	nodes, err := k.dirNodes(ctx, kids)
	if err != nil {
		return nil, err
	}
	for i, d := range kids {
		nodes[i].Counted = !d.ListedAt.IsZero()
		nodes[i].Files = counts[d.ID]
	}
	return nodes, nil
}

// paths returns the full paths of folders, then of files, in the order
// given. An ID the library does not know is left out. The folder of a file
// is looked up once per folder, so a whole folder of files costs two reads.
func (k *Core) paths(ctx context.Context, files []c.FileID, dirs []c.DirID) ([]string, error) {
	out := make([]string, 0, len(files)+len(dirs))
	known := map[c.DirID]string{}
	dirPath := func(id c.DirID) (string, bool) {
		if p, ok := known[id]; ok {
			return p, p != ""
		}
		d, err := k.Lib.Dir(ctx, id)
		if err != nil {
			known[id] = ""
			return "", false
		}
		known[id] = d.Path
		return d.Path, true
	}
	for _, id := range dirs {
		if p, ok := dirPath(id); ok {
			out = append(out, p)
		}
	}
	rows, err := k.Lib.Files(ctx, files)
	if err != nil {
		return nil, err
	}
	for _, f := range rows {
		if p, ok := dirPath(f.Dir); ok {
			out = append(out, filepath.Join(p, f.Name))
		}
	}
	return out, nil
}

// ancestors returns the folders from the drive root down to d, d included.
// A parent that is no longer known ends the chain early.
func (k *Core) ancestors(ctx context.Context, d c.Dir) []c.Dir {
	chain := []c.Dir{d}
	for at := d; at.Parent != 0; {
		up, err := k.Lib.Dir(ctx, at.Parent)
		if err != nil {
			break
		}
		chain = append([]c.Dir{up}, chain...)
		at = up
	}
	return chain
}
