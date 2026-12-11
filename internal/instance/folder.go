package instance

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
)

// DataEnv names a data folder for this run in place of the system's
// default: a scratch folder for a check, the measure's own (docs/build.md).
const DataEnv = "REFLIB_DATA"

// Folders are the data folder a copy of the app uses and the default one,
// which holds the bootstrap file that may name the other, with what that
// file holds.
type Folders struct {
	Data    string
	Default string
	// Bootstrap is the default folder's bootstrap file; zero without one.
	Bootstrap Bootstrap
}

// Bootstrap is what the bootstrap file holds (ADR 0017): the data folder
// in use, and the state of a move of it.
type Bootstrap struct {
	Path       string `json:"path"`
	MoveTo     string `json:"moveTo,omitempty"`
	KeptCopy   string `json:"keptCopy,omitempty"`
	Moved      bool   `json:"moved,omitempty"`
	MoveFailed string `json:"moveFailed,omitempty"`
}

// ErrBootstrap says the bootstrap file is there but cannot be read, or
// names no full path: the data folder is not known.
var ErrBootstrap = errors.New("the bootstrap file cannot be read or names no full path")

// FindFolders finds the data folder as the app, smidja, smidja-setup and the tools
// find it: DataEnv or the system's default, then the folder its bootstrap
// file names. system is the system's default (contracts.Platform.DataDir),
// read reads a file (os.ReadFile: the bootstrap file is the app's own).
func FindFolders(system func() (string, error), read func(string) ([]byte, error)) (Folders, error) {
	dir, err := defaultFolder(system)
	if err != nil {
		return Folders{}, err
	}
	return FoldersFrom(dir, read)
}

// FoldersFrom finds the data folder from the default one: the folder its
// bootstrap file names, else itself.
func FoldersFrom(dir string, read func(string) ([]byte, error)) (Folders, error) {
	b, err := readBootstrap(dir, read)
	if err != nil {
		return Folders{}, err
	}
	f := Folders{Data: dir, Default: dir, Bootstrap: b}
	if b.Path != "" {
		f.Data = b.Path
	}
	return f, nil
}

// defaultFolder is the one DataEnv names, made absolute, or the system's.
func defaultFolder(system func() (string, error)) (string, error) {
	if dir := os.Getenv(DataEnv); dir != "" {
		return filepath.Abs(dir)
	}
	dir, err := system()
	if err != nil {
		return "", fmt.Errorf("find the data folder: %w", err)
	}
	return dir, nil
}

// readBootstrap reads the bootstrap file in the default folder; the zero
// Bootstrap when there is none. Its paths come back cleaned, a move's that
// are not full paths empty.
func readBootstrap(defaultDir string, read func(string) ([]byte, error)) (Bootstrap, error) {
	text, err := read(filepath.Join(defaultDir, BootstrapName))
	if errors.Is(err, fs.ErrNotExist) {
		return Bootstrap{}, nil
	}
	if err != nil {
		return Bootstrap{}, fmt.Errorf("%w: %w", ErrBootstrap, err)
	}
	var b Bootstrap
	if err := json.Unmarshal(text, &b); err != nil || !filepath.IsAbs(b.Path) {
		return Bootstrap{}, fmt.Errorf("%w: %s", ErrBootstrap, filepath.Join(defaultDir, BootstrapName))
	}
	b.Path, b.MoveTo, b.KeptCopy = CleanDir(b.Path), fullPath(b.MoveTo), fullPath(b.KeptCopy)
	return b, nil
}

// fullPath is a cleaned full path, or empty for anything else.
func fullPath(path string) string {
	if !filepath.IsAbs(path) {
		return ""
	}
	return CleanDir(path)
}

// CleanDir is a folder's path cleaned, a drive's root keeping its
// separator, as contracts.CleanDirPath cleans it.
func CleanDir(path string) string {
	path = filepath.Clean(path)
	if vol := filepath.VolumeName(path); vol != "" && path == vol {
		path += string(filepath.Separator)
	}
	return path
}
