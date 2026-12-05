package worker

import (
	"fmt"
	"io"
	"os/exec"
)

// Process is a program the app runs beside the worker, such as
// llama-server (ADR 0059 §2): started here, as the worker is, so programs
// are started only in internal/platform, internal/worker and the shell.
// Its stdout and stderr go to the log a line at a time, with its name and
// process ID.
type Process struct {
	cmd  *exec.Cmd
	out  *stderrLog
	done chan struct{}
	err  error // how it exited; set once done is closed
}

// StartProcess starts exe with args. name says whose lines they are in the
// log; prepare, when not nil, is given the command before it starts: the
// platform's WindowlessChild.
func StartProcess(name, exe string, args []string, logs io.Writer, prepare func(*exec.Cmd)) (*Process, error) {
	cmd, out, err := startLogged(name, exe, args, logs, prepare, func(cmd *exec.Cmd, out *stderrLog) error {
		cmd.Stdout, cmd.Stderr = out, out
		return nil
	})
	if err != nil {
		return nil, err
	}
	p := &Process{cmd: cmd, out: out, done: make(chan struct{})}
	go p.wait()
	return p, nil
}

// startLogged starts exe with args, the one way the app starts a program
// of its own: prepare, when not nil, is given the command first (the
// platform's WindowlessChild); wire sets its pipes, out among them, the log
// its lines go to named name, whose first lines wait for the process ID.
func startLogged(name, exe string, args []string, logs io.Writer, prepare func(*exec.Cmd),
	wire func(cmd *exec.Cmd, out *stderrLog) error,
) (*exec.Cmd, *stderrLog, error) {
	cmd := exec.Command(exe, args...)
	if prepare != nil {
		prepare(cmd)
	}
	out := newNamedLog(logs, name)
	if err := wire(cmd, out); err != nil {
		return nil, nil, err
	}
	out.mu.Lock()
	err := cmd.Start()
	if err == nil {
		out.pid = cmd.Process.Pid
	}
	out.mu.Unlock()
	if err != nil {
		return nil, nil, fmt.Errorf("%s: cannot start %s: %w", name, exe, err)
	}
	return cmd, out, nil
}

func (p *Process) wait() {
	p.err = p.cmd.Wait()
	p.out.flush()
	close(p.done)
}

// PID is the process's ID.
func (p *Process) PID() int { return p.cmd.Process.Pid }

// Done is closed when the process has exited, for any reason.
func (p *Process) Done() <-chan struct{} { return p.done }

// Err is how the process exited: nil for code 0. Read it once Done is
// closed.
func (p *Process) Err() error { return p.err }

// Kill ends the process at once; Done is closed when it has gone. Killing
// one that has exited does nothing.
func (p *Process) Kill() {
	select {
	case <-p.done:
	default:
		_ = p.cmd.Process.Kill()
	}
}
