package app

import (
	"context"

	"reflib/internal/api"
	"reflib/internal/app/apierr"
	"reflib/internal/app/event"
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
