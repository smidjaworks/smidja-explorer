package app

import (
	"os"
	"path/filepath"
	"testing"

	"reflib/internal/api"
	"reflib/internal/index"

	c "reflib/internal/contracts"
)

func TestExclusionsLeaveFoldersOutOfTheLibrary(t *testing.T) {
	t.Parallel()
	core, plat, root := newCore(t)
	t.Cleanup(core.Scans.Stop)
	set := NewSettingsService(core)
	if err := set.AddLibraryDir(root); err != nil {
		t.Fatal(err)
	}
	core.Scans.Wait()
	files := func() int {
		dirs, err := set.LibraryDirs()
		if err != nil || len(dirs) != 1 {
			t.Fatalf("library folders: %+v, %v", dirs, err)
		}
		return dirs[0].Files
	}
	if n := files(); n != 4 {
		t.Fatalf("files before any exclusion: %d", n)
	}

	sub := filepath.Join(root, "sub")
	if err := set.ExcludeDir(sub); err != nil {
		t.Fatal(err)
	}
	core.Scans.Wait()
	if n := files(); n != 3 {
		t.Errorf("files with sub excluded: %d, want 3", n)
	}
	ex, err := set.Exclusions()
	if err != nil || len(ex.Dirs) != 1 || ex.Dirs[0].Why != c.ExcludedBySetting || ex.Dirs[0].Path != sub {
		t.Errorf("exclusions: %+v, %v", ex, err)
	}

	// Refused: a folder outside the library, the library folder itself, a name with a path.
	if err := set.ExcludeDir(filepath.Dir(root)); reason(err) != api.ReasonNotInLibrary {
		t.Errorf("a folder outside the library: %v", err)
	}
	if err := set.ExcludeDir(root); reason(err) != api.ReasonIsLibraryRoot {
		t.Errorf("the library folder: %v", err)
	}
	if err := set.SetExcludePatterns([]string{`a\b`}); reason(err) != api.ReasonPatternHasPath {
		t.Errorf("a name with a path: %v", err)
	}

	// Included again, then a .ignore file takes it out and shows in the list.
	if err := set.IncludeDir(sub); err != nil {
		t.Fatal(err)
	}
	core.Scans.Wait()
	if n := files(); n != 4 {
		t.Errorf("files after including again: %d", n)
	}
	if err := os.WriteFile(filepath.Join(sub, index.IgnoreFile), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := set.SetExcludePatterns([]string{" *.tif ", "*.TIF", ""}); err != nil {
		t.Fatal(err)
	}
	core.Scans.Wait()
	ex, _ = set.Exclusions()
	if len(ex.Dirs) != 1 || ex.Dirs[0].Why != c.ExcludedByIgnore || len(ex.Patterns) != 1 || ex.Patterns[0] != "*.tif" {
		t.Errorf("exclusions with a .ignore file and a name: %+v", ex)
	}
	if err := set.ShowIgnoreFile(sub); err != nil || len(plat.Revealed) != 1 || plat.Revealed[0] != filepath.Join(sub, index.IgnoreFile) {
		t.Errorf("show the .ignore file: %v, %v", err, plat.Revealed)
	}
	if got, _ := set.get(); len(got.ExcludePatterns) != 1 {
		t.Errorf("settings: %+v", got)
	}
}
