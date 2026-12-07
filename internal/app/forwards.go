package app

import (
	"context"

	"reflib/internal/api"
	"reflib/internal/app/apierr"
	"reflib/internal/app/base"
	"reflib/internal/app/counts"
	"reflib/internal/app/event"
	"reflib/internal/app/feature/governor"
	appwindow "reflib/internal/app/feature/window"
	"reflib/internal/app/job"
	"reflib/internal/app/scans"
	"reflib/internal/app/setting"
	"reflib/internal/conv"

	c "reflib/internal/contracts"
)

// The names of the shared leaves as this package has always called them
// (ADR 0069, Risks): a leaf's move changes no other file here. A file
// drops them when it moves to its feature's package, and a forward goes
// when its last user has.

// Of apierr: the errors the UI gets.
var (
	fail              = apierr.New
	withDetail        = apierr.WithDetail
	storeError        = apierr.Store
	diskError         = apierr.Disk
	fileFault         = apierr.FileFault
	errAuditUnwritten = apierr.AuditUnwritten

	errNameTaken        = apierr.NameTaken
	errFolderUnknown    = apierr.FolderUnknown
	errTagUnknown       = apierr.TagUnknown
	errTagNameEmpty     = apierr.TagNameEmpty
	errTagNameTaken     = apierr.TagNameTaken
	errTagNameAmbiguous = apierr.TagNameAmbiguous
	errTagKindUnknown   = apierr.TagKindUnknown
	errTagNotCharacter  = apierr.TagNotCharacter
	errAliasEmpty       = apierr.AliasEmpty
	errFileUnknown      = apierr.FileUnknown
	errPathNotFull      = apierr.PathNotFull
	errNotBuilt         = apierr.NotBuilt
	errCopyFailed       = apierr.CopyFailed
	errModelNotReady    = apierr.ModelNotReady
	errEmbedderNotInUse = apierr.EmbedderNotInUse
	errNotEmbedded      = apierr.NotEmbedded
	errNoFaceModels     = apierr.NoFaceModels
	errSequenceUnknown  = apierr.SequenceUnknown
	errStepUnknown      = apierr.StepUnknown
)

// Of event: the ways an event is sent. The shell and the tools make a
// gate and name the emitter through this package.
type (
	// Emit sends an event to the UI. main.go passes the Wails emitter.
	Emit = event.Emit
	// Gate holds the events back until the UI has called Boot.
	Gate = event.Gate
	// IDHub gathers the IDs of one event and sends them together.
	IDHub = event.IDHub

	hooks[A any]   = event.Hooks[A]
	guarded[T any] = event.Guarded[T]
	sequence       = event.Sequence
	throttle       = event.Throttle
	changeEvent    = event.Change
)

var (
	// NewGate makes a shut gate in front of send.
	NewGate = event.NewGate
	// NewIDHub sends the event name through emit; nil emit gives nil.
	NewIDHub = event.NewIDHub
)

// Of setting: the typed read and write of a stored setting. The generic
// ones are functions, since a generic function has no value to assign.

func readSetting[T any](ctx context.Context, store c.SettingsStore, key string) (T, error) {
	return setting.Read[T](ctx, store, key)
}

func readSettingOr[T any](ctx context.Context, store c.SettingsStore, key string, fallback T) (T, error) {
	return setting.ReadOr(ctx, store, key, fallback)
}

func readOffered[T any](ctx context.Context, store c.SettingsStore, key string, offered func(T) bool, fallback T) (T, error) {
	return setting.ReadOffered(ctx, store, key, offered, fallback)
}

func writeSetting[T any](ctx context.Context, store c.SettingsStore, key string, v T) error {
	return setting.Write(ctx, store, key, v)
}

var (
	storedVersionIs = setting.VersionIs
	storedNames     = setting.Names
)

// Of conv: the helpers this package had before the job package needed them
// (ADR 0069 step 3½).

var pageLimit = conv.Limit

func keyed[K comparable, V any](in []V, key func(V) K) map[K]V {
	return conv.Keyed(in, key)
}

// Of job: the jobs, their runner, the Queue's board and lines, the loops
// (ADR 0069 step 4).
type (
	// Job is a piece of background work the runner starts and stops.
	Job = job.Job
	// JobRunner is the one handler of the background jobs.
	JobRunner = job.JobRunner
	// JobBoard is the Queue's lines and Recent activity.
	JobBoard = job.JobBoard
	// JobLine is one line of the Queue.
	JobLine = job.JobLine
	// Problems are the latest problems the About screen lists.
	Problems = job.Problems
	// StopStage is a stage of the app's end.
	StopStage = job.StopStage

	group    = job.Group
	jobLoop  = job.Loop
	periodic = job.Periodic
	jobParts = job.Parts
	// WorkLog is the files in hand and the files processed (board 95).
	WorkLog         = job.WorkLog
	workTask        = job.WorkTask
	workOut         = job.WorkOut
	runStart[T any] = job.RunStart[T]
	runState[T any, P interface {
		*T
		SetRev(rev api.Rev)
	}] = job.RunState[T, P]
)

// The stages of the app's end, in order (quit.go).
const (
	StopFirst     = job.StopFirst
	StopGovernor  = job.StopGovernor
	StopReaders   = job.StopReaders
	StopSweeps    = job.StopSweeps
	StopCore      = job.StopCore
	StopModelWork = job.StopModelWork
	StopLast      = job.StopLast
)

const (
	backlogIdle   = job.Idle
	backlogRetry  = job.Retry
	progressEvery = job.ProgressEvery

	jobAnimSweep  = job.KindAnimSweep
	jobCounts     = job.KindCounts
	jobGovernor   = job.KindGovernor
	jobOwnerRuns  = job.KindOwnerRuns
	jobPurge      = job.KindPurge
	jobTextFix    = job.KindTextFix
	jobUpdateLook = job.KindUpdateLook
	jobVectorFix  = job.KindVectorFix
)

var (
	// NewJobBoard makes the board with a line for every kind that always has one.
	NewJobBoard = job.NewJobBoard
	// NewProblems makes an empty list of problems.
	NewProblems = job.NewProblems

	newLoop       = job.NewLoop
	newPeriodic   = job.NewPeriodic
	newJobRunner  = job.NewJobRunner
	newOwnerRuns  = job.NewOwnerRuns
	heavyHeld     = job.HeavyHeld
	turn          = job.Turn
	sleep         = job.Sleep
	endsWith      = job.EndsWith
	embedderBusy  = job.EmbedderBusy
	nextIn        = job.NextIn
	retryReason   = job.RetryReason
	pausableKinds = job.PausableKinds
)

// The work log's, which the backlog and describe tell what they hand
// their process and what came of each file.

// NewWorkLog makes the work log; lib names the files handed by ID.
var NewWorkLog = job.NewWorkLog

var (
	done       = job.Finished
	failedFor  = job.FailedFor
	laneFile   = job.LaneFile
	queueRoles = job.QueueRoles
)

// Of scans: the walks and the watches of the library folders (ADR 0069
// step 6).
type (
	// Scans walks the library folders and watches them.
	Scans = scans.Scans
	// OpenWatch watches the open folder outside the library.
	OpenWatch = scans.OpenWatch
)

var (
	// NewScans makes the walks and the watches on scan and watcher.
	NewScans = scans.NewScans

	newOpenWatch = scans.NewOpenWatch
)

const scanEvery = scans.ScanEvery

// Of counts: the held counts (ADR 0051, ADR 0069 step 6).

// Counts holds the counts and recounts them in the background.
type Counts = counts.Counts

// settingWaiting holds how many general names the last census found
// under the gate; the census writes it, the counts read it.
const settingWaiting = counts.SettingWaiting

// NewCounts makes the count service over the library.
var NewCounts = counts.NewCounts

// Of base: what every feature is given (ADR 0069 step 7).

// FileDialog is one question to the system's file dialog.
type FileDialog = base.FileDialog

// The steps of undo, the actors, the file dialog, the scratch files and
// the data folder's small files (ADR 0069 step 8).

// The arguments of a step an assistant made (ADR 0028, board 106).
const (
	StepBy       = base.StepBy
	StepByMCP    = base.StepByMCP
	StepByClient = base.StepByClient
)

const (
	dialogList     = base.DialogList
	dialogExport   = base.DialogExport
	dialogImage    = base.DialogImage
	imagePattern   = base.ImagePattern
	scratchPattern = base.ScratchPattern
	pastedPattern  = base.PastedPattern
	standInsFolder = base.StandInsFolder
)

// DropStaleScratch removes the scratch files an app that ended early left.
var DropStaleScratch = base.DropStaleScratch

var (
	stepOf          = base.StepOf
	sameActor       = base.SameActor
	copyScratch     = base.CopyScratch
	dropScratch     = base.DropScratch
	dropScratchFile = base.DropScratchFile
	writeStandIn    = base.WriteStandIn
	dropStandIn     = base.DropStandIn
	dropStandIns    = base.DropStandIns
	writeReplace    = base.WriteReplace
)

func asStep[T any](ctx context.Context, k *Core, info c.StepInfo, do func(step c.StepID) (T, error)) (T, error) {
	return base.AsStep(ctx, k.Base, info, do)
}

// The reads of files and folders, the rows, the trip to the recycle bin
// (ADR 0069 step 9).

// keyAllowDelete is the setting of the switch that lets the app delete.
const keyAllowDelete = base.KeyAllowDelete

var (
	ms               = base.Ms
	logError         = base.LogError
	reach            = base.Reach
	awayIn           = base.AwayIn
	compareNames     = base.CompareNames
	rowFiles         = base.RowFiles
	companionChanges = base.CompanionChanges
	errDeleteOff     = base.ErrDeleteOff
	trashError       = base.TrashError
)

func rowsWith[V any](ctx context.Context, k *Core, ids []c.FileID, value map[c.FileID]V) ([]api.FileRow, []V, error) {
	return base.RowsWith(ctx, k.Base, ids, value)
}

// SentList is Privacy › Sent's list of the requests to the internet.
type SentList = base.SentList

var (
	// NewSentList keeps the sent list in store.
	NewSentList = base.NewSentList

	requestHost = base.RequestHost
)

// Of the governor (ADR 0069 step 11): the shell, the tools and the
// staying code name it as before.
type (
	// Governor holds the background work for a full-screen program, the
	// battery, the card and the owner's rules.
	Governor = governor.Governor
	// OwnProcesses are the app's own processes, which the governor leaves out.
	OwnProcesses = governor.OwnProcesses
	// Pauses says which signals hold the background work.
	Pauses = governor.Pauses
	// BackgroundRules are the heavy work's mode, hours and programs.
	BackgroundRules = governor.BackgroundRules
)

// The modes of the heavy work.
const (
	ModeAuto      = governor.ModeAuto
	ModeScheduled = governor.ModeScheduled
	ModeManual    = governor.ModeManual
)

var (
	// NewGovernor makes the governor.
	NewGovernor = governor.NewGovernor
	// NewOwnProcesses looks up the app's own processes.
	NewOwnProcesses = governor.NewOwnProcesses
	// DefaultPauses, DefaultBackgroundRules and DefaultLimits are the
	// governor's settings until the owner changes them.
	DefaultPauses          = governor.DefaultPauses
	DefaultBackgroundRules = governor.DefaultBackgroundRules
	DefaultLimits          = governor.DefaultLimits

	checkLimits  = governor.CheckLimits
	storedLimits = governor.StoredLimits
	limitsMin    = governor.LimitsMin
	limitsMax    = governor.LimitsMax
)

const keyLimits = governor.KeyLimits

// Of the window (ADR 0069 step 12): the shell and main.go name it as before.
type (
	// Tray keeps what the tray icon shows (ADR 0040).
	Tray = appwindow.Tray
	// TrayView is what the tray icon shows now.
	TrayView = appwindow.TrayView
	// Lifetime hides, shows and ends the app.
	Lifetime = appwindow.Lifetime
	// Autostart starts the app with Windows, in the tray.
	Autostart = appwindow.Autostart
	// WindowPlace is where the window was and whether it was maximised.
	WindowPlace = appwindow.WindowPlace
	// Area is a rectangle of the screen.
	Area = appwindow.Area
)

const (
	// TrayArg starts the app in the tray.
	TrayArg = appwindow.TrayArg
	// WindowPlaceName is the file in the data folder that holds where the
	// window was.
	WindowPlaceName = appwindow.WindowPlaceName
)

// LoadWindowPlace reads where the window was.
var LoadWindowPlace = appwindow.LoadWindowPlace

// The names of the places of the files (ADR 0069 step 15).
type places = base.Places

var (
	placeOf  = base.PlaceOf
	siteName = base.SiteName
)

// The reads by likeness (ADR 0069 step 13's first part).
var (
	readIn      = base.ReadIn
	scopedLimit = base.ScopedLimit
)
