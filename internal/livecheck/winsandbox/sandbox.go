package winsandbox

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"reflib/internal/livecheck"
)

// Name is the name -sandbox picks Windows Sandbox by.
const Name = "windows-sandbox"

// WSBFile is the .wsb file's name in the results folder, kept as a record
// of how the run was started.
const WSBFile = "sandbox.wsb"

// EnableCommand is how the owner turns Windows Sandbox on, in an
// administrator's PowerShell, then a restart.
const EnableCommand = "Enable-WindowsOptionalFeature -Online -FeatureName Containers-DisposableClientVM -All"

// ErrNotInstalled is returned when Windows Sandbox is not on this machine.
var ErrNotInstalled = errors.New("windows Sandbox is not installed: in an administrator's PowerShell run " +
	EnableCommand + ", then restart")

// ErrAlreadyRunning is returned when a sandbox is open: Windows runs one at
// a time.
var ErrAlreadyRunning = errors.New("windows Sandbox is already running: close it first")

// The processes of a running sandbox, by the system's versions.
var processes = []string{
	"WindowsSandbox.exe", "WindowsSandboxClient.exe",
	"WindowsSandboxRemoteSession.exe", "WindowsSandboxServer.exe",
}

// Sandbox is Windows Sandbox.
type Sandbox struct{}

// Name implements livecheck.Sandbox.
func (Sandbox) Name() string { return Name }

// Start writes the .wsb file into the results folder and opens it.
func (Sandbox) Start(ctx context.Context, s livecheck.Setup) error {
	program, err := exec.LookPath("WindowsSandbox")
	if err != nil {
		return ErrNotInstalled
	}
	if running(processes...) {
		return ErrAlreadyRunning
	}
	data, err := WSB(s, webViewRuntime())
	if err != nil {
		return err
	}
	file := filepath.Join(s.Results.Host, WSBFile)
	if err := os.WriteFile(file, data, 0o644); err != nil {
		return err
	}
	cmd := exec.CommandContext(ctx, program, file)
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("opening %s: %w", file, err)
	}
	go func() { _ = cmd.Wait() }()
	return nil
}

// webViewRuntime is the folder of this computer's WebView2 runtime, empty
// when it is not there. Windows Sandbox's own may be named in its registry
// with no files behind it (seen 2026-12-21, after a Windows update), and the
// app draws no window without one.
func webViewRuntime() string {
	dir := filepath.Join(os.Getenv("ProgramFiles(x86)"), "Microsoft", "EdgeWebView", "Application")
	if info, err := os.Stat(dir); err != nil || !info.IsDir() {
		return ""
	}
	return dir
}

// Stop ends a sandbox still open: the driver shuts it down itself when it
// is done, so this is for a run that timed out or failed. A process that
// went by itself, or with another of them, is no error: what counts is
// what tasklist lists, not taskkill's words, which are in the system's
// language.
func (Sandbox) Stop() error {
	var errs []error
	for _, p := range processes {
		if !running(p) {
			continue
		}
		out, err := exec.Command("taskkill", "/F", "/IM", p).CombinedOutput()
		if err != nil && running(p) {
			errs = append(errs, fmt.Errorf("taskkill %s: %s", p, strings.TrimSpace(string(out))))
		}
	}
	return errors.Join(errs...)
}

// running says whether any of the processes runs now.
func running(names ...string) bool {
	out, err := exec.Command("tasklist", "/FO", "CSV", "/NH").Output()
	if err != nil {
		return false
	}
	return listsAny(string(out), names)
}

// listsAny says whether tasklist's CSV names any of the processes.
func listsAny(csv string, names []string) bool {
	low := strings.ToLower(csv)
	for _, n := range names {
		if strings.Contains(low, `"`+strings.ToLower(n)+`"`) {
			return true
		}
	}
	return false
}
