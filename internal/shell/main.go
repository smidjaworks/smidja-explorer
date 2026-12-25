// Package shell is the desktop app: a Wails v3 window over the Go core.
// cmd/smidja-explorer calls Main.
//
// This file is the start: the lock of the one instance, the data folder and
// the checks of its databases, then the window's app. shell.go holds the
// shell and its assembly: the log, the asset routes, the stores, the
// services, the models and the worker's host.
//
// Also in this package: the parts made without Wails, each step taking what
// an earlier one made (assemble, built on a scratch folder by
// shell_test.go); the shutdown's order (quit.go); the files dropped in from
// Explorer (filedrop.go); the updates' address and key (updates.go); the
// pipe of MCP and smidja (assistants.go); the snapshots of the metrics in
// logs/metrics.jsonl, every five minutes and at quit (metrics.go); the
// databases' schemas read and their updates before the window (databases.go);
// the start-up window (startup.go); the main window, opened, closed while
// hidden and its place kept (window.go); the icon by the clock (tray.go);
// REFLIB_PLACES, the test folders (places.go), and REFLIB_BACKGROUND, the
// windows out of sight for a check (background.go); the app's children
// started with no window of their own (children.go); the web view kept off the network,
// under the page's policy and the canvases' (offline.go); the owner's files under the file log
// (gateway.go). The built UI and the tray's icons are embedded by frontend
// and build/tray, as an embed cannot reach a parent folder.
package shell

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"time"

	"reflib/frontend"
	"reflib/internal/api"
	"reflib/internal/app"
	"reflib/internal/app/feature/datafolder"
	"reflib/internal/applog"
	"reflib/internal/contracts"
	"reflib/internal/instance"
	"reflib/internal/library/sqlitelib"
	"reflib/internal/platform"
	"reflib/internal/sqlitedb"
	"reflib/internal/thumbs/sqlitethumbs"
	"reflib/internal/update"
	"reflib/internal/vectors/sqlitevec"

	"github.com/wailsapp/wails/v3/pkg/application"
)

var logger = applog.For("shell")

// version is the app's version (update.Version).
const version = update.Version

// appName is the app's name where Windows shows it: the window's title,
// the start-up window (ADR 0064).
const appName = instance.Title

// assets is the built UI, embedded by the frontend package.
var assets = frontend.Dist

func init() {
	// Registered events get typed bindings on the UI side. Each is its own
	// call with its name written out: the binding generator reads them so.
	application.RegisterEvent[api.WorkerState](api.EvWorkerState)
	application.RegisterEvent[api.AssistantState](api.EvAssistantChanged)
	application.RegisterEvent[api.ScanStatus](api.EvLibraryScan)
	application.RegisterEvent[api.IDsChanged](api.EvDirsChanged)
	application.RegisterEvent[api.IDsChanged](api.EvThumbsReady)
	application.RegisterEvent[api.IDsChanged](api.EvTagsChanged)
	application.RegisterEvent[api.IDsChanged](api.EvSourcesChanged)
	application.RegisterEvent[api.IDsChanged](api.EvDescriptions)
	application.RegisterEvent[api.IDsChanged](api.EvSequencesChanged)
	application.RegisterEvent[api.FilesChanged](api.EvFilesChanged)
	application.RegisterEvent[api.JobsProgress](api.EvJobsProgress)
	application.RegisterEvent[api.Activity](api.EvJobsActivity)
	application.RegisterEvent[api.ExtensionRan](api.EvExtensionRan) // a command of an extension ended (step 3.1)
	application.RegisterEvent[api.WorkNow](api.EvWorkNow)
	application.RegisterEvent[api.DescribeProgress](api.EvDescribeProgress)
	application.RegisterEvent[api.SuggestProgress](api.EvSuggestProgress)
	application.RegisterEvent[api.ComparisonProgress](api.EvComparisonProgress)
	application.RegisterEvent[api.BackgroundState](api.EvBackgroundState)
	application.RegisterEvent[api.Transfer](api.EvTransfer)
	application.RegisterEvent[api.ListingStatus](api.EvListingProgress)
	application.RegisterEvent[api.ThumbCleanup](api.EvThumbsCleanup)
	application.RegisterEvent[api.LibraryCopies](api.EvLibraryCopies)
	application.RegisterEvent[api.WalkStatus](api.EvWalkProgress)
	application.RegisterEvent[api.AppRequest](api.EvAppRequest)
	application.RegisterEvent[api.FileDrag](api.EvFileDrag)
	application.RegisterEvent[api.WebPictureDrop](api.EvWebPicture)
	application.RegisterEvent[api.Rev](api.EvPinsChanged)
	application.RegisterEvent[api.Rev](api.EvNsfwChanged)
	application.RegisterEvent[api.Rev](api.EvViewsChanged)
	application.RegisterEvent[api.Rev](api.EvStorageMeasured)
	application.RegisterEvent[api.Rev](api.EvCollectionsChanged)
	application.RegisterEvent[api.Rev](api.EvUndoChanged)
	application.RegisterEvent[api.Exchange](api.EvExchange)
	application.RegisterEvent[api.FileLogState](api.EvFileLog)
	application.RegisterEvent[api.FileLogReading](api.EvFileLogReading)
	application.RegisterEvent[api.LookProgress](api.EvCopyUp)
	application.RegisterEvent[api.FolderImport](api.EvFolderImport)
	application.RegisterEvent[api.FolderImportDrop](api.EvFolderImportDropped)
	application.RegisterEvent[api.CountsChanged](api.EvCountsChanged)
	application.RegisterEvent[api.SearchIndex](api.EvSearchIndex)
}

func init() {
	// The models, the model server, the app's updates and the videos' ffmpeg, then find similar and the look-alike
	// groups: a second init only to keep each short.
	application.RegisterEvent[api.ModelsChanged](api.EvModelsChanged)
	application.RegisterEvent[api.ServerStatus](api.EvServerChanged)
	application.RegisterEvent[api.UpdateStatus](api.EvUpdatesChanged)
	application.RegisterEvent[api.VideoSupport](api.EvVideoSupport) // the ffmpeg of the videos (ADR 0082)
	// Find similar and the look-alike groups (WP11c)
	application.RegisterEvent[api.Rev](api.EvLookalikesChanged)
	application.RegisterEvent[api.Rev](api.EvDescriptionGroupsChanged)
	application.RegisterEvent[api.FacesChange](api.EvFacesChanged) // the Faces view (ADR 0070)
	application.RegisterEvent[api.OutsideDrop](api.EvOutsideImage)
	application.RegisterEvent[api.ExtensionsChanged](api.EvExtensionsChanged)
	application.RegisterEvent[api.ExtensionDrop](api.EvExtensionDropped) // board 189, 3
	application.RegisterEvent[api.MarketDownload](api.EvMarketDownload)  // board 209
	application.RegisterEvent[api.MarketChecked](api.EvMarketChecked)    // board 210
}

// Main runs the app until it quits; cmd/smidja-explorer's main calls it.
func Main() {
	defer waitForNewCopy()
	plat, placed, err := placesFromEnv(platform.New())
	if err != nil {
		fatal("", "the places", err)
	}
	webView, ok := datafolder.WebView(plat)
	if !ok {
		return
	}
	folder, err := datafolder.Find(plat.DataDir)
	if err != nil {
		fatal("", "the data folder", err)
	}
	defaultDir := folder.Default
	sessions := datafolder.OpenSessions(folder.Path)
	gw := newGateway(folder.Path)
	defer gw.close()
	lang := datafolder.NewLanguageService(defaultDir, plat)
	// While another copy runs on the folder, nothing here looks at it, moves
	// it or changes its databases: run hands that copy the start.
	other := sessions.Now().Running(plat.ProcessRunning)
	if !other && (startupFirst(folder, sessions, lang) || databasesFirst(folder, plat, gw, sessions, lang)) {
		return
	}
	sh := &shell{dataDir: folder.Path, folder: folder, webView: webView, sessions: sessions, gw: gw, lang: lang, desk: platform.NewDesktop()}
	sh.skippedChecks = other
	if err := sh.run(plat, placed); err != nil {
		fatal(datafolder.LogDir(folder.Path), "run", err)
	}
}

// fatal logs why the app cannot go on, says it in a message box of the
// system, as there is no window to say it, and exits; deferred calls do not
// run. logDir is the folder of the log, empty when none is open. A run in
// the background shows nothing on the owner's screen.
func fatal(logDir, what string, err error) {
	logger.Error(what, "err", err)
	if !inBackground() {
		datafolder.CannotStart(platform.New(), logDir, err)
	}
	os.Exit(1)
}

// run makes the Wails app, builds the parts, opens the first window and
// runs until the app quits.
func (sh *shell) run(plat contracts.Platform, placed string) error {
	opts := sh.options()
	offlineWebView(&opts)
	backgroundApp(&opts, sh.dataDir)
	sh.wails = application.New(opts)
	if sh.skippedChecks && sh.checkAfterAll() {
		return nil
	}
	defer keepBehind(sh.desk)()
	sh.begin(placed)
	took := startTimes{began: time.Now()}
	if err := sh.build(plat); err != nil {
		return err
	}
	took.built = time.Now()
	sh.firstWindow(slices.Contains(os.Args[1:], app.TrayArg))
	took.opened = time.Now()
	sh.start()
	took.log(time.Now())
	err := sh.wails.Run()
	sh.shutdown() // once more, in case Run ended another way than Quit
	return err
}

// checkAfterAll starts the app again, with the checks of a start, when this
// copy holds the single instance although the marked process runs: another
// program has the process ID of a copy that ended, and what Main left to
// that copy was not done. It reports whether it did; else the app goes on
// as it is.
func (sh *shell) checkAfterAll() bool {
	if err := sh.sessions.Orphaned(); err != nil {
		logger.Error("correct the running marker", "err", err)
		return false
	}
	if err := startAgain(); err != nil {
		logger.Error("start the app again", "err", err)
		return false
	}
	return true
}

// startTimes are when the steps of the start ended, for the log: until the
// last of them the window is not on screen, and the owner sees nothing.
type startTimes struct{ began, built, opened time.Time }

// log writes how long each step took, the jobs started at now.
func (s startTimes) log(now time.Time) {
	ms := func(from, to time.Time) int64 { return to.Sub(from).Milliseconds() }
	logger.Info("ready to show the window", "ms", ms(s.began, now),
		"databases_and_parts_ms", ms(s.began, s.built), "window_ms", ms(s.built, s.opened), "jobs_ms", ms(s.opened, now))
}

// options are the Wails app's: the UI, the routes, one copy per data
// folder, and the tray once the window is closed.
func (sh *shell) options() application.Options {
	return application.Options{
		Name:        appName,
		Description: "File explorer and reference-image library",
		Logger:      sh.wailsLogger(),
		Assets: application.AssetOptions{
			Handler:    application.AssetFileServerFS(assets),
			Middleware: sh.routes,
		},
		MarshalError: api.MarshalAPIError,
		// One copy of the app per data folder: a second one shows the first
		// window and exits inside New, before it opens a database. One that
		// Windows starts in the tray shows nothing.
		SingleInstance: &application.SingleInstanceOptions{
			UniqueID: instance.ID(sh.dataDir),
			OnSecondInstanceLaunch: func(d application.SecondInstanceData) {
				if !slices.Contains(d.Args, app.TrayArg) {
					go sh.showWindow()
				}
			},
		},
		// The app goes on in the tray with no window (ADR 0040).
		Windows:    application.WindowsOptions{DisableQuitOnLastWindowClosed: true},
		OnShutdown: sh.shutdown,
	}
}

// begin starts the log and sets the running marker, past the single
// instance: this copy is the one that runs. placed is what REFLIB_PLACES
// named, for the log.
func (sh *shell) begin(placed string) {
	sh.startLog()
	if err := sh.sessions.Begin(os.Getpid()); err != nil {
		logger.Error("set the running marker", "err", err)
	}
	logger.Info("web view", "version", sh.webView)
	if placed != "" {
		logger.Info("places from REFLIB_PLACES only", "places", placed)
	}
	if err := sh.folder.Settle(); err != nil {
		logger.Error("forget the data folder's last move", "err", err)
	}
}

// stores are the databases of the data folder, open.
type stores struct {
	lib     *sqlitelib.Library
	thumbs  *sqlitethumbs.Store
	vectors *sqlitevec.Store
	texts   *sqlitevec.Store // textvectors.db: the descriptions' vectors
	// remade says which of the files that are made again were damaged and
	// set aside, and an empty one started.
	remade remade
}

// remade says which damaged files the start set aside and made again
// empty, for the toasts of board 44.
type remade struct {
	thumbs  bool // thumbs.db
	vectors bool // vectors.db
}

// openStores opens library.db, thumbs.db and vectors.db in the data folder.
func openStores(ctx context.Context, dir string) (stores, error) {
	lib, err := openLibrary(ctx, dir)
	if err != nil {
		return stores{}, err
	}
	thumbs, thumbsRemade, err := openRemakeable(ctx, filepath.Join(dir, sqlitethumbs.FileName), sqlitethumbs.Open)
	if err != nil {
		_ = lib.Close()
		return stores{}, fmt.Errorf("open the thumbnails in %s: %w", dir, err)
	}
	vecs, vecsRemade, err := openRemakeable(ctx, filepath.Join(dir, sqlitevec.FileName), sqlitevec.Open)
	if err != nil {
		_ = thumbs.Close()
		_ = lib.Close()
		return stores{}, fmt.Errorf("open the embeddings in %s: %w", dir, err)
	}
	texts, _, err := openRemakeable(ctx, filepath.Join(dir, sqlitevec.TextFileName), sqlitevec.Open)
	if err != nil {
		_ = vecs.Close()
		_ = thumbs.Close()
		_ = lib.Close()
		return stores{}, fmt.Errorf("open the descriptions' embeddings in %s: %w", dir, err)
	}
	again := remade{thumbs: thumbsRemade, vectors: vecsRemade}
	return stores{lib: lib, thumbs: thumbs, vectors: vecs, texts: texts, remade: again}, nil
}

// openRemakeable opens thumbs.db or vectors.db. One that SQLite says is
// damaged can be made again (ADR 0027, 0031, 0046): it is set aside, never
// deleted, and an empty one takes its place, which the background work
// fills. The bool says that happened.
func openRemakeable[S any](ctx context.Context, path string, open func(context.Context, string) (S, error)) (S, bool, error) {
	store, err := open(ctx, path)
	if err == nil || !sqlitedb.IsCorrupt(err) {
		return store, false, err
	}
	name := filepath.Base(path)
	logger.Error("damaged", "file", name, "err", err)
	aside, err := sqlitedb.SetAside(path, time.Now())
	if err != nil {
		return store, false, err
	}
	logger.Warn("set aside; what it held is made again", "file", name, "aside", aside)
	store, err = open(ctx, path)
	return store, err == nil, err
}

// openLibrary opens library.db. Jobs left running by an unclean exit go back
// in the queue.
func openLibrary(ctx context.Context, dir string) (*sqlitelib.Library, error) {
	lib, err := sqlitelib.Open(ctx, filepath.Join(dir, sqlitelib.FileName))
	if err != nil {
		return nil, fmt.Errorf("open the library in %s: %w", dir, err)
	}
	if err := lib.ResetRunning(ctx); err != nil {
		_ = lib.Close()
		return nil, err
	}
	return lib, nil
}
