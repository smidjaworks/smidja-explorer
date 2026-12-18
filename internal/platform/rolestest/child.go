package rolestest

import (
	"fmt"
	"os"
	"os/exec"
	"syscall"
	"testing"
	"time"
)

// childArg is the first argument that makes the test binary a child of
// the suite's instead of running the tests (Main).
const childArg = "rolestest-child"

// The children's ways (Main), and what "say" and "fail" write.
const (
	childSleep = "sleep" // waits a minute; the test ends it sooner
	childSay   = "say"   // writes childWords and exits 0
	childFail  = "fail"  // writes childWords and exits 3
	childExit  = "exit"  // exits 0 at once
	childWords = "rolestest child here"
)

// Main is the TestMain of a package that runs the suite: the test binary
// started as a child of the suite's does what it is told and exits; else
// the tests run.
func Main(m *testing.M) {
	if len(os.Args) > 2 && os.Args[1] == childArg {
		os.Exit(child(os.Args[2]))
	}
	os.Exit(m.Run())
}

// child is what a child does in its way; its exit code.
func child(way string) int {
	switch way {
	case childSleep:
		time.Sleep(time.Minute)
	case childSay:
		fmt.Println(childWords)
	case childFail:
		fmt.Fprintln(os.Stderr, childWords)
		return 3
	}
	return 0
}

// self is the test binary's own file, which the children run.
func self(t *testing.T) string {
	t.Helper()
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	return exe
}

// startChild starts the test binary as a sleeping child, with attr set on
// it, and ends it when the test ends.
func startChild(t *testing.T, attr *syscall.SysProcAttr) *exec.Cmd {
	t.Helper()
	cmd := exec.Command(self(t), childArg, childSleep)
	cmd.SysProcAttr = attr
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { endChild(cmd) })
	return cmd
}

// endChild ends a child and waits for it; a second call does nothing.
func endChild(cmd *exec.Cmd) {
	if cmd.ProcessState != nil {
		return
	}
	_ = cmd.Process.Kill()
	_ = cmd.Wait()
}
