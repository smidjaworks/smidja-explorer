// Package mcp is the MCP server inside the app (ADR 0028): one session per
// connection to the app's local channel, over the official Go SDK, tools
// only. It reaches the library only through Library, which the app
// implements with the privacy rules; it is never given the owner's files,
// the platform, the settings or the models, and the linter keeps it from
// importing them.
//
// It serves the fifteen tools of the ADR's tables and nothing else, checks
// the access and each tool's switch at every call, and writes the call log's
// lines and the sent list's. internal/app/assistant*.go implements Library
// (the scope and the never-send rules: assistantscope.go); the call log file
// is internal/app/feature/datafolder/logfile.go, the services internal/app's
// assistants.go and privacy.go, the pipe's serving the shell's
// assistants.go.
package mcp

import (
	"bufio"
	"context"
	"errors"
	"io"
	"maps"
	"os"
	"slices"
	"sync"
	"time"

	sdk "github.com/modelcontextprotocol/go-sdk/mcp"

	"reflib/internal/applog"
	"reflib/internal/contracts"
	"reflib/internal/instance"
)

var logger = applog.For("mcp")

// Server serves the sessions of the local channel.
type Server struct {
	lib     Library
	calls   CallLog
	version string

	// Changed is called when a client connects or leaves, and after each
	// call; Refused when a session is refused because access is off.
	// Both may be nil.
	Changed func()
	Refused func(client string, at time.Time)
	Now     func() time.Time
	// Commands answers the command line (instance.ModeCLI) on the rest of
	// the connection; nil refuses it. The command line is the owner at a
	// terminal: the access, the never-send rules and the sent list are
	// not its (ADR 0028).
	Commands func(ctx context.Context, r *bufio.Reader, w io.Writer)
	// Quit ends the app, as the tray's Quit does, when the installer's
	// helper asks (instance.ModeQuit, ADR 0058); nil refuses it. It must
	// not wait for the app to stop: the stop closes this server.
	Quit func()

	mu       sync.Mutex
	sessions []*session
	conns    map[io.Closer]bool // the connections being handled
	closed   bool
	ended    chan struct{} // closed with closed: ends the pause after a failed Accept
	running  sync.WaitGroup
}

// The pause after an Accept that failed: twice as long after each further
// failure, up to acceptMost. Short enough that a client's next try finds the
// channel served again, long enough that a lasting failure costs nothing.
const (
	acceptPause = 50 * time.Millisecond
	acceptMost  = 2 * time.Second
)

// Connected is a client with a session open now.
type Connected struct {
	Client string
	Since  time.Time
}

// NewServer is a server over the library, writing its calls to calls.
func NewServer(lib Library, calls CallLog, version string) *Server {
	return &Server{lib: lib, calls: calls, version: version, Now: time.Now, ended: make(chan struct{})}
}

// Serve takes the connections of l, each in its own goroutine, until l or
// the server closes; ctx ends the sessions. An Accept that fails while l is
// open does not end it: it tries again after a pause, which the end of ctx
// or Close cuts short and ends Serve.
func (s *Server) Serve(ctx context.Context, l contracts.LocalListener) {
	failed, wait := 0, acceptPause // the Accepts failed since the last that did not
	for {
		conn, err := l.Accept()
		if errors.Is(err, contracts.ErrListenerClosed) {
			return
		}
		if err != nil {
			if failed == 0 { // the first alone: a lasting failure must not fill the log
				logger.Error("the local channel took no connection; trying again", "err", err)
			}
			if !s.pause(ctx, wait) {
				return
			}
			failed, wait = failed+1, min(2*wait, acceptMost)
			continue
		}
		if failed > 0 {
			logger.Info("the local channel takes connections again", "failed", failed)
			failed, wait = 0, acceptPause
		}
		if !s.take(conn) {
			_ = conn.Close()
			return
		}
		go func() {
			defer s.drop(conn)
			s.handle(ctx, conn)
		}()
	}
}

// pause waits before the next Accept; false when ctx or the server ended
// meanwhile.
func (s *Server) pause(ctx context.Context, wait time.Duration) bool {
	timer := time.NewTimer(wait)
	defer timer.Stop()
	select {
	case <-timer.C:
		return true
	case <-ctx.Done():
		return false
	case <-s.ended:
		return false
	}
}

// take counts a connection in; false once the server is closed.
func (s *Server) take(conn io.Closer) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return false
	}
	if s.conns == nil {
		s.conns = map[io.Closer]bool{}
	}
	s.conns[conn] = true
	s.running.Add(1)
	return true
}

// drop counts a connection out once it is handled.
func (s *Server) drop(conn io.Closer) {
	s.mu.Lock()
	delete(s.conns, conn)
	s.mu.Unlock()
	s.running.Done()
}

// Close ends every connection and session and waits for their calls to
// end. Close the listener first, so no new one starts.
func (s *Server) Close() {
	s.mu.Lock()
	if !s.closed {
		s.closed = true
		close(s.ended)
	}
	conns := slices.Collect(maps.Keys(s.conns))
	s.mu.Unlock()
	for _, conn := range conns {
		_ = conn.Close()
	}
	s.running.Wait()
}

// Connected lists the clients with a session open, the first first.
func (s *Server) Connected() []Connected {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := []Connected{}
	for _, ss := range s.sessions {
		out = append(out, Connected{Client: ss.name(), Since: ss.since})
	}
	return out
}

// handle reads smidja's hello, refuses the session while access is off, and
// serves it otherwise.
func (s *Server) handle(ctx context.Context, conn io.ReadWriteCloser) {
	defer conn.Close()
	r := bufio.NewReader(conn)
	var hello instance.Hello
	if err := instance.ReadLine(r, &hello); err != nil {
		return
	}
	if s.handleOwner(ctx, hello.Mode, r, conn) {
		return
	}
	if hello.Mode != instance.ModeMCP {
		_ = instance.WriteLine(conn, instance.Answer{Code: CodeInvalid})
		return
	}
	access, err := s.lib.Access(ctx)
	if err != nil {
		logger.Error("what assistants may do cannot be read; one is refused", "err", err)
	}
	if err != nil || access.Level == AccessOff || access.Level == "" {
		s.refuse(conn, displayName("", hello.Client))
		return
	}
	if err := instance.WriteLine(conn, instance.Answer{OK: true}); err != nil {
		return
	}
	s.serve(ctx, readCloser{r, conn}, conn, hello.Client)
}

// handleOwner serves the modes of the owner's own programs, the command
// line and the installer's quit; false for any other mode.
func (s *Server) handleOwner(ctx context.Context, mode string, r *bufio.Reader, conn io.Writer) bool {
	switch {
	case mode == instance.ModeCLI && s.Commands != nil:
		if instance.WriteLine(conn, instance.Answer{OK: true}) == nil {
			s.Commands(ctx, r, conn)
		}
	case mode == instance.ModeQuit && s.Quit != nil:
		if instance.WriteLine(conn, instance.Answer{OK: true, PID: os.Getpid()}) == nil {
			s.Quit()
		}
	default:
		return false
	}
	return true
}

// refuse tells smidja that access is off, and the app who tried.
func (s *Server) refuse(conn io.Writer, client string) {
	s.keep(Call{At: s.Now(), Client: client, Args: map[string]any{}, Result: CodeOff})
	if s.Refused != nil {
		s.Refused(client, s.Now())
	}
	_ = instance.WriteLine(conn, instance.Answer{Code: CodeOff})
}

// readCloser reads what the hello left buffered, then the connection.
type readCloser struct {
	*bufio.Reader
	io.Closer
}

// serve runs one MCP session until the client leaves or ctx ends.
func (s *Server) serve(ctx context.Context, r io.ReadCloser, w io.WriteCloser, client string) {
	ss := &session{srv: s, lib: s.lib, hello: clientName(client), since: s.Now()}
	ss.server = sdk.NewServer(&sdk.Implementation{Name: instance.AppName, Version: s.version}, &sdk.ServerOptions{
		Instructions: instructions,
	})
	ss.addTools()
	ss.server.AddReceivingMiddleware(ss.listAllowed)
	open, err := ss.server.Connect(ctx, &sdk.IOTransport{Reader: r, Writer: w}, nil)
	if err != nil {
		logger.Warn("a session did not start", "err", err)
		return
	}
	ss.open.Store(open)
	s.join(ss)
	defer s.leave(ss)
	_ = open.Wait()
}

// instructions tell the client's assistant what the server is.
const instructions = "The owner's reference-image library: search it, read files' tags, descriptions, palettes, " +
	"metadata and sources, see thumbnails, find similar files, and, when the owner allows, put tags on files " +
	"and answer suggestions. Files are named by their path from a library folder, as a search gives it. " +
	"No tool moves, renames, deletes or opens a file."

func (s *Server) join(ss *session) {
	s.mu.Lock()
	s.sessions = append(s.sessions, ss)
	s.mu.Unlock()
	s.changed()
}

func (s *Server) leave(ss *session) {
	s.mu.Lock()
	s.sessions = slices.DeleteFunc(s.sessions, func(o *session) bool { return o == ss })
	s.mu.Unlock()
	s.changed()
}

// AccessChanged tells the connected clients that the tools they may use
// changed, so they list them again. The app calls it after the level or a
// tool's switch was set.
func (s *Server) AccessChanged() {
	s.mu.Lock()
	sessions := slices.Clone(s.sessions)
	s.mu.Unlock()
	for _, ss := range sessions {
		ss.addTools() // the same tools again: the SDK then sends tools/list_changed, once
	}
}

func (s *Server) changed() {
	if s.Changed != nil {
		s.Changed()
	}
}

// keep writes a call to the call log. A log that cannot be written is
// said in the app's log and does not fail the call: the sent list is
// what must be kept.
func (s *Server) keep(c Call) {
	if err := s.calls.Write(c); err != nil {
		logger.Error("write the call log", "err", err)
	}
	s.changed()
}
