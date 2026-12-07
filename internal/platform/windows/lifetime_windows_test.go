//go:build windows

package windows

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"testing"

	"golang.org/x/sys/windows"
)

const lifetimeHelper = "REFLIB_LIFETIME_HELPER"

// TestLifetimeHelper is the app of the next test, run as its own process:
// it starts a long child, binds it, writes its ID and exits.
func TestLifetimeHelper(t *testing.T) {
	if os.Getenv(lifetimeHelper) != "1" {
		t.Skip("run by TestABoundChildDiesWithTheApp")
	}
	child := exec.Command("ping.exe", "-n", "60", "127.0.0.1")
	child.SysProcAttr = native{}.WindowlessChild()
	if err := child.Start(); err != nil {
		t.Fatal(err)
	}
	if err := (native{}).BindLifetime(child.Process.Pid); err != nil {
		_ = child.Process.Kill()
		t.Fatal(err)
	}
	fmt.Printf("child=%d\n", child.Process.Pid)
}

func TestABoundChildDiesWithTheApp(t *testing.T) {
	app := exec.Command(os.Args[0], "-test.run=^TestLifetimeHelper$", "-test.v")
	app.Env = append(os.Environ(), lifetimeHelper+"=1")
	out, err := app.Output()
	if err != nil {
		t.Fatalf("the app: %v\n%s", err, out)
	}
	pid := childOf(t, string(out))
	h, err := windows.OpenProcess(windows.SYNCHRONIZE|windows.PROCESS_TERMINATE, false, uint32(pid))
	if errors.Is(err, windows.ERROR_INVALID_PARAMETER) {
		return // gone already
	}
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = windows.CloseHandle(h) }()
	if ev, _ := windows.WaitForSingleObject(h, 10_000); ev != windows.WAIT_OBJECT_0 {
		_ = windows.TerminateProcess(h, 1)
		t.Fatal("the child outlived the app")
	}
}

// childOf is the child's ID the helper wrote.
func childOf(t *testing.T, out string) int {
	t.Helper()
	for line := range strings.Lines(out) {
		if v, ok := strings.CutPrefix(strings.TrimSpace(line), "child="); ok {
			pid, err := strconv.Atoi(v)
			if err != nil {
				t.Fatal(err)
			}
			return pid
		}
	}
	t.Fatalf("no child in:\n%s", out)
	return 0
}
