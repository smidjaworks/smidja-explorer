package shell

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"runtime/debug"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	guidefiles "reflib/docs/guide"
	"reflib/frontend"
	"reflib/internal/app/feature/guidetab"
	"reflib/internal/formats"
	"reflib/internal/platform"

	"reflib/internal/app/feature/browse"
	"reflib/internal/app/feature/metafiles"

	"reflib/internal/app/feature/exchanges"
	"reflib/internal/app/feature/extensionmarket"
	"reflib/internal/app/feature/extensions"

	"reflib/internal/api"
	"reflib/internal/app"
	"reflib/internal/app/feature/datafolder"
	"reflib/internal/app/feature/filegrouping"
	"reflib/internal/app/feature/folderimport"
	"reflib/internal/app/feature/layouts"
	"reflib/internal/app/feature/lookalikes"
	"reflib/internal/app/feature/modelmanager"
	"reflib/internal/app/feature/origins"
	"reflib/internal/app/feature/outside"
	"reflib/internal/app/feature/palettes"
	"reflib/internal/app/feature/sequencing"
	"reflib/internal/app/feature/thumbwork"
	"reflib/internal/app/feature/undo"
	"reflib/internal/app/feature/updates"
	"reflib/internal/applog"
	"reflib/internal/contracts"
	"reflib/internal/instance"
	"reflib/internal/library/sqlitelib"
	"reflib/internal/models/fetch"
	"reflib/internal/sequences"
	"reflib/internal/sqlitedb"
	"reflib/internal/thumbs/sqlitethumbs"
	"reflib/internal/update"
	"reflib/internal/vectors"
	"reflib/internal/vectors/sqlitevec"

	"github.com/wailsapp/wails/v3/pkg/application"
)

// shell is the running app: the log, the stores, the core and the parts
// beside it, and the window.
type shell struct {
	dataDir string
	folder  datafolder.DataFolder // how the data folder was found
	webView string                // the version of the web view, found before the window opened
	logs    *datafolder.LogFile   // nil when the log could not be opened
	// gw is the owner's files under the file log (ADR 0050): gw.files is
	// the one everything is given.
	gw *gateway
	// desk is the system's desktop, for the window: the owner of the
	// system's questions and the files dragged in (window.go, filedrop.go).
	desk contracts.Desktop
	// sessions is the record of the run in the data folder: the running
	// marker and what the start-up window decided (ADR 0046).
	sessions *datafolder.Sessions
	// skippedChecks says the start left the data folder unchecked, for the
	// copy marked as running (checkAfterAll).
	skippedChecks bool
	// lang is the language the owner chose, also read by the start-up
	// window (ADR 0030).
	lang *datafolder.LanguageService
	// restart asks for a new copy of the app once this one has stopped. It
	// is set by a call of the UI and read by the shutdown.
	restart atomic.Bool
	// stopped says every part stopped in time, so the databases are closed.
	stopped bool

	wails *application.App
	gate  *app.Gate // holds the events back until Boot; made by build
	place placeKeeper
	// placeSaved saves the window's place once, before its window closes.
	placeSaved sync.Once
	// The window, nil while its webview is closed; idle closes it after a
	// while hidden. winMu guards both. Never held on Wails' main thread.
	winMu  sync.Mutex
	window *appWindow
	idle   *time.Timer
	// quitting is set once the app ends: no window is shown or kept open.
	quitting atomic.Bool
	cleanup  sync.Once // the clean-up of the thumbnails starts once
	// restored says a copy took library.db's place at this start: the
	// clean-up runs at once, so no row of a file the library lacks is read.
	restored bool
	tray     trayIcon // the icon by the clock and its menu (ADR 0040)
	// metrics writes the snapshots of what the app measured (metrics.go).
	metrics metricsLog
	// webDrop is the picture a web browser's drag let go, until the page
	// names the folder it landed on (filedrop.go); nil for none.
	webDrop atomic.Pointer[app.WebPicture]
	mcp     assistants // the MCP server and its local channel (ADR 0028)

	host *app.WorkerHost
	// core holds the services' parts and the background jobs, each
	// registered with its runner (core.Runner), which starts and stops them.
	core    *app.Core
	own     *app.OwnProcesses
	roles   *app.ModelRoles       // the models in their roles
	servers *app.ModelServers     // the servers the description model runs on
	manager *modelmanager.Manager // downloads, checks and moves the models
	lib     *sqlitelib.Library
	thumbs  *sqlitethumbs.Store
	vectors *sqlitevec.Store
	texts   *sqlitevec.Store // textvectors.db, the descriptions' vectors
	down    sync.Once
}

// startLog sends the log to logs/reflib.log in the data folder as JSON
// lines, as well as to stderr as text (ADR 0075), and a crash of the Go
// runtime to logs/crash.log.
func (sh *shell) startLog() {
	dir := datafolder.LogDir(sh.dataDir)
	logs, err := datafolder.OpenLog(dir)
	if err != nil {
		applog.Setup(nil, os.Stderr, applog.LevelFromEnv())
		logger.Error("open the log; it stays on stderr", "err", err)
		return
	}
	sh.logs = logs
	applog.Setup(logs, os.Stderr, applog.LevelFromEnv())
	if crash, err := os.OpenFile(filepath.Join(dir, datafolder.CrashName), os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644); err == nil {
		if err := debug.SetCrashOutput(crash, debug.CrashOptions{}); err != nil {
			logger.Error("crash output", "err", err)
		}
		_ = crash.Close() // the runtime keeps its own copy
	}
	logger.Info("start", "version", version, "pid", os.Getpid(), "data", sh.dataDir)
}

// wailsLogger sends Wails' warnings and errors to the same log. It is made
// before the log is open; it finds the log's handler at each record.
func (sh *shell) wailsLogger() *slog.Logger {
	return slog.New(levelAtLeast{slog.LevelWarn, applog.For("wails").Handler()})
}

// levelAtLeast keeps only the records of its level and above.
type levelAtLeast struct {
	min slog.Level
	slog.Handler
}

func (l levelAtLeast) Enabled(ctx context.Context, lv slog.Level) bool {
	return lv >= l.min && l.Handler.Enabled(ctx, lv)
}

func (l levelAtLeast) WithAttrs(attrs []slog.Attr) slog.Handler {
	return levelAtLeast{l.min, l.Handler.WithAttrs(attrs)}
}

func (l levelAtLeast) WithGroup(name string) slog.Handler {
	return levelAtLeast{l.min, l.Handler.WithGroup(name)}
}

// emit sends an event to the UI once it has booted: through the gate,
// which Boot opens (docs/wails.md). The tray reads the background work
// from the same events, with or without a UI.
func (sh *shell) emit(name string, data any) {
	sh.tray.state.Note(name, data)
	sh.gate.Emit(name, data)
}

// send sends an event to the UI, once there is one, and none once the app
// ends: no page reads them then, and while Wails' loop runs the shutdown
// an event would wait for the loop, and the shutdown for the event.
func (sh *shell) send(name string, data any) {
	if sh.wails != nil && !sh.quitting.Load() {
		sh.wails.Event.Emit(name, data)
	}
}

// userGuide is the user guide built into the app (ADR 0064): the Guide
// tab's calls and the route of its pictures.
var userGuide = guidetab.New(guidefiles.Files)

// routes serves the file, thumbnail and preview routes, and the guide's
// pictures. The core is made after the asset server, which is why this is
// not core.Routes itself.
func (sh *shell) routes(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, api.RouteGuidePicture) {
			userGuide.ServePicture(w, r)
			return
		}
		sh.core.Routes(next).ServeHTTP(w, r)
	})
}

// build makes the parts (assemble) and registers the services the UI
// calls with Wails.
func (sh *shell) build(plat contracts.Platform) error {
	core, err := sh.assemble(plat)
	if err != nil {
		return err
	}
	sh.registerServices(core)
	return nil
}

// assemble opens the stores and makes the core, the worker host and every
// background job, each registered with the core's runner. It asks nothing
// of Wails: what needs the window system is a function called later, so a
// test builds the same parts without it. Each step takes what an earlier
// one made as an argument, so a step out of order does not compile.
func (sh *shell) assemble(plat contracts.Platform) (*app.Core, error) {
	sh.gate = app.NewGate(sh.send)
	sh.tray.state = &app.Tray{Changed: sh.trayChanged}
	core, again, err := sh.openParts(plat)
	if err != nil {
		return nil, err
	}
	sh.useDataFolder(core)
	sh.wireCore(core)
	sh.emitFrom(core)
	sh.useDialogs(core)
	backlog := core.StartThumbWork(sh.thumbs, sh.host, sh.gw.files, sh.emit)
	sh.useIntegrity(core, backlog, again)
	gov := sh.useBackground(plat, core, backlog)
	cleanup := sh.useSweeps(core, backlog)
	manager, err := sh.useModelManager(plat, core, gov)
	if err != nil {
		return nil, err
	}
	sh.useVectors(plat, core, manager, cleanup, backlog)
	sh.useModels(core, manager, gov)
	sh.useLifetime(plat, core)
	sh.useAssistants(plat, core)
	sh.useUpdates(plat, core)
	core.CanvasTokens = frontend.Tokens // first in an extension's canvas component (ADR 0072, stage 6)
	core.ShownLanguage = func() string { return datafolder.ShownLanguage(sh.lang.Language()) }
	core.UseExtensions()
	sh.core = core
	return core, nil
}

// useSweeps makes what sweeps and copies the databases on a schedule: the
// clean-up of thumbs.db, which it returns for the vector files to join;
// the scheduled copies of library.db (board 122), checked first and held
// only by the owner's pause; the clearing out of old records; and the
// hashing of the files the probe never reads.
func (sh *shell) useSweeps(core *app.Core, backlog *thumbwork.Backlog) *thumbwork.Cleanup {
	cleanup := thumbwork.NewCleanup(sh.lib, sh.thumbs, backlog.HeldFor(api.JobCleanup))
	core.UseCleanup(cleanup)
	path := filepath.Join(sh.dataDir, sqlitelib.FileName)
	check := func(ctx context.Context) error { return sqlitedb.QuickCheckReadOnly(ctx, path) }
	core.UseCopies(datafolder.NewCopies(sh.lib, path, sh.lib.ScheduledCopy, check, backlog.PausedFor(api.JobCopy)))
	core.UseSweeps()
	core.UseHasher(thumbwork.NewHasher(sh.lib, sh.gw.files, sh.gw.run))
	return cleanup
}

// openParts opens the stores, makes the worker's host and the core over
// the library; again says which damaged files were made again.
func (sh *shell) openParts(plat contracts.Platform) (core *app.Core, again remade, err error) {
	opened, err := openStores(context.Background(), sh.dataDir)
	if err != nil {
		return nil, remade{}, err
	}
	sh.lib, sh.thumbs, sh.vectors, sh.texts = opened.lib, opened.thumbs, opened.vectors, opened.texts
	sh.host = sh.newHost(plat)
	core = app.NewCore(app.WatchForExtensions(opened.lib), plat, sh.gw.files, sh.gw.run)
	if err := core.LoadShowNsfw(context.Background()); err != nil { // before the window asks for a file
		logger.Error("the switch for files marked NSFW", "err", err)
	}
	if err := core.LoadGrouping(context.Background()); err != nil { // and before it lists or folds one
		logger.Error("the switches of the file groups", "err", err)
	}
	return core, opened.remade, nil
}

// wireCore hands the core what the shell knows: the WebView, the system, the
// library's format, the clipboard, and how to restart the app and the
// worker; and the host the core's problems.
func (sh *shell) wireCore(core *app.Core) {
	core.About.WebView = sh.webView
	core.About.System = platform.System()
	var err error
	if core.About.DatabaseFormat, err = sqlitelib.Schema.Version(); err != nil {
		logger.Error("the format of the library", "err", err)
	}
	sh.host.Problems = core.Problems
	core.Restart = func() {
		// Not inside the call that asked or answered: the shutdown waits for calls to end.
		core.Leave(func() {
			sh.restart.Store(true)
			go sh.quitToRestart()
		})
	}
	core.Clip = func(text string) bool { return sh.wails.Clipboard.SetText(text) }
	core.RestartWorker = sh.host.Restart
}

// registerServices registers every service the UI calls.
func (sh *shell) registerServices(core *app.Core) {
	for _, svc := range sh.allServices(core) {
		sh.wails.RegisterService(svc)
	}
}

// allServices are the services the UI calls: the core's, the model
// manager's, the language's and the guide's.
func (sh *shell) allServices(core *app.Core) []application.Service {
	return append(services(app.NewAppService(version, sh.host, core), core),
		application.NewService(modelmanager.NewService(sh.manager)),
		application.NewService(sh.lang),
		application.NewService(guidetab.NewGuideService(userGuide)))
}

// useModelManager makes the model manager (ADR 0047 §4, §16), the one
// source of the installed models: the models folder beside smidja-explorer.exe by
// default, the worker it checks models with, the governor's word on the
// card's memory, the check of the runtime pack's files before each
// load_runtime, and the registry built again when a model's state or a
// role changes; every request it makes to the internet goes in the core's
// sent list (board 131).
func (sh *shell) useModelManager(plat contracts.Platform, core *app.Core, gov *app.Governor) (*modelmanager.Manager, error) {
	exe, err := os.Executable()
	if err != nil {
		return nil, err
	}
	mgr, err := modelmanager.NewManager(sh.lib, plat, sh.gw.files, filepath.Dir(exe), sh.gw.run)
	if err != nil {
		return nil, err
	}
	mgr.Emit = sh.emit
	mgr.Sent = core.Sent.Record
	mgr.Libraries = core.LibraryPaths
	mgr.CanLoad = gov.CanLoad
	mgr.Runtime = func() modelmanager.Runtime {
		if s := sh.host.Supervisor(); s != nil {
			return s
		}
		return nil
	}
	mgr.StateChanged = func() {
		if err := sh.roles.Rebuild(context.Background()); err != nil {
			logger.Error("the models in their roles", "err", err)
		}
	}
	mgr.StopVideos = core.StopVideos
	mgr.VideosChanged = core.LookForVideoTool
	core.VideoDir = mgr.VideoDir
	mgr.UseDataFolder(context.Background(), sh.dataDir)
	sh.host.CheckPack = mgr.VerifyPack
	sh.host.Pack = func() (contracts.LoadRuntimeParams, bool) { return mgr.RuntimeParams(context.Background()) }
	sh.manager = mgr
	sh.gw.useStores(sh.lib, mgr)
	return mgr, nil
}

// followOwnServer has the manager follow the owner's own server being set
// or unset before the registry is built again: a model it ran without its
// files waits for them, or is checked there again (board 175).
func (sh *shell) followOwnServer(manager *modelmanager.Manager) {
	rebuild := sh.servers.Changed
	sh.servers.Changed = func() {
		manager.ServerChanged(context.Background())
		if rebuild != nil {
			rebuild()
		}
	}
}

// useVectors hands the core vectors.db and the vectors in memory, makes the
// clean-up sweep it, keeping the data of the models in an embedder's
// role, and has the repair run at the start (ADR 0027, 0047 §17). It makes
// the model servers and the models in their roles first, read through
// the manager, which useModels fills.
func (sh *shell) useVectors(plat contracts.Platform, core *app.Core, manager *modelmanager.Manager, cleanup *thumbwork.Cleanup, backlog *thumbwork.Backlog) {
	sh.servers = sh.modelServers(plat, manager)
	manager.ServerFor = sh.servers.ForCheck // a model llama-server runs is checked through it
	manager.Imager = sh.host
	manager.OwnServer = func() bool { _, ok := sh.servers.Own(); return ok } // a model it runs needs no card here
	manager.StopServers = func(ctx context.Context) error { sh.servers.Reset(ctx); return nil }
	run := app.WorkerRunners(sh.host)
	run.Server = sh.servers.Run
	sh.roles = app.NewModelRoles(sh.lib, manager.Reader(), run)
	core.UseServers(sh.roles, sh.servers)
	sh.followOwnServer(manager)
	sh.roles.Announce = manager.RolesMoved
	core.ModelsDir = func() string { return manager.FolderPath(context.Background()) }
	core.Held = vectors.NewLoader(sh.vectors)
	core.Vectors = core.Held.Watch(sh.vectors) // the vectors held follow the writes
	cleanup.UseVectors(core.Vectors, sh.roles.KeepModels)
	repair := thumbwork.NewVectorRepair(sh.lib, core.Vectors, backlog.Held)
	isText := thumbwork.TextModel(sh.lib)
	repair.Takes = func(ctx context.Context, model string) bool { return !isText(ctx, model) }
	core.UseVectorRepair(repair, sh.useTexts(core, cleanup, backlog, isText))
}

// useTexts has the descriptions' vectors kept in textvectors.db (ADR 0027,
// 0059 §4): held in memory for search by a sentence, swept and repaired
// like vectors.db, each of its own models. It returns their repair.
func (sh *shell) useTexts(core *app.Core, cleanup *thumbwork.Cleanup, backlog *thumbwork.Backlog, isText func(context.Context, string) bool) *thumbwork.VectorRepair {
	core.TextHeld = vectors.NewLoader(sh.texts)
	core.Texts = core.TextHeld.Watch(sh.texts)
	cleanup.UseVectorFile(sqlitevec.TextFileName, core.Texts, sh.roles.KeepModels)
	repair := thumbwork.NewVectorRepair(sh.lib, core.Texts, backlog.Held)
	repair.Takes = isText
	return repair
}

// modelServers makes the servers the description model runs on (ADR 0059
// §2): llama-server from the models folder, its libraries from the GPU
// pack's, its output in the app's log,
// with no console, sent the worker's thumbnails; or the owner's server at
// the address in the settings.
func (sh *shell) modelServers(plat contracts.Processes, manager *modelmanager.Manager) *app.ModelServers {
	s := app.NewModelServers(sh.lib)
	s.Program = func() (string, []string) { return manager.LlamaProgram(context.Background()) }
	s.Logs = applog.Sink
	s.Prepare = windowless(plat)
	s.Bind, s.Listener = plat.BindLifetime, plat.ListenerOn
	s.Imager = sh.host
	s.FreeCard = func() { sh.host.FreeCard(context.Background()) } // the worker's idle models make room for a server's
	if err := s.Load(context.Background()); err != nil {
		logger.Error("the model server's address", "err", err)
	}
	return s
}

// useModels makes the scheduler of model work and the census, has the
// governor free the card through the worker when it holds heavy work, and
// builds the registry of the models in their roles (ADR 0047 §12, §15);
// then the Queue's lines, every part being made.
func (sh *shell) useModels(core *app.Core, manager *modelmanager.Manager, gov *app.Governor) {
	d := app.NewDescribe(core.Lib, core.Vectors, sh.roles.Registry, sh.gw.files, sh.gw.run)
	d.UseTexts(core.Texts)
	census := app.NewCensus(core.Lib, sh.roles.Registry)
	d.Tagged = census.Tagged
	d.Drained = func() {
		census.Drained()
		gov.ModelsDrained()   // "Run now" lasts until the queue is empty
		sh.servers.StopIdle() // the descriptions are done: the card is freed (board 84)
	}
	gov.FreeCard = sh.host.FreeCard
	core.UseModels(sh.roles, d, census)
	core.UseComparison()
	core.Comparison.Unload = func(ctx context.Context, model string) error {
		if s := sh.host.Supervisor(); s != nil {
			return s.UnloadModel(ctx, model)
		}
		return nil
	}
	gov.ModelBusy = func() bool { return d.Busy() || core.Comparison.Busy() }
	core.UseClassifier(app.NewClassifier(core.Lib, core.Vectors, core.Held))
	if core.Texts != nil {
		core.UseCaptionMatch(app.NewCaptionMatch(core.Lib, core.Texts))
	}
	core.UseSuggest()
	core.UseLookalikes(lookalikes.NewLookalikes(core.Base))
	if core.Texts != nil {
		core.UseDescriptionGroups(lookalikes.NewDescriptionGroups(core.Base, core.Texts, core.TextHeld))
	}
	core.UseFaceGroups()                                                              // after the classifier, whose match by face names the faces
	core.UseSequences(sequencing.NewSequences(core.Sequencing, sequenceFinders()...)) // after the descriptions: their vectors make a folder due
	core.UseOutside(sh.emit)
	core.WebClient = update.Named(fetch.ExternalClient(core.Plat)) // a picture a browser drags in as its address (board 136), named as every request is
	sh.useLines(core, manager)
}

// sequenceFinders are the finders of sequences (ADR 0061 §2), the one
// place they are listed; what an earlier one finds wins where two meet.
func sequenceFinders() []contracts.SequenceFinder {
	return []contracts.SequenceFinder{sequences.Rules{}}
}

// useLines gives the Queue its lines (board 6): a download's from the
// model manager's events, the clean-up's and the library check's, and
// when each last finished.
func (sh *shell) useLines(core *app.Core, manager *modelmanager.Manager) {
	manager.Emit = core.Jobs.Note(sh.emit)
	if err := core.UseLines(context.Background()); err != nil {
		logger.Error("read the last finish of the background work", "err", err)
	}
}

// useDialogs hands the core the system's dialogs, and the version an
// export names.
func (sh *shell) useDialogs(core *app.Core) {
	core.Pick = func(title string) (string, error) { return pickFolder(sh.wails, title) }
	core.PickFile = func(d app.FileDialog) (string, error) { return pickFile(sh.wails, d) }
	core.Version = version
}

// useIntegrity follows library.db's health (board 44), a damaged file
// stopping the backlog for the run, and records this version in it,
// unless the file is damaged.
func (sh *shell) useIntegrity(core *app.Core, backlog *thumbwork.Backlog, again remade) {
	check := datafolder.NewIntegrity(filepath.Join(sh.dataDir, sqlitelib.FileName), sh.sessions)
	check.Damaged = backlog.Damaged
	core.UseIntegrity(check)
	sh.restored = sh.sessions.Now().RestoredMs != 0
	if again.thumbs {
		core.Integrity.ThumbsRemade()
	}
	if again.vectors {
		core.Integrity.VectorsRemade()
	}
	if s := sh.sessions.Now(); s.Damaged || s.OpenAnyway {
		return
	}
	if err := datafolder.RecordVersion(context.Background(), sh.lib, version); err != nil {
		logger.Error("record the version in the library", "err", err)
	}
}

// useLifetime hands the core the window, the end of the app, the tray and
// starting with Windows (ADR 0040), moved first from the program file of a
// version before the app's name.
func (sh *shell) useLifetime(plat contracts.Install, core *app.Core) {
	core.Tray = sh.tray.state
	core.Lifetime = app.Lifetime{
		Hide: sh.hideWindow,
		Show: sh.showWindow,
		End:  sh.quit,
	}
	moveAutostart(plat)
	// The value is named as the installer names it, whatever Wails would
	// make of the title.
	opts := application.AutostartOptions{Identifier: instance.AppName, Arguments: []string{app.TrayArg}}
	core.Autostart = app.Autostart{
		// Each asks Wails when it is called, not here: the parts are made
		// without it (assemble).
		Enable:  func() error { return sh.wails.Autostart.EnableWithOptions(opts) },
		Disable: func() error { return sh.wails.Autostart.Disable() },
		Enabled: func() (bool, error) { return sh.wails.Autostart.IsEnabled() },
	}
}

// moveAutostart moves starting with Windows from reflib.exe, the program file
// of the versions before the app's name, beside this one, to this one, with its arguments (ADR 0064). The installer does the same; a
// portable copy unpacked over an earlier one has only this.
func moveAutostart(plat contracts.Install) {
	exe, err := os.Executable()
	if err != nil {
		return
	}
	if resolved, err := filepath.EvalSymlinks(exe); err == nil {
		exe = resolved
	}
	old := filepath.Join(filepath.Dir(exe), instance.OldProgram)
	moved, err := plat.MoveAutostart(old, exe, instance.AppName)
	switch {
	case err != nil:
		logger.Error("starting with Windows: move it", "from", instance.OldProgram, "err", err)
	case moved:
		logger.Info("starting with Windows: moved", "from", instance.OldProgram)
	}
}

// useBackground makes the reading of sources, the search indexer, the
// palettes, the layouts and the governor that holds them and the thumbnail backlog,
// with their stored settings. It returns the governor.
func (sh *shell) useBackground(plat contracts.Platform, core *app.Core, backlog *thumbwork.Backlog) *app.Governor {
	core.UseSources(origins.NewSources(core.Lib, sh.gw.files, sh.gw.run))
	core.UseMerge(app.NewMerge(core.Lib))
	core.UseSearchIndex(browse.NewSearchIndexer(core.Lib))
	core.UsePalettes(palettes.NewPalettes(core.Lib, sh.thumbs, formats.App().Drawn))
	core.UseLayouts(layouts.NewLayouts(core.Lib, sh.thumbs, sh.vectors))
	core.UseAnimationSweep(sh.host)
	if err := core.LoadThumbSettings(context.Background()); err != nil {
		logger.Error("read the thumbnail settings", "err", err)
	}
	sh.own = app.NewOwnProcesses(plat, os.Getpid(), sh.host.PID)
	gov := app.NewGovernor(plat, sh.ownPIDs, backlog.Hold)
	core.UseGovernor(gov)
	backlog.Heavy = gov.Fill
	gov.OnOverride(backlog.Announce)
	gov.OnChange(func(class contracts.WorkClass, _ contracts.Allowance, _ string) {
		if class == contracts.WorkHeavy {
			backlog.Announce()
		}
	})
	if err := core.LoadPauses(context.Background()); err != nil {
		logger.Error("read the switches of the background work", "err", err)
	}
	return gov
}

// emitFrom hands the core the gate, which Boot opens, and the parts of the
// core that send events the emitter behind it.
func (sh *shell) emitFrom(core *app.Core) {
	core.Gate = sh.gate
	core.Scans.Emit = sh.emit
	core.UseTransfers(sh.emit)
	core.EmitListing(sh.emit)
	core.EmitWalks(sh.emit)
}

// workerIdleAfter is how long the worker may have nothing to do before it
// exits; the next request starts it again (ADR 0040).
const workerIdleAfter = 5 * time.Minute

// modelsIdleAfter is how long the worker keeps its models loaded with no
// work for them; the next work loads them again (ADR 0047 §13).
const modelsIdleAfter = 5 * time.Minute

// newHost makes the worker host, which starts the worker below normal
// priority and without a console window, and lets it exit when idle.
func (sh *shell) newHost(plat contracts.Processes) *app.WorkerHost {
	host := app.NewWorkerHost(sh.emit, applog.Sink)
	host.Lower = plat.LowerPriority
	host.Prepare = windowless(plat)
	host.Bind = plat.BindLifetime
	host.IdleAfter, host.ModelsIdleAfter = workerIdleAfter, modelsIdleAfter
	return host
}

// services are the types the UI calls (docs/wails.md).
func services(svc *app.AppService, core *app.Core) []application.Service {
	return []application.Service{
		application.NewService(svc),
		application.NewService(browse.NewNavService(core.Browser)),
		application.NewService(app.NewLibraryService(core)),
		application.NewService(app.NewTagService(core)),
		application.NewService(app.NewNsfwService(core)),
		application.NewService(app.NewSettingsService(core)),
		application.NewService(app.NewJobService(core)),
		application.NewService(browse.NewFileOpsService(core.Browser)),
		application.NewService(browse.NewPinService(core.Browser)),
		application.NewService(origins.NewSourceService(core.Origins)),
		application.NewService(app.NewReviewService(core)),
		application.NewService(browse.NewViewService(core.Browser)),
		application.NewService(browse.NewCollectionService(core.Browser)),
		application.NewService(undo.NewUndoService(core.Undoing)),
		application.NewService(exchanges.NewExportService(core.Exchanges)),
		application.NewService(lookalikes.NewLookalikeService(core.Lookalikes)),
		application.NewService(app.NewFacesService(core)),
		application.NewService(app.NewRoleService(core)),
		application.NewService(undo.NewFileLogService(core.Undoing)),
		application.NewService(folderimport.NewFolderImportService(core.Importing)),
		application.NewService(datafolder.NewStorageService(core.Data)),
		application.NewService(outside.NewOutsideService(core.Outside)),
		application.NewService(palettes.NewPaletteService(core.Base, formats.App().Drawn)),
		application.NewService(sequencing.NewSequenceService(core.Sequencing)),
		application.NewService(filegrouping.NewFileGroupService(core.Base)),
		application.NewService(metafiles.NewMetadataService(core.Metafiles)),
		application.NewService(app.NewDescribeService(core)),
		application.NewService(app.NewDescriptionsService(core)),
		application.NewService(app.NewSuggestService(core)),
		application.NewService(app.NewServerService(core)),
		application.NewService(app.NewAssistantService(core)),
		application.NewService(app.NewPrivacyService(core)),
		application.NewService(app.NewWorkService(core)),
		application.NewService(updates.NewUpdatesService(core.Updates)),
		application.NewService(extensions.NewExtensionService(core.Extensions)),
		application.NewService(extensionmarket.NewExtensionMarketService(core.Market)),
	}
}

// ownPIDs are the app's processes the governor leaves out: this one, the
// worker, the processes they started as last looked up (the web view's
// among them), and the model servers that run now (ADR 0047 §12).
func (sh *shell) ownPIDs() []int { return append(sh.own.PIDs(), sh.servers.PIDs()...) }

// start runs the worker and the background jobs, in the order of the
// runner's plan (internal/app/job/jobplan.go), and walks every library folder
// again, as at each start.
func (sh *shell) start() {
	// First the formats the extensions make the pictures of: the scan gives
	// each file its kind by them (ADR 0072).
	if err := sh.core.LookAtPreviewFormats(context.Background()); err != nil {
		logger.Error("the formats of the extensions", "err", err)
	}
	// Before the backlog and the scan: the files a new stand-in adapter
	// reads are marked unread, and the scan's backlog takes them (ADR 0056).
	if err := sh.core.SweepStandIns(context.Background()); err != nil {
		logger.Error("read the files of the stand-in adapters again", "err", err)
	}
	sh.host.Start()
	if err := sh.manager.Start(context.Background()); err != nil {
		logger.Error("the model downloads and checks", "err", err)
	}
	if missing := sh.core.Runner.Missing(); len(missing) > 0 {
		logger.Error("no job was made for kinds the plan of the jobs names", "kinds", missing)
	}
	sh.core.Runner.Start()
	sh.core.LookForVideoTool()
	sh.core.Importing.TagLeftCopies() // of an import the app stopped in (ADR 0052 §3)
	sh.startTray()
	sh.startAssistants()
	sh.startMetrics()
	if err := sh.core.ScanLibrary(context.Background()); err != nil {
		logger.Error("list the library folders", "err", err)
	}
}

// startTray hands the tray the state of the background work before any
// event tells it.
func (sh *shell) startTray() {
	status, err := sh.core.JobStatus(context.Background())
	if err != nil {
		logger.Error("the tray: the jobs", "err", err)
	}
	sh.tray.state.Start(status, sh.core.Background(), sh.host.State().State)
}

// useDataFolder gives the core the data folder, has undo write its step lines and the changes seen outside the app to the file log, and removes
// the scratch files left when the app ended before they were done with.
func (sh *shell) useDataFolder(core *app.Core) {
	core.DataDir = sh.dataDir
	core.Folder = sh.folder
	core.StepLine = sh.gw.log.Step
	core.SeenOutside = sh.gw.log.Outside
	core.UseFileLog(sh.gw.log, sh.gw.setReads, sh.emit)
	app.DropStaleScratch(sh.dataDir)
}

// besideApp is the path of a program beside the running one, and whether
// it is there.
func besideApp(name string) (string, bool) {
	exe, err := os.Executable()
	if err != nil {
		return name, false
	}
	path := filepath.Join(filepath.Dir(exe), name)
	_, err = os.Stat(path)
	return path, err == nil
}
