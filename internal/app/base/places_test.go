package base

import (
	"path/filepath"
	"testing"

	c "reflib/internal/contracts"
	"reflib/internal/testkit"
)

func TestPlaceOf(t *testing.T) {
	testkit.Windows(t)
	t.Parallel()
	roots := []c.Dir{{Name: "Refs", Path: `D:\Refs`}, {Name: "Old", Path: `D:\Refs\Old`}}
	for path, want := range map[string]string{
		`D:\Refs\Armor`:      filepath.Join("Refs", "Armor"),
		`D:\Refs`:            "Refs",
		`D:\Refs\Old\Armor`:  filepath.Join("Old", "Armor"),
		`D:\Elsewhere\Armor`: `D:\Elsewhere\Armor`,
		`D:\RefsMore\Armor`:  `D:\RefsMore\Armor`,
		"":                   "",
	} {
		if got := PlaceOf(filepath.FromSlash(path), roots); got != filepath.FromSlash(want) {
			t.Errorf("PlaceOf(%q) = %q, want %q", path, got, want)
		}
	}
}
