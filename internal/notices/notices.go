// Package notices is the list of what the app is built from that others
// made, each part with its version, its licence and the licence's text. The
// licences page of the settings and the portable folder both read it.
//
// licences.json is written by cmd/notices (wails3 task notices) from the
// checkout: the Go modules compiled into the app, with the folders inside them
// that have a licence of their own, the UI's npm packages, the libraries
// inside libvips' DLL, and the fixed parts listed in
// build/licenses/components.json. It is embedded here, and this package's
// test fails when a Go module or an npm package of the build is missing.
//
// The settings show it under Licences.
package notices

import (
	_ "embed"
	"encoding/json"
)

//go:embed licences.json
var embedded []byte

// The parts of the program a component belongs to, in the order the page
// lists them.
const (
	PartApp    = "app"    // this repository's own code
	PartGo     = "go"     // compiled into smidja-explorer.exe
	PartNpm    = "npm"    // the UI, compiled into smidja-explorer.exe
	PartFont   = "font"   // the UI's fonts
	PartWorker = "worker" // smidja-worker.exe and libvips-42.dll
)

// Component is one part of the build.
type Component struct {
	Name    string `json:"name"`
	Version string `json:"version"`
	Licence string `json:"licence"` // an SPDX expression where there is one
	Part    string `json:"part"`
	URL     string `json:"url,omitempty"`
	Text    string `json:"text"` // the key of its licence text in Set.Texts
}

// Set is every component and the licence texts they use. Many share a text,
// so each is kept once, by a key made from its content.
type Set struct {
	Components []Component       `json:"components"`
	Texts      map[string]string `json:"texts"`
}

// Load reads the set embedded at build time.
func Load() (Set, error) {
	var s Set
	err := json.Unmarshal(embedded, &s)
	return s, err
}
