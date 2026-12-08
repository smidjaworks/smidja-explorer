package instance

import (
	"errors"
	"io/fs"
	"path/filepath"
	"strconv"
	"testing"
)

// files is a read over a map, for the bootstrap file.
func files(m map[string]string) func(string) ([]byte, error) {
	return func(path string) ([]byte, error) {
		if text, ok := m[path]; ok {
			return []byte(text), nil
		}
		return nil, fs.ErrNotExist
	}
}

func system(dir string) func() (string, error) {
	return func() (string, error) { return dir, nil }
}

func TestWithoutABootstrapTheDefaultIsTheDataFolder(t *testing.T) {
	t.Setenv(DataEnv, "")
	def := filepath.Join(t.TempDir(), "reflib")
	f, err := FindFolders(system(def), files(nil))
	if err != nil || f.Data != def || f.Default != def || f.Bootstrap != (Bootstrap{}) {
		t.Errorf("got %+v, %v", f, err)
	}
}

func TestTheBootstrapNamesTheDataFolder(t *testing.T) {
	t.Setenv(DataEnv, "")
	def, chosen := filepath.Join(t.TempDir(), "reflib"), filepath.Join(t.TempDir(), "lib")
	text := `{"path":` + strconv.Quote(chosen+string(filepath.Separator)) + `,"moveTo":"relative","keptCopy":` + strconv.Quote(def) + `}`
	f, err := FindFolders(system(def), files(map[string]string{filepath.Join(def, BootstrapName): text}))
	if err != nil {
		t.Fatal(err)
	}
	if f.Data != chosen || f.Default != def || f.Bootstrap.MoveTo != "" || f.Bootstrap.KeptCopy != def {
		t.Errorf("got %+v", f)
	}
}

func TestTheEnvironmentNamesTheDefaultFolder(t *testing.T) {
	dir := t.TempDir()
	t.Setenv(DataEnv, dir)
	f, err := FindFolders(func() (string, error) { return "", errors.New("not asked") }, files(nil))
	if err != nil || f.Data != dir || f.Default != dir {
		t.Errorf("got %+v, %v", f, err)
	}
}

func TestABootstrapThatNamesNoFullPathIsAnError(t *testing.T) {
	t.Setenv(DataEnv, "")
	def := t.TempDir()
	for _, text := range []string{`{"path":"lib"}`, `not json`, `{}`} {
		_, err := FindFolders(system(def), files(map[string]string{filepath.Join(def, BootstrapName): text}))
		if !errors.Is(err, ErrBootstrap) {
			t.Errorf("%s: got %v", text, err)
		}
	}
	unreadable := func(string) ([]byte, error) { return nil, fs.ErrPermission }
	if _, err := FindFolders(system(def), unreadable); !errors.Is(err, ErrBootstrap) {
		t.Errorf("unreadable: got %v", err)
	}
}

func TestADrivesRootKeepsItsSeparator(t *testing.T) {
	root := filepath.VolumeName(t.TempDir())
	if root == "" {
		t.Skip("no volume names here")
	}
	sep := string(filepath.Separator)
	if got := CleanDir(root + sep + "a" + sep + ".."); got != root+sep {
		t.Errorf("CleanDir(%q) = %q", root, got)
	}
}
