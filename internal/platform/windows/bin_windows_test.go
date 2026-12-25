//go:build windows

package windows

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"reflib/internal/contracts"

	"golang.org/x/sys/windows"
)

func TestOnlyALocalFinalPathHasABin(t *testing.T) {
	for final, want := range map[string]string{
		`\\?\C:\Pictures\a.png`:             `C:\Pictures\a.png`,
		`\\?\UNC\host\share\a.png`:          "",
		`\\?\Volume{1234}\a.png`:            "",
		`C:\Pictures\a.png`:                 "",
		`\\?\GLOBALROOT\Device\Thing\a.png`: "",
	} {
		got, err := localFinal(final)
		if want == "" {
			if !errors.Is(err, contracts.ErrNoRecycleBin) {
				t.Errorf("%s: got %q, %v, want ErrNoRecycleBin", final, got, err)
			}
			continue
		}
		if err != nil || got != want {
			t.Errorf("%s: got %q, %v, want %q", final, got, err, want)
		}
	}
}

// junction makes link a junction to target, as mklink /J does.
func junction(t *testing.T, link, target string) {
	t.Helper()
	if out, err := exec.Command("cmd", "/c", "mklink", "/J", link, target).CombinedOutput(); err != nil {
		t.Skipf("mklink /J: %v %s", err, out)
	}
}

func TestTheBinIsThatOfTheVolumeAJunctionLeadsTo(t *testing.T) {
	// The junction is in the temporary folder; its target is beside the
	// test, which may be another drive.
	target, err := os.MkdirTemp(".", "bin-target-")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(target)
	target, _ = filepath.Abs(target)
	putFile(t, filepath.Join(target, "a.png"), []byte("a"))
	link := filepath.Join(t.TempDir(), "link")
	junction(t, link, target)
	where, err := canRecycle(filepath.Join(link, "a.png"))
	if err != nil && !errors.Is(err, contracts.ErrNoRecycleBin) && !errors.Is(err, contracts.ErrTooLargeForBin) {
		t.Fatalf("canRecycle through a junction: %v", err)
	}
	if err == nil && !strings.EqualFold(where, filepath.Join(target, "a.png")) {
		t.Errorf("the file is at %q, want %q", where, filepath.Join(target, "a.png"))
	}
	root, err := volumeRoot(filepath.Join(target, "a.png"))
	if err != nil || !strings.EqualFold(root, filepath.VolumeName(target)+`\`) {
		t.Errorf("the volume of %s: %q, %v", target, root, err)
	}
}

// freeDrive finds a letter no drive has.
func freeDrive(t *testing.T) string {
	t.Helper()
	used, err := windows.GetLogicalDrives()
	if err != nil {
		t.Fatal(err)
	}
	for l := 'Z'; l >= 'D'; l-- {
		if used&(1<<(l-'A')) == 0 {
			return string(l) + ":"
		}
	}
	t.Skip("no free drive letter")
	return ""
}

func TestADriveMadeWithSubstHasNoBin(t *testing.T) {
	if substDrive(filepath.VolumeName(os.TempDir())) {
		t.Fatalf("the temporary folder's drive reads as made with subst")
	}
	dir := t.TempDir()
	putFile(t, filepath.Join(dir, "a.png"), []byte("a"))
	drive := freeDrive(t)
	if out, err := exec.Command("subst", drive, dir).CombinedOutput(); err != nil {
		t.Skipf("subst: %v %s", err, out)
	}
	defer exec.Command("subst", drive, "/d").Run()
	if !substDrive(drive) {
		t.Errorf("%s made with subst is not seen as such", drive)
	}
	if err := NewFiles().Trash(context.Background(), []string{drive + `\a.png`}); !errors.Is(err, contracts.ErrNoRecycleBin) {
		t.Errorf("Trash on a subst drive: %v, want ErrNoRecycleBin", err)
	}
	if _, err := os.Stat(filepath.Join(dir, "a.png")); err != nil {
		t.Errorf("the file went: %v", err)
	}
}

// A file deleted through a junction is looked for in the bin where it really
// was, as Trash gave it to the shell, also when its own folder is gone since.
func TestAFileIsLookedForWhereItReallyWas(t *testing.T) {
	target, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(t.TempDir(), "link")
	junction(t, link, target)
	file := filepath.Join(link, "a.png")
	putFile(t, file, []byte("a"))
	where, err := canRecycle(file)
	if errors.Is(err, contracts.ErrNoRecycleBin) {
		t.Skipf("this drive has no bin: %v", err)
	}
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(file); err != nil {
		t.Fatal(err)
	}
	if got := realPlace(file); !strings.EqualFold(got, where) {
		t.Errorf("looked for at %s, the bin has it from %s", got, where)
	}
	if got, want := realPlace(filepath.Join(link, "gone", "b.png")), filepath.Join(filepath.Dir(where), "gone", "b.png"); !strings.EqualFold(got, want) {
		t.Errorf("below a folder that is gone: %s, want %s", got, want)
	}
	w, err := wantedOf(contracts.Binned{Path: file})
	if err != nil || w.path != file || w.key != contracts.PathKey(where) {
		t.Errorf("wanted %+v, %v", w, err)
	}
}
