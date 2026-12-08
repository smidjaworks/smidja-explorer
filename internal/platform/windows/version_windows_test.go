//go:build windows

package windows

import "testing"

func TestWindowsIsNamedByItsBuild(t *testing.T) {
	for _, tc := range []struct {
		major, build int
		want         string
	}{{10, 26200, "11"}, {10, 22000, "11"}, {10, 19045, "10"}, {6, 9600, ""}} {
		if got := releaseName(tc.major, tc.build); got != tc.want {
			t.Errorf("%d.%d: %q, want %q", tc.major, tc.build, got, tc.want)
		}
	}
}

func TestTheSystemVersionNamesItsRelease(t *testing.T) {
	v, err := native{}.SystemVersion()
	if err != nil || v.Build == 0 || v.Release != releaseName(v.Major, v.Build) {
		t.Errorf("got %+v, %v", v, err)
	}
}
