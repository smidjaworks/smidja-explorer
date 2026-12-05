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
