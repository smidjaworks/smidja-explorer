package anyos

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
	"time"

	"reflib/internal/contracts"
)

// outputLimit is how much of a short run's output ProgramOutput keeps: a
// version line, never a program's whole talk.
const outputLimit = 8 << 10

// FindProgram is Platform.FindProgram as every system has it: name looked
// up on PATH with the system's endings (exec.LookPath), or the file at
// checked when it is set. A system's package adds what only it knows (on
// Windows, the Store's stand-ins).
func FindProgram(name, at string) (contracts.FoundProgram, error) {
	if at != "" {
		info, err := os.Stat(at)
		if err != nil || !info.Mode().IsRegular() {
			return contracts.FoundProgram{}, fmt.Errorf("%s: %w", at, contracts.ErrProgramNotFound)
		}
		return contracts.FoundProgram{Path: at}, nil
	}
	path, err := exec.LookPath(name)
	if err != nil || name == "" {
		return contracts.FoundProgram{}, fmt.Errorf("%s: %w", name, contracts.ErrProgramNotFound)
	}
	if abs, err := filepath.Abs(path); err == nil {
		path = abs
	}
	return contracts.FoundProgram{Path: path}, nil
}

// ProgramOutput is Platform.ProgramOutput as every system has it: the
// program run with attr (the system's WindowlessChild), ended when ctx
// ends, its output kept up to outputLimit.
func ProgramOutput(ctx context.Context, attr *syscall.SysProcAttr, path string, args ...string) (string, error) {
	cmd := exec.CommandContext(ctx, path, args...)
	cmd.SysProcAttr = attr
	out := &capped{limit: outputLimit}
	cmd.Stdout, cmd.Stderr = out, out
	cmd.WaitDelay = time.Second // a child left holding the pipes does not hold the call
	err := cmd.Run()
	return string(out.b), err
}

// capped keeps the first limit bytes written to it and takes the rest
// without keeping it. exec writes to it from one goroutine at a time, as
// stdout and stderr are the same writer.
type capped struct {
	b     []byte
	limit int
}

func (c *capped) Write(p []byte) (int, error) {
	if room := c.limit - len(c.b); room > 0 {
		c.b = append(c.b, p[:min(room, len(p))]...)
	}
	return len(p), nil
}
