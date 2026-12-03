package main

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"io"
	"log"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"runtime/debug"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"reflib/internal/api"
	"reflib/internal/app"
	"reflib/internal/contracts"
	"reflib/internal/library/sqlitelib"
	"reflib/internal/models"
	"reflib/internal/thumbs/sqlitethumbs"
	"reflib/internal/vectors"
	"reflib/internal/vectors/sqlitevec"

	"github.com/wailsapp/wails/v3/pkg/application"
)

// shutdownLimit is how long the app waits for its parts to stop before it
// exits all the same. The databases are safe either way: SQLite keeps them
// whole when a process ends mid-write.
const shutdownLimit = 15 * time.Second

// shell is the running app: the log, the stores, the core and the parts
// beside it, and the window.
type shell struct {
	dataDir string
	folder  app.DataFolder // how the data folder was found
	webView string         // the version of the web view, found before the window opened
	logs    *app.LogFile   // nil when the log could not be opened
	// gw is the owner's files under the file log (ADR 0050): gw.files is
	// the one everything is given.
	gw *gateway
	// sessions is the record of the run in the data folder: the running
	// marker and what the start-up window decided (ADR 0046).
	sessions *app.Sessions
	// restart asks for a new copy of the app once this one has stopped. It
	// is set by a call of the UI and read by the shutdown.
	restart atomic.Bool
	// stopped says every part stopped in time, so the databases are closed.
	stopped bool

	wails *application.App
	gate  *app.Gate // holds the events back until Boot; made by build
	place placeKeeper
	// The window, nil while its webview is closed; idle closes it after a
	// while hidden. winMu guards both. Never held on Wails' main thread.
	winMu  sync.Mutex
	window *appWindow
	idle   *time.Timer
	// quitting is set once the app ends: no window is shown or kept open.
	quitting atomic.Bool
	cleanup  sync.Once // the clean-up of the thumbnails starts once
	tray     trayIcon  // the icon by the clock and its menu (ADR 0040)

	host    *app.WorkerHost
	core    *app.Core
	backlog *app.Backlog
	gov     *app.Governor
	own     *app.OwnProcesses
	prune   *app.Pruner
	purge   *app.Purger
	hash    *app.Hasher
	repair  *app.VectorRepair
	roles   *app.ModelRoles   // the models in their roles
	servers *app.ModelServers // the servers the description model runs on
	manager *models.Manager   // downloads, checks and moves the models
	lib     *sqlitelib.Library
	thumbs  *sqlitethumbs.Store
	vectors *sqlitevec.Store
	texts   *sqlitevec.Store // textvectors.db, the descriptions' vectors
	textFix *app.VectorRepair
	down    sync.Once
}

// startLog sends the log to logs/reflib.log in the data folder, as well as
// to stderr, and a crash of the Go runtime to logs/crash.log.
func (sh *shell) startLog() {
	dir := app.LogDir(sh.dataDir)
	logs, err := app.OpenLog(dir)
	if err != nil {
		log.Print(err) // the log stays on stderr
		return
	}
	sh.logs = logs
	log.SetOutput(io.MultiWriter(logs, os.Stderr))
	log.SetFlags(log.LstdFlags | log.Lmicroseconds)
	if crash, err := os.OpenFile(filepath.Join(dir, app.CrashName), os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644); err == nil {
		if err := debug.SetCrashOutput(crash, debug.CrashOptions{}); err != nil {
			log.Print("crash output: ", err)
		}
		_ = crash.Close() // the runtime keeps its own copy
	}
	log.Printf("start: reflib %s, process %d, data folder %s", version, os.Getpid(), sh.dataDir)
}

// wailsLogger sends Wails' warnings and errors to the same log. It is made
// before the log is open, so it finds the log's writer at each line.
func (sh *shell) wailsLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(logWriter{}, &slog.HandlerOptions{Level: slog.LevelWarn}))
}

// logWriter writes to wherever the standard log writes now.
type logWriter struct{}

func (logWriter) Write(p []byte) (int, error) { return log.Writer().Write(p) }

// instanceID names the lock that keeps one copy of the app per data folder.
func instanceID(dataDir string) string {
	sum := sha256.Sum256([]byte(strings.ToLower(filepath.Clean(dataDir))))
	return "reflib-" + hex.EncodeToString(sum[:8])
}

// emit sends an event to the UI once it has booted: through the gate,
// which Boot opens (docs/wails.md). The tray reads the background work
// from the same events, with or without a UI.
func (sh *shell) emit(name string, data any) {
	sh.tray.state.Note(name, data)
	sh.gate.Emit(name, data)
}

// send sends an event to the UI, once there is one.
func (sh *shell) send(name string, data any) {
	if sh.wails != nil {
		sh.wails.Event.Emit(name, data)
	}
}

// routes serves the file, thumbnail and preview routes. The core is made
// after the asset server, which is why this is not core.Routes itself.
func (sh *shell) routes(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		sh.core.Routes(next).ServeHTTP(w, r)
	})
}

// build opens the stores and makes the core, the worker host, the backlog
// and the services.
func (sh *shell) build(plat contracts.Platform) error {
	sh.gate = app.NewGate(sh.send)
	sh.tray.state = &app.Tray{Changed: sh.trayChanged}
	core, thumbsRemade, err := sh.openParts(plat)
	if err != nil {
		return err
	}
	sh.useIntegrity(core, thumbsRemade)
	sh.useDataFolder(core)
	sh.wireCore(core)
	sh.emitFrom(core)
	sh.useDialogs(core)
	sh.backlog = core.StartThumbWork(sh.thumbs, sh.host, sh.gw.files, sh.emit)
	sh.useBackground(plat, core)
	core.UseCleanup(app.NewCleanup(sh.lib, sh.thumbs, sh.backlog.HeldFor(api.JobCleanup)))
	if err := sh.useVectors(plat, core); err != nil {
		return err
	}
	sh.useModels(core)
	sh.prune = app.NewPruner(core)
	sh.purge = app.NewPurger(core)
	sh.hash = app.NewHasher(sh.lib, sh.gw.files)
	core.UseHasher(sh.hash)
	sh.useLifetime(core)
	sh.core = core
	sh.registerServices(core)
	return nil
}

// openParts opens the stores, makes the worker's host and the core over
// the library; thumbsRemade says thumbs.db was made again.
func (sh *shell) openParts(plat contracts.Platform) (core *app.Core, thumbsRemade bool, err error) {
	opened, err := openStores(context.Background(), sh.dataDir)
	if err != nil {
		return nil, false, err
	}
	sh.lib, sh.thumbs, sh.vectors, sh.texts = opened.lib, opened.thumbs, opened.vectors, opened.texts
	sh.host = sh.newHost(plat)
	return app.NewCore(opened.lib, plat, sh.gw.files), opened.thumbsRemade, nil
}

// wireCore hands the core what the shell knows: the WebView, the
// library's format, the clipboard, and how to restart the app and the
// worker; and the host the core's problems.
func (sh *shell) wireCore(core *app.Core) {
	core.About.WebView = sh.webView
	var err error
	if core.About.DatabaseFormat, err = sqlitelib.Schema.Version(); err != nil {
		log.Print("the format of the library: ", err)
	}
	sh.host.Problems = core.Problems
	core.Restart = func() {
		sh.restart.Store(true)
		// Not inside the call that asked: the shutdown waits for calls to end.
		go sh.quitToRestart()
	}
	core.Clip = func(text string) bool { return sh.wails.Clipboard.SetText(text) }
	core.RestartWorker = sh.host.Restart
}

// registerServices registers every service the UI calls.
func (sh *shell) registerServices(core *app.Core) {
	for _, svc := range services(app.NewAppService(version, sh.host, core), core) {
		sh.wails.RegisterService(svc)
	}
	sh.wails.RegisterService(application.NewService(models.NewService(sh.manager)))
}

// useModelManager makes the model manager (ADR 0047 §4, §16), the one
// source of the installed models: the models folder beside reflib.exe by
// default, the worker it checks models with, the governor's word on the
// card's memory, the check of the runtime pack's files before each
// load_runtime, and the registry built again when a model's state or a
// role changes.
func (sh *shell) useModelManager(plat contracts.Platform) error {
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	mgr, err := models.NewManager(sh.lib, plat, sh.gw.files, filepath.Dir(exe))
	if err != nil {
		return err
	}
	mgr.Emit = sh.emit
	mgr.CanLoad = sh.gov.CanLoad
	mgr.Runtime = func() models.Runtime {
		if s := sh.host.Supervisor(); s != nil {
			return s
		}
		return nil
	}
	mgr.StateChanged = func() {
		if err := sh.roles.Rebuild(context.Background()); err != nil {
			log.Print("the models in their roles: ", err)
		}
	}
	mgr.UseDataFolder(context.Background(), sh.dataDir)
	sh.host.CheckPack = mgr.VerifyPack
	sh.host.Pack = func() (contracts.LoadRuntimeParams, bool) { return mgr.RuntimeParams(context.Background()) }
	sh.manager = mgr
	sh.gw.useStores(sh.lib, mgr)
	return nil
}

// useVectors hands the core vectors.db and the vectors in memory, makes the
// clean-up sweep it, keeping the data of the models in an embedder's
// role, and prepares the repair at start (ADR 0027, 0047 §17). It makes
// the model manager and the models in their roles first, read through
// the manager, which useModels fills.
func (sh *shell) useVectors(plat contracts.Platform, core *app.Core) error {
	if err := sh.useModelManager(plat); err != nil {
		return err
	}
	sh.servers = sh.modelServers(plat)
	sh.manager.ServerFor = sh.servers.ForCheck // a model llama-server runs is checked through it
	sh.manager.Imager = sh.host
	sh.manager.StopServers = func(ctx context.Context) error { sh.servers.Reset(ctx); return nil }
	run := app.WorkerRunners(sh.host)
	run.Server = sh.servers.Run
	sh.roles = app.NewModelRoles(sh.lib, sh.manager.Reader(), run)
	core.UseServers(sh.roles, sh.servers)
	sh.roles.Announce = sh.manager.RolesMoved
	core.ModelsDir = func() string { return sh.manager.FolderPath(context.Background()) }
	core.Held = vectors.NewLoader(sh.vectors)
	core.Vectors = core.Held.Watch(sh.vectors) // the vectors held follow the writes
	core.Cleanup.UseVectors(core.Vectors, sh.roles.KeepModels)
	sh.repair = app.NewVectorRepair(sh.lib, core.Vectors, sh.backlog.Held)
	isText := app.TextModel(sh.lib)
	sh.repair.Takes = func(ctx context.Context, model string) bool { return !isText(ctx, model) }
	sh.useTexts(core, isText)
	return nil
}

// useTexts has the descriptions' vectors kept in textvectors.db (ADR 0027,
// 0059 §4): held in memory for search by a sentence, swept and repaired
// like vectors.db, each of its own models.
func (sh *shell) useTexts(core *app.Core, isText func(context.Context, string) bool) {
	core.TextHeld = vectors.NewLoader(sh.texts)
	core.Texts = core.TextHeld.Watch(sh.texts)
	core.Cleanup.UseVectorFile(sqlitevec.TextFileName, core.Texts, sh.roles.KeepModels)
	sh.textFix = app.NewVectorRepair(sh.lib, core.Texts, sh.backlog.Held)
	sh.textFix.Takes = isText
}

// modelServers makes the servers the description model runs on (ADR 0059
// §2): llama-server from the models folder, its libraries from the GPU
// pack's, its output in the app's log,
// with no console, sent the worker's thumbnails; or the owner's server at
// the address in the settings.
func (sh *shell) modelServers(plat contracts.Platform) *app.ModelServers {
	s := app.NewModelServers(sh.lib)
	s.Program = func() (string, []string) { return sh.manager.LlamaProgram(context.Background()) }
	s.Logs = log.Writer()
	s.Prepare = plat.HideConsole
	s.Bind = plat.BindLifetime
	s.Imager = sh.host
	s.FreeCard = sh.host.FreeCard // the worker's idle models make room for a server's
	if err := s.Load(context.Background()); err != nil {
		log.Print("the model server's address: ", err)
	}
	return s
}

// useModels makes the scheduler of model work and the census, has the
// governor free the card through the worker when it holds heavy work, and
// builds the registry of the models in their roles (ADR 0047 §12, §15);
// then the Queue's lines, every part being made.
func (sh *shell) useModels(core *app.Core) {
	d := app.NewDescribe(core.Lib, core.Vectors, sh.roles.Registry, sh.gw.files)
	d.UseTexts(core.Texts)
	census := app.NewCensus(core.Lib, sh.roles.Registry)
	d.Tagged = census.Tagged
	d.Drained = func() {
		census.Drained()
		sh.gov.ModelsDrained() // "Run now" lasts until the queue is empty
		sh.servers.StopIdle()  // the descriptions are done: the card is freed (board 84)
	}
	sh.gov.FreeCard = sh.host.FreeCard
	core.UseModels(sh.roles, d, census)
	core.UseComparison()
	core.Comparison.Unload = func(ctx context.Context, model string) error {
		if s := sh.host.Supervisor(); s != nil {
			return s.UnloadModel(ctx, model)
		}
		return nil
	}
	sh.gov.ModelBusy = func() bool { return d.Busy() || core.Comparison.Busy() }
	core.UseClassifier(app.NewClassifier(core.Lib, core.Vectors, core.Held))
	core.UseSuggest()
	core.UseLookalikes(app.NewLookalikes(core))
	core.UseOutside(sh.emit)
	sh.useLines(core)
}

// useLines gives the Queue its lines (board 6): a download's from the
// model manager's events, the clean-up's and the library check's, and
// when each last finished.
func (sh *shell) useLines(core *app.Core) {
	sh.manager.Emit = core.Jobs.Note(sh.emit)
	if err := core.UseLines(context.Background()); err != nil {
		log.Print("the last finish of the background work: ", err)
	}
}

// useDialogs hands the core the system's dialogs, and the version an
// export names.
func (sh *shell) useDialogs(core *app.Core) {
	core.Pick = func(title string) (string, error) { return pickFolder(sh.wails, title) }
	core.PickFile = func(d app.FileDialog) (string, error) { return pickFile(sh.wails, d) }
	core.Version = version
}

// useIntegrity follows library.db's health (board 44) and records this
// version in it, unless the file is damaged.
func (sh *shell) useIntegrity(core *app.Core, thumbsRemade bool) {
	core.Integrity = app.NewIntegrity(filepath.Join(sh.dataDir, sqlitelib.FileName), sh.sessions)
	core.Integrity.Problems = core.Problems
	if thumbsRemade {
		core.Integrity.ThumbsRemade()
	}
	if s := sh.sessions.Now(); s.Damaged || s.OpenAnyway {
		return
	}
	if err := app.RecordVersion(context.Background(), sh.lib, version); err != nil {
		log.Print("record the version in the library: ", err)
	}
}

// useLifetime hands the core the window, the end of the app, the tray and
// starting with Windows (ADR 0040).
func (sh *shell) useLifetime(core *app.Core) {
	core.Tray = sh.tray.state
	core.Lifetime = app.Lifetime{
		Hide: sh.hideWindow,
		Show: sh.showWindow,
		End:  sh.quit,
	}
	opts := application.AutostartOptions{Arguments: []string{app.TrayArg}}
	core.Autostart = app.Autostart{
		Enable:  func() error { return sh.wails.Autostart.EnableWithOptions(opts) },
		Disable: sh.wails.Autostart.Disable,
		Enabled: sh.wails.Autostart.IsEnabled,
	}
}

// quit ends the app: the shutdown order of docs/wails.md runs in Wails'
// quit. Never inside a call of the UI, which the shutdown waits for.
func (sh *shell) quit() {
	sh.quitting.Store(true)
	go sh.wails.Quit()
}

// quitToRestart ends the app for a new copy to start. Under `wails3 dev`
// this process stays after Quit, so its window is closed first: the guard
// lets it go once quitting is set.
func (sh *shell) quitToRestart() {
	sh.quitting.Store(true)
	closeBeforeWaiting(sh.wails)
	sh.wails.Quit()
}

// useBackground makes the reading of sources, the search indexer, the
// palettes and the governor that holds them and the thumbnail backlog,
// with their stored settings.
func (sh *shell) useBackground(plat contracts.Platform, core *app.Core) {
	core.UseSources(app.NewSources(core.Lib, sh.gw.files))
	core.UseMerge(app.NewMerge(core.Lib))
	core.UseSearchIndex(app.NewSearchIndexer(core.Lib))
	core.UsePalettes(app.NewPalettes(core.Lib, sh.thumbs))
	if err := core.LoadThumbSettings(context.Background()); err != nil {
		log.Print("the thumbnail settings: ", err)
	}
	sh.own = app.NewOwnProcesses(plat, os.Getpid(), sh.host.PID)
	sh.gov = app.NewGovernor(plat, sh.ownPIDs, sh.backlog.Hold)
	core.Governor = sh.gov
	sh.backlog.Heavy = sh.gov.Fill
	sh.gov.OnOverride(sh.backlog.Announce)
	sh.gov.OnChange(func(class contracts.WorkClass, _ contracts.Allowance, _ string) {
		if class == contracts.WorkHeavy {
			sh.backlog.Announce()
		}
	})
	if err := core.LoadPauses(context.Background()); err != nil {
		log.Print("the switches of the background work: ", err)
	}
}

// emitFrom hands the core the gate, which Boot opens, and the parts of the
// core that send events the emitter behind it.
func (sh *shell) emitFrom(core *app.Core) {
	core.Gate = sh.gate
	core.Scans.Emit = sh.emit
	core.UseTransfers(sh.emit)
	core.UseListing(sh.emit)
	core.UseWalks(sh.emit)
}

// workerIdleAfter is how long the worker may have nothing to do before it
// exits; the next request starts it again (ADR 0040).
const workerIdleAfter = 5 * time.Minute

// newHost makes the worker host, which starts the worker below normal
// priority and without a console window, and lets it exit when idle.
func (sh *shell) newHost(plat contracts.Platform) *app.WorkerHost {
	host := app.NewWorkerHost(sh.emit, log.Writer())
	host.Lower = plat.LowerPriority
	host.Prepare = plat.HideConsole
	host.Bind = plat.BindLifetime
	host.IdleAfter = workerIdleAfter
	return host
}

// services are the types the UI calls (docs/wails.md).
func services(svc *app.AppService, core *app.Core) []application.Service {
	return []application.Service{
		application.NewService(svc),
		application.NewService(app.NewNavService(core)),
		application.NewService(app.NewLibraryService(core)),
		application.NewService(app.NewTagService(core)),
		application.NewService(app.NewSettingsService(core)),
		application.NewService(app.NewJobService(core)),
		application.NewService(app.NewFileOpsService(core)),
		application.NewService(app.NewPinService(core)),
		application.NewService(app.NewSourceService(core)),
		application.NewService(app.NewReviewService(core)),
		application.NewService(app.NewViewService(core)),
		application.NewService(app.NewCollectionService(core)),
		application.NewService(app.NewUndoService(core)),
		application.NewService(app.NewExportService(core)),
		application.NewService(app.NewLookalikeService(core)),
		application.NewService(app.NewRoleService(core)),
		application.NewService(app.NewFileLogService(core)),
		application.NewService(app.NewFolderImportService(core)),
		application.NewService(app.NewStorageService(core)),
		application.NewService(app.NewOutsideService(core)),
		application.NewService(app.NewPaletteService(core)),
		application.NewService(app.NewDescribeService(core)),
		application.NewService(app.NewSuggestService(core)),
		application.NewService(app.NewServerService(core)),
	}
}

// ownPIDs are the app's processes the governor leaves out: this one, the
// worker, the processes they started as last looked up (the web view's
// among them), and the model servers that run now (ADR 0047 §12).
func (sh *shell) ownPIDs() []int { return append(sh.own.PIDs(), sh.servers.PIDs()...) }

// start runs the worker, the backlog and its governor, and walks every
// library folder again, as at each start.
func (sh *shell) start() {
	// Before the backlog and the scan: the files a new stand-in adapter
	// reads are marked unread, and the scan's backlog takes them (ADR 0056).
	if err := sh.core.SweepStandIns(context.Background()); err != nil {
		log.Print("reading the files of the stand-in adapters again: ", err)
	}
	sh.core.Counts.Start() // every count once, in the background (ADR 0051)
	sh.core.Integrity.Damaged = sh.backlog.Damaged
	sh.core.Integrity.Start()
	sh.host.Start()
	if err := sh.manager.Start(context.Background()); err != nil {
		log.Print("the model downloads and checks: ", err)
	}
	sh.gov.Start()
	sh.prune.Start()
	sh.hash.Start()
	sh.core.Palettes.Start()
	sh.purge.Start()
	sh.backlog.Start()
	sh.core.Sources.Start()
	sh.core.Merge.Start()
	sh.core.Census.Start()
	sh.core.Describe.Start()
	sh.core.Classifier.Start()
	sh.core.Lookalikes.Start()
	sh.repair.Start()
	sh.textFix.Start()
	sh.core.Index.Start()
	sh.core.TagLeftCopies() // of an import the app stopped in (ADR 0052 §3)
	sh.startTray()
	if err := sh.core.ScanLibrary(context.Background()); err != nil {
		log.Print("listing the library folders: ", err)
	}
}

// startTray hands the tray the state of the background work before any
// event tells it.
func (sh *shell) startTray() {
	status, err := sh.core.JobStatus(context.Background())
	if err != nil {
		log.Print("the tray: the jobs: ", err)
	}
	sh.tray.state.Start(status, sh.core.Background(), sh.host.State().State)
}

// shutdown saves where the window was and stops the parts in order,
// waiting at most shutdownLimit. It runs once, from Wails' quit or after
// Run returns, whichever comes first.
func (sh *shell) shutdown() {
	sh.down.Do(sh.shutdownOnce)
}

func (sh *shell) shutdownOnce() {
	sh.quitting.Store(true)
	if err := sh.place.save(sh.dataDir); err != nil {
		log.Print("saving the window's place: ", err)
	}
	done := make(chan struct{})
	go func() {
		defer close(done)
		sh.stop()
	}()
	select {
	case <-done:
		sh.stopped = true
		if err := sh.sessions.End(); err != nil {
			log.Print("clear the running marker: ", err)
		}
		log.Print("stopped")
	case <-time.After(shutdownLimit):
		log.Printf("still stopping after %s; exiting all the same", shutdownLimit)
	}
	sh.startAgainIfAsked() // once the databases are closed, while the log is open
	sh.gw.close()
	sh.closeLog()
}

// closeLog sends the log back to stderr and closes the file.
func (sh *shell) closeLog() {
	if sh.logs != nil {
		log.SetOutput(os.Stderr)
		_ = sh.logs.Close()
		sh.logs = nil
	}
}

// stop ends what runs, each part before what it uses.
func (sh *shell) stop() {
	sh.gov.Stop()
	sh.core.Transfers.Close() // what it copies stops at a whole file
	sh.core.Open.Stop()       // the watches before the library closes under them
	sh.stopReaders()
	sh.stopScans()
	sh.stopModelWork()
	sh.closeHubs()
	sh.host.Stop()
	sh.core.Thumbs.StandIns.Close() // the stand-ins' files, once the worker has stopped (ADR 0056)
	sh.core.Integrity.Stop()        // a check on its read connection, before the library closes
	sh.core.Jobs.Close()            // jobs.progress reads the library
	sh.closeStores()
}

// stopReaders stops the jobs that read the library in the background.
func (sh *shell) stopReaders() {
	// The sources, the merge, the hasher and the search indexer before the
	// scans and the hubs: what they read is told on through sources.changed,
	// tags.changed, counts.changed and the scans' events, and what the scans
	// find wakes them. The merge before the indexer: it changes indexed tags.
	sh.core.Sources.Stop()    // between two files; it needs only the library
	sh.core.Merge.Stop()      // between two chunks; it needs only the library
	sh.core.Census.Stop()     // between two pages; it needs only the library
	sh.core.Classifier.Stop() // between two batches, before the worker and vectors.db
	sh.core.Lookalikes.Stop() // between two steps, before vectors.db
	sh.hash.Stop()            // within a chunk of the file it reads; it needs only the library
	sh.core.Palettes.Stop()   // between two files, before thumbs.db closes
	sh.core.Index.Stop()      // between two chunks; it needs only the library
}

// stopScans stops the scans, the walks, the pruning and the core's own
// work, after the readers they wake.
func (sh *shell) stopScans() {
	sh.core.Scans.Stop()
	sh.core.Walks.Close()
	sh.prune.Stop()
	sh.purge.Stop()
	sh.core.Stop() // the counts and the refills it queues, before the backlog they feed
}

// stopModelWork stops what runs on the worker or beside it, before the
// worker stops, and the thumbnails being made.
func (sh *shell) stopModelWork() {
	sh.core.Describe.Stop()                  // after its batch, before the worker and vectors.db
	sh.servers.StopAll(context.Background()) // llama-server after the batch that used it
	sh.core.Comparison.Stop()                // after its batch, before the worker
	sh.backlog.Stop()                        // before the worker, so the jobs with it end well
	sh.core.Cleanup.Stop()
	sh.repair.Stop()       // between two pages, before vectors.db closes
	sh.textFix.Stop()      // the same for textvectors.db
	sh.manager.Stop()      // the downloads keep their parts; before the worker and the library
	sh.core.Thumbs.Close() // the thumbnails being made, before their store closes
}

// closeHubs closes the hubs that tell the UI what changed.
func (sh *shell) closeHubs() {
	sh.core.ThumbsReady.Close()
	sh.core.TagsChanged.Close()
	sh.core.SourcesChanged.Close()
	sh.core.Described.Close()
}

// closeStores closes the database files, the library last.
func (sh *shell) closeStores() {
	for _, s := range []struct {
		what  string
		store io.Closer
	}{
		{"the thumbnails", sh.thumbs},
		{"the embeddings", sh.vectors},
		{"the descriptions' embeddings", sh.texts},
		{"the library", sh.lib},
	} {
		if err := s.store.Close(); err != nil {
			log.Printf("closing %s: %v", s.what, err)
		}
	}
}

// useDataFolder gives the core the data folder, has undo write its step lines to the file log, and removes
// the scratches an export left when the app ended in the middle of it, and a pasted image's file.
func (sh *shell) useDataFolder(core *app.Core) {
	core.DataDir = sh.dataDir
	core.Folder = sh.folder
	core.StepLine = sh.gw.log.Step
	core.UseFileLog(sh.gw.log, sh.gw.setReads, sh.emit)
	app.DropStaleScratch(sh.dataDir)
}
