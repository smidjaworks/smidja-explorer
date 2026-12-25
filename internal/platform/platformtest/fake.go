// Package platformtest holds the stand-ins of internal/platform for tests,
// never part of the app: Fake, a contracts.Platform that answers from fields
// the test sets and records what it was asked to do, and FakeFiles, a
// contracts.Files in memory. What they share with the real implementation
// (the walk, the checked rename and copy, the rules of a name) they call in
// internal/platform; nothing is copied here.
package platformtest

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"image"
	"image/png"
	"io"
	"io/fs"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"syscall"
	"time"

	"reflib/internal/contracts"
	"reflib/internal/platform"
	"reflib/internal/platform/anyos"
)

// Fake is a contracts.Platform with no operating system behind it. The zero
// value is not usable; call NewFake.
//
// It is a contracts.Files too, on the real disk: it changes and reads the
// files of a test's t.TempDir() as the real one does, with the system's own
// parts (the recycle bin, the watches, opening and showing files, icons,
// origins) played from its fields and recorded. It passes the suite of
// internal/platform/filestest as the real one does. Tests whose code still
// reads the disk directly use it; FakeFiles keeps its files in memory.
type Fake struct {
	mu sync.Mutex

	// What the fake answers with. Set these before use.
	Now         contracts.Activity          // returned by Activity
	GPU         *contracts.GPUUsage         // returned by GPUUsage, with GPUProcs' others filled in; nil: no reading
	GPUProcs    map[int]GPUProc             // the card's use per process, by process ID
	Card        contracts.GPUInfo           // returned by GPUInfo
	ProxyAddr   string                      // returned by Proxy for every address; "" for none
	Children    map[int][]int               // the processes each process started, for ChildProcesses
	Programs    []string                    // returned by RunningPrograms
	Origins     map[string]contracts.Origin // by path
	DriveKinds  map[string]string           // by path prefix; no match gives "fixed"
	PlaceList   []contracts.Place           // returned by Places
	DataFolder  string                      // returned by DataDir
	FreeBytes   int64                       // returned by FreeSpace; 0 means a terabyte
	DriveBytes  int64                       // the size DriveSpace gives every drive; 0 means two terabytes
	NoWebView   bool                        // WebViewVersion reports none
	Display     string                      // returned by DisplayLanguage, a BCP 47 tag; "" as when it cannot be read
	Clipboard   []byte                      // the PNG ClipboardImage gives; nil: no picture on the clipboard
	ClipFiles   contracts.ClipboardFiles    // the files on the clipboard, as ClipboardFiles gives and SetClipboardFiles keeps
	NoClipboard bool                        // SetClipboardFiles fails, as on a system without a clipboard
	NoIcons     bool                        // FileIcon answers ErrNoIcons, as on a system without icons
	WatchErr    error                       // returned by Watch when set, as by a system without watching
	RenameErr   error                       // returned by Rename when set, as when a file is in use
	FailCopy    map[string]error            // returned by CopyFile, MoveFile and Rename for a source of this name, as for a file held open
	FailMakeDir map[string]error            // returned by MakeDir for a folder of this name
	SourceStays map[string]error            // a source of this name is on another drive and cannot be taken: Rename refuses it, MoveFile copies it and leaves it, for this reason
	BinDir      string                      // the folder Trash moves the files into; "" holds them in memory
	FailTrash   map[string]error            // returned by Trash for a path of this name; nothing of that call moves
	ReadBytes   int64                       // returned by ProcessReadBytes
	Running     map[int]bool                // the process IDs ProcessRunning finds
	// Found answers FindProgram, by the path asked at, else by the name;
	// what is not in it is ErrProgramNotFound.
	Found map[string]contracts.FoundProgram
	// Outputs answers ProgramOutput, by the path and the arguments joined
	// by spaces ("C:\node\node.exe --version"); what is not in it fails as
	// a program that cannot run.
	Outputs map[string]string
	Err     error // returned by every method when set

	// What the fake was asked to do.
	Trashed  []string
	Restored []string // the paths Restore put back
	Revealed []string
	Opened   []string
	URLs     []string // the web addresses OpenURL opened
	Told     []string // the titles of the message boxes shown
	Lowered  []int
	Icons    []string // the names FileIcon was asked for, with the size: ".psd 48"
	Bound    []int
	// Listeners is the process ListenerOn names for a port.
	Listeners map[int]int
	Started   [][]string // the programs StartApart was asked to start, each with its arguments
	// Jobs are the programs StartInJob started, which run until a test
	// ends them.
	Jobs []*FakeJob
	// PathOfUser is the user's own PATH, which UserPath reads and
	// SetUserPath writes.
	PathOfUser string
	// AutostartMoves are the calls of MoveAutostart: from, to, name.
	AutostartMoves [][3]string
	Renamed        [][2]string // from, to
	Copied         [][2]string
	Moved          [][2]string
	// The paths HandOver was told of.
	HandedOver []string
	// Every call of Files, with its actor; one whose context names none is
	// refused with ErrNoActor (ADR 0050 §12).
	Calls []FakeCall

	bin     []binItem                               // what Trash took, oldest first
	watches map[string]func(contracts.FolderChange) // armed watches, by lower-case root
	trees   map[string]bool                         // whether each watch takes the folders below
}

var (
	_ contracts.Platform = (*Fake)(nil)
	_ contracts.Files    = (*Fake)(nil)
)

func NewFake() *Fake {
	return &Fake{
		Origins:    map[string]contracts.Origin{},
		DriveKinds: map[string]string{},
		watches:    map[string]func(contracts.FolderChange){},
		trees:      map[string]bool{},
	}
}

// Watch arms a watch that reports only what a test plays with Change.
func (f *Fake) Watch(ctx context.Context, root string, tree bool, changed func(contracts.FolderChange)) (func(), error) {
	if err := f.acted(ctx, "watch", root, ""); err != nil {
		return nil, err
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.Err != nil {
		return nil, f.Err
	}
	if f.WatchErr != nil {
		return nil, f.WatchErr
	}
	key := contracts.PathKey(root)
	f.watches[key] = changed
	f.trees[key] = tree
	return func() {
		f.mu.Lock()
		defer f.mu.Unlock()
		delete(f.watches, key)
		delete(f.trees, key)
	}, nil
}

// Watching reports whether a watch of root is armed, and whether it takes
// the folders below.
func (f *Fake) Watching(root string) (on, tree bool) {
	f.mu.Lock()
	defer f.mu.Unlock()
	key := contracts.PathKey(root)
	_, on = f.watches[key]
	return on, f.trees[key]
}

// Change plays a change to the watch of root, as the system would report
// it. It reports whether such a watch was armed.
func (f *Fake) Change(root string, ch contracts.FolderChange) bool {
	f.mu.Lock()
	changed := f.watches[contracts.PathKey(root)]
	f.mu.Unlock()
	if changed == nil {
		return false
	}
	changed(ch)
	return true
}

func (f *Fake) ReadOrigin(ctx context.Context, path string) (contracts.Origin, bool, error) {
	if err := f.acted(ctx, "origin", path, ""); err != nil {
		return contracts.Origin{}, false, err
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	o, ok := f.Origins[path]
	return o, ok, f.Err
}

func (f *Fake) Places() ([]contracts.Place, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]contracts.Place(nil), f.PlaceList...), f.Err
}

func (f *Fake) Activity([]int) (contracts.Activity, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.Now, f.Err
}

// GPUProc is one process's use of the card, for Fake.GPUProcs.
type GPUProc struct {
	Pct, EncPct, MemMB int
}

// GPUUsage answers GPU, ErrNoGPUReading while it is nil. With a source that
// gives per-process numbers, the others' are summed from GPUProcs, leaving
// out own, as the system's are.
func (f *Fake) GPUUsage(own []int) (contracts.GPUUsage, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.GPU == nil {
		return contracts.GPUUsage{}, contracts.ErrNoGPUReading
	}
	u := *f.GPU
	if u.Source == contracts.GPUFromWhole {
		return u, f.Err
	}
	u.OthersPct, u.OthersEncPct, u.OthersMemMB = 0, 0, 0
	u.ProcMemMB = make(map[int]int, len(f.GPUProcs))
	for pid, p := range f.GPUProcs {
		u.ProcMemMB[pid] = p.MemMB
		if !slices.Contains(own, pid) {
			u.OthersPct += p.Pct
			u.OthersEncPct += p.EncPct
			u.OthersMemMB += p.MemMB
		}
	}
	return u, f.Err
}

// GPUInfo is Card.
func (f *Fake) GPUInfo() (contracts.GPUInfo, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.Card, f.Err
}

// Proxy is ProxyAddr, for every address.
func (f *Fake) Proxy(*url.URL) (*url.URL, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.Err != nil || f.ProxyAddr == "" {
		return nil, f.Err
	}
	return url.Parse(f.ProxyAddr)
}

// ChildProcesses follows Children down from pid.
func (f *Fake) ChildProcesses(pid int) ([]int, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return anyos.Descendants(pid, f.Children), f.Err
}

// RunningPrograms answers Programs.
func (f *Fake) RunningPrograms() ([]string, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return slices.Clone(f.Programs), f.Err
}

func (f *Fake) LowerPriority(pid int) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.Lowered = append(f.Lowered, pid)
	return f.Err
}

// Icon returns a fixed one-pixel PNG, and records what it was asked for.
func (f *Fake) Icon(ctx context.Context, name string, size int) ([]byte, error) {
	if err := f.acted(ctx, "icon", name, ""); err != nil {
		return nil, err
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	f.Icons = append(f.Icons, fmt.Sprintf("%s %d", name, size))
	if f.NoIcons {
		return nil, contracts.ErrNoIcons
	}
	return append([]byte(nil), onePixelPNG...), f.Err
}

// Trash takes files off the disk into BinDir, or into memory without one,
// from where Restore puts them back. As the system's, it looks at every path
// first: a folder, a link or a file that is not there refuses the call, and
// nothing moves.
func (f *Fake) Trash(ctx context.Context, paths []string) error {
	if err := f.acted(ctx, "trash", strings.Join(paths, "|"), ""); err != nil {
		return err
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.Err != nil {
		return f.Err
	}
	for _, p := range paths {
		if err := f.mayTrash(p); err != nil {
			return err
		}
	}
	for _, p := range paths {
		item, err := f.toBin(p)
		if err != nil {
			return err
		}
		f.bin = append(f.bin, item)
		f.Trashed = append(f.Trashed, p)
	}
	return nil
}

// mayTrash says why the bin refuses the file at path: what is there is no
// plain file, or FailTrash names it.
func (f *Fake) mayTrash(path string) error {
	info, err := os.Lstat(path)
	if err != nil {
		return err
	}
	if !info.Mode().IsRegular() {
		return fmt.Errorf("%s: %w", path, contracts.ErrNotAFile)
	}
	return f.FailTrash[filepath.Base(path)]
}

// binItem is a file Trash took: where it was, when, and where the fake
// keeps it: at held in BinDir, or, without one, its bytes, mode and time.
type binItem struct {
	from, held string
	at         time.Time
	data       []byte
	info       fs.FileInfo
}

// toBin takes the file at path off the disk; the lock is held.
func (f *Fake) toBin(path string) (binItem, error) {
	item := binItem{from: path, at: time.Now()}
	if f.BinDir != "" {
		item.held = filepath.Join(f.BinDir, fmt.Sprintf("%d-%s", len(f.Trashed), filepath.Base(path)))
		return item, anyos.RenameChecked(path, item.held)
	}
	var err error
	if item.info, err = os.Stat(path); err != nil {
		return item, err
	}
	if item.data, err = os.ReadFile(path); err != nil {
		return item, err
	}
	return item, os.Remove(path)
}

// back puts the file on the disk again, where it was, with its time.
func (b binItem) back(path string) error {
	if b.held != "" {
		return anyos.RenameChecked(b.held, path)
	}
	if err := os.WriteFile(path, b.data, b.info.Mode().Perm()); err != nil {
		return err
	}
	return os.Chtimes(path, b.info.ModTime(), b.info.ModTime())
}

// Restore puts back the newest file Trash took from path at after or later,
// as the shell's Restore does.
func (f *Fake) Restore(ctx context.Context, path string, after time.Time) error {
	if err := f.acted(ctx, "restore", path, ""); err != nil {
		return err
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.Err != nil {
		return f.Err
	}
	at := -1
	for i, item := range f.bin {
		if contracts.PathKey(item.from) == contracts.PathKey(path) && !item.at.Before(after) {
			at = i
		}
	}
	if at < 0 {
		return fmt.Errorf("restore %s: %w", path, contracts.ErrNotInBin)
	}
	if _, err := os.Lstat(path); err == nil {
		return fmt.Errorf("restore %s: %w", path, contracts.ErrNameTaken)
	}
	if err := f.bin[at].back(path); err != nil {
		return err
	}
	f.bin = slices.Delete(f.bin, at, at+1)
	f.Restored = append(f.Restored, path)
	return nil
}

// RestoreAll is Restore of each item.
func (f *Fake) RestoreAll(ctx context.Context, items []contracts.Binned) []error {
	return anyos.RestoreEach(ctx, f, items)
}

func (f *Fake) Reveal(ctx context.Context, path string) error {
	if err := f.acted(ctx, "reveal", path, ""); err != nil {
		return err
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	f.Revealed = append(f.Revealed, path)
	return f.Err
}

// OpenWithSystem records the path of a file or folder that is there; it
// starts nothing.
func (f *Fake) OpenWithSystem(ctx context.Context, path string) error {
	if err := f.acted(ctx, "open-with", path, ""); err != nil {
		return err
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.Err != nil {
		return f.Err
	}
	if _, err := os.Stat(path); err != nil {
		return err
	}
	f.Opened = append(f.Opened, path)
	return nil
}

// OpenURL records a web address, as the system's does refusing any other;
// it starts nothing.
func (f *Fake) OpenURL(address string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.Err != nil {
		return f.Err
	}
	if !contracts.WebAddress(address) {
		return contracts.ErrNotWebAddress
	}
	f.URLs = append(f.URLs, address)
	return nil
}

func (f *Fake) DataDir() (string, error) { return f.DataFolder, f.Err }

// ClipboardImage is the picture set in Clipboard, nil for none.
func (f *Fake) ClipboardImage() ([]byte, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.Clipboard, f.Err
}

// ClipboardFiles are the files set in ClipFiles.
func (f *Fake) ClipboardFiles() (contracts.ClipboardFiles, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return contracts.ClipboardFiles{Paths: slices.Clone(f.ClipFiles.Paths), Cut: f.ClipFiles.Cut}, f.Err
}

// SetClipboardFiles keeps the files in ClipFiles, so ClipboardFiles gives them back.
func (f *Fake) SetClipboardFiles(files contracts.ClipboardFiles) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.Err != nil {
		return f.Err
	}
	if f.NoClipboard {
		return contracts.ErrNotOnThisSystem
	}
	f.ClipFiles = contracts.ClipboardFiles{Paths: slices.Clone(files.Paths), Cut: files.Cut}
	return nil
}

func (f *Fake) WebViewVersion() (string, error) {
	if f.NoWebView {
		return "", errors.New("no web view")
	}
	return "1.0", f.Err
}

// ProcessMemory is a small, steady amount for any process.
func (f *Fake) ProcessMemory(int) (contracts.MemoryUse, error) {
	return contracts.MemoryUse{Now: 64 << 20, Peak: 80 << 20}, f.Err
}

// ProcessReadBytes is ReadBytes, for any process.
func (f *Fake) ProcessReadBytes(int) (int64, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.ReadBytes, f.Err
}

// ProcessRunning finds the IDs in Running.
func (f *Fake) ProcessRunning(pid int) bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.Running[pid]
}

// DisplayLanguage is Display.
func (f *Fake) DisplayLanguage() string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.Display
}

// SystemVersion is that of a Windows 11.
func (f *Fake) SystemVersion() (contracts.SystemVersion, error) {
	return contracts.SystemVersion{Major: 10, Build: 26200, Release: "11"}, f.Err
}

func (f *Fake) Tell(title, text, link string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.Told = append(f.Told, title)
}

// DriveSpace names the drive by the volume of the path (/ without one),
// free as FreeSpace says, of DriveBytes.
func (f *Fake) DriveSpace(path string) (contracts.DriveSpace, error) {
	free, err := f.FreeSpace(path)
	f.mu.Lock()
	defer f.mu.Unlock()
	total := f.DriveBytes
	if total == 0 {
		total = 2 << 40
	}
	return contracts.DriveSpace{Root: filepath.VolumeName(path) + string(filepath.Separator), Free: free, Total: total}, err
}

// SetFreeBytes changes FreeBytes while the fake is in use: a drive that
// fills while a download runs.
func (f *Fake) SetFreeBytes(n int64) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.FreeBytes = n
}

func (f *Fake) FreeSpace(string) (int64, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.FreeBytes == 0 {
		return 1 << 40, f.Err
	}
	return f.FreeBytes, f.Err
}

// DriveKind answers from the longest matching prefix in DriveKinds.
func (f *Fake) DriveKind(path string) (string, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	kind, best := "fixed", -1
	for prefix, k := range f.DriveKinds {
		if len(prefix) > best && len(path) >= len(prefix) && path[:len(prefix)] == prefix {
			kind, best = k, len(prefix)
		}
	}
	return kind, f.Err
}

// WindowlessChild has nothing to set.
func (f *Fake) WindowlessChild() *syscall.SysProcAttr { return nil }

// ListenLocal serves the system's real local channel: a test talks to it
// as a client would.
func (f *Fake) ListenLocal(name string) (contracts.LocalListener, error) {
	return platform.New().ListenLocal(name)
}

// DialLocal opens the system's real local channel.
func (f *Fake) DialLocal(name string) (io.ReadWriteCloser, error) {
	return platform.New().DialLocal(name)
}

// StartApart records the program and its arguments in Started and starts
// nothing; it returns Err.
func (f *Fake) StartApart(program string, args ...string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.Started = append(f.Started, append([]string{program}, args...))
	return f.Err
}

// UserPath is PathOfUser, or Err.
func (f *Fake) UserPath() (string, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.PathOfUser, f.Err
}

// SetUserPath sets PathOfUser unless Err is set.
func (f *Fake) SetUserPath(value string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.Err != nil {
		return f.Err
	}
	f.PathOfUser = value
	return nil
}

// MoveAutostart records the call in AutostartMoves and moves nothing; it
// returns Err.
func (f *Fake) MoveAutostart(from, to, name string) (bool, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.AutostartMoves = append(f.AutostartMoves, [3]string{from, to, name})
	return false, f.Err
}

// BindLifetime records the process ID in Bound and returns Err.
func (f *Fake) BindLifetime(pid int) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.Bound = append(f.Bound, pid)
	return f.Err
}

// ListenerOn returns Listeners' process for the port, and Err.
func (f *Fake) ListenerOn(port int) (int, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.Listeners[port], f.Err
}

var onePixelPNG = func() []byte {
	var b bytes.Buffer
	if err := png.Encode(&b, image.NewNRGBA(image.Rect(0, 0, 1, 1))); err != nil {
		panic(err)
	}
	return b.Bytes()
}()

// CheckName applies the rules of Windows, so tests see what the owner sees.
func (f *Fake) CheckName(name string) contracts.NameCheck { return anyos.WindowsName(name) }

// Rename renames on the real disk, refusing a taken name, and records it.
// RenameErr, when set, is returned instead and nothing is renamed; so is
// the error FailCopy has for the name of from.
func (f *Fake) Rename(ctx context.Context, from, to string) error {
	if err := f.acted(ctx, "rename", from, to); err != nil {
		return err
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.Err != nil {
		return f.Err
	}
	if err := f.FailCopy[filepath.Base(from)]; err != nil {
		return err
	}
	if f.SourceStays[filepath.Base(from)] != nil {
		return contracts.ErrOtherDrive
	}
	if f.RenameErr != nil {
		return f.RenameErr
	}
	if err := anyos.RenameChecked(from, to); err != nil {
		return err
	}
	f.Renamed = append(f.Renamed, [2]string{from, to})
	return nil
}

// CopyFile copies on the real disk, refusing a taken name, and records it.
// A source named in FailCopy fails with its error.
func (f *Fake) CopyFile(ctx context.Context, from, to string, progress func(done int64) bool) error {
	if err := f.acted(ctx, "copy", from, to); err != nil {
		return err
	}
	if err := f.failFor(from); err != nil {
		return err
	}
	if err := anyos.CopyChecked(from, to, progress); err != nil {
		return err
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	f.Copied = append(f.Copied, [2]string{from, to})
	return nil
}

// MoveFile renames on the real disk, refusing a taken name, and records it.
// It asks progress once, before the rename: an answer of false stops the
// move, and nothing moves.
func (f *Fake) MoveFile(ctx context.Context, from, to string, progress func(done int64) bool) error {
	if err := f.acted(ctx, "move", from, to); err != nil {
		return err
	}
	if err := f.failFor(from); err != nil {
		return err
	}
	if progress != nil && !progress(0) {
		return fmt.Errorf("move %s to %s: %w", from, to, contracts.ErrCancelled)
	}
	if why := f.SourceStays[filepath.Base(from)]; why != nil {
		return errors.Join(f.CopyFile(ctx, from, to, progress), contracts.ErrSourceStayed, why)
	}
	if err := anyos.RenameChecked(from, to); err != nil {
		return err
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	f.Moved = append(f.Moved, [2]string{from, to})
	return nil
}

func (f *Fake) RemoveEmptyDir(ctx context.Context, path string) error {
	if err := f.acted(ctx, "rmdir", path, ""); err != nil {
		return err
	}
	if f.Error() != nil {
		return f.Error()
	}
	return anyos.RemoveEmpty(path)
}

// failFor is the error set for a source, or the one for every method.
func (f *Fake) failFor(from string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.Err != nil {
		return f.Err
	}
	return f.FailCopy[filepath.Base(from)]
}

// Error is the error set for every method.
func (f *Fake) Error() error {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.Err
}

// List reads the real disk.
func (f *Fake) List(ctx context.Context, dir string) ([]contracts.Entry, error) {
	if err := f.acted(ctx, "list", dir, ""); err != nil {
		return nil, err
	}
	return f.list(ctx, dir)
}

// list reads the real disk unrecorded, for a walk.
func (f *Fake) list(ctx context.Context, dir string) ([]contracts.Entry, error) {
	if err := f.Error(); err != nil {
		return nil, err
	}
	return platform.NewFiles().List(ctx, dir)
}

// Stat reads the real disk.
func (f *Fake) Stat(ctx context.Context, path string) (contracts.Entry, error) {
	if err := f.acted(ctx, "stat", path, ""); err != nil {
		return contracts.Entry{}, err
	}
	if err := f.Error(); err != nil {
		return contracts.Entry{}, err
	}
	return platform.NewFiles().Stat(ctx, path)
}

// Walk walks the real disk.
func (f *Fake) Walk(ctx context.Context, root string, visit func(contracts.Entry) error) error {
	if err := f.acted(ctx, "walk", root, ""); err != nil {
		return err
	}
	return anyos.WalkWith(ctx, root, f.list, visit)
}

// Open opens a file of the real disk.
func (f *Fake) Open(ctx context.Context, path string) (contracts.ReadFile, error) {
	if err := f.acted(ctx, "open", path, ""); err != nil {
		return nil, err
	}
	if err := f.Error(); err != nil {
		return nil, err
	}
	return platform.NewFiles().Open(ctx, path)
}

// HandOver records the path.
func (f *Fake) HandOver(ctx context.Context, path string) {
	mustName(f.acted(ctx, "hand-over", path, ""))
	f.mu.Lock()
	defer f.mu.Unlock()
	f.HandedOver = append(f.HandedOver, path)
}

// MakeDir makes the folder on the real disk.
func (f *Fake) MakeDir(ctx context.Context, path string) error {
	if err := f.acted(ctx, "mkdir", path, ""); err != nil {
		return err
	}
	if err := f.Error(); err != nil {
		return err
	}
	if err := f.FailMakeDir[filepath.Base(path)]; err != nil {
		return err
	}
	return platform.NewFiles().MakeDir(ctx, path)
}

// CreateNew writes on the real disk, as the system's does.
func (f *Fake) CreateNew(ctx context.Context, path string) (contracts.NewFile, error) {
	if err := f.acted(ctx, "create", path, ""); err != nil {
		return nil, err
	}
	if err := f.Error(); err != nil {
		return nil, err
	}
	return platform.NewFiles().CreateNew(ctx, path)
}

// ReplaceOwn writes on the real disk, as the system's does.
func (f *Fake) ReplaceOwn(ctx context.Context, path, md5 string) (contracts.NewFile, error) {
	if err := f.acted(ctx, "replace", path, ""); err != nil {
		return nil, err
	}
	if err := f.Error(); err != nil {
		return nil, err
	}
	return platform.NewFiles().ReplaceOwn(ctx, path, md5)
}

// acted records a call of Files and refuses it when its context names no
// actor.
func (f *Fake) acted(ctx context.Context, op, path, to string) error {
	a, ok := contracts.ActorOf(ctx)
	f.mu.Lock()
	f.Calls = append(f.Calls, FakeCall{Op: op, Path: path, To: to, Actor: a, Named: ok})
	f.mu.Unlock()
	return named(ctx, op, path)
}
