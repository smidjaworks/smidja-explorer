package rolestest

import (
	"bytes"
	"context"
	"errors"
	"strings"
	"sync"
	"testing"
	"time"

	c "reflib/internal/contracts"
	"reflib/internal/suite"
)

// RunPrograms runs the tests every Programs passes, on the test binary
// itself as the program (Main).
func RunPrograms(t *testing.T, p c.Programs) {
	run(t, p, suite.Tests[c.Programs]{
		"FindProgramChecksAFile":          testFindProgramChecksAFile,
		"FindProgramFindsNoneThatIsNot":   testFindProgramFindsNoneThatIsNot,
		"ProgramOutputGivesWhatItWrote":   testProgramOutputGivesWhatItWrote,
		"ProgramOutputFailsOnAnExitCode":  testProgramOutputFailsOnAnExitCode,
		"StartInJobRunsAndKeepsTheOutput": testStartInJobRunsAndKeepsTheOutput,
		"StartInJobStopEndsTheProgram":    testStartInJobStopEndsTheProgram,
	})
}

func testFindProgramChecksAFile(t *testing.T, p c.Programs) {
	found, err := p.FindProgram("", self(t))
	if err != nil || found.Path != self(t) || found.StoreAlias {
		t.Errorf("FindProgram at the test's program = %+v, %v", found, err)
	}
}

func testFindProgramFindsNoneThatIsNot(t *testing.T, p c.Programs) {
	if _, err := p.FindProgram("rolestest-no-such-program", ""); !errors.Is(err, c.ErrProgramNotFound) {
		t.Errorf("FindProgram of no such program: %v", err)
	}
	if _, err := p.FindProgram("", t.TempDir()); !errors.Is(err, c.ErrProgramNotFound) {
		t.Errorf("FindProgram at a folder: %v", err)
	}
}

func testProgramOutputGivesWhatItWrote(t *testing.T, p c.Programs) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	out, err := p.ProgramOutput(ctx, self(t), childArg, childSay)
	if err != nil || !strings.Contains(out, childWords) {
		t.Errorf("ProgramOutput = %q, %v", out, err)
	}
}

func testProgramOutputFailsOnAnExitCode(t *testing.T, p c.Programs) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	out, err := p.ProgramOutput(ctx, self(t), childArg, childFail)
	if err == nil || !strings.Contains(out, childWords) {
		t.Errorf("ProgramOutput of a failing program = %q, %v; want its output and an error", out, err)
	}
}

func testStartInJobRunsAndKeepsTheOutput(t *testing.T, p c.Programs) {
	var out lockedBuffer
	job, err := p.StartInJob(c.JobStart{Path: self(t), Args: []string{childArg, childSay}, Dir: t.TempDir(), Out: &out, Processes: 4})
	if !supported(t, err) || err != nil {
		t.Fatalf("StartInJob: %v", err)
	}
	defer job.Stop()
	if job.PID() <= 0 || !within(job.Done(), 30*time.Second) {
		t.Fatalf("the job's program %d did not end", job.PID())
	}
	if job.Err() != nil || !strings.Contains(out.String(), childWords) {
		t.Errorf("the job ended with %v, wrote %q", job.Err(), out.String())
	}
}

func testStartInJobStopEndsTheProgram(t *testing.T, p c.Programs) {
	job, err := p.StartInJob(c.JobStart{Path: self(t), Args: []string{childArg, childSleep}})
	if !supported(t, err) || err != nil {
		t.Fatalf("StartInJob: %v", err)
	}
	job.Stop()
	if !within(job.Done(), 10*time.Second) {
		t.Fatalf("the job's program %d outlived Stop", job.PID())
	}
	job.Stop() // a second Stop does nothing
}

// within is whether done is closed within limit.
func within(done <-chan struct{}, limit time.Duration) bool {
	select {
	case <-done:
		return true
	case <-time.After(limit):
		return false
	}
}

// lockedBuffer is a buffer a job's output is written to while a test
// reads it.
type lockedBuffer struct {
	mu sync.Mutex
	b  bytes.Buffer
}

func (l *lockedBuffer) Write(p []byte) (int, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.b.Write(p)
}

func (l *lockedBuffer) String() string {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.b.String()
}
