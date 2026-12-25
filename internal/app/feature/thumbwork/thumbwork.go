package thumbwork

import (
	"context"

	"reflib/internal/app/base"
)

// Thumbwork is the thumbnails and the work beside them (ADR 0069 step
// 24): the thumbnails, previews and animations (Thumbs) with their
// settings and the stand-ins, the backlog that makes them in the
// background with the owner's pause, the clean-up of thumbs.db and the
// vectors, the hasher, the repair of the vectors, the sweeps, and the
// system's icons.
type Thumbwork struct {
	*base.Base
	// Thumbs makes and keeps the thumbnails. nil means there are none: file
	// rows then carry no thumbnail address and the route answers 404.
	Thumbs *Thumbs
	// Backlog makes the thumbnails of the library folders in the
	// background. nil means there is none: set it with UseBacklog.
	Backlog *Backlog
	// Cleanup sweeps thumbs.db of the thumbnails of files the library no
	// longer has. nil means there is none.
	Cleanup *Cleanup
	// ModelsPause pauses the models (the describe jobs) or lets them go on:
	// an owner's pause kept by an earlier version paused them as a kind.
	// The assembly sets it.
	ModelsPause func(ctx context.Context, on bool) error
	// VideosChanged is told that videos may have a picture now, or no longer
	// (UseVideoTool): the rows shown are read again. nil tells no one.
	VideosChanged func()
	refill        refillState // the refill after the thumbnail settings changed
	video         videoState
	icons         iconCache // the system's icons the /icon/ route gave
}

// NewThumbwork is the thumbnails' work over the base, with nothing built.
func NewThumbwork(b *base.Base) *Thumbwork { return &Thumbwork{Base: b} }
