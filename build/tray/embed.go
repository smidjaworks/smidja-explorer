// Package tray holds the tray's icons for the app to embed.
package tray

import "embed"

// Icons are the tray's icons, one file per state and taskbar, each holding
// 16 to 32 px; made by design/scripts/tray_ico.py from design/icons/tray/.
//
//go:embed *.ico
var Icons embed.FS
