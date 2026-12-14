//go:build windows

package windows

import (
	"bytes"
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"reflib/internal/contracts"

	"golang.org/x/sys/windows"
)

// TestJobHelper is the small program the job tests start: this test
// binary run again with a mode after "--". It does nothing in a plain run.
//
//	version  writes "tool v1.2.3" and exits
//	sleep    writes "ready" and REFLIB_JOB_TEST, and sleeps a minute
//	alloc    takes 96 MiB, touches it, and writes "allocated"
//	spawn    starts itself in sleep mode, writes "child=<pid>" or
//	         "spawn refused", and sleeps a minute
func TestJobHelper(t *testing.T) {
	if flag.NArg() == 0 {
		t.Skip("started by the job tests")
	}
	switch flag.Arg(0) {
	case "version":
		fmt.Println("tool v1.2.3")
	case "sleep":
		fmt.Println("ready", os.Getenv("REFLIB_JOB_TEST"))
		time.Sleep(time.Minute)
	case "alloc":
		b := make([]byte, 96<<20)
		for i := 0; i < len(b); i += 4096 {
			b[i] = 1
		}
		fmt.Println("allocated")
	case "spawn":
		spawn()
	}
	os.Exit(0)
}

// spawn starts a sleeping copy of the helper and writes what happened.
func spawn() {
	child := exec.Command(os.Args[0], helperArgs("sleep")...)
	if err := child.Start(); err != nil {
		fmt.Println("spawn refused")
	} else {
		fmt.Printf("child=%d\n", child.Process.Pid)
	}
	time.Sleep(time.Minute)
}

func helperArgs(mode string) []string {
	return []string{"-test.run=^TestJobHelper$", "--", mode}
}

// syncBuffer is output written by exec's goroutine, from the program's
// pipe, and read by the test: each write wakes a wait (waitFor), which
// needs no poll.
type syncBuffer struct {
	mu    sync.Mutex
	b     bytes.Buffer
	wrote chan struct{} // closed at the next write
}

func newSyncBuffer() *syncBuffer { return &syncBuffer{wrote: make(chan struct{})} }

func (s *syncBuffer) Write(p []byte) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	close(s.wrote)
	s.wrote = make(chan struct{})
	return s.b.Write(p)
}

func (s *syncBuffer) String() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.b.String()
}

// holds is whether the output holds want, and the channel closed at the
// next write.
func (s *syncBuffer) holds(want string) (bool, <-chan struct{}) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return strings.Contains(s.b.String(), want), s.wrote
}

// startHelper starts the helper in a job with the caps given.
func startHelper(t *testing.T, mode string, memory uint64, processes int) (contracts.JobProcess, *syncBuffer) {
	t.Helper()
	out := newSyncBuffer()
	p, err := native{}.StartInJob(contracts.JobStart{
		Path: os.Args[0], Args: helperArgs(mode), Dir: t.TempDir(),
		Env: []string{"REFLIB_JOB_TEST=1"}, Out: out, MemoryBytes: memory, Processes: processes,
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(p.Stop)
	return p, out
}

// waitFor waits until out holds want, or fails.
func waitFor(t *testing.T, out *syncBuffer, want string) {
	t.Helper()
	limit := time.After(20 * time.Second)
	for {
		ok, wrote := out.holds(want)
		if ok {
			return
		}
		select {
		case <-wrote:
		case <-limit:
			t.Fatalf("no %q in %q", want, out.String())
		}
	}
}

// waitDone waits until the job's program has gone, or fails.
func waitDone(t *testing.T, p contracts.JobProcess) {
	t.Helper()
	select {
	case <-p.Done():
	case <-time.After(20 * time.Second):
		t.Fatal("the program did not end")
	}
}

func TestAProgramInAJobEndsWithIt(t *testing.T) {
	p, out := startHelper(t, "sleep", 512<<20, 4)
	waitFor(t, out, "ready 1") // the variable added to its environment
	if !(native{}).ProcessRunning(p.PID()) {
		t.Fatal("the program is not running")
	}
	p.Stop()
	waitDone(t, p)
	if p.Err() == nil {
		t.Error("a program ended by its job exited cleanly")
	}
	p.Stop() // a second Stop does nothing
}

func TestAJobCapsMemory(t *testing.T) {
	p, out := startHelper(t, "alloc", 64<<20, 4)
	waitDone(t, p)
	if p.Err() == nil || strings.Contains(out.String(), "allocated") {
		t.Fatalf("96 MiB taken under a 64 MiB cap: %v, %q", p.Err(), out.String())
	}
	q, out := startHelper(t, "alloc", 1<<30, 4)
	waitDone(t, q)
	if q.Err() != nil || !strings.Contains(out.String(), "allocated") {
		t.Fatalf("96 MiB refused under 1 GiB: %v, %q", q.Err(), out.String())
	}
}

func TestAJobCapsProcesses(t *testing.T) {
	_, out := startHelper(t, "spawn", 0, 1)
	waitFor(t, out, "spawn refused")
}

func TestAJobEndsWhatTheProgramStarted(t *testing.T) {
	p, out := startHelper(t, "spawn", 0, 4)
	waitFor(t, out, "child=")
	_, after, _ := strings.Cut(out.String(), "child=")
	pid, err := strconv.Atoi(strings.TrimSpace(strings.SplitN(after, "\n", 2)[0]))
	if err != nil {
		t.Fatal(err)
	}
	h, err := windows.OpenProcess(windows.SYNCHRONIZE, false, uint32(pid))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = windows.CloseHandle(h) }()
	p.Stop()
	waitDone(t, p)
	if ev, _ := windows.WaitForSingleObject(h, 10_000); ev != windows.WAIT_OBJECT_0 {
		t.Fatal("the program's child outlived the job")
	}
}

func TestProgramOutputReadsAVersion(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	out, err := native{}.ProgramOutput(ctx, os.Args[0], helperArgs("version")...)
	if err != nil || !strings.Contains(out, "tool v1.2.3") {
		t.Fatalf("%q, %v", out, err)
	}
	short, cancel := context.WithTimeout(context.Background(), 300*time.Millisecond)
	defer cancel()
	start := time.Now()
	if _, err := (native{}).ProgramOutput(short, os.Args[0], helperArgs("sleep")...); err == nil || time.Since(start) > 10*time.Second {
		t.Fatalf("a program past its time: %v after %v", err, time.Since(start))
	}
}

func TestFindProgram(t *testing.T) {
	found, err := native{}.FindProgram("cmd", "")
	if err != nil || !strings.EqualFold(filepath.Base(found.Path), "cmd.exe") || found.StoreAlias {
		t.Fatalf("cmd: %+v, %v", found, err)
	}
	if _, err := (native{}).FindProgram("no-such-program-anywhere", ""); !errors.Is(err, contracts.ErrProgramNotFound) {
		t.Fatalf("missing: %v", err)
	}
	if found, err := (native{}).FindProgram("", os.Args[0]); err != nil || found.Path != os.Args[0] {
		t.Fatalf("at: %+v, %v", found, err)
	}
	if _, err := (native{}).FindProgram("", t.TempDir()); !errors.Is(err, contracts.ErrProgramNotFound) {
		t.Fatalf("a folder: %v", err)
	}
}

// TestStoreAliases reads the aliases this machine has, where it has them:
// winget is a program installed, never a stand-in.
func TestStoreAliases(t *testing.T) {
	local, err := windows.KnownFolderPath(windows.FOLDERID_LocalAppData, 0)
	if err != nil {
		t.Skip(err)
	}
	apps := filepath.Join(local, "Microsoft", "WindowsApps")
	if winget := filepath.Join(apps, "winget.exe"); fileThere(winget) && storeAlias(winget) {
		t.Error("winget is read as a stand-in")
	}
	for _, name := range []string{"python.exe", "python3.exe"} {
		if path := filepath.Join(apps, name); fileThere(path) {
			t.Logf("%s: stand-in %v", name, storeAlias(path))
		}
	}
	if storeAlias(os.Args[0]) {
		t.Error("a plain program is read as a stand-in")
	}
}

func fileThere(path string) bool {
	_, err := os.Lstat(path)
	return err == nil
}
