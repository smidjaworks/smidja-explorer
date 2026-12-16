package contracts_test

import (
	"path/filepath"
	"testing"

	c "reflib/internal/contracts"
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
	cases := []struct{ path, want string }{
		{"/lib/art/cats/a.png", "Refs/cats/a.png"},
		{"/LIB/Art/a.png", "Refs/a.png"},
		{"/lib/art", "Refs"},
		{"/lib/art/inner/b.png", "Inner/b.png"},
		{"/elsewhere/c.png", "c.png"},
	}
	for _, tc := range cases {
		if got := c.LibraryPath(roots, p(tc.path)); got != tc.want {
			t.Errorf("%s: %q, want %q", tc.path, got, tc.want)
		}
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
	root := filepath.VolumeName(t.TempDir())
	if root == "" {
		t.Skip("no volume names here")
	}
	sep := string(filepath.Separator)
	if got := c.CleanDirPath(root + sep + "a" + sep + ".."); got != root+sep {
		t.Errorf("CleanDirPath(%q) = %q", root, got)
	}
}
