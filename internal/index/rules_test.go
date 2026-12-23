package index

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"reflib/internal/library/memlib"
	"reflib/internal/platform/platformtest"
	"reflib/internal/testkit"

	c "reflib/internal/contracts"
)

func TestMatchName(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		pattern, name string
		want          bool
	}{
		{"*.tmp", "a.TMP", true},
		{"*.tmp", "a.tmp.png", false},
		{"_wip*", "_WIP sketches", true},
		{"node_modules", "node_modules", true},
		{"node_modules", "node_modules2", false},
		{"a?c", "abc", true},
		{"a?c", "ac", false},
		{"*", "", true},
		{"[x]", "[x]", true},
		{"*a*b", "xxaxxb", true},
		{"*a*b", "xxaxxbc", false},
	} {
		if got := MatchName(tc.pattern, tc.name); got != tc.want {
			t.Errorf("MatchName(%q, %q) = %v, want %v", tc.pattern, tc.name, got, tc.want)
		}
	}
}

// excludedTree is a library folder with one folder chosen in the settings,
// one matched by a name and one holding a .ignore file.
func excludedTree(t *testing.T) (root string, lib *memlib.Library, s *Scanner) {
	t.Helper()
	root = t.TempDir()
	for _, f := range []string{"a.png", "keep/k.png", "chosen/c.png", "chosen/below/d.png", "_wip/w.png", "quiet/q.png", "quiet/" + IgnoreFile} {
		write(t, filepath.Join(root, filepath.FromSlash(f)), "x")
	}
	lib = memlib.New()
	d, _ := lib.EnsureDir(bg, root)
	if err := lib.SetLibrary(bg, d.ID, true); err != nil {
		t.Fatal(err)
	}
	s = &Scanner{Files: platformtest.NewFake(), Store: lib}
	s.SetRules(Rules{Dirs: []string{filepath.Join(root, "CHOSEN")}, Patterns: []string{"_wip*"}})
	return root, lib, s
}

func TestScanTreeSkipsWhatIsExcluded(t *testing.T) {
	testkit.Windows(t)
	t.Parallel()
	ctx := bg
	root, lib, s := excludedTree(t)
	got, err := s.ScanTree(ctx, root, nil)
	if err != nil {
		t.Fatal(err)
	}
	if got.Folders != 2 || got.Files != 2 {
		t.Errorf("walk: %+v, want the root and keep, 2 files", got)
	}
	want := map[string]string{"keep": "", "chosen": c.ExcludedBySetting, "_wip": c.ExcludedByPattern, "quiet": c.ExcludedByIgnore}
	for name, why := range want {
		d, _ := lib.EnsureDir(ctx, filepath.Join(root, name))
		if d.Excluded != why || d.Library != (why == "") {
			t.Errorf("%s: excluded %q library %v, want %q", name, d.Excluded, d.Library, why)
		}
	}
	if below, _ := lib.EnsureDir(ctx, filepath.Join(root, "chosen", "below")); below.Library {
		t.Errorf("a folder below an excluded one is in the library")
	}

	// Taking the rule away brings the folder back at the next walk.
	s.SetRules(Rules{Patterns: []string{"_wip*"}})
	if _, err := s.ScanTree(ctx, root, nil); err != nil {
		t.Fatal(err)
	}
	r, _ := lib.EnsureDir(ctx, root)
	found := names(t, lib, c.Query{Dirs: []c.DirID{r.ID}, Recursive: true, InLibrary: true})
	if !slices.Equal(found, []string{"a.png", "c.png", "d.png", "k.png"}) {
		t.Errorf("library files after including again: %v", found)
	}
}

func TestRefreshFollowsAnIgnoreFile(t *testing.T) {
	t.Parallel()
	ctx := bg
	root, lib, s := excludedTree(t)
	if _, err := s.ScanTree(ctx, root, nil); err != nil {
		t.Fatal(err)
	}
	r, _ := lib.EnsureDir(ctx, root)
	inLib := c.Query{Dirs: []c.DirID{r.ID}, Recursive: true, InLibrary: true}

	// The .ignore file goes: the folder is walked into the library.
	quiet := filepath.Join(root, "quiet")
	if err := os.Rename(filepath.Join(quiet, IgnoreFile), filepath.Join(root, "moved-ignore")); err != nil {
		t.Fatal(err)
	}
	back, err := s.Refresh(ctx, Refresh{Root: root, Dirs: []string{quiet}})
	if err != nil {
		t.Fatal(err)
	}
	if back.Added != 2 { // q.png walked into the library, moved-ignore in the root listed again
		t.Errorf("added %d, want 2", back.Added)
	}
	if found := names(t, lib, inLib); !slices.Contains(found, "q.png") {
		t.Errorf("after the .ignore file went: %v", found)
	}

	// One comes into keep: keep leaves the library, and a change below it is passed over.
	write(t, filepath.Join(root, "keep", IgnoreFile), "")
	if _, err := s.Refresh(ctx, Refresh{Root: root, Dirs: []string{filepath.Join(root, "keep")}}); err != nil {
		t.Fatal(err)
	}
	if d, _ := lib.EnsureDir(ctx, filepath.Join(root, "keep")); d.Excluded != c.ExcludedByIgnore || d.Library {
		t.Errorf("keep after a .ignore file came: %+v", d)
	}
	write(t, filepath.Join(root, "keep", "new.png"), "n")
	listed, err := s.Refresh(ctx, Refresh{Root: root, Dirs: []string{filepath.Join(root, "keep")}})
	if err != nil || len(listed.Dirs) != 0 || listed.Added != 0 {
		t.Errorf("a change in an excluded folder was listed: %v, %v", listed, err)
	}
}
