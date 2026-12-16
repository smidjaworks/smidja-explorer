// Package program is the one place that knows what a program's file is
// called on the system the app runs on: the worker is "smidja-worker" to the
// code and smidja-worker.exe on Windows' disk. The app's own programs, the model
// server, the uninstaller, a release's installer and the names of running
// programs all go through it, and the names this system has in an
// extension's manifest (Target) and in a list of downloads (System).
//
// It is part of the platform layer, and apart from internal/platform only
// so the packages that import nothing but the standard library
// (internal/instance, internal/datafiles, internal/update, shared with smidja
// and the installer's helper) can use it: it imports only the standard
// library itself. The systems are rows of one table; a system that names
// its programs as written, with no ending, needs no row until it has an
// installer.
package program

import (
	"runtime"
	"strings"
)

// Names is how one system names its program files.
type Names struct {
	// Ext ends a program's file name (".exe"); empty where a program is
	// named as written.
	Ext string
	// Installer ends the name of a release's installer for the system
	// ("-amd64-installer.exe", ADR 0058); empty where none is built.
	Installer string
}

// systems is the table, by the name Go gives a system (GOOS).
var systems = map[string]Names{
	"windows": {Ext: ".exe", Installer: "-amd64-installer.exe"},
}

// native is the running system's row.
var native = For(runtime.GOOS)

// For is the names of a system by Go's name for it; a system without a row
// names its programs as written and has no installer.
func For(system string) Names { return systems[system] }

// File is the file name of the program called name: "smidja-worker" is
// smidja-worker.exe on Windows.
func (n Names) File(name string) string { return name + n.Ext }

// Is says whether a file name, as the system lists a running one, is a
// program's: on Windows only what ends in .exe, so not the system's own
// entries ("[System Process]", "Registry"); case is not compared.
func (n Names) Is(file string) bool {
	return strings.HasSuffix(strings.ToLower(strings.TrimSpace(file)), n.Ext)
}

// Key is a program's name as compared: lower case, without the ending, so
// "Game.EXE", "game.exe" and "game" are the same program.
func (n Names) Key(file string) string {
	return strings.TrimSuffix(strings.ToLower(strings.TrimSpace(file)), n.Ext)
}

// InstallerFile is the name of the installer whose name starts with stem
// ("smidja-explorer-1.1.0" gives smidja-explorer-1.1.0-amd64-installer.exe); empty where no
// installer is built for the system.
func (n Names) InstallerFile(stem string) string {
	if n.Installer == "" {
		return ""
	}
	return stem + n.Installer
}

// InstallerStem is what an installer's file name starts with, before the
// system's ending; not ok for any other name, and for every name where no
// installer is built.
func (n Names) InstallerStem(file string) (stem string, ok bool) {
	if n.Installer == "" {
		return "", false
	}
	stem, ok = strings.CutSuffix(file, n.Installer)
	return stem, ok && stem != ""
}

// File is the file name of the program called name on this system.
func File(name string) string { return native.File(name) }

// Is says whether a running file's name is a program's on this system.
func Is(file string) bool { return native.Is(file) }

// Key is a program's name as compared on this system.
func Key(file string) string { return native.Key(file) }

// InstallerFile is the name of this system's installer that starts with
// stem; empty where none is built.
func InstallerFile(stem string) string { return native.InstallerFile(stem) }

// InstallerStem is what the name of an installer for this system starts
// with; not ok for any other name.
func InstallerStem(file string) (stem string, ok bool) { return native.InstallerStem(file) }

// System is Go's name for this system ("windows", "linux"): what a download
// built for one system names it by, a runtime of the models' catalogue and
// a library of deps.lock.json.
func System() string { return runtime.GOOS }

// Target is this system and its processor as an extension's manifest names
// them, for the program it gives per system: "windows-amd64".
func Target() string { return runtime.GOOS + "-" + runtime.GOARCH }
