// Package runtime is the app's table of the runtimes an extension's tool
// runs on (exe, node, python, command, docker), and what it does with them: finds
// the runtime's program, reads its version, compares it with the
// manifest's requires, and builds the command the tool starts with. It
// checks and never installs anything (smidja-extensions decision 0005;
// docs/design/extensions.md §4.4).
//
// It is pure: no file is read and no program run here. The finding and the
// version's short run are the platform's (contracts.Programs, behind
// Prober), so the table is tested against a fake's answers. Programs are
// named without the system's ending ("node"); the platform adds it.
//
//	table.go     the table: each runtime's programs, version and download page
//	requires.go  requires (">=18", ">=3.10 <4") on dotted numbers
//	check.go     Check: a runtime found, its version within requires, as codes
//	start.go     Start: the program and arguments a tool starts with; Shown:
//	             the same as one line, as the owner agrees to it
//	docker.go    docker's image reference, its container's name and stop
package runtime

import (
	"regexp"
	"slices"
)

// The runtimes a manifest's run may name.
const (
	Exe     = "exe"     // the tool's own program, one per system
	Node    = "node"    // a script run by Node.js
	Python  = "python"  // a script run by Python 3
	Command = "command" // any program, as written; the escape hatch
	Docker  = "docker"  // an image run by Docker, its port bound to loopback
)

// Program is one way to reach a runtime's program: its name, looked up on
// PATH, and the arguments that go before everything else (py's "-3").
type Program struct {
	Name   string
	Prefix []string
}

// Runtime is one row of the table.
type Runtime struct {
	Name string
	// Programs are tried in order; the first found and within requires
	// is used. Empty for exe and command, whose program the manifest names.
	Programs []Program
	// VersionArgs read the version ("--version"); Version finds it in what
	// the program wrote, its first group the dotted number.
	VersionArgs []string
	Version     *regexp.Regexp
	// Floor is what the app itself requires beside the manifest (Python 3,
	// not 2); "" for none.
	Floor string
	// Download is the page the owner is sent to when it is missing or too
	// old: always the app's, never the manifest's.
	Download string
	// Engine: the version's second group is the engine's, and an empty one
	// is an engine not running (docker).
	Engine bool
	// Script: started as <program> <prefix> <entry> <args>; otherwise the
	// program is started with the args alone.
	Script bool
}

var table = map[string]Runtime{
	Exe: {Name: Exe},
	Node: {
		Name:        Node,
		Programs:    []Program{{Name: "node"}},
		VersionArgs: []string{"--version"},
		Version:     regexp.MustCompile(`\bv?(\d+(?:\.\d+)*)`),
		Download:    "https://nodejs.org/en/download",
		Script:      true,
	},
	Python: {
		Name:        Python,
		Programs:    []Program{{Name: "py", Prefix: []string{"-3"}}, {Name: "python3"}, {Name: "python"}},
		VersionArgs: []string{"--version"},
		Version:     regexp.MustCompile(`Python (\d+(?:\.\d+)*)`),
		Floor:       ">=3",
		Download:    "https://www.python.org/downloads/",
		Script:      true,
	},
	Command: {Name: Command},
	Docker: {
		Name:     Docker,
		Programs: []Program{{Name: "docker"}},
		// The client's version, then the engine's: empty, with an error,
		// when the engine does not answer.
		VersionArgs: []string{"version", "--format", "{{.Client.Version}}|{{.Server.Version}}"},
		Version:     regexp.MustCompile(`(\d+(?:\.\d+)*)\S*?\|(\d+(?:\.\d+)*)?`),
		Download:    "https://docs.docker.com/get-started/get-docker/",
		Engine:      true,
	},
}

// Lookup is the row of a runtime by its name in the manifest.
func Lookup(name string) (Runtime, bool) {
	r, ok := table[name]
	return r, ok
}

// Names are the runtimes the app knows, sorted: what Settings › Extensions
// › Runtimes lists.
func Names() []string {
	names := make([]string, 0, len(table))
	for name := range table {
		names = append(names, name)
	}
	slices.Sort(names)
	return names
}
