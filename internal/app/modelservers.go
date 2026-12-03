package app

import (
	"cmp"
	"context"
	"errors"
	"io"
	"log"
	"os/exec"
	"slices"
	"sync"
	"time"

	"reflib/internal/models"

	c "reflib/internal/contracts"
)

// The model servers (ADR 0059 §2, board 84): the description model and the
// text model run in llama-server, one process per model, which the app
// starts on a loopback address when there is work, stops when the work is
// done, and has stopped by the governor's hold of heavy work like the
// taggers (models.HoldServer). Or the owner's own server, at an address on
// this computer kept in the settings, takes every such model: the app
// never starts or stops it, and its requests wait while heavy work is held.

// settingServerAddress is the owner's server's address; empty or missing
// runs the app's own.
const settingServerAddress = "models.serverAddress"

// serverIdle is how long the app's server is left after it was last asked
// to start before the end of the work stops it: a sentence searched a
// moment ago is not stopped under its answer.
const serverIdle = time.Minute

// The errors of a server the app runs before it starts.
var (
	// errNoProgram: llama-server is not in the models folder.
	errNoProgram = errors.New("llama-server is not in the models folder")
	// errServerMemory: the card has too little memory free for the model.
	errServerMemory = errors.New("the graphics card has too little memory free for the model")
)

// ModelServers makes and keeps the servers the models in roles run on.
// The zero value is not usable; call NewModelServers.
type ModelServers struct {
	lib c.SettingsStore
	// Exe is where llama-server.exe is now: in the models folder. nil, or
	// a file that is not there, starts none.
	Exe func() string
	// Logs takes the servers' output a line at a time; nil drops it.
	Logs io.Writer
	// Prepare is given each server's command before it starts: the
	// platform's HideConsole. nil leaves it as it is.
	Prepare func(*exec.Cmd)
	// Bind is told each server's process ID once it started: the
	// platform's BindLifetime, so it dies with the app. nil binds none.
	Bind func(pid int) error
	// CanLoad is the governor's word on the card's memory before a server
	// loads its model; nil lets it load.
	CanLoad func(needMB int) (bool, string)
	// Imager makes the image a captioner is sent: the worker's thumbnail.
	Imager models.Imager
	// Changed is told the owner's address changed: the registry is built
	// again with the server in use. nil tells no one.
	Changed func()

	mu    sync.Mutex
	own   *models.OwnServer     // the owner's server, while an address is set
	app   map[string]*appServer // the app's servers, by model ID
	clock func() time.Time
	stops group // the servers stopped on their own goroutine; StopAll waits for them
}

// NewModelServers keeps the owner's address in lib.
func NewModelServers(lib c.SettingsStore) *ModelServers {
	return &ModelServers{lib: lib, app: map[string]*appServer{}, clock: time.Now}
}

// Load reads the owner's address from the settings. An address that is no
// longer taken (not on this computer) is left unused and logged.
func (s *ModelServers) Load(ctx context.Context) error {
	addr, err := readSetting[string](ctx, s.lib, settingServerAddress)
	if err != nil || addr == "" {
		return err
	}
	own, err := models.NewOwnServer(addr)
	if err != nil {
		log.Printf("the model server: the address in the settings: %v", err)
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

// SetAddress makes the owner's server at addr the one every model a
// server runs uses, or the app's own again for "". An address not on this
// computer is refused (models.ErrRemoteServer). The app's servers stop,
// and the registry is built again.
func (s *ModelServers) SetAddress(ctx context.Context, addr string) error {
	var own *models.OwnServer
	if addr != "" {
		var err error
		if own, err = models.NewOwnServer(addr); err != nil {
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
	s.StopAll(ctx)
	if s.Changed != nil {
		s.Changed()
	}
	return nil
}

// Own is the owner's server while an address is set.
func (s *ModelServers) Own() (*models.OwnServer, bool) {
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
			Captioner: models.NewServerCaptioner(entry, srv, s.Imager), Server: srv,
			Resolver: models.NewServerResolver(entry, srv), Matcher: models.NewServerMatcher(entry, srv, s.Imager),
		}, nil
	case c.ProducerEmbedder:
		return models.Served{Embedder: models.NewServerEmbedder(entry, srv, nil), Server: srv}, nil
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
	exe := ""
	if s.Exe != nil {
		exe = s.Exe()
	}
	logs := s.Logs
	if logs == nil {
		logs = io.Discard
	}
	return &appServer{
		model: m.Entry.ID, dir: m.Dir, vramMB: m.Entry.VRAMMB, exe: exe, canLoad: s.CanLoad, clock: s.clock,
		srv: models.NewLlamaServer(models.LlamaConfig{Exe: exe, Entry: m.Entry, Dir: m.Dir, Logs: logs, Prepare: s.Prepare, Bind: s.Bind}),
	}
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
	if !s.stops.Go(func(context.Context) { stopServer(a) }) {
		stopServer(a)
	}
}

// Stop ends every server the app runs: the governor's hold of heavy work
// (through models.HoldServer), and the app's end. The owner's is left
// alone. It is a contracts.ModelServer only for HoldServer.
func (s *ModelServers) Stop(ctx context.Context) error {
	var errs []error
	for _, a := range s.appServers() {
		errs = append(errs, a.Stop(ctx))
	}
	return errors.Join(errs...)
}

// StopAll is Stop with its error logged, at the app's end: it also waits
// for the servers being stopped on their own goroutines.
func (s *ModelServers) StopAll(ctx context.Context) {
	if err := s.Stop(ctx); err != nil {
		log.Printf("the model servers: %v", err)
	}
	s.stops.Stop()
}

// StopIdle stops the app's servers not asked to start for serverIdle:
// the work is done (board 84), which frees the card at once.
func (s *ModelServers) StopIdle() {
	for _, a := range s.appServers() {
		if a.idleFor() >= serverIdle {
			stopServer(a)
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

// Start, Health and BaseURL make the set a contracts.ModelServer for
// HoldServer, which only stops it.
func (s *ModelServers) Start(context.Context) error  { return nil }
func (s *ModelServers) Health(context.Context) error { return nil }
func (s *ModelServers) BaseURL() string              { return "" }

var _ c.ModelServer = (*ModelServers)(nil)

// UseGovernor has the governor stop the app's servers when heavy work
// becomes held, which frees the card (ADR 0008, 0059 §2).
func (s *ModelServers) UseGovernor(g c.Governor) {
	models.HoldServer(g, s, func(err error) { log.Printf("the model servers, held: %v", err) })
}

// UseServers has the models a server runs use servers: the governor
// stops the app's when heavy work becomes held and says whether the card
// has the memory to start one, a change of roles stops those no longer in
// one, a new address of the owner's builds the registry again, and the
// end of the describe work stops them (board 84). Call it before
// UseModels, which builds the registry.
func (k *Core) UseServers(roles *ModelRoles, s *ModelServers) {
	k.Servers = s
	if k.Governor != nil {
		s.UseGovernor(k.Governor)
		s.CanLoad = k.Governor.CanLoad
	}
	roles.OnChange(s.Keep)
	s.Changed = func() {
		if err := roles.Rebuild(context.Background()); err != nil {
			log.Print("the models in their roles: ", err)
		}
	}
}

// stopServer stops a's server, its error logged.
func stopServer(a *appServer) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	if err := a.Stop(ctx); err != nil {
		log.Printf("the model server of %s: %v", a.model, err)
	}
}

// appServer is the app's llama-server of one model, with the checks
// before it starts: the program in place and the card's memory.
type appServer struct {
	model, dir, exe string
	vramMB          int
	canLoad         func(needMB int) (bool, string)
	srv             *models.LlamaServer
	clock           func() time.Time

	mu   sync.Mutex
	used time.Time // the last Start
}

// Start starts the server unless it runs, after its checks.
func (a *appServer) Start(ctx context.Context) error {
	a.mu.Lock()
	a.used = a.clock()
	a.mu.Unlock()
	if a.srv.BaseURL() != "" {
		return a.srv.Start(ctx)
	}
	if !models.ProgramThere(a.exe) {
		return errNoProgram
	}
	if a.canLoad != nil && a.srv.Failed() == nil {
		if ok, _ := a.canLoad(a.vramMB); !ok {
			return errServerMemory
		}
	}
	return a.srv.Start(ctx)
}

func (a *appServer) Stop(ctx context.Context) error   { return a.srv.Stop(ctx) }
func (a *appServer) Health(ctx context.Context) error { return a.srv.Health(ctx) }
func (a *appServer) BaseURL() string                  { return a.srv.BaseURL() }

var _ c.ModelServer = (*appServer)(nil)

// idleFor is how long since the server was last asked to start.
func (a *appServer) idleFor() time.Duration {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.clock().Sub(a.used)
}
