package previews

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"reflib/internal/testkit"

	c "reflib/internal/contracts"
)

var (
	pngBytes  = []byte("\x89PNG\r\n\x1a\n")
	jpegBytes = []byte{0xFF, 0xD8, 0xFF}
)

// open opens the store of dir.
func open(t *testing.T, dir string) *Store {
	t.Helper()
	s, err := Open(dir)
	testkit.Must(t, err)
	return s
}

// names are the files of an extension's folder.
func names(t *testing.T, s *Store, extension string) []string {
	t.Helper()
	files, err := os.ReadDir(s.dir(extension))
	if err != nil && !os.IsNotExist(err) {
		t.Fatal(err)
	}
	var out []string
	for _, f := range files {
		out = append(out, f.Name())
	}
	return out
}

func TestWhatIsKeptIsReadAgain(t *testing.T) {
	dir := t.TempDir()
	s := open(t, dir)
	old := time.Date(1965, 1, 2, 3, 4, 5, 6, time.UTC).UnixNano() // before 1970: a negative time
	for id, p := range map[c.FileID]Picture{
		1: {Size: 400, ModTime: 77, Version: 1, Width: 32, Height: 16},
		2: {Size: 0, ModTime: old, Version: 12},
	} {
		testkit.Must(t, s.Put("pixel-text", id, p, pngBytes))
	}
	testkit.Must(t, s.Put("pixel-text", 3, Picture{Size: 5, ModTime: 6, Version: 1, None: NoPreview}, nil))
	testkit.Must(t, s.Put("other", 1, Picture{Size: 5, ModTime: 6, Version: 1}, jpegBytes))

	again := open(t, dir)
	if got := again.Owners(); !slices.Equal(got, []string{"other", "pixel-text"}) {
		t.Errorf("owners %v", got)
	}
	if got := again.Files("pixel-text"); !slices.Equal(got, []c.FileID{1, 2, 3}) {
		t.Errorf("files %v", got)
	}
	for _, id := range []c.FileID{1, 2, 3} {
		was, _ := s.Of("pixel-text", id)
		if got, ok := again.Of("pixel-text", id); !ok || got != was {
			t.Errorf("file %d: %+v, want %+v", id, got, was)
		}
	}
	p, _ := again.Of("other", 1)
	if b, err := os.ReadFile(p.Path); err != nil || string(b) != string(jpegBytes) || filepath.Ext(p.Path) != endJPEG {
		t.Errorf("%s holds %q, %v", p.Path, b, err)
	}
}

func TestANewPictureTakesTheLastOnesPlace(t *testing.T) {
	s := open(t, t.TempDir())
	testkit.Must(t, s.Put("a", 1, Picture{Size: 1, ModTime: 1, Version: 1}, pngBytes))
	testkit.Must(t, s.Put("a", 1, Picture{Size: 1, ModTime: 1, Version: 2, None: Unreadable}, nil))
	if got := names(t, s, "a"); !slices.Equal(got, []string{"1_1_1_2_0x0.unreadable"}) {
		t.Errorf("kept %v", got)
	}
	if p, _ := s.Of("a", 1); p.None != Unreadable || p.Path != "" {
		t.Errorf("%+v", p)
	}
}

func TestOpenClearsWhatACrashLeft(t *testing.T) {
	dir := t.TempDir()
	s := open(t, dir)
	testkit.Must(t, os.MkdirAll(s.dir("a"), 0o755))
	for _, name := range []string{
		"1_1_5_1_0x0.png", "1_1_9_1_0x0.png", // two states of one file
		"2_1_1_1_0x0.png.new", "mine.png",
	} {
		testkit.Must(t, os.WriteFile(filepath.Join(s.dir("a"), name), pngBytes, 0o644))
	}
	s = open(t, dir)
	if got := names(t, s, "a"); !slices.Equal(got, []string{"1_1_9_1_0x0.png", "mine.png"}) {
		t.Errorf("left %v", got)
	}
	s.Drop("a")
	if got := names(t, s, "a"); !slices.Equal(got, []string{"mine.png"}) {
		t.Errorf("after the drop %v: a file that is not the app's stays", got)
	}
}

func TestForgetAndDrop(t *testing.T) {
	s := open(t, t.TempDir())
	for id := range c.FileID(3) {
		testkit.Must(t, s.Put("a", id+1, Picture{Version: 1}, pngBytes))
	}
	s.Forget("a", []c.FileID{2, 9})
	if got := s.Files("a"); !slices.Equal(got, []c.FileID{1, 3}) {
		t.Errorf("files %v", got)
	}
	s.Drop("a")
	if _, err := os.Stat(s.dir("a")); !os.IsNotExist(err) || len(s.Owners()) != 0 {
		t.Errorf("the folder is there: %v, owners %v", err, s.Owners())
	}
}

func TestWhatCannotBeKept(t *testing.T) {
	s := open(t, t.TempDir())
	for name, err := range map[string]error{
		"an ID that is none":       s.Put("../x", 1, Picture{}, pngBytes),
		"no file":                  s.Put("a", 0, Picture{}, pngBytes),
		"no picture and no reason": s.Put("a", 1, Picture{}, nil),
		"a picture and a reason":   s.Put("a", 1, Picture{None: NoPreview}, pngBytes),
	} {
		if err == nil {
			t.Errorf("%s: kept", name)
		}
	}
}

func TestANilStoreKeepsNone(t *testing.T) {
	var s *Store
	if _, ok := s.Of("a", 1); ok || s.Files("a") != nil || s.Owners() != nil {
		t.Error("a nil store has pictures")
	}
}

func TestForIsTheStateOfTheFile(t *testing.T) {
	at := time.Unix(5, 7)
	p := Picture{Size: 3, ModTime: at.UnixNano()}
	if !p.For(c.File{Size: 3, ModifiedAt: at}) || p.For(c.File{Size: 4, ModifiedAt: at}) || p.For(c.File{Size: 3, ModifiedAt: at.Add(1)}) {
		t.Error("the state is the size and the time")
	}
}
