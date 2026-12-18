//go:build !windows

package platform

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"time"

	"reflib/internal/contracts"
	"reflib/internal/platform/anyos"
)

// machine is the placeholder for systems without an implementation yet
// (Linux is planned, see docs/linux-port.md). Browsing works; the rest
// reports ErrNotImplemented, a gap a system's own package fills, or
// contracts.ErrNotOnThisSystem for what such a system will not have. A method
// with no error to answer with says on it what it answers instead.
type machine struct{}

// disk is the owner's files there: the shared reads, the rest below.
type disk struct{ anyos.Disk }

// marks reads what these systems keep of an entry.
type marks struct{}

// desktop does nothing: there is no window system to ask yet.
type desktop struct{}

// System is the code of the system the build is for: "linux", or "other"
// for every system without texts of its own. The UI chooses the texts that
// name the system's things by it (api.BootInfo).
func System() string {
	if runtime.GOOS == "linux" {
		return "linux"
	}
	return "other"
}

// native is the fallback: every system without a package of its own.
// Linux compares names with case; the others it stands in for (macOS's
// usual disks) fold it.
func native() anyos.System {
	return anyos.System{
		Platform: machine{}, Files: disk{anyos.Disk{Marks: marks{}}}, Desktop: desktop{}, Marks: marks{},
		NamesFoldCase: runtime.GOOS != "linux",
	}
}

// Created falls back to the modified time: most of these systems do not
// record when a file landed on disk in what a listing returns.
func (marks) Created(info fs.FileInfo) time.Time { return info.ModTime() }

// MarkHidden cannot hide a file here without renaming it: a dot in front of
// the name is what hides it.
func (marks) MarkHidden(string) error { return ErrNotImplemented }

// Hidden reports whether a listing entry is a dot file.
func (marks) Hidden(info fs.FileInfo) bool { return strings.HasPrefix(info.Name(), ".") }

// ReadOnly reports whether the owner may not write the entry.
func (marks) ReadOnly(info fs.FileInfo) bool { return info.Mode().Perm()&0o200 == 0 }

func (machine) Places() ([]contracts.Place, error) {
	return append(knownDirs(), contracts.Place{Kind: "drive", Name: "/", Path: "/"}), nil
}

func (disk) ReadOrigin(context.Context, string) (contracts.Origin, bool, error) {
	return contracts.Origin{}, false, nil
}

// Activity reads nothing here yet: nothing in front, no idle time, on mains,
// so the governor holds work only for what it reads elsewhere.
func (machine) Activity([]int) (contracts.Activity, error) {
	return contracts.Activity{}, nil
}

// GPUUsage: no card is read here yet; the governor then holds heavy work
// only for its other signals.
func (machine) GPUUsage([]int) (contracts.GPUUsage, error) {
	return contracts.GPUUsage{}, contracts.ErrNoGPUReading
}

// GPUInfo: no card is read here yet, so the runtime pack is not offered;
// no runtime part is known to be missing.
func (machine) GPUInfo() (contracts.GPUInfo, error) {
	return contracts.GPUInfo{}, nil
}

// Proxy is the environment's (HTTPS_PROXY, HTTP_PROXY, NO_PROXY).
func (machine) Proxy(target *url.URL) (*url.URL, error) {
	return http.ProxyFromEnvironment(&http.Request{URL: target})
}

func (machine) ChildProcesses(int) ([]int, error)  { return nil, ErrNotImplemented }
func (machine) RunningPrograms() ([]string, error) { return nil, ErrNotImplemented }

func (machine) LowerPriority(int) error         { return ErrNotImplemented }
func (machine) FreeSpace(string) (int64, error) { return 0, ErrNotImplemented }

func (machine) DriveSpace(string) (contracts.DriveSpace, error) {
	return contracts.DriveSpace{}, ErrNotImplemented
}

// WindowlessChild has nothing to set: these systems open no window for a
// child.
func (machine) WindowlessChild() *syscall.SysProcAttr { return nil }

// WebViewVersion: WebKitGTK is a dependency of the package, not something
// the owner installs, so there is nothing to look for.
func (machine) WebViewVersion() (string, error) { return "system", nil }

// UserPath and SetUserPath are the installer's, which is Windows only.
func (machine) UserPath() (string, error) { return "", contracts.ErrNotOnThisSystem }

func (machine) SetUserPath(string) error { return contracts.ErrNotOnThisSystem }

// MoveAutostart has nothing to move, truly: no version before the app's
// name started with these systems.
func (machine) MoveAutostart(string, string, string) (bool, error) { return false, nil }

func (machine) SystemVersion() (contracts.SystemVersion, error) {
	return contracts.SystemVersion{}, ErrNotImplemented
}

// Tell writes to stderr: there is no message box without a window system.
// DisplayLanguage reads the locale the environment sets, as POSIX systems
// name it ("cs_CZ.UTF-8" is cs-CZ); empty when none is set.
func (machine) DisplayLanguage() string {
	for _, name := range []string{"LC_ALL", "LC_MESSAGES", "LANG"} {
		if v := os.Getenv(name); v != "" && v != "C" && v != "POSIX" {
			tag, _, _ := strings.Cut(v, ".")
			return strings.ReplaceAll(tag, "_", "-")
		}
	}
	return ""
}

func (machine) Tell(title, text, link string) {
	fmt.Fprintln(os.Stderr, title)
	fmt.Fprintln(os.Stderr, text)
	fmt.Fprintln(os.Stderr, link)
}
func (disk) Icon(context.Context, string, int) ([]byte, error) { return nil, contracts.ErrNoIcons }
func (disk) Trash(context.Context, []string) error             { return ErrNotImplemented }
func (disk) Restore(context.Context, string, time.Time) error  { return ErrNotImplemented }
func (disk) Reveal(context.Context, string) error              { return ErrNotImplemented }

// OpenURL opens nothing here yet; an address that is no web address is
// refused first, as everywhere.
func (machine) OpenURL(address string) error {
	if !contracts.WebAddress(address) {
		return contracts.ErrNotWebAddress
	}
	return ErrNotImplemented
}

func (machine) FindProgram(name, at string) (contracts.FoundProgram, error) {
	return anyos.FindProgram(name, at)
}

func (machine) ProgramOutput(ctx context.Context, path string, args ...string) (string, error) {
	return anyos.ProgramOutput(ctx, nil, path, args...)
}

// StartInJob is not written for these systems yet: a cgroup is the plan
// for Linux. Extensions' tools do not start here meanwhile.
func (machine) StartInJob(contracts.JobStart) (contracts.JobProcess, error) {
	return nil, ErrNotImplemented
}

// BindLifetime binds nothing here yet: Windows comes first (the port is
// deferred). The callers log it; the worker still exits when its stdin
// closes, and a model server is killed when the app stops.
func (machine) BindLifetime(int) error { return ErrNotImplemented }

func (machine) ListenerOn(int) (int, error) { return 0, ErrNotImplemented }

func (machine) ProcessMemory(int) (contracts.MemoryUse, error) {
	return contracts.MemoryUse{}, ErrNotImplemented
}
func (machine) ProcessReadBytes(int) (int64, error) { return 0, ErrNotImplemented }

// ProcessRunning cannot tell here yet and says no, as the contract has a
// system that cannot tell answer: the copy that left the running marker
// is taken as gone.
func (machine) ProcessRunning(int) bool { return false }

// DriveKind cannot tell the kind of a drive here yet and says "fixed", as
// the contract has a system that cannot tell answer: every folder may
// hold a library.
func (machine) DriveKind(string) (string, error) { return "fixed", nil }

// Watch is not written for these systems yet; inotify is the plan for Linux
// (ADR 0037). The app finds changes by its scans meanwhile.
func (disk) Watch(context.Context, string, bool, func(contracts.FolderChange)) (func(), error) {
	return nil, contracts.ErrWatchNotSupported
}

// Open starts the desktop's opener: `open` on macOS, `xdg-open` elsewhere.
func (disk) OpenWithSystem(_ context.Context, path string) error {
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
func (machine) DataDir() (string, error) {
	if base := os.Getenv("XDG_DATA_HOME"); filepath.IsAbs(base) {
		return filepath.Join(base, anyos.AppFolder), nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".local", "share", anyos.AppFolder), nil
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
func (machine) CheckName(name string) contracts.NameCheck {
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
func (disk) Rename(_ context.Context, from, to string) error { return anyos.RenameChecked(from, to) }

func (disk) CopyFile(_ context.Context, from, to string, progress func(done int64) bool) error {
	return anyos.CopyChecked(from, to, progress)
}

// MoveFile renames; a move to another drive is not built for these systems.
func (disk) MoveFile(_ context.Context, from, to string, _ func(done int64) bool) error {
	return anyos.RenameChecked(from, to)
}

func (disk) RemoveEmptyDir(_ context.Context, path string) error { return anyos.RemoveEmpty(path) }

// CreateNew writes a part made only if free (O_EXCL) under a name new for
// this call. Commit links it to path, which fails rather than replace, and
// then lets the part's name go; these systems remove by name, and the name
// is one this call made.
func (disk) CreateNew(_ context.Context, path string) (contracts.NewFile, error) {
	if _, err := os.Lstat(path); err == nil {
		return nil, fmt.Errorf("create %s: %w", path, contracts.ErrNameTaken)
	}
	return newPart(path)
}

// newPart makes the part of a file at path.
func newPart(path string) (*newFile, error) {
	part, err := anyos.PartName(path)
	if err != nil {
		return nil, err
	}
	f, err := os.OpenFile(part, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if err != nil {
		return nil, err
	}
	return &newFile{f: f, path: path}, nil
}

// newFile is a part being written.
type newFile struct {
	f    *os.File
	path string
	done bool
}

func (n *newFile) Write(p []byte) (int, error) { return n.f.Write(p) }

func (n *newFile) Commit() error {
	if n.done {
		return errors.New("create: the file was committed or abandoned")
	}
	n.done = true
	err := n.f.Sync()
	if cerr := n.f.Close(); err == nil {
		err = cerr
	}
	if err == nil {
		err = os.Link(n.f.Name(), n.path)
		if errors.Is(err, fs.ErrExist) {
			err = contracts.ErrNameTaken
		}
	}
	_ = os.Remove(n.f.Name()) // the part this call made
	if err != nil {
		return fmt.Errorf("create %s: %w", n.path, err)
	}
	return nil
}

func (n *newFile) Abandon() {
	if n.done {
		return
	}
	n.done = true
	_ = n.f.Close()
	_ = os.Remove(n.f.Name()) // the part this call made
}

// ClipboardImage reads no clipboard on these systems yet: the app then has
// no picture to paste.
func (machine) ClipboardImage() ([]byte, error) { return nil, ErrNotImplemented }

// ClipboardFiles reads no clipboard on these systems yet: the app then has
// no files to paste.
func (machine) ClipboardFiles() (contracts.ClipboardFiles, error) {
	return contracts.ClipboardFiles{}, ErrNotImplemented
}

// SetClipboardFiles writes no clipboard on these systems yet: the app
// keeps what was copied itself.
func (machine) SetClipboardFiles(contracts.ClipboardFiles) error { return ErrNotImplemented }

// SetOwnerWindow is ignored: no question of the system's is put in front of
// the window here.
func (desktop) SetOwnerWindow(uintptr) {}

// TakeFileDrops does nothing here: elsewhere the web view takes the files
// dragged over it itself.
func (desktop) TakeFileDrops(uintptr, contracts.FileDrag) (stop func(), err error) {
	return func() {}, nil
}

// KeepBehind does nothing here: these systems have no way in yet to hand
// the foreground back.
func (desktop) KeepBehind() (stop func(), err error) { return func() {}, nil }

// ReplaceOwn writes a part as CreateNew does; its Commit checks the MD5 of
// the file at path and renames the part over it. These systems have no
// rename by handle, so the check and the rename are two steps.
func (disk) ReplaceOwn(_ context.Context, path, md5 string) (contracts.NewFile, error) {
	part, err := newPart(path)
	if err != nil {
		return nil, err
	}
	return &ownFile{newFile: *part, md5: md5}, nil
}

// ownFile is a part that replaces a file of the app's own on Commit.
type ownFile struct {
	newFile
	md5 string
}

func (n *ownFile) Commit() error {
	if n.done {
		return errors.New("replace: the file was committed or abandoned")
	}
	n.done = true
	err := n.f.Sync()
	if cerr := n.f.Close(); err == nil {
		err = cerr
	}
	if err == nil {
		err = sameMD5(n.path, n.md5)
	}
	if err == nil {
		err = os.Rename(n.f.Name(), n.path)
	}
	if err != nil {
		_ = os.Remove(n.f.Name()) // the part this call made
		return fmt.Errorf("replace %s: %w", n.path, err)
	}
	return nil
}

// sameMD5 checks the file at path has the MD5 want.
func sameMD5(path, want string) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer func() { _ = f.Close() }()
	if sum, err := anyos.MD5Of(f); err != nil || sum != want {
		return errors.Join(contracts.ErrChangedSince, err)
	}
	return nil
}
