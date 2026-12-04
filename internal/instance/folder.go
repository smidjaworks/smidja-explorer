package instance

import (
	"fmt"
	"os"
	"path/filepath"
)

// DataEnv names a data folder for this run in place of the system's
// default: a scratch folder for a check, the measure's own (docs/build.md).
const DataEnv = "REFLIB_DATA"

// Folders are the data folder a copy of the app uses and the default one,
// which holds the bootstrap file that may name the other.
type Folders struct {
	Data    string
	Default string
}

// FindFolders finds the data folder as the app finds it: DataEnv or the
// system's default, then the folder its bootstrap file names. system is
// the system's default (contracts.Platform.DataDir), read reads a file
// (os.ReadFile: the bootstrap file is the app's own).
func FindFolders(system func() (string, error), read func(string) ([]byte, error)) (Folders, error) {
	dir := os.Getenv(DataEnv)
	if dir == "" {
		var err error
		if dir, err = system(); err != nil {
			return Folders{}, fmt.Errorf("find the data folder: %w", err)
		}
	} else if abs, err := filepath.Abs(dir); err == nil {
		dir = abs
	}
	f := Folders{Data: dir, Default: dir}
	if data, err := read(filepath.Join(dir, BootstrapName)); err == nil {
		f.Data = FolderIn(data, dir)
	}
	return f, nil
}
