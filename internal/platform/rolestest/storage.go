package rolestest

import (
	"path/filepath"
	"slices"
	"testing"

	c "reflib/internal/contracts"
	"reflib/internal/suite"
)

// RunStorage runs the tests every Storage passes. It reads; the only
// folder it names is the test's own.
func RunStorage(t *testing.T, s c.Storage) {
	run(t, s, suite.Tests[c.Storage]{
		"PlacesAreFullPaths":         testPlacesAreFullPaths,
		"DataDirIsAFullPath":         testDataDirIsAFullPath,
		"DriveKindIsOneOfThree":      testDriveKindIsOneOfThree,
		"SpaceOfTheTestsFolder":      testSpaceOfTheTestsFolder,
		"CheckNameRefusesWhatNoneDo": testCheckNameRefusesWhatNoneDo,
	})
}

func testPlacesAreFullPaths(t *testing.T, s c.Storage) {
	places, err := s.Places()
	if err != nil || len(places) == 0 {
		t.Fatalf("Places = %v, %v", places, err)
	}
	for _, pl := range places {
		if !filepath.IsAbs(pl.Path) || pl.Name == "" || (pl.Kind != "drive" && pl.Kind != "known") {
			t.Errorf("a place %+v", pl)
		}
	}
}

func testDataDirIsAFullPath(t *testing.T, s c.Storage) {
	dir, err := s.DataDir()
	if err != nil || !filepath.IsAbs(dir) {
		t.Errorf("DataDir = %q, %v", dir, err)
	}
}

func testDriveKindIsOneOfThree(t *testing.T, s c.Storage) {
	kind, err := s.DriveKind(t.TempDir())
	if err != nil || !slices.Contains([]string{"fixed", "removable", "network"}, kind) {
		t.Errorf("DriveKind = %q, %v", kind, err)
	}
}

func testSpaceOfTheTestsFolder(t *testing.T, s c.Storage) {
	dir := t.TempDir()
	free, err := s.FreeSpace(dir)
	if !supported(t, err) || err != nil || free <= 0 {
		t.Fatalf("FreeSpace = %d, %v", free, err)
	}
	space, err := s.DriveSpace(dir)
	if !supported(t, err) || err != nil {
		t.Fatalf("DriveSpace: %v", err)
	}
	if space.Root == "" || space.Free <= 0 || space.Total < space.Free {
		t.Errorf("DriveSpace = %+v", space)
	}
}

func testCheckNameRefusesWhatNoneDo(t *testing.T, s c.Storage) {
	for name, want := range map[string]string{
		"a picture.png": "", "": c.NameEmpty, "   ": c.NameEmpty,
		"..": c.NameReserved, "a/b": c.NameChars, "a\x00b": c.NameChars,
	} {
		if got := s.CheckName(name).Problem; got != want {
			t.Errorf("CheckName(%q) = %q, want %q", name, got, want)
		}
	}
}
