package app

import "reflib/internal/app/feature/layouts"

// The layouts' ties to the rest of the app (ADR 0077): their wiring beside
// the thumbnails.

// UseLayouts has the layouts kept as the worker reads new files and
// filled in the background for the files read before: held with the
// backlog, on its line of the Queue. Call it after StartThumbWork and
// UseBacklog.
func (k *Core) UseLayouts(l *layouts.Layouts) {
	k.Layouts = l
	k.Runner.Add(l)
	if k.Thumbs != nil {
		k.Thumbs.Greyed = l.Made
	}
}
