package contracts_test

import (
	"path/filepath"
	"slices"
	"testing"

	c "reflib/internal/contracts"
	"reflib/internal/testkit"
)

func TestWithinIsTheRootOrBelowIt(t *testing.T) {
	p := filepath.FromSlash
	cases := []struct {
		name       string
		path, root string
		want       bool
	}{
		{"the root itself", "/lib/art", "/lib/art", true},
		{"a folder below", "/lib/art/2024", "/lib/art", true},
		{"deep below", "/lib/art/2024/may/a", "/lib/art", true},
		{"without regard to case", "/LIB/Art/2024", "/lib/art", true},
		{"the root with its separator", "/lib/art/2024", "/lib/art/", true},
		{"the path not clean", "/lib/art/../art/2024/.", "/lib/art", true},
		{"a name that only starts the same", "/lib/artists", "/lib/art", false},
		{"the folder above", "/lib", "/lib/art", false},
		{"beside it", "/lib/photos", "/lib/art", false},
		{"below the top", "/lib", "/", true},
	}
	for _, tc := range cases {
		if got := c.Within(p(tc.path), p(tc.root)); got != tc.want {
			t.Errorf("%s: Within(%q, %q) = %v, want %v", tc.name, tc.path, tc.root, got, tc.want)
		}
	}
}

func TestFoldersOverlapEitherWay(t *testing.T) {
	p := filepath.FromSlash
	cases := []struct {
		name        string
		path, other string
		want        c.Overlap
	}{
		{"the same folder", "/refs", "/REFS", c.Inside},
		{"inside the other", "/refs/models", "/refs", c.Inside},
		{"holding the other", "/", "/refs", c.Holds},
		{"beside it", "/refs-data", "/refs", c.Apart},
	}
	for _, tc := range cases {
		if got := c.OverlapOf(p(tc.path), p(tc.other)); got != tc.want {
			t.Errorf("%s: OverlapOf(%q, %q) = %v, want %v", tc.name, tc.path, tc.other, got, tc.want)
		}
	}
	others := []string{p("/art"), p("/refs"), p("/refs/old")}
	if got, how := c.FirstOverlap(p("/refs/models"), others); got != p("/refs") || how != c.Inside {
		t.Errorf("the first overlap: %q, %v", got, how)
	}
	if got, how := c.FirstOverlap(p("/photos"), others); got != "" || how != c.Apart {
		t.Errorf("no overlap: %q, %v", got, how)
	}
}

// A library path is from the library folder down under its name, with
// forward slashes; the deepest library folder is the one a file is in.
func TestLibraryPathIsFromTheLibraryFolderDown(t *testing.T) {
	p := filepath.FromSlash
	roots := []c.Dir{{Path: p("/lib/art"), Name: "Refs"}, {Path: p("/lib/art/inner"), Name: "Inner"}}
	cases := []struct{ path, fold, withCase string }{
		{"/lib/art/cats/a.png", "Refs/cats/a.png", "Refs/cats/a.png"},
		{"/LIB/Art/a.png", "Refs/a.png", "a.png"},
		{"/LIB/Art/Cats/a.png", "Refs/Cats/a.png", "a.png"},
		{"/lib/art", "Refs", "Refs"},
		{"/lib/art/", "Refs", "Refs"},
		{"/lib/art/inner/b.png", "Inner/b.png", "Inner/b.png"},
		{"/elsewhere/c.png", "c.png", "c.png"},
	}
	eachRule(t, func(t *testing.T, fold bool) {
		for _, tc := range cases {
			want := tc.withCase
			if fold {
				want = tc.fold
			}
			if got := c.LibraryPath(roots, p(tc.path)); got != want {
				t.Errorf("%s: %q, want %q", tc.path, got, want)
			}
		}
	})
}

// Two library folders of one name are told apart by the one the library
// knew first, whatever their order; a name a folder has of its own is not
// given to another, and folders told apart already stay as they are.
func TestLibraryFoldersOfOneNameAreToldApart(t *testing.T) {
	defer c.SetNamesFoldCase(true)()
	p := filepath.FromSlash
	roots := []c.Dir{
		{ID: 9, Path: p("/a/Refs"), Name: "Refs"},
		{ID: 2, Path: p("/b/refs"), Name: "refs"},
		{ID: 5, Path: p("/c/Refs (2)"), Name: "Refs (2)"},
		{ID: 7, Path: p("/d/Refs"), Name: "Refs"},
	}
	want := []string{"Refs (4)", "refs", "Refs (2)", "Refs (3)"}
	apart := c.NamedApart(roots)
	for i, d := range apart {
		if d.Name != want[i] || d.Path != roots[i].Path {
			t.Errorf("%s is %q, want %q", roots[i].Path, d.Name, want[i])
		}
	}
	if roots[0].Name != "Refs" {
		t.Errorf("the folders given are changed: %+v", roots[0])
	}
	if got := c.LibraryPath(apart, p("/d/Refs/cats/a.png")); got != "Refs (3)/cats/a.png" {
		t.Errorf("a path of the third: %q", got)
	}
	if again := c.NamedApart(apart); !slices.EqualFunc(again, apart, func(a, b c.Dir) bool { return a.Name == b.Name }) {
		t.Errorf("told apart again: %+v", again)
	}
}

// eachRule runs fn under each name rule in turn and restores the one there
// was. The rule is the package's, so these tests never run in parallel.
func eachRule(t *testing.T, fn func(t *testing.T, fold bool)) {
	for _, fold := range []bool{true, false} {
		t.Run(map[bool]string{true: "fold", false: "with case"}[fold], func(t *testing.T) {
			defer c.SetNamesFoldCase(fold)()
			fn(t, fold)
		})
	}
}

// Under the rule of names with case, as Linux has it, a.jpg and A.jpg are
// two names, and every comparison of names and paths keeps them apart.
func TestNamesWithCaseKeepCaseApart(t *testing.T) {
	p := filepath.FromSlash
	defer c.SetNamesFoldCase(false)()
	if c.NamesFoldCase() {
		t.Fatal("the rule should say names keep their case")
	}
	if c.NameKey("Photo.PNG") != "Photo.PNG" || c.PathKey(p("/Lib/Art/")) != p("/Lib/Art") {
		t.Errorf("keys: %q, %q", c.NameKey("Photo.PNG"), c.PathKey(p("/Lib/Art/")))
	}
	if c.SameName("a.jpg", "A.jpg") || !c.SameName("a.jpg", "a.jpg") {
		t.Error("SameName should compare with case")
	}
	if c.SamePath(p("/Lib/Art/a.png"), p("/lib/art/a.png")) {
		t.Error("SamePath should compare with case")
	}
	if c.Within(p("/LIB/Art/2024"), p("/lib/art")) || !c.Within(p("/lib/art/2024"), p("/lib/art")) {
		t.Error("Within should compare with case")
	}
	if c.OverlapOf(p("/refs"), p("/REFS")) != c.Apart {
		t.Error("/refs and /REFS should be two folders")
	}
}

// The rule a test sets is undone by the function it returns, and a program
// that never sets it folds case, as Windows does.
func TestTheNameRuleFoldsCaseUnlessSet(t *testing.T) {
	if !c.NamesFoldCase() || c.NameKey("A.JPG") != "a.jpg" {
		t.Fatal("the rule should fold case by default")
	}
	restore := c.SetNamesFoldCase(false)
	if c.NamesFoldCase() {
		t.Error("the rule should be set")
	}
	restore()
	if !c.NamesFoldCase() || !c.SameName("a.jpg", "A.JPG") {
		t.Error("the rule should be restored")
	}
}

func TestSameNameIsWithoutRegardToCase(t *testing.T) {
	cases := []struct {
		a, b string
		want bool
	}{
		{"a.png", "a.png", true},
		{"Photo.PNG", "photo.png", true},
		{"Čaj.jpg", "čAJ.JPG", true},
		{"a.png", "b.png", false},
		{"a.png", "a.png ", false},
		{"", "", true},
	}
	for _, tc := range cases {
		if got := c.SameName(tc.a, tc.b); got != tc.want {
			t.Errorf("SameName(%q, %q) = %v, want %v", tc.a, tc.b, got, tc.want)
		}
		if tc.want != (c.NameKey(tc.a) == c.NameKey(tc.b)) {
			t.Errorf("SameName and NameKey disagree on %q and %q", tc.a, tc.b)
		}
	}
}

func TestSamePathComparesAsWritten(t *testing.T) {
	p := filepath.FromSlash
	if !c.SamePath(p("/Lib/Art/a.png"), p("/lib/art/A.PNG")) {
		t.Error("one path in two cases should be the same")
	}
	if c.SamePath(p("/lib/art/a.png"), p("/lib/other/a.png")) {
		t.Error("two folders should differ")
	}
	if c.SamePath(p("/lib/art/"), p("/lib/art")) {
		t.Error("SamePath should not clean the paths")
	}
}

func TestADrivesRootKeepsItsSeparator(t *testing.T) {
	testkit.Windows(t)
	root := filepath.VolumeName(t.TempDir())
	if root == "" {
		t.Skip("no volume names here")
	}
	sep := string(filepath.Separator)
	if got := c.CleanDirPath(root + sep + "a" + sep + ".."); got != root+sep {
		t.Errorf("CleanDirPath(%q) = %q", root, got)
	}
}
