package app

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"reflib/internal/api"

	c "reflib/internal/contracts"
)

// The data folder holds library.db, thumbs.db, vectors.db and the log.
// The default one is the system's (on Windows %LOCALAPPDATA%\reflib); the
// owner may choose another, and the bootstrap file in the default folder
// records it. A folder the bootstrap file names is never made: when it
// cannot be reached the app asks, and does not start an empty library
// there (design board "Start-up", plan: states every 1a screen must draw).

// BootstrapName is the file in the default data folder that names the one in use.
const BootstrapName = "data-folder.json"

// bootstrap is what the bootstrap file holds.
type bootstrap struct {
	Path string `json:"path"`
}

// DataFolder is where the data folder is, and how it was found.
type DataFolder struct {
	Path string
	// Chosen is true when the bootstrap file names it. Such a folder must
	// exist and hold a library; the default one is made on first start.
	Chosen bool
}

// ErrDataUnreachable means the chosen data folder, or its library, is not there.
var ErrDataUnreachable = errors.New("the data folder cannot be reached")

// FindDataFolder reads the bootstrap file in the default folder. Without one,
// the default folder is the data folder.
func FindDataFolder(defaultDir string) (DataFolder, error) {
	text, err := os.ReadFile(filepath.Join(defaultDir, BootstrapName))
	if errors.Is(err, fs.ErrNotExist) {
		return DataFolder{Path: defaultDir}, nil
	}
	if err != nil {
		return DataFolder{}, fmt.Errorf("read %s: %w", BootstrapName, err)
	}
	var b bootstrap
	if err := json.Unmarshal(text, &b); err != nil || !filepath.IsAbs(b.Path) {
		return DataFolder{}, fmt.Errorf("%s does not name a full path", BootstrapName)
	}
	path := c.CleanDirPath(b.Path)
	return DataFolder{Path: path, Chosen: c.PathKey(path) != c.PathKey(c.CleanDirPath(defaultDir))}, nil
}

// Check reports ErrDataUnreachable for a chosen folder that is not there or
// holds no library, the file named libraryFile. The default folder is made
// when it is missing.
func (d DataFolder) Check(libraryFile string) error {
	if !d.Chosen {
		return os.MkdirAll(d.Path, 0o755)
	}
	if !HasLibrary(d.Path, libraryFile) {
		return ErrDataUnreachable
	}
	return nil
}

// HasLibrary reports whether a folder holds the library's file.
func HasLibrary(dir, libraryFile string) bool {
	info, err := os.Stat(filepath.Join(dir, libraryFile))
	return err == nil && info.Mode().IsRegular()
}

// SaveDataFolder records the data folder in the bootstrap file of the
// default folder, which it makes when it is missing.
func SaveDataFolder(defaultDir, path string) error {
	if err := os.MkdirAll(defaultDir, 0o755); err != nil {
		return err
	}
	text, err := json.MarshalIndent(bootstrap{Path: c.CleanDirPath(path)}, "", "  ")
	if err != nil {
		return err
	}
	return writeReplace(filepath.Join(defaultDir, BootstrapName), text)
}

// writeReplace writes a file through a temporary one beside it, so a crash
// leaves the old file or the new one, never half of one.
func writeReplace(path string, data []byte) error {
	tmp := path + ".new"
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

// DataFolder says where the data folder is and how much its databases hold.
func (s *AppService) DataFolder() (api.DataFolderInfo, error) {
	return api.DataFolderInfo{Path: s.core.DataDir, Bytes: databaseBytes(s.core.DataDir)}, nil
}

// OpenDataFolder opens the data folder in the file manager.
func (s *AppService) OpenDataFolder() error {
	if err := s.core.Plat.Open(s.core.DataDir); err != nil {
		return withDetail(api.APIFileSystem, api.ReasonOpenFailed, "Could not open the data folder", err)
	}
	return nil
}

// databaseBytes adds up the database files in a folder, with their journals.
func databaseBytes(dir string) int64 {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return 0
	}
	var total int64
	for _, e := range entries {
		name := strings.ToLower(e.Name())
		if !strings.HasSuffix(name, ".db") && !strings.HasSuffix(name, ".db-wal") && !strings.HasSuffix(name, ".db-shm") {
			continue
		}
		if info, err := e.Info(); err == nil && info.Mode().IsRegular() {
			total += info.Size()
		}
	}
	return total
}
