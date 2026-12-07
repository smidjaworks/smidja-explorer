package app

import (
	"os"
	"path/filepath"
	"testing"
)

// A data folder may hold the owner's files (review 2026-12-04, A1): the
// start removes from updates\ and standins\ only the files the app named,
// and a folder that still holds anything stays.
func TestTheStartRemovesOnlyTheAppsOwnFiles(t *testing.T) {
	dir := t.TempDir()
	ours := []string{
		filepath.Join(updateDirName, "reflib-1.2.0-amd64-installer.exe.part"),
		filepath.Join(standInsFolder, "812-1a2b-kx3e9f0-psd2.jpg"),
	}
	owners := []string{
		filepath.Join(updateDirName, "notes.txt"),
		filepath.Join(updateDirName, "drafts", "a.png"),
		filepath.Join(standInsFolder, "holiday.jpg"),
	}
	for _, rel := range append(append([]string{}, ours...), owners...) {
		write(t, filepath.Join(dir, rel))
	}
	clearUpdateFiles(dir)
	DropStaleScratch(dir)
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
	dir := t.TempDir()
	write(t, filepath.Join(dir, updateDirName, "reflib-1.2.0-amd64-installer.exe"))
	clearUpdateFiles(dir)
	if _, err := os.Stat(filepath.Join(dir, updateDirName)); !os.IsNotExist(err) {
		t.Errorf("the folder stayed: %v", err)
	}
}
