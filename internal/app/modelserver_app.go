package app

import (
	"context"
	"errors"
	"sync"
	"time"

	"reflib/internal/models"
	"reflib/internal/models/serve"

	c "reflib/internal/contracts"
)

// The app's llama-server of one model (ADR 0059 §2, board 84): the checks
// before it starts (the program in place, the card's memory), the server
// itself, made again when llama-server's download changed, and why it
// last stopped, for its state in Settings › Models.

// The errors of a server the app runs before it starts.
var (
	// errNoProgram: llama-server is not ready in the models folder.
	errNoProgram = errors.New("llama-server is not in the models folder")
	// errServerMemory: the card has too little memory free for the model.
	errServerMemory = errors.New("the graphics card has too little memory free for the model")
)

// appServer is the app's llama-server of one model.
type appServer struct {
	model, dir string
	vramMB     int
	program    func() (string, []string)
	canLoad    func(needMB int) (bool, string)
	cfg        serve.LlamaConfig // its program and libraries filled in at each start
	clock      func() time.Time

	mu        sync.Mutex
	srv       *serve.LlamaServer // nil until it first starts
	used      time.Time          // the last Start
	stopped   string             // why it last stopped: an api.ServerStop constant, "" for none said
	stoppedAt time.Time
}

var _ c.ModelServer = (*appServer)(nil)

// Start starts the server unless it runs, after its checks.
func (a *appServer) Start(ctx context.Context) error {
	srv, err := a.ready()
	if err != nil {
		return err
	}
	return srv.Start(ctx)
}

// ready is the server to start, after its checks: one running already, or
// one with the program as it is now and the card's memory free.
func (a *appServer) ready() (*serve.LlamaServer, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.used = a.clock()
	if a.srv != nil && a.srv.BaseURL() != "" {
		return a.srv, nil
	}
	exe, libs := "", []string(nil)
	if a.program != nil {
		exe, libs = a.program()
	}
	if !models.ProgramThere(exe) {
		return nil, errNoProgram
	}
	if a.srv == nil || a.cfg.Exe != exe {
		a.cfg.Exe, a.cfg.Libs = exe, libs
		a.srv = serve.NewLlamaServer(a.cfg)
	}
	if a.canLoad != nil && a.srv.Failed() == nil {
		if ok, _ := a.canLoad(a.vramMB); !ok {
			return nil, errServerMemory
		}
	}
	return a.srv, nil
}

// server is the server once made; nil before it first started.
func (a *appServer) server() *serve.LlamaServer {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.srv
}

// Stop stops the server without saying why.
func (a *appServer) Stop(ctx context.Context) error { return a.stopFor(ctx, "") }

// stopFor stops the server; a server that ran keeps why (an api.ServerStop
// constant) and when, for its state.
func (a *appServer) stopFor(ctx context.Context, why string) error {
	srv := a.server()
	if srv == nil {
		return nil
	}
	if srv.Facts().PID != 0 && why != "" {
		a.mu.Lock()
		a.stopped, a.stoppedAt = why, a.clock()
		a.mu.Unlock()
	}
	return srv.Stop(ctx)
}

func (a *appServer) Health(ctx context.Context) error {
	if srv := a.server(); srv != nil {
		return srv.Health(ctx)
	}
	return serve.ErrServerStopped
}

func (a *appServer) BaseURL() string {
	if srv := a.server(); srv != nil {
		return srv.BaseURL()
	}
	return ""
}

func (a *appServer) APIKey() string {
	if srv := a.server(); srv != nil {
		return srv.APIKey()
	}
	return ""
}

// idleFor is how long since the server was last asked to start.
func (a *appServer) idleFor() time.Duration {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.clock().Sub(a.used)
}

// appFacts is the server's facts and why it last stopped.
type appFacts struct {
	serve.ServerFacts
	stopped   string
	stoppedAt time.Time
}

// facts is the server now.
func (a *appServer) facts() appFacts {
	var f appFacts
	if srv := a.server(); srv != nil {
		f.ServerFacts = srv.Facts()
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	f.stopped, f.stoppedAt = a.stopped, a.stoppedAt
	return f
}
