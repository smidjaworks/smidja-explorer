// Package frontend holds the built UI for the app to embed, and the design
// system's token stylesheet for the canvas of an extension (tokens.go).
package frontend

import "embed"

// Dist is the built UI, frontend/dist. It holds a placeholder file in git so
// the module builds before the UI has been built once.
//
//go:embed all:dist
var Dist embed.FS
