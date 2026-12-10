package platformtest

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"

	"reflib/internal/contracts"
)

// FindProgram answers from Found: by at when it is set, else by name.
func (f *Fake) FindProgram(name, at string) (contracts.FoundProgram, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.Err != nil {
		return contracts.FoundProgram{}, f.Err
	}
	key := name
	if at != "" {
		key = at
	}
	if found, ok := f.Found[key]; ok {
		return found, nil
	}
	return contracts.FoundProgram{}, fmt.Errorf("%s: %w", key, contracts.ErrProgramNotFound)
}

// ProgramOutput answers from Outputs, by the path and the arguments.
func (f *Fake) ProgramOutput(ctx context.Context, path string, args ...string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.Err != nil {
		return "", f.Err
	}
	key := strings.Join(append([]string{path}, args...), " ")
	if out, ok := f.Outputs[key]; ok {
		return out, nil
	}
	return "", fmt.Errorf("fake: %s does not run", key)
}

// StartInJob starts nothing: it records the start in Jobs and returns
// Err when set.
func (f *Fake) StartInJob(start contracts.JobStart) (contracts.JobProcess, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.Err != nil {
		return nil, f.Err
	}
	job := &FakeJob{Start: start, pid: 1000 + len(f.Jobs), done: make(chan struct{})}
	f.Jobs = append(f.Jobs, job)
	return job, nil
}

// FakeJob is a program the Fake started: it runs until Exit or Stop.
type FakeJob struct {
	Start contracts.JobStart // how it was started
	pid   int
	once  sync.Once
	done  chan struct{}
	err   error
}

// Exit ends the program as if it exited by itself with err.
func (j *FakeJob) Exit(err error) {
	j.once.Do(func() {
		j.err = err
		close(j.done)
	})
}

// Stopped says whether Stop ended it.
func (j *FakeJob) Stopped() bool {
	select {
	case <-j.done:
		return errors.Is(j.err, errStopped)
	default:
		return false
	}
}

// errStopped is how a FakeJob ended by Stop exited.
var errStopped = errors.New("fake: the job was ended")

func (j *FakeJob) PID() int              { return j.pid }
func (j *FakeJob) Done() <-chan struct{} { return j.done }
func (j *FakeJob) Err() error            { return j.err }
func (j *FakeJob) Stop()                 { j.Exit(errStopped) }
