// Package thumbwork is the thumbnails and the work beside them (ADR 0069
// step 24): Thumbwork over the base, which the core embeds (thumbwork.go).
//
// The thumbnails, the viewer's previews and the tiles' animations
// (thumbs.go, Thumbs.Animation, ADR 0068) with their settings
// (thumbsettings.go) and the tiles' size (tilesize.go); the stand-ins in the
// data folder's standins folder and their sweep per adapter version
// (standins.go, standinsweep.go, ADR 0056) and the pictures extensions made
// in their place (keptpreviews.go); the videos' frames and previews, and the
// ffmpeg that comes and goes (videos.go, ADR 0082); the backlog, its kinds'
// pauses and the owner's pause kept across a restart (backlog.go,
// backlogjob.go, backlogkinds.go, ownerpause.go) and the jobs the screen ends
// (backlogshown.go); the clean-up of thumbs.db and of the vectors
// (cleanup.go, cleanupsched.go, vecsweep.go); the repair of the vectors
// (vecrepair.go); the hasher (hasher.go, ADR 0043); the sweep that
// reads the length of the animations read before (animsweep.go); the
// system's icons (icons.go).
//
// The wiring with the worker host and the Settings service's calls are
// internal/app/thumbworkuse.go; the route /anim/ is internal/app/routes.go.
package thumbwork

import "reflib/internal/applog"

var logger = applog.For("thumbwork")
