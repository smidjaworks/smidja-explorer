package app

import (
	"reflib/internal/api"
	"reflib/internal/app/apierr"
	"reflib/internal/app/event"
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
	published[T any, P interface {
		*T
		SetRev(rev api.Rev)
	}] = event.Published[T, P]
	sequence    = event.Sequence
	throttle    = event.Throttle
	changeEvent = event.Change
)

var (
	// NewGate makes a shut gate in front of send.
	NewGate = event.NewGate
	// NewIDHub sends the event name through emit; nil emit gives nil.
	NewIDHub = event.NewIDHub
)
