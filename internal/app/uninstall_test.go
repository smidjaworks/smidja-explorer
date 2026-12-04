package app

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"reflib/internal/audit"
	"reflib/internal/sqlitedb"
	"reflib/internal/uninstall"
	"reflib/internal/vectors/sqlitevec"
)

// The uninstaller takes the data folder's files by name (ADR 0058): every
// name the app writes there must be one it knows, or ticking "Also remove
// the library" would leave it behind.
func TestUninstallKnowsTheDataFolder(t *testing.T) {
	dir := t.TempDir()
	at := time.Date(2026, 12, 4, 10, 0, 0, 0, time.UTC)
	lib := filepath.Join(dir, libraryFile)
	names := []string{
		libraryFile, libraryFile + "-wal", thumbsFile, vectorsFile + "-shm", sqlitevec.TextFileName,
		filepath.Base(sqlitedb.BackupName(lib, at)), filepath.Base(sqlitedb.DamagedName(lib, at)),
		libraryFile + sqlitedb.FailedInfix + "20261204T100000Z",
		WindowPlaceName, WindowPlaceName + ".new", SessionFile, LastExportFile, ComparisonFile,
		BootstrapName, CrashName,
		strings.Replace(scratchPattern, "*", "1", 1), strings.Replace(pastedPattern, "*", "2", 1),
		filepath.Join(filepath.Base(LogDir(dir)), LogName), filepath.Join(filepath.Base(LogDir(dir)), OldLogName),
		filepath.Join(filepath.Base(LogDir(dir)), CrashName), filepath.Join(filepath.Base(LogDir(dir)), CallLogName),
		filepath.Join(filepath.Base(LogDir(dir)), audit.FileName),
		filepath.Join(standInsFolder, "a", "b.jpg"),
		updatePendingName, installerResultName, filepath.Join(updateDirName, "reflib-0.2.0-amd64-installer.exe.part"),
	}
	for _, n := range names {
		p := filepath.Join(dir, n)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	found := map[string]bool{}
	for _, p := range uninstall.DataFiles(dir).Files {
		found[p] = true
	}
	for _, n := range names {
		if !found[filepath.Join(dir, n)] {
			t.Errorf("the uninstaller does not know %s", n)
		}
	}
}
