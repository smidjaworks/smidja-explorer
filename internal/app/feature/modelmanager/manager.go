package modelmanager

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"sync"
	"time"

	"reflib/internal/api"
	"reflib/internal/app/event"
	c "reflib/internal/contracts"
	"reflib/internal/models"
	"reflib/internal/models/fetch"
	"reflib/internal/worker"
)

// Store is what the manager keeps in library.db: the models' rows and
// roles, and the settings (the models folder, the delete switch).
type Store interface {
	c.ModelStore
	c.SettingsStore
}

// Runtime is the part of the supervised worker the manager drives:
// *worker.Supervisor. It loads the runtime and a model for the known-answer
// check, unloads a model before its files go, and restarts the worker
// without the runtime before the folder moves.
type Runtime interface {
	models.Worker
	LoadRuntime(ctx context.Context, p c.LoadRuntimeParams) (c.LoadRuntimeResult, error)
	UnloadModel(ctx context.Context, model string) error
	RestartWithoutRuntime(ctx context.Context) error
	RetryModel(model string)
	SetPack(p c.LoadRuntimeParams)
	State() worker.State
}

var _ Runtime = (*worker.Supervisor)(nil)

// Manager downloads, checks, moves and removes the models and the runtime
// pack (ADR 0014, 0047 §4, §11, §16). There is one; it is a struct, not an
// interface. Its tests run it against a local HTTP server.
type Manager struct {
	store Store
	plat  c.Platform
	files c.Files // the models folder is the app's own: the audit passes it by (ADR 0050 §6)
	// appRun names the actions of the manager's changes and of what it
	// shows in the file manager.
	appRun *c.Run
	cat    models.Catalogue // the built-in one, or merged with a fetched one
	http   *http.Client

	builtIn models.Catalogue
	upd     updateState
	checkMu sync.Mutex // one fetch of the catalogue at a time
	dataDir string     // where the fetched catalogue is kept; "" keeps none

	// ProgramDir is the folder of smidja-explorer.exe, where the default models
	// folder is.
	ProgramDir string
	// Runtime is the running worker's supervisor; nil, or a nil result,
	// while there is none.
	Runtime func() Runtime
	// Emit sends an event to the UI; nil sends none.
	Emit func(name string, data any)
	// CanLoad is the governor's: whether a model needing that much of the
	// card's memory may load now. nil lets it.
	CanLoad func(needMB int) (bool, string)
	// StateChanged is told after a model's state or a role changed: the
	// registry is built again. nil tells nothing.
	StateChanged func()
	// ServerFor is the server a model llama-server runs is checked on at
	// install (the app's, started for the check, or the owner's), or the
	// detail the check waits with; nil checks none: they wait.
	ServerFor func(e models.CatalogueEntry, dir string) (srv c.ModelServer, wait string)
	// Imager makes the images a description model is checked with: the
	// worker's thumbnail.
	Imager models.Imager
	// OwnServer says whether the owner's own model server is set: a model
	// llama-server runs then runs there, and needs nothing of this
	// computer's card (board 175). nil is never.
	OwnServer func() bool
	// StopServers stops the app's model servers before llama-server's
	// files or a model it runs are moved or removed. nil stops none.
	StopServers func(ctx context.Context) error
	// StopVideos has the videos no longer read with the video pack, and
	// waits for what reads one, before its files are moved or removed. nil
	// stops none.
	StopVideos func(ctx context.Context) error
	// VideosChanged is told when the video pack is there, gone or moved:
	// ffmpeg is looked for again. nil tells nothing.
	VideosChanged func()
	// Sent is told each request to the internet, for Privacy › Sent
	// (board 131): what it was (api.SentCatalogue, api.SentModelDownload),
	// the address asked, the one the answer came from after redirects, and
	// what it got. nil tells none.
	Sent func(what, asked, answered, got string)
	// Libraries is the library folders' paths, which the models folder
	// never meets (board 160); nil meets none.
	Libraries    func(ctx context.Context) ([]string, error)
	clock        func() time.Time
	sameDrive    func(a, b string) bool // whether a rename moves a folder between a and b
	saveEvery    time.Duration          // how often a download's progress is stored
	emitEvery    time.Duration          // and sent
	stallTimer   fetch.AfterFunc        // starts a download's stall watch; nil for time.AfterFunc
	catalogueFor time.Duration          // the longest a fetch of the catalogue takes; zero for catalogueTime
	checkRetry   time.Duration          // how long a check that waits waits; zero for checkRetry
	mu           sync.Mutex
	jobs         map[string]*job // downloads and checks running, by model ID
	fetching     string          // the download from the queue that runs; "" for none
	pumpMu       sync.Mutex      // one look at the queue at a time
	moving       bool
	revs         event.Sequence // the row is read and numbered under one lock
	wg           sync.WaitGroup
	packMu       sync.Mutex // one check of the pack's files at a time
	stopped      bool
	stopOnce     sync.Once
	baseCtx      context.Context
	cancelBase   context.CancelFunc
}

// job is a download or a check running in the background.
type job struct {
	cancel context.CancelFunc
	done   chan struct{}
}

// NewManager makes the manager over the built-in catalogue.
func NewManager(store Store, plat c.Platform, files c.Files, programDir string, run *c.Run) (*Manager, error) {
	cat, err := models.BuiltIn()
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithCancel(context.Background())
	return &Manager{
		store: store, plat: plat, files: files, appRun: run, cat: cat, builtIn: cat, http: fetch.ExternalClient(plat), ProgramDir: programDir,
		clock: time.Now, sameDrive: sameVolume, saveEvery: 2 * time.Second, emitEvery: 500 * time.Millisecond,
		jobs: map[string]*job{}, baseCtx: ctx, cancelBase: cancel,
	}, nil
}

// Catalogue is the catalogue in use.
func (m *Manager) Catalogue() models.Catalogue {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.cat
}

// Start goes on with what was under way when the app last closed: a
// download that was running goes on first, the queue after it, a check
// that had not ended runs again. A paused download stays paused.
func (m *Manager) Start(ctx context.Context) error {
	m.retireVideoPacks(ctx) // one the app closed on after its update was ready
	rows, err := m.store.Models(ctx)
	if err != nil {
		return err
	}
	for _, row := range rows {
		switch row.State {
		case c.ModelDownloading:
			m.queue(ctx, row.ID, queueFirst)
		case c.ModelChecking:
			m.begin(row.ID, m.checkJob)
		}
	}
	m.pump(ctx)
	return nil
}

// Stop ends the downloads and checks, keeping their parts and their
// state, and waits for them.
func (m *Manager) Stop() {
	m.stopOnce.Do(func() {
		m.mu.Lock()
		m.stopped = true
		m.mu.Unlock()
		m.cancelBase()
		m.wg.Wait()
	})
}

// begin runs work for a model in the background, unless something runs
// for it already; it reports whether the work started.
func (m *Manager) begin(id string, work func(ctx context.Context, id string) error) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.stopped || m.jobs[id] != nil {
		return false
	}
	ctx, cancel := context.WithCancel(m.baseCtx)
	j := &job{cancel: cancel, done: make(chan struct{})}
	m.jobs[id] = j
	m.wg.Add(1)
	go func() {
		defer m.wg.Done()
		defer close(j.done)
		defer cancel()
		err := work(ctx, id)
		m.mu.Lock()
		delete(m.jobs, id)
		m.mu.Unlock()
		if err != nil && !errors.Is(err, context.Canceled) {
			logger.Error("model job failed", "model", id, "err", err)
		}
		m.changed(id)
		m.pump(m.baseCtx)
	}()
	return true
}

// halt cancels a model's work and waits for it. It reports whether any
// ran.
func (m *Manager) halt(id string) bool {
	m.mu.Lock()
	j := m.jobs[id]
	m.mu.Unlock()
	if j == nil {
		return false
	}
	j.cancel()
	<-j.done
	return true
}

// running says whether work runs for a model.
func (m *Manager) running(id string) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.jobs[id] != nil
}

// runtime is the running worker, or nil.
func (m *Manager) runtime() Runtime {
	if m.Runtime == nil {
		return nil
	}
	return m.Runtime()
}

// changed tells the UI a model's row changed; "" for the folder or all.
func (m *Manager) changed(id string) {
	if m.Emit == nil {
		return
	}
	m.revs.Send(m.Emit, api.EvModelsChanged, func(rev api.Rev) (any, bool) {
		ev := api.ModelsChanged{ID: id, Rev: rev}
		if id != "" {
			if row, err := m.store.Model(context.Background(), id); err == nil {
				ev.State, ev.Done, ev.Total = string(row.State), row.BytesDone, row.BytesTotal
			}
		}
		return ev, true
	})
}

// installed is a model's row and its entry as installed.
func (m *Manager) installed(ctx context.Context, id string) (c.InstalledModel, models.CatalogueEntry, error) {
	row, err := m.store.Model(ctx, id)
	if err != nil {
		return c.InstalledModel{}, models.CatalogueEntry{}, err
	}
	var e models.CatalogueEntry
	if err := json.Unmarshal(row.Manifest, &e); err != nil || e.ID == "" {
		return row, models.CatalogueEntry{}, errors.New(id + ": the manifest as installed cannot be read")
	}
	return row, e, nil
}

// setState stores a model's state and tells the UI.
func (m *Manager) setState(ctx context.Context, id string, state c.ModelState, detail string) {
	if err := m.store.SetModelState(context.WithoutCancel(ctx), id, state, detail); err != nil {
		logger.Error("storing the model state", "model", id, "state", state, "err", err)
	}
	m.changed(id)
	m.rolesChanged()
}

// rolesChanged tells StateChanged.
func (m *Manager) rolesChanged() {
	if m.StateChanged != nil {
		m.StateChanged()
	}
}

// tellSent tells Sent of a request, when there is one to tell.
func (m *Manager) tellSent(what, asked, answered, got string) {
	if m.Sent != nil {
		m.Sent(what, asked, answered, got)
	}
}

// sentDownload tells Sent of a request for a model's file, name.
func (m *Manager) sentDownload(asked, answered, name string, got fetch.Outcome) {
	m.tellSent(api.SentModelDownload, asked, answered, sentGot(name, got))
}

// sentGot is what a request got, as the sent list names it: the file's
// name, api.SentStopped for one stopped (a pause, the app closing),
// api.UpdateBadReply for an answer that was not the file, or
// api.UpdateUnreachable.
func sentGot(name string, got fetch.Outcome) string {
	switch got {
	case fetch.OutcomeFile:
		return name
	case fetch.OutcomeStopped:
		return api.SentStopped
	case fetch.OutcomeBadReply:
		return api.UpdateBadReply
	}
	return api.UpdateUnreachable
}
