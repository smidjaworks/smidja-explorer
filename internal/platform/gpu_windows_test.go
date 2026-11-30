package platform

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"reflib/internal/contracts"
)

// The real card, read as the governor reads it: only that the numbers are
// there and in range. Nothing loads the card and nothing is timed (ADR 0039).
func TestTheCardIsRead(t *testing.T) {
	if nvmlDLL.Load() != nil {
		t.Skip("no NVIDIA driver on this machine")
	}
	p := New()
	own := []int{os.Getpid()}
	var u contracts.GPUUsage
	var err error
	for range 2 { // the counters' use is a rate, known from the second read
		u, err = p.GPUUsage(own)
	}
	if errors.Is(err, contracts.ErrNoGPUReading) {
		t.Skip("no NVIDIA card on this machine")
	}
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("the card: %+v", u)
	if u.MemTotalMB <= 0 || u.MemFreeMB < 0 || u.MemFreeMB > u.MemTotalMB {
		t.Errorf("memory: %d MB free of %d", u.MemFreeMB, u.MemTotalMB)
	}
	if u.WholePct < 0 || u.WholePct > 100 {
		t.Errorf("the whole card: %d%%", u.WholePct)
	}
	if u.Source != contracts.GPUFromWhole && (u.OthersPct < 0 || u.OthersPct > 100 || u.OthersEncPct < 0) {
		t.Errorf("others' use from %s: %d%%, encoder %d%%", u.Source, u.OthersPct, u.OthersEncPct)
	}
	if !slices.Contains([]string{contracts.GPUFromNVML, contracts.GPUFromCounters, contracts.GPUFromWhole}, u.Source) {
		t.Errorf("source %q", u.Source)
	}
}

func TestAChildProcessAndTheRunningProgramsAreListed(t *testing.T) {
	p := New()
	child := exec.Command("cmd.exe", "/q", "/k")
	in, err := child.StdinPipe() // cmd waits on it until it is closed
	if err != nil {
		t.Fatal(err)
	}
	if err := child.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() { _ = in.Close(); _ = child.Wait() }()
	kids, err := p.ChildProcesses(os.Getpid())
	if err != nil || !slices.Contains(kids, child.Process.Pid) {
		t.Errorf("children of this process: %v, %v; want %d among them", kids, err, child.Process.Pid)
	}
	names, err := p.RunningPrograms()
	self := strings.ToLower(filepath.Base(os.Args[0]))
	if err != nil || !slices.Contains(names, self) || !slices.Contains(names, "cmd.exe") {
		t.Errorf("running programs: %d names, %v; want %s and cmd.exe among them", len(names), err, self)
	}
}
