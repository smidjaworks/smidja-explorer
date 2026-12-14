package market

import "testing"

// Fits at its edges: no requires fits all; the app's version is read
// without a v, a pre-release or build metadata; a requires this app cannot
// read fits nothing; an app that is no release fits all.
func TestFitsAtItsEdges(t *testing.T) {
	t.Parallel()
	cases := []struct {
		requires, app string
		want          bool
	}{
		{"", "1.0.0", true},
		{"   ", "1.0.0", true},
		{">=1.2.0", "v1.2.0", true},
		{">=1.3.0", "v1.2.0", false},
		{">=1.2.0", " v1.2.0 ", true},
		{">=1.2.0", "1.2.0+abc", true},
		{"<1.2.0", "1.2.0+abc", false},
		{">=1.2.0", "1.2.0-dev+abc", true},
		{">=1.0 <2", "1.5.0", true},
		{">=1.0,<2", "2.0.0", false},
		{">=1.0 <2", "2.0.0", false},
		{"1.2.0", "1.2.0", false},       // no bound's sign
		{"~1.2", "1.2.0", false},        // a sign this app does not read
		{">=v1.0.0", "1.2.0", false},    // a v in requires is not read
		{">=1.0.0+abc", "1.2.0", false}, // nor build metadata
		{">=", "1.2.0", false},          // a sign without a version
		{"garbage", "dev", true},        // a build of one's own fits all
		{">=1.0.0", "", true},           // as does no version
		{">=99.0.0", "v-dev", true},     // and one that is no release
	}
	for _, tc := range cases {
		if got := Fits(tc.requires, tc.app); got != tc.want {
			t.Errorf("Fits(%q, %q) = %v, want %v", tc.requires, tc.app, got, tc.want)
		}
	}
}

// release takes the v, the pre-release and the build metadata off.
func TestReleaseIsTheVersionAlone(t *testing.T) {
	t.Parallel()
	for in, want := range map[string]string{
		"1.4.0": "1.4.0", "v1.4.0": "1.4.0", "1.4.0-dev": "1.4.0", "1.4.0+abc": "1.4.0",
		"v1.4.0-dev+abc": "1.4.0", " 1.4.0 ": "1.4.0", "": "",
	} {
		if got := release(in); got != want {
			t.Errorf("release(%q) = %q, want %q", in, got, want)
		}
	}
}

// The names of an item without a publisher, and a version by its name.
func TestNamesAndVersionsOfAnItem(t *testing.T) {
	t.Parallel()
	if FullName("", "lookup") != "lookup" || IDOf(Item{Name: "lookup"}) != "lookup" {
		t.Error("an item without a publisher is named by its ID alone")
	}
	if id := IDOf(Item{Name: "other.lookup", Publisher: Publisher{ID: "pw"}}); id != "other.lookup" {
		t.Errorf("a name without its publisher's prefix: %q", id)
	}
	it := Item{Versions: []Version{{Version: "2.0.0"}, {Version: "1.0.0"}}}
	if v, ok := VersionOf(it, "1.0.0"); !ok || v.Version != "1.0.0" {
		t.Errorf("1.0.0: %+v, %v", v, ok)
	}
	if _, ok := VersionOf(it, "3.0.0"); ok {
		t.Error("a version the item does not list was found")
	}
}

// An item none of whose versions this app runs offers none, and an item
// with no versions waits for none.
func TestNothingOfferedWhenNoVersionFits(t *testing.T) {
	t.Parallel()
	it := Item{Versions: []Version{{Version: "2.0.0", Requires: ">=3.0"}, {Version: "1.0.0", Requires: "~1"}}}
	if v, ok := Offered(it, "2.5.0"); ok {
		t.Errorf("offered %+v", v)
	}
	if v, ok := Waiting(Item{}, "1.0.0", "2.5.0"); ok {
		t.Errorf("waiting for %+v of an item without versions", v)
	}
}
