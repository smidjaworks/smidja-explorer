package contracts

import (
	"context"
	"errors"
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
	GPUUtil        int           // percent, from other processes; -1 if unknown
	GPUMemFreeMB   int           // -1 if unknown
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

// Why Platform.Trash moved nothing.
var (
	ErrNoRecycleBin   = errors.New("this drive has no recycle bin")
	ErrTooLargeForBin = errors.New("the file is too large for the recycle bin")
	ErrNotAFile       = errors.New("only files can be moved to the recycle bin")
	ErrNotRecycled    = errors.New("the system did not move the file to the recycle bin")
)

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
	// LowerPriority puts a child process below normal priority.
	LowerPriority(pid int) error
	// FileIcon returns the system icon for a file type as PNG.
	FileIcon(ext string, size int) ([]byte, error)
	// Trash moves files to the recycle bin, and only there: it never deletes
	// for good (ADR 0033). Every path is checked first, and if the bin could
	// not take one of them (ErrNoRecycleBin, ErrTooLargeForBin, ErrNotAFile)
	// nothing is moved at all. ErrNotRecycled means the system refused or
	// left a file where it was.
	Trash(paths []string) error
	// CreatedTime returns when the file landed on disk, falling back to the
	// modified time where the filesystem does not record it.
	CreatedTime(path string) (time.Time, error)
	RevealInFileManager(path string) error
	// Open opens a file with the program the system has for its type, as a
	// double click in the file manager does. A file that is not there is an
	// error and starts nothing.
	Open(path string) error
	// DriveKind returns "fixed", "removable" or "network" for the drive a
	// path is on. Only fixed drives may hold library folders (ADR 0025).
	DriveKind(path string) (string, error)
	// DataDir returns the default data folder: where library.db, thumbs.db
	// and vectors.db are kept unless the owner chose another place (ADR 0017).
	// It is per user and does not roam between machines.
	DataDir() (string, error)
	// BindLifetime makes a child process die with this one.
	BindLifetime(pid int) error
}
