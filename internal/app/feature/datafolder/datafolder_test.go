package datafolder

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"reflib/internal/api"
)

const libFile = "library.db"

func TestTheDefaultFolderIsMadeAChosenOneNever(t *testing.T) {
	t.Parallel()
	def := filepath.Join(t.TempDir(), "default")
	got, err := FindDataFolder(def)
	if err != nil || got.Path != def || got.Chosen {
		t.Fatalf("without a bootstrap file: %+v, %v", got, err)
	}
	if err := got.Check(libFile); err != nil {
		t.Fatal(err)
	}
	if info, err := os.Stat(def); err != nil || !info.IsDir() {
		t.Errorf("the default folder was not made: %v", err)
	}

	away := filepath.Join(t.TempDir(), "unplugged")
	if err := SaveDataFolder(def, away); err != nil {
		t.Fatal(err)
	}
	got, err = FindDataFolder(def)
	if err != nil || got.Path != away || !got.Chosen {
		t.Fatalf("with a bootstrap file: %+v, %v", got, err)
	}
	if err := got.Check(libFile); !errors.Is(err, ErrDataUnreachable) {
		t.Errorf("a chosen folder that is not there: %v", err)
	}
	if _, err := os.Stat(away); !os.IsNotExist(err) {
		t.Errorf("a chosen folder was made: %v", err)
	}

	// There, but without a library: still not started empty.
	if err := os.MkdirAll(away, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := got.Check(libFile); !errors.Is(err, ErrDataUnreachable) {
		t.Errorf("a chosen folder without a library: %v", err)
	}
	touch(t, filepath.Join(away, libFile))
	if err := got.Check(libFile); err != nil {
		t.Errorf("a chosen folder with its library: %v", err)
	}

	// Naming the default folder again makes it the default.
	if err := SaveDataFolder(def, def); err != nil {
		t.Fatal(err)
	}
	if got, _ := FindDataFolder(def); got.Chosen {
		t.Errorf("the default folder counts as chosen: %+v", got)
	}
}

func TestABrokenBootstrapFileIsAnError(t *testing.T) {
	t.Parallel()
	def := t.TempDir()
	if err := os.WriteFile(filepath.Join(def, BootstrapName), []byte(`{"path":"relative"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := FindDataFolder(def); err == nil {
		t.Errorf("a relative path was taken")
	}
}

func touch(t *testing.T, path string) {
	t.Helper()
	if err := os.WriteFile(path, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
}

// startupFor is a start-up service over a missing folder; picked is what
// the folder dialog answers, restarted counts the starts.
func startupFor(t *testing.T, picked *string) (svc *StartupService, def, away string, restarted *int) {
	t.Helper()
	def, away = t.TempDir(), filepath.Join(t.TempDir(), "away")
	n := 0
	svc = NewStartupService(def, away, libFile, func(string) (string, error) { return *picked, nil }, func() { n++ }, func() {})
	return svc, def, away, &n
}

func TestStartupWaitsForTheFolderOrAsksBeforeANewLibrary(t *testing.T) {
	t.Parallel()
	picked := ""
	svc, def, away, restarted := startupFor(t, &picked)
	if p := svc.Problem(); p.Kind != api.StartupUnreachable || p.Path != away {
		t.Errorf("problem: %+v", p)
	}
	if svc.TryAgain() || *restarted != 0 {
		t.Errorf("tried again while the folder is still away")
	}
	if err := os.MkdirAll(away, 0o755); err != nil {
		t.Fatal(err)
	}
	touch(t, filepath.Join(away, libFile))
	if !svc.TryAgain() || *restarted != 1 {
		t.Errorf("the folder came back but the app did not start: %d", *restarted)
	}

	// A cancelled dialog does nothing; a folder without a library is only named.
	if got, err := svc.Choose("t"); err != nil || got.Path != "" || *restarted != 1 {
		t.Errorf("cancelled: %+v, %v", got, err)
	}
	empty := t.TempDir()
	picked = empty
	got, err := svc.Choose("t")
	if err != nil || got.Path != empty || got.HasLibrary || *restarted != 1 {
		t.Errorf("a folder without a library: %+v, %v", got, err)
	}
	if f, _ := FindDataFolder(def); f.Path != def {
		t.Errorf("the bootstrap file changed before the owner agreed: %+v", f)
	}
	if err := svc.StartNew(empty); err != nil || *restarted != 2 {
		t.Errorf("start new: %v, %d", err, *restarted)
	}
	if f, _ := FindDataFolder(def); f.Path != empty || !f.Chosen {
		t.Errorf("the new folder was not recorded: %+v", f)
	}

	// A folder with a library is used at once.
	picked = away
	if got, err := svc.Choose("t"); err != nil || !got.HasLibrary || *restarted != 3 {
		t.Errorf("a folder with a library: %+v, %v", got, err)
	}
	if err := svc.StartNew("relative"); reason(err) != api.ReasonPathNotFull {
		t.Errorf("a relative path: %v", err)
	}
}
