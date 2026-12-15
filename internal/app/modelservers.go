package app

import (
	"cmp"
	"context"
	"errors"
	"io"
	"os/exec"
	"slices"
	"sync"
	"sync/atomic"
	"time"

	"reflib/internal/api"
	"reflib/internal/models"
	"reflib/internal/models/serve"

	c "reflib/internal/contracts"
)

// The model servers (ADR 0059 §2, board 84): the description model and the
// text model run in llama-server, one process per model, which the app
// starts on a loopback address when there is work, stops when the work is
// done, and has stopped by the governor's hold of heavy work like the
// taggers (serve.HoldServer). Or the owner's own server, at an address on
// this computer kept in the settings, takes every such model: the app
// never starts or stops it, and its requests wait while heavy work is held.

// The settings of the owner's server: its address (empty or missing runs
// the app's own) and the API key its requests carry (empty sends none).
// The key is stored like the other settings and never logged.
const (
	settingServerAddress = "models.serverAddress"
	settingServerKey     = "models.serverKey"
)

// serverIdle is how long the app's server is left after it was last asked
// to start before the end of the work stops it: a sentence searched a
// moment ago is not stopped under its answer.
const serverIdle = time.Minute

// ModelServers makes and keeps the servers the models in roles run on.
// The zero value is not usable; call NewModelServers.
type ModelServers struct {
	lib c.SettingsStore
	// Program is llama-server's program as installed and ready, and the
	// folders its libraries are loaded from (the GPU pack's): the models
	// folder's. nil, or a program that is not there, starts none.
	Program func() (exe string, libs []string)
	// Logs takes the servers' output a line at a time; nil drops it.
	Logs io.Writer
	// Prepare is given each server's command before it starts: the
	// platform's WindowlessChild. nil leaves it as it is.
	Prepare func(*exec.Cmd)
	// Bind is told each server's process ID once it started: the
	// platform's BindLifetime, so it dies with the app. nil binds none.
	Bind func(pid int) error
	// Listener says which process listens on a port: the platform's
	// ListenerOn, so no other program is taken for a server. nil believes
	// whoever answers.
	Listener func(port int) (pid int, err error)
	// CanLoad is the governor's word on the card's memory before a server
	// loads its model; nil lets it load.
	CanLoad func(needMB int) (bool, string)
	// FreeCard frees the card of the app's own worker, once its batch in
	// flight has ended: the models it keeps loaded while it waits for
	// work leave room for a server's model that CanLoad found too little
	// room for. The next look at the card, a moment later, lets the
	// server start. nil frees nothing.
	FreeCard func()
	// Imager makes the image a captioner is sent: the worker's thumbnail.
	Imager models.Imager
	// Changed is told the owner's server changed: the registry is built
	// again with the server in use. nil tells no one.
	Changed func()
	// OnChange is told when one of the app's servers starts, gets ready,
	// ends or is stopped: the server.changed event. nil tells no one.
	OnChange func()

	mu  sync.Mutex
	own *serve.OwnServer      // the owner's server, while an address is set
	key string                // the owner's server's API key
	app map[string]*appServer // the app's servers, by model ID
	// checks are the app's servers made for an install check alone, until
	// the check stops them: their processes are the app's too (PIDs).
	checks []*serve.LlamaServer
	clock  func() time.Time
	stops  group // the servers stopped on their own goroutine; StopAll waits for them
	// freeing says FreeCard runs, so a server that waits asks it once.
	freeing atomic.Bool
}

// NewModelServers keeps the owner's address in lib.
func NewModelServers(lib c.SettingsStore) *ModelServers {
	return &ModelServers{lib: lib, app: map[string]*appServer{}, clock: time.Now}
}

// Load reads the owner's address and key from the settings. An address
// that is no longer taken (not on this computer) is left unused and
// logged.
func (s *ModelServers) Load(ctx context.Context) error {
	key, err := readSetting[string](ctx, s.lib, settingServerKey)
	if err != nil {
		return err
	}
	addr, err := readSetting[string](ctx, s.lib, settingServerAddress)
	if err != nil {
		return err
	}
	s.mu.Lock()
	s.key = key
	s.mu.Unlock()
	if addr == "" {
		return nil
	}
	own, err := serve.NewOwnServer(addr, key)
	if err != nil {
		serversLog.Error("the address in the settings", "err", err)
		return nil
	}
	s.mu.Lock()
	s.own = own
	s.mu.Unlock()
	return nil
}

// Address is the owner's server's address, "" while the app runs its own.
func (s *ModelServers) Address() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.own == nil {
		return ""
	}
	return s.own.BaseURL()
}

// KeySet says whether the owner gave an API key for their server.
func (s *ModelServers) KeySet() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.key != ""
}

// SetAddress makes the owner's server at addr the one every model a
// server runs uses, or the app's own again for "". An address not on this
// computer is refused (serve.ErrRemoteServer). The app's servers stop,
// and the registry is built again.
func (s *ModelServers) SetAddress(ctx context.Context, addr string) error {
	var own *serve.OwnServer
	if addr != "" {
		var err error
		if own, err = serve.NewOwnServer(addr, s.ownKey()); err != nil {
			return err
		}
		addr = own.BaseURL()
	}
	if err := writeSetting(ctx, s.lib, settingServerAddress, addr); err != nil {
		return err
	}
	s.mu.Lock()
	s.own = own
	s.mu.Unlock()
	s.Reset(ctx) // not StopAll: that ends the group, and nothing would start again
	s.tellChanged()
	return nil
}

// SetKey keeps the API key the owner's server takes, "" for none; the
// owner's server in use carries it from now on.
func (s *ModelServers) SetKey(ctx context.Context, key string) error {
	if err := writeSetting(ctx, s.lib, settingServerKey, key); err != nil {
		return err
	}
	s.mu.Lock()
	s.key = key
	var err error
	if s.own != nil {
		s.own, err = serve.NewOwnServer(s.own.BaseURL(), key)
	}
	s.mu.Unlock()
	if err != nil {
		return err
	}
	s.tellChanged()
	return nil
}

func (s *ModelServers) ownKey() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.key
}

// tellChanged has the registry built again with the server in use.
func (s *ModelServers) tellChanged() {
	if s.Changed != nil {
		s.Changed()
	}
}

// Own is the owner's server while an address is set.
func (s *ModelServers) Own() (*serve.OwnServer, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.own, s.own != nil
}

// Run is the registry's runner of a model a server runs: its captioner or
// text embedder on the owner's server, or on the app's server of it.
func (s *ModelServers) Run(m models.ServerModel) (models.Served, error) {
	srv := s.serverOf(m)
	entry := m.Entry.ServerRunner(m.Dir)
	switch entry.Info.Producer {
	case c.ProducerCaptioner:
		return models.Served{
			Captioner: serve.NewServerCaptioner(entry, srv, s.Imager), Server: srv,
			Resolver: serve.NewServerResolver(entry, srv), Matcher: serve.NewServerMatcher(entry, srv, s.Imager),
		}, nil
	case c.ProducerEmbedder:
		return models.Served{Embedder: serve.NewServerEmbedder(entry, srv, nil), Server: srv}, nil
	}
	return models.Served{}, errors.New("a model a server runs is a captioner or a text embedder")
}

// serverOf is the server the model runs on: the owner's, or the app's of
// it, made once per model and folder.
func (s *ModelServers) serverOf(m models.ServerModel) c.ModelServer {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.own != nil {
		return s.own
	}
	if a, ok := s.app[m.Entry.ID]; ok && a.dir == m.Dir {
		return a
	}
	a := s.newAppServer(m)
	if old, ok := s.app[m.Entry.ID]; ok {
		s.stopLater(old) // its folder moved: the old one goes
	}
	s.app[m.Entry.ID] = a
	return a
}

// newAppServer is the app's server of a model, not started. s.mu is held.
func (s *ModelServers) newAppServer(m models.ServerModel) *appServer {
	return &appServer{
		model: m.Entry.ID, dir: m.Dir, vramMB: m.Entry.VRAMMB, program: s.Program, canLoad: s.canLoad, clock: s.clock,
		cfg: s.llamaConfig(m.Entry, m.Dir),
	}
}

// llamaConfig is how the app runs llama-server for the entry's model in
// dir; its program and libraries are filled in when it starts.
func (s *ModelServers) llamaConfig(e models.CatalogueEntry, dir string) serve.LlamaConfig {
	logs := s.Logs
	if logs == nil {
		logs = io.Discard
	}
	return serve.LlamaConfig{
		Entry: e, Dir: dir, Logs: logs, Prepare: s.Prepare, Bind: s.Bind, Listener: s.Listener,
		OnChange: func() {
			if s.OnChange != nil {
				s.OnChange()
			}
		},
	}
}

// ForCheck is the server the check of a model llama-server runs is made
// on at install (modelmanager.Manager.ServerFor): the owner's, or a
// server of the app's made for the check alone, which the check stops; or
// the detail it waits with: llama-server not ready, or the card's memory.
func (s *ModelServers) ForCheck(e models.CatalogueEntry, dir string) (c.ModelServer, string) {
	if own, ok := s.Own(); ok {
		return own, ""
	}
	exe, libs := s.program()
	if !models.ProgramThere(exe) {
		return nil, models.DetailWaitingServer
	}
	if ok, why := s.canLoad(e.VRAMMB); !ok {
		return nil, models.DetailWaiting + why
	}
	cfg := s.llamaConfig(e, dir)
	cfg.Exe, cfg.Libs = exe, libs
	return s.forCheck(serve.NewLlamaServer(cfg)), ""
}

// checkServer is a server of the app's made for one install check: its
// process is among the app's (PIDs) from its start until the check stops
// it, so the governor never takes its use of the card for another
// program's (gpu_busy).
type checkServer struct {
	*serve.LlamaServer
	forget func()
}

// Stop ends the server and forgets it.
func (k checkServer) Stop(ctx context.Context) error {
	defer k.forget()
	return k.LlamaServer.Stop(ctx)
}

// forCheck keeps srv among the check servers until it is stopped.
func (s *ModelServers) forCheck(srv *serve.LlamaServer) checkServer {
	s.mu.Lock()
	s.checks = append(s.checks, srv)
	s.mu.Unlock()
	return checkServer{LlamaServer: srv, forget: func() {
		s.mu.Lock()
		s.checks = slices.DeleteFunc(s.checks, func(k *serve.LlamaServer) bool { return k == srv })
		s.mu.Unlock()
	}}
}

// canLoad is CanLoad, the governor's word on the card's memory for a
// model of the app's servers; while it is no, the app's own worker is
// asked to free the card (FreeCard), so the models it keeps loaded do not
// hold the server back for good.
func (s *ModelServers) canLoad(needMB int) (bool, string) {
	if s.CanLoad == nil {
		return true, ""
	}
	ok, why := s.CanLoad(needMB)
	if !ok {
		s.freeCard()
	}
	return ok, why
}

// freeCard runs FreeCard on a goroutine StopAll waits for, unless it
// runs already.
func (s *ModelServers) freeCard() {
	if s.FreeCard == nil || !s.freeing.CompareAndSwap(false, true) {
		return
	}
	if !s.stops.Go(func(context.Context) {
		defer s.freeing.Store(false)
		s.FreeCard()
	}) {
		s.freeing.Store(false)
	}
}

// program is llama-server's program and libraries now; "" for none.
func (s *ModelServers) program() (string, []string) {
	if s.Program == nil {
		return "", nil
	}
	return s.Program()
}

// Keep stops the app's servers of models the registry no longer has, and
// forgets them: a role changed, a model was removed.
func (s *ModelServers) Keep(reg *models.Registry) {
	in := reg.Servers()
	s.mu.Lock()
	var gone []*appServer
	for id, a := range s.app {
		if !slices.Contains(in, c.ModelServer(a)) {
			gone = append(gone, a)
			delete(s.app, id)
		}
	}
	s.mu.Unlock()
	for _, a := range gone {
		s.stopLater(a)
	}
}

// stopLater stops a on a goroutine StopAll waits for; after StopAll, on
// the caller's.
func (s *ModelServers) stopLater(a *appServer) {
	if !s.stops.Go(func(context.Context) { stopServer(a, "") }) {
		stopServer(a, "")
	}
}

// Stop ends every server the app runs: the governor's hold of heavy work
// (through serve.HoldServer). The owner's is left alone.
func (s *ModelServers) Stop(ctx context.Context) error {
	return s.stopEvery(ctx, api.ServerStopHeld)
}

// StopNow is Stop on the owner's word (board 84): each server starts again
// with the next batch.
func (s *ModelServers) StopNow(ctx context.Context) error {
	return s.stopEvery(ctx, api.ServerStopByYou)
}

// stopEvery stops each of the app's servers, saying why.
func (s *ModelServers) stopEvery(ctx context.Context, why string) error {
	var errs []error
	for _, a := range s.appServers() {
		errs = append(errs, a.stopFor(ctx, why))
	}
	return errors.Join(errs...)
}

// StartNow starts each of the app's servers of the models in roles, on
// goroutines of their own (board 84's Start): a start takes up to two
// minutes, and the server.changed events say how it goes. A start that
// fails is logged; the state says why.
func (s *ModelServers) StartNow() {
	for _, a := range s.appServers() {
		s.stops.Go(func(ctx context.Context) {
			if err := a.Start(ctx); err != nil {
				serversLog.Error("the model server", "model", a.model, "err", err)
			}
		})
	}
}

// StopAll is Stop with its error logged, at the app's end: it also waits
// for the servers being stopped on their own goroutines.
func (s *ModelServers) StopAll(ctx context.Context) {
	if err := s.stopEvery(ctx, ""); err != nil {
		serversLog.Error("stopping the model servers", "err", err)
	}
	s.stops.Stop()
}

// KillAll kills each of the app's servers and waits for none of them: the
// app's end, when its parts did not stop in time.
func (s *ModelServers) KillAll() {
	ctx, cancel := context.WithCancel(context.Background())
	cancel() // LlamaServer.Stop kills first, then stops waiting at once
	_ = s.stopEvery(ctx, "")
}

// Reset stops each of the app's servers, which forgets a server's two
// ends: "Start again".
func (s *ModelServers) Reset(ctx context.Context) {
	if err := s.stopEvery(ctx, ""); err != nil {
		serversLog.Error("stopping the model servers", "err", err)
	}
}

// StopIdle stops the app's servers not asked to start for serverIdle:
// the work is done (board 84), which frees the card at once.
func (s *ModelServers) StopIdle() {
	for _, a := range s.appServers() {
		if a.idleFor() >= serverIdle {
			stopServer(a, api.ServerStopIdle)
		}
	}
}

func (s *ModelServers) appServers() []*appServer {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]*appServer, 0, len(s.app))
	for _, a := range s.app {
		out = append(out, a)
	}
	slices.SortFunc(out, func(a, b *appServer) int { return cmp.Compare(a.model, b.model) })
	return out
}

// PIDs are the processes of the app's servers that run now, those of the
// install checks among them: the governor leaves them out of the card's
// other users at once, before its look at the app's children finds them
// (ADR 0047 §12).
func (s *ModelServers) PIDs() []int {
	var pids []int
	for _, a := range s.appServers() {
		if pid := a.facts().PID; pid != 0 {
			pids = append(pids, pid)
		}
	}
	s.mu.Lock()
	checks := slices.Clone(s.checks)
	s.mu.Unlock()
	for _, k := range checks {
		if pid := k.PID(); pid != 0 {
			pids = append(pids, pid)
		}
	}
	return pids
}

var _ serve.Stopper = (*ModelServers)(nil)

// UseGovernor has the governor stop the app's servers when heavy work
// becomes held, which frees the card (ADR 0008, 0059 §2).
func (s *ModelServers) UseGovernor(g c.Governor) {
	serve.HoldServer(g, s, func(err error) { serversLog.Error("the model servers, held", "err", err) })
}

// UseServers has the models a server runs use servers: the governor
// stops the app's when heavy work becomes held and says whether the card
// has the memory to start one, a change of roles stops those no longer in
// one, a new address of the owner's builds the registry again, the end of
// the describe work stops them (board 84), and each change of one of the
// app's servers is sent to the UI. Call it before UseModels, which builds
// the registry.
func (k *Core) UseServers(roles *ModelRoles, s *ModelServers) {
	k.Servers = s
	if k.Governor != nil {
		s.UseGovernor(k.Governor)
		s.CanLoad = k.Governor.CanLoad
	}
	roles.OnChange(s.Keep)
	s.Changed = func() {
		if err := roles.Rebuild(context.Background()); err != nil {
			serversLog.Error("the models in their roles", "err", err)
		}
	}
	s.OnChange = k.sendServer
}

// stopServer stops a's server, saying why, its error logged.
func stopServer(a *appServer, why string) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	if err := a.stopFor(ctx, why); err != nil {
		serversLog.Error("the model server", "model", a.model, "err", err)
	}
}
