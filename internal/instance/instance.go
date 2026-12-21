// Package instance names one copy of the app: the single-instance lock and
// the local channel (the named pipe) are named after its data folder, so
// smidja finds the app that keeps that folder (ADR 0028). Beside the
// standard library it imports only contracts and platform/program, so smidja
// holds no database code.
//
// It also holds the hello on the pipe (with the installer's quit); smidja's
// commands and their request (commands.go), with SMIDJA_CALL, the call of
// an extension's tool smidja runs in (CallEnv); the app's
// names (Title, smidja explorer; AppName, its program smidja-explorer.exe;
// Name, still reflib, the lock's and the pipe's, so a new build finds a copy
// of an earlier one, ADR 0064) and the program names; and the data folder
// found as the app finds it (FindFolders).
package instance

import (
	"crypto/sha256"
	"encoding/hex"
	"path/filepath"

	"reflib/internal/contracts"
	"reflib/internal/platform/program"
)

// Name is the app's short name as its copies find each other: the lock's
// and the pipe's. It stays "reflib" after the app was named smidja
// explorer, so a new build still finds a copy of an earlier version on the
// same data folder (the installer's quit, smidja, a second start) and the data
// folder keeps its name (ADR 0064).
const Name = "reflib"

// AppName is the app's name where a program reads it: its program file's,
// the MCP server's, the public JSON's "app" (ADR 0064).
const AppName = "smidja-explorer"

// Title is the app's name where people read it: the window's, the tray's,
// Windows' lists. Lower case, as the owner's other apps (ADR 0064).
const Title = "smidja explorer"

// TrayArg starts the app with no window, as if just closed: as Windows
// starts it at sign-in, and smidja when no copy runs (ADR 0040, 0028).
const TrayArg = "--tray"

// Program is the app's program file, and CLI the command-line program's,
// side by side in the app's folder, as this system names them
// (smidja-explorer.exe and smidja.exe on Windows). OldProgram is the program
// file of the versions before the name (reflib.exe): starting with the
// system that still names it moves to Program.
var (
	Program    = program.File(AppName)
	OldProgram = program.File(Name)
	CLI        = program.File("smidja")
)

// ID names the lock that keeps one copy of the app per data folder. The
// folder is hashed by NameKey of filepath.Clean, not by PathKey: an ID
// must stay the same from one version to the next.
func ID(dataDir string) string {
	sum := sha256.Sum256([]byte(contracts.NameKey(filepath.Clean(dataDir))))
	return Name + "-" + hex.EncodeToString(sum[:8])
}

// PipeName is the name of the app's local channel for a data folder: the
// instance's ID.
func PipeName(dataDir string) string { return ID(dataDir) }

// BootstrapName is the file in the default data folder that names the one
// in use, when the owner chose another (ADR 0017).
const BootstrapName = "data-folder.json"
