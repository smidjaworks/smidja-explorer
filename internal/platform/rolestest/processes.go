package rolestest

import (
	"net"
	"os"
	"slices"
	"testing"

	c "reflib/internal/contracts"
	"reflib/internal/suite"
)

// RunProcesses runs the tests every Processes passes. Each starts its own
// child, the test binary again (Main), and touches no other process.
func RunProcesses(t *testing.T, p c.Processes) {
	run(t, p, suite.Tests[c.Processes]{
		"ChildProcessesFindAChild":   testChildProcessesFindAChild,
		"ProcessRunningUntilItEnds":  testProcessRunningUntilItEnds,
		"ProcessMemoryOfThisOne":     testProcessMemoryOfThisOne,
		"ProcessReadBytesOfThisOne":  testProcessReadBytesOfThisOne,
		"LowerPriorityAndBindAChild": testLowerPriorityAndBindAChild,
		"ListenerOnFindsThisOne":     testListenerOnFindsThisOne,
		"StartApartStartsAProgram":   testStartApartStartsAProgram,
	})
}

func testChildProcessesFindAChild(t *testing.T, p c.Processes) {
	cmd := startChild(t, p.WindowlessChild())
	kids, err := p.ChildProcesses(os.Getpid())
	if !supported(t, err) || err != nil {
		t.Fatalf("ChildProcesses: %v", err)
	}
	if !slices.Contains(kids, cmd.Process.Pid) {
		t.Errorf("ChildProcesses = %v, without the child %d", kids, cmd.Process.Pid)
	}
}

func testProcessRunningUntilItEnds(t *testing.T, p c.Processes) {
	if !p.ProcessRunning(os.Getpid()) {
		t.Skip("this system cannot tell whether a process runs")
	}
	cmd := startChild(t, p.WindowlessChild())
	if !p.ProcessRunning(cmd.Process.Pid) {
		t.Errorf("the child %d is not running", cmd.Process.Pid)
	}
	endChild(cmd)
	if p.ProcessRunning(cmd.Process.Pid) {
		t.Errorf("the child %d still runs after it ended", cmd.Process.Pid)
	}
	if p.ProcessRunning(0) || p.ProcessRunning(-1) {
		t.Errorf("a process ID of none runs")
	}
}

func testProcessMemoryOfThisOne(t *testing.T, p c.Processes) {
	mem, err := p.ProcessMemory(os.Getpid())
	if !supported(t, err) || err != nil {
		t.Fatalf("ProcessMemory: %v", err)
	}
	if mem.Now <= 0 || mem.Peak < mem.Now {
		t.Errorf("ProcessMemory = %+v", mem)
	}
}

func testProcessReadBytesOfThisOne(t *testing.T, p c.Processes) {
	n, err := p.ProcessReadBytes(os.Getpid())
	if !supported(t, err) || err != nil {
		t.Fatalf("ProcessReadBytes: %v", err)
	}
	if n < 0 {
		t.Errorf("ProcessReadBytes = %d", n)
	}
}

func testLowerPriorityAndBindAChild(t *testing.T, p c.Processes) {
	cmd := startChild(t, p.WindowlessChild())
	if err := p.LowerPriority(cmd.Process.Pid); supported(t, err) && err != nil {
		t.Errorf("LowerPriority: %v", err)
	}
	if err := p.BindLifetime(cmd.Process.Pid); supported(t, err) && err != nil {
		t.Errorf("BindLifetime: %v", err)
	}
}

func testListenerOnFindsThisOne(t *testing.T, p c.Processes) {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	port := l.Addr().(*net.TCPAddr).Port
	pid, err := p.ListenerOn(port)
	_ = l.Close()
	if !supported(t, err) || err != nil {
		t.Fatalf("ListenerOn: %v", err)
	}
	if pid != os.Getpid() {
		t.Errorf("ListenerOn(%d) = %d, want this process %d", port, pid, os.Getpid())
	}
	if pid, err := p.ListenerOn(port); err != nil || pid != 0 {
		t.Errorf("ListenerOn a closed port = %d, %v; want 0", pid, err)
	}
}

// The program started apart exits at once; only that it started is seen.
func testStartApartStartsAProgram(t *testing.T, p c.Processes) {
	err := p.StartApart(self(t), childArg, childExit)
	if !supported(t, err) || err != nil {
		t.Fatalf("StartApart: %v", err)
	}
	if err := p.StartApart(self(t)+".none", childArg, childExit); err == nil {
		t.Errorf("StartApart of no program started one")
	}
}
