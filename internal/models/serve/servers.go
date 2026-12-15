package serve

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	c "reflib/internal/contracts"
	"reflib/internal/loopback"
	"reflib/internal/models"
	"reflib/internal/worker"
)

// The model servers (ADR 0059 §2): LlamaServer, which the app runs, and
// OwnServer, the owner's. Locality comes from the address (ADR 0016): the
// app runs its server on a loopback address, and takes only a loopback
// address of the owner's until the rules for a remote producer are built.

// The errors of a server.
var (
	// ErrServerStopped: the server the app runs is not running.
	ErrServerStopped = errors.New("models: the model server is not running")
	// ErrServerCrashed: it went away again after its one restart; it stays
	// down until it is stopped and started.
	ErrServerCrashed = errors.New("models: the model server went away twice")
	// ErrRemoteServer: an address of the owner's that is not on this
	// machine; nothing is sent elsewhere (ADR 0016).
	ErrRemoteServer = errors.New("models: the model server's address is not on this machine")
)

// loopbackHost is where the app's own server listens.
const loopbackHost = "127.0.0.1"

// LlamaConfig is how the app runs llama-server for one model.
type LlamaConfig struct {
	Exe   string                // llama-server.exe, from its download
	Entry models.CatalogueEntry // the model's entry, with its server part
	Dir   string                // the model's folder
	Logs  io.Writer             // where its output goes, a line at a time
	// Prepare is given the command before it starts: the platform's
	// WindowlessChild. nil leaves it as it is.
	Prepare func(*exec.Cmd)
	// Bind is told the process ID once it started: the platform's
	// BindLifetime, so it dies with the app. nil binds none.
	Bind func(pid int) error
	// Listener says which process listens on a port of this computer: the
	// platform's ListenerOn, so another program that took the port is never
	// taken for the server. nil, or an error, believes whoever answers.
	Listener func(port int) (pid int, err error)
	// Ready is how long it may take to load the model and say it is
	// healthy; 0 is two minutes.
	Ready time.Duration
	// Libs are folders put first on its PATH: the GPU pack's, whose cuBLAS
	// llama-server's CUDA backend loads (the spike of phase 5, section 2).
	Libs []string
	// OnChange is told, on a goroutine of its own, when the server starts,
	// gets ready, ends by itself or is stopped. nil tells no one.
	OnChange func()
}

// LlamaServer is llama-server, run by the app on a loopback address with a
// free port: started by Start with the model's files from its entry,
// waited for until healthy, ended by Stop. When it goes away by itself it
// is started once again; a second time it stays down (ErrServerCrashed)
// until Stop.
type LlamaServer struct {
	cfg    LlamaConfig
	client *http.Client
	poll   time.Duration // between two health checks while it starts
	// freePort finds the port of each launch: loopback.FreePort.
	freePort func() (int, error)

	mu      sync.Mutex
	proc    *worker.Process
	port    int       // proc's, on loopbackHost
	base    string    // "http://127.0.0.1:port", while proc runs
	key     string    // the API key proc was started with
	since   time.Time // when proc started, then when it got ready
	ready   bool      // proc answered its health
	crashes int       // since Start: one is restarted, two stop it
	ended   int       // every time it went away by itself, for its facts
	failed  error     // why it stays down until Stop
}

var _ c.ModelServer = (*LlamaServer)(nil)

// NewLlamaServer is the server of cfg's model, not started.
func NewLlamaServer(cfg LlamaConfig) *LlamaServer {
	if cfg.Ready <= 0 {
		cfg.Ready = 2 * time.Minute
	}
	if cfg.Logs == nil {
		cfg.Logs = io.Discard
	}
	return &LlamaServer{cfg: cfg, client: loopbackClient(healthLimit), poll: 100 * time.Millisecond, freePort: loopback.FreePort}
}

// Start starts the server unless it runs, and waits until it is healthy.
// A server not healthy within the time to get ready is ended, so it holds
// no memory of the card: the next Start launches a new one.
func (s *LlamaServer) Start(ctx context.Context) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	s.mu.Lock()
	err := s.failed
	if err == nil && s.proc == nil {
		err = s.launch()
	}
	s.mu.Unlock()
	if err != nil {
		return err
	}
	p, err := s.waitHealthy(ctx)
	if errors.Is(err, context.DeadlineExceeded) && ctx.Err() == nil {
		s.end(p)
		return fmt.Errorf("%w: %w", ErrServerStopped, err)
	}
	if err == nil {
		s.gotReady(p)
	}
	return err
}

// gotReady marks p ready, the first time it answered.
func (s *LlamaServer) gotReady(p *worker.Process) {
	s.mu.Lock()
	first := s.proc == p && !s.ready
	if first {
		s.ready, s.since = true, time.Now()
	}
	s.mu.Unlock()
	if first {
		s.changed()
	}
}

// changed tells OnChange, on its own goroutine, so it may read the
// server's facts.
func (s *LlamaServer) changed() {
	if s.cfg.OnChange != nil {
		go s.cfg.OnChange()
	}
}

// end kills p, unless it is no longer the server's process, as one that
// never got ready; it is not counted as a crash.
func (s *LlamaServer) end(p *worker.Process) {
	s.mu.Lock()
	mine := p != nil && s.proc == p
	if mine {
		s.proc, s.base, s.key, s.ready = nil, "", "", false
	}
	s.mu.Unlock()
	if mine {
		p.Kill()
		s.changed()
	}
}

// launch starts the process on a free port and watches it. s.mu is held.
func (s *LlamaServer) launch() error {
	port, err := s.freePort()
	if err != nil {
		return err
	}
	key, err := newKey()
	if err != nil {
		return err
	}
	args := s.cfg.Entry.LlamaArgs(s.cfg.Dir, loopbackHost, port)
	p, err := worker.StartProcess("llama-server", s.cfg.Exe, args, s.cfg.Logs, s.prepare(key))
	if err != nil {
		return err
	}
	if s.cfg.Bind != nil {
		if err := s.cfg.Bind(p.PID()); err != nil {
			logger.Warn("bind llama-server to the app", "pid", p.PID(), "err", err)
		}
	}
	s.proc, s.base, s.key = p, "http://"+net.JoinHostPort(loopbackHost, strconv.Itoa(port)), key
	s.port, s.since, s.ready = port, time.Now(), false
	go s.watch(p)
	s.changed()
	return nil
}

// prepare is the command's preparation: the platform's, then the
// environment with the API key and the folders of Libs first on PATH.
// Each key is new, so a page that learned an old one learns nothing.
func (s *LlamaServer) prepare(key string) func(*exec.Cmd) {
	return func(cmd *exec.Cmd) {
		if s.cfg.Prepare != nil {
			s.cfg.Prepare(cmd)
		}
		env := append(cmd.Environ(), apiKeyVar+"="+key)
		if len(s.cfg.Libs) > 0 {
			path := append(slices.Clone(s.cfg.Libs), os.Getenv("PATH"))
			env = append(env, "PATH="+strings.Join(path, string(os.PathListSeparator)))
		}
		cmd.Env = env
	}
}

// apiKeyVar is the variable llama-server reads its API key from, so the key
// is never on its command line.
const apiKeyVar = "LLAMA_API_KEY"

// newKey is a random API key.
func newKey() (string, error) {
	b := make([]byte, 24)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

// watch waits for p to exit: by Stop, which has let go of it already, or
// by itself, when it is started once again, then left down.
func (s *LlamaServer) watch(p *worker.Process) {
	<-p.Done()
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.proc != p {
		return
	}
	s.proc, s.base, s.key, s.ready = nil, "", "", false
	s.crashes++
	s.ended++
	defer s.changed()
	if s.crashes > 1 {
		s.failed = errors.Join(ErrServerCrashed, p.Err())
		return
	}
	if err := s.launch(); err != nil {
		s.failed = err
	}
}

// errNotOurs: another program answers on the port the server was given;
// the server, which could not take it, is about to exit.
var errNotOurs = errors.New("models: another program answers on the model server's port")

// waitHealthy asks the server's health until it answers, it fails, or
// the time to get ready runs out. The process is the one asked last: one
// that went away meanwhile was started once again.
func (s *LlamaServer) waitHealthy(ctx context.Context) (*worker.Process, error) {
	ctx, cancel := context.WithTimeout(ctx, s.cfg.Ready)
	defer cancel()
	tick := time.NewTicker(s.poll)
	defer tick.Stop()
	for {
		p, err := s.healthy(ctx)
		if err == nil || errors.Is(err, ErrServerStopped) || errors.Is(err, ErrServerCrashed) {
			return p, err
		}
		select {
		case <-ctx.Done():
			return p, fmt.Errorf("models: the model server did not get ready: %w (%w)", ctx.Err(), err)
		case <-tick.C:
		}
	}
}

// healthy is Health of the process that runs now, its answer taken only
// when that process is the one listening on the port.
func (s *LlamaServer) healthy(ctx context.Context) (*worker.Process, error) {
	s.mu.Lock()
	p, port := s.proc, s.port
	s.mu.Unlock()
	if err := s.Health(ctx); err != nil {
		return p, err
	}
	s.mu.Lock()
	same := p != nil && s.proc == p
	s.mu.Unlock()
	if !same || !s.listens(p, port) {
		return p, errNotOurs
	}
	return p, nil
}

// listens says whether p is who listens on port, as far as the system
// tells.
func (s *LlamaServer) listens(p *worker.Process, port int) bool {
	if s.cfg.Listener == nil {
		return true
	}
	pid, err := s.cfg.Listener(port)
	if err != nil {
		logger.Warn("who listens on llama-server's port", "port", port, "err", err)
		return true
	}
	return pid == p.PID()
}

// Health asks llama-server's /health: 200 once the model is loaded.
func (s *LlamaServer) Health(ctx context.Context) error {
	s.mu.Lock()
	base, failed := s.base, s.failed
	s.mu.Unlock()
	switch {
	case failed != nil:
		return failed
	case base == "":
		return ErrServerStopped
	}
	return getOK(ctx, s.client, base+"/health", "")
}

// Stop ends the server and waits for it to exit; it may be started again,
// and a server left down by two crashes is then started afresh.
func (s *LlamaServer) Stop(ctx context.Context) error {
	s.mu.Lock()
	p := s.proc
	s.proc, s.base, s.key, s.ready, s.crashes, s.failed = nil, "", "", false, 0, nil
	s.mu.Unlock()
	if p == nil {
		return nil
	}
	defer s.changed()
	// llama-server has no request to end it, and Windows no signal a
	// console program without a console gets: it is killed, which loses
	// nothing, as it keeps nothing but the model it read.
	p.Kill()
	select {
	case <-p.Done():
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// BaseURL is the address of its OpenAI-style API while it runs.
func (s *LlamaServer) BaseURL() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.base == "" {
		return ""
	}
	return s.base + "/v1"
}

// APIKey is the key the running server was started with; "" when stopped.
func (s *LlamaServer) APIKey() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.key
}

// ServerFacts is what the app's server shows of itself (board 84).
type ServerFacts struct {
	PID   int       // 0 when it is not running
	Base  string    // "http://127.0.0.1:port" while it runs
	Ready bool      // it answered its health: running, else starting
	Since time.Time // when it got ready, or when it started while not yet
	Ended int       // the times it went away by itself
	// Failed is why it stays down until Stop, nil otherwise.
	Failed error
}

// Facts is the server now.
func (s *LlamaServer) Facts() ServerFacts {
	s.mu.Lock()
	defer s.mu.Unlock()
	f := ServerFacts{Base: s.base, Ready: s.ready, Ended: s.ended, Failed: s.failed}
	if s.proc != nil {
		f.PID, f.Since = s.proc.PID(), s.since
	}
	return f
}

// Ended is how many times the server went away by itself since it was
// made: each was started again once, or left it down.
func (s *LlamaServer) Ended() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.ended
}

// Failed is why the server stays down until Stop: it went away twice
// (ErrServerCrashed), or could not be started again; nil otherwise.
func (s *LlamaServer) Failed() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.failed
}

// PID is the running server's process ID, 0 when it is not running.
func (s *LlamaServer) PID() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.proc == nil {
		return 0
	}
	return s.proc.PID()
}

// OwnServer is a server the owner runs, at an address the owner gives: the
// app never starts or stops it; Start only checks it and Health asks its
// list of models.
type OwnServer struct {
	base   string
	key    string // the owner's API key for it; "" sends none
	client *http.Client
}

var _ c.ModelServer = (*OwnServer)(nil)

// NewOwnServer is the owner's server at base, its OpenAI-style API
// ("http://localhost:8080/v1"), its requests carrying key when it is set.
// An address not on this machine is ErrRemoteServer (ADR 0016).
func NewOwnServer(base, key string) (*OwnServer, error) {
	u, err := url.Parse(base)
	if err != nil || (u.Scheme != "http" && u.Scheme != models.SchemeHTTPS) || u.Host == "" {
		return nil, fmt.Errorf("models: %q is not a server's address", base)
	}
	if !loopback.Host(u.Hostname()) {
		return nil, fmt.Errorf("%w: %s", ErrRemoteServer, u.Hostname())
	}
	return &OwnServer{base: strings.TrimSuffix(base, "/"), key: key, client: loopbackClient(healthLimit)}, nil
}

// Start checks that the server answers.
func (s *OwnServer) Start(ctx context.Context) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	return s.Health(ctx)
}

// Stop leaves the owner's server alone.
func (s *OwnServer) Stop(context.Context) error { return nil }

// Health asks its list of models, which every OpenAI-style server has.
func (s *OwnServer) Health(ctx context.Context) error {
	return getOK(ctx, s.client, s.base+"/models", s.key)
}

func (s *OwnServer) BaseURL() string { return s.base }

func (s *OwnServer) APIKey() string { return s.key }
