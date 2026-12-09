package worker

import (
	"bytes"
	"context"
	"io"
	"log/slog"
	"strings"
	"sync"

	"reflib/internal/applog"
)

// maxLine is the longest stderr line kept whole; a longer one is cut.
const maxLine = 4 << 10

// stderrLog copies the worker's stderr to the log one line at a time, each
// a record at the level the line starts with, with the program and its
// process ID, so the lines of a worker that crashed can be told from those
// of the one that replaced it.
type stderrLog struct {
	out  *slog.Logger
	name string // the program the lines are of: "worker", "llama-server"

	mu      sync.Mutex // held from before the start until pid is known
	pid     int
	partial []byte
}

// workerName names the worker's lines in the log.
const workerName = "worker"

// newNamedLog is a stderrLog of another program the app starts: into the
// app's log when w is applog.Sink, a text log of its own over another w.
func newNamedLog(w io.Writer, name string) *stderrLog {
	return &stderrLog{out: applog.Over(w, "worker"), name: name}
}

func (s *stderrLog) Write(p []byte) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.partial = append(s.partial, p...)
	for {
		i := bytes.IndexByte(s.partial, '\n')
		if i < 0 {
			break
		}
		s.line(s.partial[:i])
		s.partial = s.partial[i+1:]
	}
	if len(s.partial) > maxLine {
		s.line(s.partial)
		s.partial = s.partial[:0]
	}
	return len(p), nil
}

// flush writes a last line that had no newline. Called once the worker has
// exited.
func (s *stderrLog) flush() {
	s.mu.Lock()
	defer s.mu.Unlock()
	if len(s.partial) > 0 {
		s.line(s.partial)
		s.partial = nil
	}
}

func (s *stderrLog) line(b []byte) {
	b = bytes.TrimRight(b, "\r")
	if len(b) > 0 {
		level, text := levelOf(string(b))
		s.out.Log(context.Background(), level, text, "program", s.name, "pid", s.pid)
	}
}

// levelOf reads the level a line of the worker starts with ("info ",
// "warn ", "error ", "debug "), and the rest of the line; a line without
// one is Info, kept whole.
func levelOf(line string) (slog.Level, string) {
	word, rest, ok := strings.Cut(line, " ")
	if !ok {
		return slog.LevelInfo, line
	}
	switch word {
	case "debug":
		return slog.LevelDebug, rest
	case "info":
		return slog.LevelInfo, rest
	case "warn", "warning":
		return slog.LevelWarn, rest
	case "error":
		return slog.LevelError, rest
	}
	return slog.LevelInfo, line
}
