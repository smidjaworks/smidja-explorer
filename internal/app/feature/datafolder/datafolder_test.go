package datafolder

import (
	"context"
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
	if err := got.Prepare(libFile); err != nil {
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
	if err := got.Prepare(libFile); !errors.Is(err, ErrDataUnreachable) {
		t.Errorf("a chosen folder that is not there: %v", err)
	}
	if _, err := os.Stat(away); !os.IsNotExist(err) {
		t.Errorf("a chosen folder was made: %v", err)
	}

	// There, but without a library: still not started empty.
	if err := os.MkdirAll(away, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := got.Prepare(libFile); !errors.Is(err, ErrDataUnreachable) {
		t.Errorf("a chosen folder without a library: %v", err)
	}
	touch(t, filepath.Join(away, libFile))
	if err := got.Prepare(libFile); err != nil {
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
	svc = NewStartupService(def, away, libFile, newLibraryAt, func(string) (string, error) { return *picked, nil }, func() { n++ }, func() {})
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
	f, err := FindDataFolder(def)
	if err != nil || f.Path != empty || !f.Chosen {
		t.Errorf("the new folder was not recorded: %+v, %v", f, err)
	}
	if err := f.Prepare(libFile); err != nil {
		t.Errorf("the next start does not open the new library: %v", err)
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

// A new library that cannot be made records nothing and leaves nothing in
// the folder; the owner can press again.
func TestANewLibraryThatCannotBeMadeStartsNothing(t *testing.T) {
	t.Parallel()
	def, empty, restarted := t.TempDir(), t.TempDir(), 0
	fails := true
	create := func(ctx context.Context, path string) error {
		if fails {
			touch(t, path)
			return errors.New("no space left on the disk")
		}
		return newLibraryAt(ctx, path)
	}
	svc := NewStartupService(def, filepath.Join(def, "away"), libFile, create, nil, func() { restarted++ }, func() {})
	if err := svc.StartNew(empty); reason(err) != api.ReasonNewLibraryFailed {
		t.Errorf("got %v", err)
	}
	if f, _ := FindDataFolder(def); f.Chosen || restarted != 0 || len(filesIn(t, empty)) != 0 {
		t.Errorf("recorded %+v, started %d times, left %v", f, restarted, filesIn(t, empty))
	}
	if err := svc.StartNew(filepath.Join(empty, "gone")); reason(err) != api.ReasonNewLibraryFailed {
		t.Errorf("a folder that is not there: %v", err)
	}
	fails = false
	if err := svc.StartNew(empty); err != nil || restarted != 1 {
		t.Errorf("again: %v, started %d times", err, restarted)
	}
	if err := svc.StartNew(empty); err == nil || restarted != 1 {
		t.Errorf("a second press started the app again: %v, %d", err, restarted)
	}
}
