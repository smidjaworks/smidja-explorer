package extensions

import (
	"errors"
	"io/fs"
	"slices"
	"testing"
)

func TestReadManifestTakesTheAppsOwnFirst(t *testing.T) {
	both := FileMap{"extension.json": []byte("every"), "extension." + AppID + ".json": []byte("own")}
	if got, err := ReadManifest(both); err != nil || string(got) != "own" {
		t.Errorf("both: %q, %v", got, err)
	}
	if got, err := ReadManifest(FileMap{"extension.json": []byte("every")}); err != nil || string(got) != "every" {
		t.Errorf("every app's: %q, %v", got, err)
	}
	if _, err := ReadManifest(FileMap{}); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("none: %v", err)
	}
	if names := ManifestNames(); len(names) != 2 || names[1] != "extension.json" {
		t.Errorf("ManifestNames: %v", names)
	}
}

func TestEntryForTakesThePathElseTheTarget(t *testing.T) {
	byTarget := Entry{ByPlatform: map[string]string{"windows-amd64": "a.exe"}}
	for _, c := range []struct {
		e            Entry
		target, want string
	}{
		{Entry{Path: "run.exe"}, "windows-amd64", "run.exe"},
		{byTarget, "windows-amd64", "a.exe"},
		{byTarget, "linux-amd64", ""},
		{Entry{}, "windows-amd64", ""},
	} {
		if got := c.e.For(c.target); got != c.want {
			t.Errorf("%+v.For(%s) = %q, want %q", c.e, c.target, got, c.want)
		}
	}
}

func TestCheckAddressedHoldsTheManifestToItself(t *testing.T) {
	m := CheckManifest(manifestBytes(t, base()), goodFiles()).Manifest
	if found := CheckAddressed(m); !slices.ContainsFunc(found, func(f Finding) bool { return f.Code == CodeServedRun }) {
		t.Errorf("a served run not found: %v", codes(found))
	}
	m.Run = nil
	if found := CheckAddressed(m); len(found) != 0 {
		t.Errorf("findings: %v", codes(found))
	}
}
