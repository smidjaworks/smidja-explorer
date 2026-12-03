package worker

import (
	"bytes"
	"io"
	"log"
	"sync"
)

// maxLine is the longest stderr line kept whole; a longer one is cut.
const maxLine = 4 << 10

// stderrLog copies the worker's stderr to the log one line at a time, each
// with the time and the worker's process ID, so the lines of a worker that
// crashed can be told from those of the one that replaced it.
type stderrLog struct {
	out  *log.Logger
	name string // the program the lines are of: "worker", "llama-server"

	mu      sync.Mutex // held from before the start until pid is known
	pid     int
	partial []byte
}

// workerName names the worker's lines in the log.
const workerName = "worker"

func newStderrLog(w io.Writer) *stderrLog { return newNamedLog(w, workerName) }

// newNamedLog is a stderrLog of another program the app starts.
func newNamedLog(w io.Writer, name string) *stderrLog {
	return &stderrLog{out: log.New(w, "", log.LstdFlags|log.Lmicroseconds), name: name}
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
		s.out.Printf("%s %d: %s", s.name, s.pid, b)
	}
}
