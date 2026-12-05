// Package instance names one copy of the app: the single-instance lock and
// the local channel (the named pipe) are named after its data folder, so
// rl finds the app that keeps that folder (ADR 0028). Standard library
// only, so rl holds no database code.
package instance

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"path/filepath"
	"strings"

	"reflib/internal/platform/program"
)

// Name is the app's short name: the lock's, the pipe's, the MCP server's
// and the program's. It changes in this one place when the app is named
// (ADR 0028 question 12).
const Name = "reflib"

// TrayArg starts the app with no window, as if just closed: as Windows
// starts it at sign-in, and rl when no copy runs (ADR 0040, 0028).
const TrayArg = "--tray"

// Program is the app's program file, and RL the command-line program's,
// side by side in the app's folder, as this system names them (reflib.exe
// and rl.exe on Windows).
var (
	Program = program.File(Name)
	RL      = program.File("rl")
)

// ID names the lock that keeps one copy of the app per data folder.
func ID(dataDir string) string {
	sum := sha256.Sum256([]byte(strings.ToLower(filepath.Clean(dataDir))))
	return Name + "-" + hex.EncodeToString(sum[:8])
}

// PipeName is the name of the app's local channel for a data folder: the
// instance's ID.
func PipeName(dataDir string) string { return ID(dataDir) }

// BootstrapName is the file in the default data folder that names the one
// in use, when the owner chose another (ADR 0017).
const BootstrapName = "data-folder.json"

// FolderIn is the data folder the bootstrap file's bytes name, or the
// default one when they name none.
func FolderIn(bootstrap []byte, defaultDir string) string {
	var b struct {
		Path string `json:"path"`
	}
	if json.Unmarshal(bootstrap, &b) != nil || b.Path == "" {
		return defaultDir
	}
	return b.Path
}
