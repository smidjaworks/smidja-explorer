// Package layouts is the pictures' layouts (ADR 0077, board 221): the job
// that keeps them (layouts.go). A file read for the first time gets its
// layout from the worker's 32 by 32 greys at once (Made); the job fills in
// the files read before, from their stored thumbnails, decoded in Go.
// Find similar by layout and why a file is there are LookalikeService's
// (internal/app/feature/lookalikes, layoutfind.go). The wiring beside the
// thumbnails is internal/app/layoutsuse.go; the layout itself is
// internal/layout.
package layouts

import "reflib/internal/applog"

var logger = applog.For("layouts")
