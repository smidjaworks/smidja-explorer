package extensions

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"reflib/internal/api"
	"reflib/internal/app/base"

	c "reflib/internal/contracts"
)

// droppingRig is the rig with a run, which the reads of a screen name.
func droppingRig(t *testing.T) *rig {
	t.Helper()
	r := newRig(t)
	r.x.b.Run = c.NewRun(time.Now())
	return r
}

// One package or one folder with a manifest is an extension dragged; two
// things, a folder without one, another file or a path gone is not.
func TestDraggedIsOnePackageOrOneExtensionsFolder(t *testing.T) {
	t.Parallel()
	r := droppingRig(t)
	root := t.TempDir()
	pkg := filepath.Join(root, "Lookup.SMIDJA-EXTENSION")
	must(t, os.WriteFile(pkg, []byte("zip"), 0o644))
	folder := filepath.Join(root, "lookup")
	writeJSON(t, filepath.Join(folder, "extension.json"), manifest())
	bare := filepath.Join(root, "bare")
	must(t, os.MkdirAll(bare, 0o755))
	picture := filepath.Join(root, "knight.png")
	must(t, os.WriteFile(picture, []byte("png"), 0o644))
	cases := []struct {
		paths []string
		want  api.ExtensionDrop
	}{
		{[]string{pkg}, api.ExtensionDrop{Path: pkg, Way: api.ExtensionDropFile}},
		{[]string{folder}, api.ExtensionDrop{Path: folder, Way: api.ExtensionDropFolder}},
		{[]string{pkg, folder}, api.ExtensionDrop{}},
		{[]string{bare}, api.ExtensionDrop{}},
		{[]string{picture}, api.ExtensionDrop{}},
		{[]string{filepath.Join(root, "gone.smidja-extension")}, api.ExtensionDrop{}},
		{[]string{"lookup.smidja-extension"}, api.ExtensionDrop{}},
		{nil, api.ExtensionDrop{}},
	}
	for _, tc := range cases {
		if got := r.x.Dragged(tctx, tc.paths); got != tc.want {
			t.Errorf("%v: %+v, want %+v", tc.paths, got, tc.want)
		}
	}
}

// Choose… asks with the system's dialog filtered to packages, starting
// where the last one ended; the folder's dialog answers a folder, and a
// failure of either is taken as cancelled. No system dialog opens here.
func TestChooseAddAsksWithTheSystemsDialogs(t *testing.T) {
	t.Parallel()
	r := droppingRig(t)
	s := NewExtensionService(r.x)
	start := t.TempDir()
	var asked []base.FileDialog
	r.x.b.PickFile = func(d base.FileDialog) (string, error) {
		asked = append(asked, d)
		return filepath.Join(start, "lookup.smidja-extension"), nil
	}
	for range 2 {
		path, err := s.ChooseAddFile("Choose an extension", "Extensions")
		must(t, err)
		if path != filepath.Join(start, "lookup.smidja-extension") {
			t.Errorf("chose %q", path)
		}
	}
	if len(asked) != 2 || asked[0].Pattern != base.ExtensionPattern || asked[0].Name != "Extensions" || asked[1].Dir != start {
		t.Errorf("asked %+v", asked)
	}
	r.x.b.Pick = func(title string) (string, error) { return `D:\Tools\` + title, nil }
	if path, err := s.ChooseAddFolder("lookup"); err != nil || path != `D:\Tools\lookup` {
		t.Errorf("folder %q, %v", path, err)
	}
	r.x.b.Pick = func(string) (string, error) { return "", errors.New("no dialog") }
	if path, err := s.ChooseAddFolder("lookup"); err != nil || path != "" {
		t.Errorf("a failed dialog: %q, %v", path, err)
	}
}
