package contracts

import (
	"context"
	"errors"
	"net/url"
	"os/exec"
	"time"
)

// Policy and platform (ADR 0011, 0016)

// RemoteRule allows one remote producer for part of the library.
type RemoteRule struct {
	Producer  string      // a Producer constant
	DirPrefix string      // empty = every folder
	Kinds     []MediaKind // empty = images only; documents and text must be listed
}

// PrivacyPolicy decides whether a producer may see a file. Local producers
// are always allowed. Remote producers need Settings.AllowRemote and a
// matching RemoteRule. Model and runtime downloads are not producers: they
// send nothing about the library and are not subject to this check.
type PrivacyPolicy interface {
	Allows(producer string, loc Locality, f File) bool
}

// SentRecord notes that something left the machine.
type SentRecord struct {
	File     FileID
	Producer string
	Host     string
	What     string // "image", "text", "md5", "post url"
	At       time.Time
}

// SentLog is the per-file record of what was sent where.
type SentLog interface {
	RecordSent(ctx context.Context, r SentRecord) error
	SentFor(ctx context.Context, file FileID) ([]SentRecord, error)
}

// Activity is what the governor reads to decide whether background work may
// run (ADR 0021). Every value leaves out this app's own processes.
type Activity struct {
	FullScreenBusy bool          // a full-screen game or presentation is in front
	ListedProgram  string        // a program from Settings.PauseFor that is running; empty if none
	CPUUtil        int           // percent, from other processes
	IdleFor        time.Duration // since the last keyboard or mouse input
	OnBattery      bool
}

// Place is a starting point for browsing: a drive, or one of the user's
// standard folders.
type Place struct {
	Kind string // "drive" or "known"
	Name string // "C:", "Pictures"
	Path string // absolute
}

// FolderChange is what a watch reports (ADR 0037): which folder changed, not
// what happened to which file. Every system can report that much, and the
// app answers it the same way everywhere, by listing the folder again.
type FolderChange struct {
	// Dir is a folder whose entries changed: one was added, removed, renamed
	// or written to.
	Dir string
	// New means Dir itself appeared below the root, created or moved in: it
	// must be walked with everything below it.
	New bool
	// Lost means changes were dropped, as when the system's buffer ran over.
	// Dir is the root, and all of it must be walked again.
	Lost bool
	// Ended means the watch stopped by itself, as when the root went away.
	// Nothing more is reported.
	Ended bool
}

// ErrWatchNotSupported is returned by Platform.Watch on a system without an
// implementation. The app then finds changes by its scans alone.
var ErrWatchNotSupported = errors.New("watching folders is not supported on this system")

// GPUUsage is one reading of the graphics card (ADR 0047 §12): what other
// programs use of it, per process where the system tells, and the card as a
// whole. A number not known is -1.
type GPUUsage struct {
	OthersPct    int    // use by every process not among the app's own, percent
	OthersEncPct int    // their use of the video encoder, percent
	OthersMemMB  int    // their dedicated memory
	WholePct     int    // the whole card, the app's own use included
	MemFreeMB    int    // the card's memory free
	MemTotalMB   int    // the card's memory
	Source       string // where the per-process numbers came from: GPUFromNVML, GPUFromCounters or GPUFromWhole
}

// Where GPUUsage's per-process numbers came from.
const (
	GPUFromNVML     = "nvml"     // the driver's library
	GPUFromCounters = "counters" // the system's performance counters
	GPUFromWhole    = "whole"    // neither: only the whole card is known
)

// ErrNoGPUReading is returned by Platform.GPUUsage where nothing tells what
// the card does: no card, no driver library and no counters, or a system
// without an implementation.
var ErrNoGPUReading = errors.New("the graphics card cannot be read on this system")

// GPUInfo is what the graphics card and the system offer the runtime pack
// (ADR 0047 §16): the NVIDIA card and its driver, read through the
// driver's own library, and the VC++ runtime DLLs ONNX Runtime imports.
type GPUInfo struct {
	NVIDIA       bool   // an NVIDIA card answered through its driver's library
	Name         string // the card's name
	Driver       string // the driver's version, "621.01"
	ComputeMajor int    // the card's compute capability, 8 and 6 for 8.6
	ComputeMinor int
	// VCMissing lists the VC++ runtime DLLs not in the system folder, by
	// name; empty when all of them are there.
	VCMissing []string
}

// VCRuntimeDLLs are the VC++ runtime DLLs onnxruntime.dll imports from the
// system; the app neither ships nor downloads them.
var VCRuntimeDLLs = []string{"MSVCP140.dll", "MSVCP140_1.dll", "VCRUNTIME140.dll", "VCRUNTIME140_1.dll"}

// ErrNoIcons is returned by Platform.FileIcon on a system without an
// implementation. The UI then shows the file's type in place of an icon.
var ErrNoIcons = errors.New("file icons are not supported on this system")

// Why Platform.Trash moved nothing.
var (
	ErrNoRecycleBin   = errors.New("this drive has no recycle bin")
	ErrTooLargeForBin = errors.New("the file is too large for the recycle bin")
	ErrTooLongForBin  = errors.New("the path is too long for the recycle bin")
	ErrNotAFile       = errors.New("only files can be moved to the recycle bin")
	ErrNotRecycled    = errors.New("the system did not move the file to the recycle bin")
)

// Why Platform.Restore put nothing back.
var (
	ErrNotInBin    = errors.New("the recycle bin holds no such file")
	ErrNotRestored = errors.New("the system left the file in the recycle bin")
)

// Why Platform.Rename did not rename.
var (
	ErrNameTaken = errors.New("another file or folder already has this name")
	ErrInUse     = errors.New("another program has the file open")
	ErrDenied    = errors.New("the system does not allow this change")
	// Why Platform.CopyFile or MoveFile stopped.
	ErrCancelled  = errors.New("stopped before it was done")
	ErrOtherDrive = errors.New("the place is on another drive")
	ErrDiskFull   = errors.New("the drive is full")
	ErrTooLong    = errors.New("the path would be longer than the system allows")
	ErrNotEmpty   = errors.New("the folder is not empty")
	// Why Platform.OpenURL opened nothing.
	ErrNotWebAddress = errors.New("only an http or https address is opened")
)

// WebAddress reports whether address is an absolute http or https address
// with a host: the only kind Platform.OpenURL opens.
func WebAddress(address string) bool {
	u, err := url.Parse(address)
	return err == nil && (u.Scheme == "http" || u.Scheme == "https") && u.Host != "" && u.User == nil
}

// The problems Platform.CheckName finds with a name (board 15).
const (
	NameEmpty    = "name_empty"    // nothing, or only spaces
	NameChars    = "name_chars"    // has characters the system does not allow; NameCheck.Chars lists them
	NameEnd      = "name_end"      // ends in a dot or a space
	NameReserved = "name_reserved" // a name the system keeps for itself, such as CON or ..
	NameLong     = "name_long"     // longer than the system allows
)

// NameCheck is what Platform.CheckName says of a name: no Problem when the
// name may be used.
type NameCheck struct {
	Problem string
	Chars   string // for NameChars: the visible characters not allowed, each once, in the order typed; empty when only control characters are
}

// SystemVersion is the version of the operating system, for the
// diagnostics page.
type SystemVersion struct {
	Major, Minor, Build int
}

// MemoryUse is the memory a process holds, in bytes: now, and the most it
// has held since it started. On Windows these are its working set and peak
// working set.
type MemoryUse struct {
	Now, Peak int64
}

// Platform is the small set of OS-specific operations. The interface is the
// same on every operating system; internal/platform has one implementation
// per system and a fake. Nothing outside that package may ask which system
// it is running on.
type Platform interface {
	OriginReader
	// Places lists the drives and the user's standard folders (pictures,
	// downloads, desktop, documents) that exist.
	Places() ([]Place, error)
	// Activity samples the machine. Called every few seconds by the governor.
	Activity(ownPIDs []int) (Activity, error)
	// GPUUsage reads the graphics card, counting the processes in own as
	// the app's, not as other programs'. Called every few seconds by the
	// governor. ErrNoGPUReading where nothing can be read.
	GPUUsage(own []int) (GPUUsage, error)
	// GPUInfo says what the graphics card and its driver are, and whether
	// the VC++ runtime is there, for the runtime pack. A machine without an
	// NVIDIA card or its driver's library answers with NVIDIA false, not an
	// error.
	GPUInfo() (GPUInfo, error)
	// Proxy is the proxy the system's settings give for an address, nil
	// for none: on Windows the current user's WinHTTP settings, a fixed
	// proxy or the automatic script; elsewhere the environment. Model and
	// runtime downloads go through it (ADR 0047 §4).
	Proxy(target *url.URL) (*url.URL, error)
	// ChildProcesses lists the processes started by pid and, in turn, by
	// them: the app's worker and its web view's processes.
	ChildProcesses(pid int) ([]int, error)
	// RunningPrograms lists the file names of the programs running now
	// ("game.exe"), each once, for the program list of the background work.
	RunningPrograms() ([]string, error)
	// LowerPriority puts a child process below normal priority.
	LowerPriority(pid int) error
	// HideConsole prepares a console program the app starts, before it
	// starts, so the system opens no console window for it.
	HideConsole(cmd *exec.Cmd)
	// FileIcon returns the system's icon for a file as PNG, in the
	// smallest of the system's icon sizes that is at least size pixels, or
	// the largest. A name that is only an extension (".psd") gives the icon
	// of that type and touches no file; a full path gives the file's own
	// icon, for the types whose files carry one (programs, shortcuts,
	// icons). ErrNoIcons on a system that has none to give.
	FileIcon(name string, size int) ([]byte, error)
	// Trash moves files to the recycle bin, and only there: it never deletes
	// for good (ADR 0033). Every path is checked first, and if the bin could
	// not take one of them (ErrNoRecycleBin, ErrTooLargeForBin,
	// ErrTooLongForBin, ErrNotAFile) nothing is moved at all. ErrNotRecycled
	// means the system refused or left a file where it was.
	Trash(paths []string) error
	// Restore puts a file the app sent to the recycle bin back where it was:
	// the newest item of the bin whose original path is path and that was
	// deleted at after or later, through the shell's own Restore (ADR 0046
	// §3), never by moving the bin's files by hand. A name taken at path is
	// ErrNameTaken and nothing moves; no such item is ErrNotInBin. It is the
	// only way out of the bin, and only for a step the owner undoes.
	Restore(path string, after time.Time) error
	// CreatedTime returns when the file landed on disk, falling back to the
	// modified time where the filesystem does not record it.
	CreatedTime(path string) (time.Time, error)
	RevealInFileManager(path string) error
	// Open opens a file with the program the system has for its type, as a
	// double click in the file manager does. A file that is not there is an
	// error and starts nothing. ErrTooLong means the system cannot hand this
	// path to a program (on Windows, a path of 260 characters or more).
	Open(path string) error
	// OpenURL opens a web address in the browser the system has. Anything
	// but an http or https address (WebAddress) is ErrNotWebAddress and
	// starts nothing.
	OpenURL(address string) error
	// DriveKind returns "fixed", "removable" or "network" for the drive a
	// path is on. Only fixed drives may hold library folders (ADR 0025).
	DriveKind(path string) (string, error)
	// DataDir returns the default data folder: where library.db, thumbs.db
	// and vectors.db are kept unless the owner chose another place (ADR 0017).
	// It is per user and does not roam between machines.
	DataDir() (string, error)
	// FreeSpace returns the bytes free for this user on the drive a path is on.
	FreeSpace(path string) (int64, error)
	// WebViewVersion returns the version of the web view the window is drawn
	// in (on Windows the WebView2 runtime); an error when there is none.
	WebViewVersion() (string, error)
	// SystemVersion returns the version of the operating system.
	SystemVersion() (SystemVersion, error)
	// Tell shows a message box of the system, for what must be said before
	// the app has a window. With a link, it offers OK and Cancel, and OK
	// opens the link in the browser.
	Tell(title, text, link string)
	// Watch follows root (ADR 0037): with tree, root and every folder below
	// it; without, root's own entries only. It returns once the watch is
	// armed, and calls changed from a goroutine of its own, one call at a
	// time. stop ends the watch and returns once changed will not be called
	// again; it must be called even after a change that says Ended.
	Watch(root string, tree bool, changed func(FolderChange)) (stop func(), err error)
	// BindLifetime makes a child process die with this one.
	BindLifetime(pid int) error
	// ProcessMemory says how much memory a process holds: this app or its
	// worker, for the measured targets (cmd/measure).
	ProcessMemory(pid int) (MemoryUse, error)
	// ProcessReadBytes says how many bytes a process has read from files
	// since it started, cached reads counted: how far a check of a database
	// is (ADR 0046).
	ProcessReadBytes(pid int) (int64, error)
	// ProcessRunning says whether a process with this ID runs now: whether
	// the copy of the app that left the running marker is still there.
	ProcessRunning(pid int) bool
	// CheckName says whether name may name a file or folder on this system.
	CheckName(name string) NameCheck
	// Rename gives a file or folder another name or place, and never
	// replaces what is there: ErrNameTaken when to exists. A change of case
	// alone is allowed. ErrInUse when another program holds it, ErrDenied
	// when the system refuses.
	Rename(from, to string) error
	// CopyFile copies a file to a path that must be free (ErrNameTaken),
	// with its changed time. progress is told the bytes copied so far; when
	// it returns false the copy stops, nothing is left at to, and the error
	// is ErrCancelled.
	CopyFile(from, to string, progress func(done int64) bool) error
	// MoveFile moves a file to a path that must be free, also to another
	// drive: there the system copies it and then takes it from where it
	// was, so the file is never in neither place. When the source could not
	// be taken (held open, read-only) the move fails, ErrInUse or ErrDenied,
	// and the file is in both places. Cancelled as CopyFile.
	MoveFile(from, to string, progress func(done int64) bool) error
	// RemoveEmptyDir removes a folder that holds nothing, after a move took
	// out what it held. A folder holding anything stays: ErrNotEmpty.
	RemoveEmptyDir(path string) error
}
