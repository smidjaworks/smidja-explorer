//go:build !windows

package platform

import (
	"fmt"
	"io/fs"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"reflib/internal/contracts"
)

// native is the placeholder for systems without an implementation yet
// (Linux is planned, see docs/plan.md). Browsing works; the rest reports
// ErrNotImplemented.
type native struct{}

func newNative() contracts.Platform { return native{} }

// Created falls back to the modified time: most of these systems do not
// record when a file landed on disk in what a listing returns.
func Created(info fs.FileInfo) time.Time { return info.ModTime() }

// MarkHidden cannot hide a file here without renaming it: a dot in front of
// the name is what hides it.
func MarkHidden(string) error { return ErrNotImplemented }

// Hidden reports whether a listing entry is a dot file.
func Hidden(info fs.FileInfo) bool { return strings.HasPrefix(info.Name(), ".") }

func (native) Places() ([]contracts.Place, error) {
	return append(knownDirs(), contracts.Place{Kind: "drive", Name: "/", Path: "/"}), nil
}

func (native) ReadOrigin(string) (contracts.Origin, bool, error) {
	return contracts.Origin{}, false, nil
}

func (native) Activity([]int) (contracts.Activity, error) {
	return contracts.Activity{}, nil
}

// GPUUsage: no card is read here yet; the governor then holds heavy work
// only for its other signals.
func (native) GPUUsage([]int) (contracts.GPUUsage, error) {
	return contracts.GPUUsage{}, contracts.ErrNoGPUReading
}

// GPUInfo: no card is read here yet, so the runtime pack is not offered.
func (native) GPUInfo() (contracts.GPUInfo, error) {
	return contracts.GPUInfo{VCMissing: contracts.VCRuntimeDLLs}, nil
}

// Proxy is the environment's (HTTPS_PROXY, HTTP_PROXY, NO_PROXY).
func (native) Proxy(target *url.URL) (*url.URL, error) {
	return http.ProxyFromEnvironment(&http.Request{URL: target})
}

func (native) ChildProcesses(int) ([]int, error)  { return nil, ErrNotImplemented }
func (native) RunningPrograms() ([]string, error) { return nil, ErrNotImplemented }

func (native) LowerPriority(int) error         { return ErrNotImplemented }
func (native) FreeSpace(string) (int64, error) { return 0, ErrNotImplemented }

// HideConsole has nothing to do: these systems open no window for a child.
func (native) HideConsole(*exec.Cmd) {}

// WebViewVersion: WebKitGTK is a dependency of the package, not something
// the owner installs, so there is nothing to look for.
func (native) WebViewVersion() (string, error) { return "system", nil }

func (native) SystemVersion() (contracts.SystemVersion, error) {
	return contracts.SystemVersion{}, ErrNotImplemented
}

// Tell writes to stderr: there is no message box without a window system.
func (native) Tell(title, text, link string) {
	fmt.Fprintln(os.Stderr, title)
	fmt.Fprintln(os.Stderr, text)
	fmt.Fprintln(os.Stderr, link)
}
func (native) FileIcon(string, int) ([]byte, error) { return nil, contracts.ErrNoIcons }
func (native) Trash([]string) error                 { return ErrNotImplemented }
func (native) Restore(string, time.Time) error      { return ErrNotImplemented }
func (native) RevealInFileManager(string) error     { return ErrNotImplemented }
func (native) OpenURL(string) error                 { return ErrNotImplemented }
func (native) BindLifetime(int) error               { return ErrNotImplemented }

func (native) ProcessMemory(int) (contracts.MemoryUse, error) {
	return contracts.MemoryUse{}, ErrNotImplemented
}
func (native) ProcessReadBytes(int) (int64, error) { return 0, ErrNotImplemented }

// ProcessRunning says no: these systems keep no marker yet.
func (native) ProcessRunning(int) bool          { return false }
func (native) DriveKind(string) (string, error) { return "fixed", nil }

// Watch is not written for these systems yet; inotify is the plan for Linux
// (ADR 0037). The app finds changes by its scans meanwhile.
func (native) Watch(string, bool, func(contracts.FolderChange)) (func(), error) {
	return nil, contracts.ErrWatchNotSupported
}

// Open starts the desktop's opener: `open` on macOS, `xdg-open` elsewhere.
func (native) Open(path string) error {
	if _, err := os.Stat(path); err != nil {
		return err
	}
	opener := "xdg-open"
	if runtime.GOOS == "darwin" {
		opener = "open"
	}
	cmd := exec.Command(opener, path)
	if err := cmd.Start(); err != nil {
		return err
	}
	go func() { _ = cmd.Wait() }()
	return nil
}

// DataDir follows the XDG rule: $XDG_DATA_HOME, or ~/.local/share.
func (native) DataDir() (string, error) {
	if base := os.Getenv("XDG_DATA_HOME"); filepath.IsAbs(base) {
		return filepath.Join(base, appFolder), nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".local", "share", appFolder), nil
}

func (native) CreatedTime(path string) (time.Time, error) {
	info, err := os.Stat(path)
	if err != nil {
		return time.Time{}, err
	}
	return info.ModTime(), nil
}

// knownDirs returns the standard folders under the home folder that exist.
// It is the fallback where the system has no better way to ask.
func knownDirs() []contracts.Place {
	home, err := os.UserHomeDir()
	if err != nil {
		return nil
	}
	var out []contracts.Place
	for _, name := range []string{"Pictures", "Downloads", "Desktop", "Documents"} {
		p := filepath.Join(home, name)
		if st, err := os.Stat(p); err == nil && st.IsDir() {
			out = append(out, contracts.Place{Kind: "known", Name: name, Path: p})
		}
	}
	return out
}

// CheckName refuses what no system of this kind allows in a name.
func (native) CheckName(name string) contracts.NameCheck {
	switch {
	case strings.TrimSpace(name) == "":
		return contracts.NameCheck{Problem: contracts.NameEmpty}
	case name == "." || name == "..":
		return contracts.NameCheck{Problem: contracts.NameReserved}
	case strings.ContainsAny(name, "/\x00"):
		return contracts.NameCheck{Problem: contracts.NameChars, Chars: "/"}
	}
	return contracts.NameCheck{}
}

// Rename checks the name is free, then renames. The gap between the two is
// left until this system has an implementation of its own.
func (native) Rename(from, to string) error { return renameChecked(from, to) }

func (native) CopyFile(from, to string, progress func(done int64) bool) error {
	return copyChecked(from, to, progress)
}

// MoveFile renames; a move to another drive is not built for these systems.
func (native) MoveFile(from, to string, _ func(done int64) bool) error {
	return renameChecked(from, to)
}

func (native) RemoveEmptyDir(path string) error { return removeEmpty(path) }
