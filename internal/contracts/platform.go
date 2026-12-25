package contracts

import (
	"context"
	"errors"
	"io"
	"net/url"
	"syscall"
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
// are always allowed. Remote producers need the owner's switch for them and a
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
	// RecordSents is RecordSent for many records in one transaction: every
	// file one answer named (ADR 0028). A record of a file the library
	// does not have is left out, not an error.
	RecordSents(ctx context.Context, rs []SentRecord) error
	SentFor(ctx context.Context, file FileID) ([]SentRecord, error)
	// SentSummary counts, per host, the files a producer sent something
	// of since a time, each file once per host; the most files first, then
	// by host.
	SentSummary(ctx context.Context, producer string, since time.Time) ([]SentCount, error)
	// PruneSent removes the records older than a time (they are kept 90
	// days, ADR 0028) and says how many went.
	PruneSent(ctx context.Context, before time.Time) (int, error)
}

// SentCount is how many files went to one host.
type SentCount struct {
	Host  string
	Files int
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

// ErrWatchNotSupported is returned by Files.Watch on a system without an
// implementation. The app then finds changes by its scans alone.
var ErrWatchNotSupported = errors.New("watching folders is not supported on this system")

// GPUUsage is one reading of the graphics card (ADR 0047 §12): what other
// programs use of it, per process where the system tells, and the card as a
// whole. A number not known is -1.
type GPUUsage struct {
	OthersPct    int // use by every process not among the app's own, percent
	OthersEncPct int // their use of the video encoder, percent
	OthersMemMB  int // their dedicated memory
	WholePct     int // the whole card, the app's own use included
	MemFreeMB    int // the card's memory free
	MemTotalMB   int // the card's memory
	// ProcMemMB is the dedicated memory of each process on the card, by
	// its ID, where the system tells (its GPU counters); nil when not.
	ProcMemMB map[int]int
	Source    string // where the per-process numbers came from: GPUFromNVML, GPUFromCounters or GPUFromWhole
}

// Where GPUUsage's per-process numbers came from.
const (
	GPUFromNVML     = "nvml"     // the driver's library
	GPUFromCounters = "counters" // the system's performance counters
	GPUFromWhole    = "whole"    // neither: only the whole card is known
)

// ErrNoGPUReading is returned by Machine.GPUUsage where nothing tells what
// the card does: no card, no driver library and no counters, or a system
// without an implementation.
var ErrNoGPUReading = errors.New("the graphics card cannot be read on this system")

// GPUInfo is what the graphics card and the system offer the runtime pack
// (ADR 0047 §16): the NVIDIA card and its driver, read through the
// driver's own library, and the system's runtime parts ONNX Runtime
// imports.
type GPUInfo struct {
	NVIDIA       bool   // an NVIDIA card answered through its driver's library
	Name         string // the card's name
	Driver       string // the driver's version, "621.01"
	ComputeMajor int    // the card's compute capability, 8 and 6 for 8.6
	ComputeMinor int
	// RuntimeMissing lists, by name, the parts of the system ONNX Runtime
	// imports that the app neither ships nor downloads and that are not
	// there: on Windows the VC++ runtime DLLs not in the system folder.
	// Empty when all of them are there.
	RuntimeMissing []string
}

// ErrNoIcons is returned by Files.Icon on a system without an
// implementation. The UI then shows the file's type in place of an icon.
var ErrNoIcons = errors.New("file icons are not supported on this system")

// Why Files.Trash moved nothing.
var (
	ErrNoRecycleBin   = errors.New("this drive has no recycle bin")
	ErrTooLargeForBin = errors.New("the file is too large for the recycle bin")
	ErrTooLongForBin  = errors.New("the path is too long for the recycle bin")
	ErrNotAFile       = errors.New("only files can be moved to the recycle bin")
	ErrNotRecycled    = errors.New("the system did not move the file to the recycle bin")
)

// Why Files.Restore put nothing back.
var (
	ErrNotInBin    = errors.New("the recycle bin holds no such file")
	ErrNotRestored = errors.New("the system left the file in the recycle bin")
)

// Why Files.Rename did not rename.
var (
	ErrNameTaken = errors.New("another file or folder already has this name")
	ErrInUse     = errors.New("another program has the file open")
	ErrDenied    = errors.New("the system does not allow this change")
	// Why Files.CopyFile or MoveFile stopped.
	ErrCancelled  = errors.New("stopped before it was done")
	ErrOtherDrive = errors.New("the place is on another drive")
	ErrDiskFull   = errors.New("the drive is full")
	ErrTooLong    = errors.New("the path would be longer than the system allows")
	ErrNotEmpty   = errors.New("the folder is not empty")
	// ErrSourceStayed is what Files.MoveFile adds to ErrInUse or ErrDenied
	// when the file was copied whole to another drive and could not be taken
	// from where it was: it is in both places.
	ErrSourceStayed = errors.New("copied, but the source stayed")
	// Why Files.ReplaceOwn did not replace: the file is not as the app
	// wrote it.
	ErrChangedSince = errors.New("the file changed since the app wrote it")
	// Why SystemUI.OpenURL opened nothing.
	ErrNotWebAddress = errors.New("only an http or https address is opened")
)

// WebAddress reports whether address is an absolute http or https address
// with a host: the only kind SystemUI.OpenURL opens.
func WebAddress(address string) bool {
	u, err := url.Parse(address)
	return err == nil && (u.Scheme == "http" || u.Scheme == "https") && u.Host != "" && u.User == nil
}

// The problems Storage.CheckName finds with a name (board 15).
const (
	NameEmpty    = "name_empty"    // nothing, or only spaces
	NameChars    = "name_chars"    // has characters the system does not allow; NameCheck.Chars lists them
	NameEnd      = "name_end"      // ends in a dot or a space
	NameReserved = "name_reserved" // a name the system keeps for itself, such as CON or ..
	NameLong     = "name_long"     // longer than the system allows
)

// NameCheck is what Storage.CheckName says of a name: no Problem when the
// name may be used.
type NameCheck struct {
	Problem string
	Chars   string // for NameChars: the visible characters not allowed, each once, in the order typed; empty when only control characters are
}

// SystemVersion is the version of the operating system, for the
// diagnostics page: its numbers, and the release it goes by (Windows'
// "11", which is 10.0 inside), empty when the system's package does not
// know one.
type SystemVersion struct {
	Major, Minor, Build int
	Release             string
}

// MemoryUse is the memory a process holds, in bytes: now, and the most it
// has held since it started. On Windows these are its working set and peak
// working set.
type MemoryUse struct {
	Now, Peak int64
}

// Platform is the small set of OS-specific operations on the machine, the
// sum of its roles: Machine (the load and the card), Processes, Programs
// (the programs extensions run on), Storage (places, drives, names),
// LocalChannel, Clipboard, SystemInfo, SystemUI and Install. The owner's
// files are reached through Files (ADR 0050), the window's side through
// Desktop. A consumer that uses one or two roles takes just those; the
// wide ones (the core's Base, the shell) take Platform.
//
// The interface is the same on every operating system; internal/platform
// gives the implementation of the running one (a package per system below
// it), and platformtest a fake. Nothing outside internal/platform may ask
// which system it is running on. What a system without an operation does
// is said on each role: an error the caller already handles where the
// method has one (ErrNotOnThisSystem, or the role's own), a documented answer
// where it has none.
type Platform interface {
	Machine
	Processes
	Programs
	Storage
	LocalChannel
	Clipboard
	SystemInfo
	SystemUI
	Install
}

// ErrNotOnThisSystem is returned by an operation of Platform the running
// system's implementation does not do, for now or for good: the caller
// treats the thing as not there on this system. internal/platform's
// ErrNotImplemented is one kind of it (errors.Is holds), for a gap a later
// implementation fills; ErrNotOnThisSystem itself is for what the system will
// not have, such as the installer's PATH elsewhere than on Windows. The
// roles' own errors (ErrNoGPUReading, ErrWatchNotSupported, ErrNoIcons) say
// more where the caller acts on it.
var ErrNotOnThisSystem = errors.New("platform: not supported on this system")

// Machine is what the machine is and how busy it is, read by the governor
// (ADR 0021, 0047 §12) and the runtime pack. A system without a way to read
// the activity answers with an empty Activity (nothing in front, no idle
// time, on mains), the card with ErrNoGPUReading and GPUInfo with NVIDIA
// false, so background work runs for its other signals.
type Machine interface {
	// Activity samples the machine. Called every few seconds by the governor.
	Activity(ownPIDs []int) (Activity, error)
	// GPUUsage reads the graphics card, counting the processes in own as
	// the app's, not as other programs'. Called every few seconds by the
	// governor. ErrNoGPUReading where nothing can be read.
	GPUUsage(own []int) (GPUUsage, error)
	// GPUInfo says what the graphics card and its driver are, and which of
	// the system's runtime parts the runtime pack needs are missing. A
	// machine without an NVIDIA card or its driver's library answers with
	// NVIDIA false, not an error.
	GPUInfo() (GPUInfo, error)
	// RunningPrograms lists the file names of the programs running now
	// ("game.exe"), each once, for the program list of the background work.
	RunningPrograms() ([]string, error)
}

// Processes is the app's hold on processes: its children started without
// a window, below normal priority and ending with it; who listens on a
// port; what a process has used; a program started apart. Where the system
// cannot do one yet the method answers ErrNotOnThisSystem (BindLifetime and
// LowerPriority too: the callers log it and go on); ProcessRunning, which
// has no error, answers false.
type Processes interface {
	// ChildProcesses lists the processes started by pid and, in turn, by
	// them: the app's worker and its web view's processes.
	ChildProcesses(pid int) ([]int, error)
	// LowerPriority puts a child process below normal priority.
	LowerPriority(pid int) error
	// WindowlessChild is how a program the app starts in the background
	// (the worker, a model server) is started so that it shows no window of
	// its own: the system's attributes for the new process, set on the
	// command before it starts; nil where there is nothing to set. Each
	// call gives attributes of its own.
	WindowlessChild() *syscall.SysProcAttr
	// BindLifetime makes a child process die with this one, however this
	// one ends: on Windows a job object that kills its processes when the
	// app's handle to it closes.
	BindLifetime(pid int) error
	// ListenerOn is the process that listens on a TCP port of 127.0.0.1,
	// 0 when none does: whether the server the app started took its port,
	// or another program was there first.
	ListenerOn(port int) (pid int, err error)
	// ProcessMemory says how much memory a process holds: this app or its
	// worker, for the measured targets (cmd/measure).
	ProcessMemory(pid int) (MemoryUse, error)
	// ProcessReadBytes says how many bytes a process has read from files
	// since it started, cached reads counted: how far a check of a database
	// is (ADR 0046).
	ProcessReadBytes(pid int) (int64, error)
	// ProcessRunning says whether a process with this ID runs now: whether
	// the copy of the app that left the running marker is still there. A
	// system that cannot tell answers false: the copy is taken as gone.
	ProcessRunning(pid int) bool
	// StartApart starts a program that goes on after this one ends, out
	// of the job object this one may be in: smidja starting the app in the
	// tray (ADR 0028).
	StartApart(program string, args ...string) error
}

// Storage is where things are kept: the places to browse, the app's data
// folder, the drives and their space, and the names a file may have. Every
// system answers Places, DataDir and CheckName; one that cannot tell a
// drive's kind answers "fixed", and one that cannot read its space
// ErrNotOnThisSystem.
type Storage interface {
	// Places lists the drives and the user's standard folders (pictures,
	// downloads, desktop, documents) that exist.
	Places() ([]Place, error)
	// DataDir returns the default data folder: where library.db, thumbs.db
	// and vectors.db are kept unless the owner chose another place (ADR 0017).
	// It is per user and does not roam between machines.
	DataDir() (string, error)
	// DriveKind returns "fixed", "removable" or "network" for the drive a
	// path is on. Only fixed drives may hold library folders (ADR 0025).
	DriveKind(path string) (string, error)
	// FreeSpace returns the bytes free for this user on the drive a path is on.
	FreeSpace(path string) (int64, error)
	// DriveSpace returns the drive a path is on, by the root of its volume,
	// with the bytes free for this user and its size: Settings › Storage
	// (board 70) shows one bar per drive.
	DriveSpace(path string) (DriveSpace, error)
	// CheckName says whether name may name a file or folder on this system.
	CheckName(name string) NameCheck
}

// LocalChannel is the app's channel on this machine (ADR 0028), which
// smidja and the installer's helper reach the running app by. A system
// without one answers ErrNotOnThisSystem: the app runs, and no program can
// connect.
type LocalChannel interface {
	// ListenLocal serves the app's local channel under a name: on Windows
	// the named pipe \\.\pipe\<name>, which only the current user may open
	// and no other machine may reach; elsewhere a Unix socket. Nothing
	// listens on the network.
	ListenLocal(name string) (LocalListener, error)
	// DialLocal opens the channel ListenLocal serves under name;
	// ErrNoListener when nothing serves it.
	DialLocal(name string) (io.ReadWriteCloser, error)
}

// Clipboard is the system's clipboard: a picture pasted in (ADR 0055) and
// files copied or cut between the app and the file manager. A system
// without a clipboard the app can reach answers ErrNotOnThisSystem; the app
// then has no picture to paste and keeps what it copied itself.
type Clipboard interface {
	// ClipboardImage is the picture on the system's clipboard, a bitmap
	// such as a browser's "Copy image" or a screenshot puts there, as PNG;
	// nil when the clipboard holds none. Files copied in the file manager
	// are not a picture (ADR 0055).
	ClipboardImage() ([]byte, error)
	// ClipboardFiles are the files and folders on the system's clipboard,
	// as the file manager copies or cuts them; no paths when it holds
	// none.
	ClipboardFiles() (ClipboardFiles, error)
	// SetClipboardFiles puts files and folders on the system's clipboard,
	// so the file manager pastes them: copied, or cut to be moved. No
	// paths empties the clipboard.
	SetClipboardFiles(files ClipboardFiles) error
}

// SystemInfo is what the system says of itself and its settings, for the
// diagnostics page, the language and the downloads. What a system cannot
// read is an error, or for DisplayLanguage empty.
type SystemInfo interface {
	// SystemVersion returns the version of the operating system.
	SystemVersion() (SystemVersion, error)
	// WebViewVersion returns the version of the web view the window is drawn
	// in (on Windows the WebView2 runtime); an error when there is none.
	WebViewVersion() (string, error)
	// DisplayLanguage is the language the system shows its own words in,
	// as a BCP 47 tag ("cs-CZ", "en-GB"): on Windows the first of the
	// user's preferred display languages. Empty when it cannot be read.
	// "Same as Windows" in Settings › Language follows it (ADR 0030).
	DisplayLanguage() string
	// Proxy is the proxy the system's settings give for an address, nil
	// for none: on Windows the current user's WinHTTP settings, a fixed
	// proxy or the automatic script; elsewhere the environment. Model and
	// runtime downloads go through it (ADR 0047 §4).
	Proxy(target *url.URL) (*url.URL, error)
}

// SystemUI is what the app shows through the system rather than its own
// window: a web page in the browser, a message box before there is a
// window. A system without a browser to hand answers OpenURL with
// ErrNotOnThisSystem; Tell, without a message box, writes to stderr.
type SystemUI interface {
	// OpenURL opens a web address in the browser the system has. Anything
	// but an http or https address (WebAddress) is ErrNotWebAddress and
	// starts nothing.
	OpenURL(address string) error
	// Tell shows a message box of the system, for what must be said before
	// the app has a window. With a link, it offers OK and Cancel, and OK
	// opens the link in the browser.
	Tell(title, text, link string)
}

// Install is what the installation changes in the user's system: the
// user's own PATH (the installer's helper, ADR 0058) and starting with the
// system (ADR 0064). Only cmd/smidja-setup and the shell's start call it.
// A system without an installer of the app's answers the PATH with
// ErrNotOnThisSystem, and MoveAutostart with nothing moved.
type Install interface {
	// UserPath is the current user's own PATH as stored, without the
	// system's part; "" when there is none.
	UserPath() (string, error)
	// SetUserPath stores the current user's own PATH and tells running
	// programs it changed. Only the installer's helper calls it, to put
	// smidja.exe's folder on it and take it off (ADR 0058).
	SetUserPath(value string) error
	// MoveAutostart makes every start with the system that runs the
	// program file from run the program file to instead, with the same
	// arguments, registered under name; it says whether there was one.
	// The app moves its own from the program file of a version before
	// its name (ADR 0064).
	MoveAutostart(from, to, name string) (bool, error)
}

// Programs is the part of Platform that finds the programs an extension
// runs on and starts them (internal/extensions/runtime): a runtime such as
// node or python found and its version read, and a tool started in a job
// of its own. Programs are named as the code names them, without the
// system's ending ("node").
type Programs interface {
	// FindProgram finds the program called name on PATH, or, when at is
	// set, checks the program file at that path instead (the path the
	// owner set for a runtime, an extension's own program).
	// ErrProgramNotFound when there is none. On Windows a stand-in of the
	// Store's that only offers to install the program (the "python" App
	// Execution Alias) is found with StoreAlias set.
	FindProgram(name, at string) (FoundProgram, error)
	// ProgramOutput runs a program briefly, without a window, and gives
	// what it wrote to stdout and stderr, the first few kilobytes: a
	// version read with "--version". It is ended when ctx ends, which the
	// caller gives a short timeout; a non-zero exit is an error, with the
	// output still given.
	ProgramOutput(ctx context.Context, path string, args ...string) (string, error)
	// StartInJob starts a program without a window in a job of its own:
	// its memory and its number of processes capped, its output written to
	// Out, and it and every process it starts ended with the job, by
	// JobProcess.Stop or when the app ends however it ends.
	// A system without jobs yet answers with an error and starts nothing.
	StartInJob(start JobStart) (JobProcess, error)
}

// FoundProgram is a program FindProgram found.
type FoundProgram struct {
	Path string
	// StoreAlias: the file is the Windows Store's stand-in, which runs
	// nothing but offers to install the program; it is not the program.
	StoreAlias bool
}

// ErrProgramNotFound: FindProgram found no such program.
var ErrProgramNotFound = errors.New("the program is not found")

// JobStart is how StartInJob starts a program.
type JobStart struct {
	Path string   // the program file, as FindProgram found it
	Args []string // its arguments
	Dir  string   // the folder it runs in; "" for the app's
	// Env is added to the app's environment ("SMIDJA_PORT=51234").
	Env []string
	// Out takes its stdout and stderr; nil discards them.
	Out io.Writer
	// MemoryBytes caps the memory of all its processes together;
	// Processes caps how many run at once. 0 sets no cap.
	MemoryBytes uint64
	Processes   int
}

// JobProcess is a program StartInJob started.
type JobProcess interface {
	// PID is the ID of the program's own process.
	PID() int
	// Done is closed when the program has exited and the job has ended
	// the processes it left.
	Done() <-chan struct{}
	// Err is how it exited: nil for code 0. Read it once Done is closed.
	Err() error
	// Stop ends the job: the program and every process it started. Done
	// is closed once they have gone; a second Stop does nothing.
	Stop()
}

// ClipboardFiles are files and folders on the system's clipboard by their
// paths, and whether they were cut, to be moved where they are pasted.
type ClipboardFiles struct {
	Paths []string
	Cut   bool
}

// LocalListener takes the connections to the app's local channel, one at
// a time. Accept after Close is ErrListenerClosed, and so is one that Close
// ended while it waited. Any other error is that one connection's alone, or
// a passing lack of resources: Accept may be called again after it, and
// takes the next client as if nothing had failed.
type LocalListener interface {
	Accept() (io.ReadWriteCloser, error)
	Close() error
}

// The local channel's errors.
var (
	ErrNoListener     = errors.New("nothing serves the local channel")
	ErrListenerClosed = errors.New("the local channel is closed")
)

// DriveSpace is a drive by the root of its volume (C:\, or the folder
// another volume is mounted at), with the bytes free for this user and its
// size.
type DriveSpace struct {
	Root  string
	Free  int64
	Total int64
}
