//go:build windows

package platform

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestDriveSpaceNamesTheVolumeAndItsSize(t *testing.T) {
	dir := t.TempDir()
	got, err := native{}.DriveSpace(dir)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasSuffix(got.Root, `\`) || !strings.EqualFold(got.Root[:2], filepath.VolumeName(dir)) {
		t.Errorf("root %q of %s", got.Root, dir)
	}
	if got.Free <= 0 || got.Total < got.Free {
		t.Errorf("free %d of %d", got.Free, got.Total)
	}
}
