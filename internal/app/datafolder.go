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
	"reflib/internal/datafiles"
	"reflib/internal/instance"

	c "reflib/internal/contracts"
)

// The data folder holds library.db, thumbs.db, vectors.db and the log.
// The default one is the system's (on Windows %LOCALAPPDATA%\reflib); the
// owner may choose another, and the bootstrap file in the default folder
// records it. A folder the bootstrap file names is never made: when it
// cannot be reached the app asks, and does not start an empty library
// there (design board "Start-up", plan: states every 1a screen must draw).

// BootstrapName is the file in the default data folder that names the one in use.
const BootstrapName = instance.BootstrapName

// bootstrap is what the bootstrap file holds.
type bootstrap struct {
	Path       string `json:"path"`
	MoveTo     string `json:"moveTo,omitempty"`
	KeptCopy   string `json:"keptCopy,omitempty"`
	Moved      bool   `json:"moved,omitempty"`
	MoveFailed string `json:"moveFailed,omitempty"`
}

// DataFolder is where the data folder is, and how it was found.
type DataFolder struct {
	Path string
	// Default is the default data folder, which holds the bootstrap file.
	Default string
	// Chosen is true when the bootstrap file names it. Such a folder must
	// exist and hold a library; the default one is made on first start.
	Chosen bool
	// MoveTo is where the data folder moves at this start; empty when it stays.
	MoveTo string
	// KeptCopy is the old data folder after a move, until the owner hides it.
	KeptCopy string
	// Moved and MoveFailed tell the first start after a move how it went.
	Moved      bool
	MoveFailed string
}

// ErrDataUnreachable means the chosen data folder, or its library, is not there.
var ErrDataUnreachable = errors.New("the data folder cannot be reached")

// FindDataFolder reads the bootstrap file in the default folder. Without one,
// the default folder is the data folder.
func FindDataFolder(defaultDir string) (DataFolder, error) {
	text, err := os.ReadFile(filepath.Join(defaultDir, BootstrapName))
	if errors.Is(err, fs.ErrNotExist) {
		return DataFolder{Path: defaultDir, Default: defaultDir}, nil
	}
	if err != nil {
		return DataFolder{}, fmt.Errorf("read %s: %w", BootstrapName, err)
	}
	var b bootstrap
	if err := json.Unmarshal(text, &b); err != nil || !filepath.IsAbs(b.Path) {
		return DataFolder{}, fmt.Errorf("%s does not name a full path", BootstrapName)
	}
	path := c.CleanDirPath(b.Path)
	return DataFolder{
		Path:       path,
		Default:    defaultDir,
		Chosen:     c.PathKey(path) != c.PathKey(c.CleanDirPath(defaultDir)),
		MoveTo:     fullPath(b.MoveTo),
		KeptCopy:   fullPath(b.KeptCopy),
		Moved:      b.Moved,
		MoveFailed: b.MoveFailed,
	}, nil
}

// fullPath is a cleaned full path, or empty for anything else.
func fullPath(path string) string {
	if !filepath.IsAbs(path) {
		return ""
	}
	return c.CleanDirPath(path)
}

// Settle forgets how the last move went, once this start has read it: the
// toast and the notice are for the first start after a move only.
func (d DataFolder) Settle() error {
	if !d.Moved && d.MoveFailed == "" {
		return nil
	}
	return d.settled().save()
}

// settled is the folder without how the last move went, which is told on
// one start only and so is never written back.
func (d DataFolder) settled() DataFolder {
	d.Moved, d.MoveFailed = false, ""
	return d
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
	return DataFolder{Path: c.CleanDirPath(path), Default: defaultDir}.save()
}

// save writes the bootstrap file in the default folder, which it makes when
// it is missing.
func (d DataFolder) save() error {
	if err := os.MkdirAll(d.Default, 0o755); err != nil {
		return err
	}
	b := bootstrap{Path: d.Path, MoveTo: d.MoveTo, KeptCopy: d.KeptCopy, Moved: d.Moved, MoveFailed: d.MoveFailed}
	text, err := json.MarshalIndent(b, "", "  ")
	if err != nil {
		return err
	}
	return writeReplace(d.Default, filepath.Join(d.Default, BootstrapName), text)
}

// LanguageName is the file in the default data folder that holds the
// language the owner chose (ADR 0030): there, not in library.db, so the
// start-up window reads it while the data folder cannot be reached.
const LanguageName = datafiles.LanguageName

// storedLanguage is what the language file holds.
type storedLanguage struct {
	Chosen string `json:"chosen"`
}

// readLanguage is the choice stored in defaultDir; empty when there is
// none or it cannot be read.
func readLanguage(defaultDir string) string {
	text, err := os.ReadFile(filepath.Join(defaultDir, LanguageName))
	if err != nil {
		return ""
	}
	var l storedLanguage
	if json.Unmarshal(text, &l) != nil {
		return ""
	}
	return l.Chosen
}

// saveLanguage stores the choice in defaultDir, which it makes when it is
// missing.
func saveLanguage(defaultDir, chosen string) error {
	if err := os.MkdirAll(defaultDir, 0o755); err != nil {
		return err
	}
	text, err := json.Marshal(storedLanguage{Chosen: chosen})
	if err != nil {
		return err
	}
	return writeReplace(defaultDir, filepath.Join(defaultDir, LanguageName), text)
}

// writeReplace writes a file of the app's own in its data folder dataDir
// through a temporary one beside it, so a crash leaves the old file or the
// new one, never half of one. It is the one writer of the data folder's
// small files (ADR 0050 §6), and refuses any path that is not inside
// dataDir: it never writes a file of the owner's.
func writeReplace(dataDir, path string, data []byte) error {
	if !insideDataFolder(dataDir, path) {
		return fmt.Errorf("write %s: %w", path, errOutsideDataFolder)
	}
	tmp := path + ".new"
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

// DataFolder says where the data folder is and how much its databases hold,
// and names the old one a move kept while it still holds databases.
func (s *AppService) DataFolder() (api.DataFolderInfo, error) {
	f := s.core.folder()
	info := api.DataFolderInfo{
		Path:       s.core.DataDir,
		Bytes:      databaseBytes(s.core.DataDir),
		Moved:      f.Moved,
		MoveFailed: f.MoveFailed,
	}
	if f.KeptCopy != "" {
		if kept := databaseBytes(f.KeptCopy); kept > 0 {
			info.KeptCopy, info.KeptBytes = f.KeptCopy, kept
		}
	}
	return info, nil
}

// OpenDataFolder opens the data folder in the file manager.
func (s *AppService) OpenDataFolder() error {
	if err := s.core.Files.OpenWithSystem(owner(c.ByOpen), s.core.DataDir); err != nil {
		return withDetail(api.APIFileSystem, api.ReasonOpenFailed, "Could not open the data folder", err)
	}
	return nil
}

// databaseBytes adds up the database files in a folder, with their journals.
func databaseBytes(dir string) int64 {
	var total int64
	for _, f := range databaseFiles(dir) {
		total += f.size
	}
	return total
}

// dbFile is a database file, or the journal of one, in the data folder.
type dbFile struct {
	name string
	size int64
}

// databaseFiles lists the database files in a folder, with their journals.
func databaseFiles(dir string) []dbFile {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil
	}
	var files []dbFile
	for _, e := range entries {
		name := strings.ToLower(e.Name())
		if !strings.HasSuffix(name, ".db") && !strings.HasSuffix(name, ".db-wal") && !strings.HasSuffix(name, ".db-shm") {
			continue
		}
		if info, err := e.Info(); err == nil && info.Mode().IsRegular() {
			files = append(files, dbFile{name: e.Name(), size: info.Size()})
		}
	}
	return files
}

// errOutsideDataFolder refuses a write of the app's own small files to a
// path outside the data folder.
var errOutsideDataFolder = errors.New("the path is not inside the data folder")

// insideDataFolder says whether path lies below dataDir, a full path.
func insideDataFolder(dataDir, path string) bool {
	if dataDir == "" || !filepath.IsAbs(dataDir) || !filepath.IsAbs(path) {
		return false
	}
	path = filepath.Clean(path)
	return c.Within(path, dataDir) && c.PathKey(path) != c.PathKey(c.CleanDirPath(dataDir))
}
