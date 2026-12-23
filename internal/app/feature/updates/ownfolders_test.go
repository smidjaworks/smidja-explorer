package updates

import (
	"os"
	"path/filepath"
	"testing"

	"reflib/internal/app/base"
	"reflib/internal/testkit"
)

// A data folder may hold the owner's files (review 2026-12-04, A1): the
// start removes from updates\ and standins\ only the files the app named,
// and a folder that still holds anything stays.
func TestTheStartRemovesOnlyTheAppsOwnFiles(t *testing.T) {
	testkit.Windows(t)
	t.Parallel()
	dir := t.TempDir()
	ours := []string{
		filepath.Join(updateDirName, "smidja-explorer-1.2.0-amd64-installer.exe.part"),
		filepath.Join(base.StandInsFolder, "812-1a2b-kx3e9f0-psd2.jpg"),
	}
	owners := []string{
		filepath.Join(updateDirName, "notes.txt"),
		filepath.Join(updateDirName, "drafts", "a.png"),
		filepath.Join(base.StandInsFolder, "holiday.jpg"),
	}
	for _, rel := range append(append([]string{}, ours...), owners...) {
		write(t, filepath.Join(dir, rel))
	}
	clearUpdateFiles(dir)
	base.DropStaleScratch(dir)
	for _, rel := range ours {
		if _, err := os.Stat(filepath.Join(dir, rel)); !os.IsNotExist(err) {
			t.Errorf("%s stayed: %v", rel, err)
		}
	}
	for _, rel := range owners {
		if _, err := os.Stat(filepath.Join(dir, rel)); err != nil {
			t.Errorf("the owner's %s went: %v", rel, err)
		}
	}
}

// updates\ goes once the app's installers were the only files in it.
func TestAnEmptiedUpdatesFolderGoes(t *testing.T) {
	testkit.Windows(t)
	t.Parallel()
	dir := t.TempDir()
	write(t, filepath.Join(dir, updateDirName, "smidja-explorer-1.2.0-amd64-installer.exe"))
	clearUpdateFiles(dir)
	if _, err := os.Stat(filepath.Join(dir, updateDirName)); !os.IsNotExist(err) {
		t.Errorf("the folder stayed: %v", err)
	}
}

// write puts a small file at path, with its folders.
func write(t *testing.T, path string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
}
