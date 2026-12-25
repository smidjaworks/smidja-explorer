package linux

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"reflib/internal/contracts"
)

// fakeVols puts home on device 1 and vol on device 2, mounted at vol;
// anything else is device 3, on no mount the trash may use.
type fakeVols struct{ home, vol string }

func (f fakeVols) device(p string) (uint64, error) {
	switch {
	case under(f.home, p):
		return 1, nil
	case under(f.vol, p):
		return 2, nil
	}
	return 3, nil
}

func (f fakeVols) top(p string) (string, error) {
	if under(f.vol, p) {
		return f.vol, nil
	}
	return "", errors.New("no mount")
}

func under(root, p string) bool { return p == root || strings.HasPrefix(p, root+"/") }

// rig is a bin over a home and a volume in the test's own folder, with a
// clock that moves a second each time it is read.
type rig struct {
	bin
	home, vol, binDir string
}

func newRig(t *testing.T) *rig {
	t.Helper()
	base, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	r := &rig{home: filepath.Join(base, "home"), vol: filepath.Join(base, "vol")}
	r.binDir = filepath.Join(r.home, ".local", "share", "Trash")
	mkdirs(t, r.home, r.vol)
	clock := time.Now().Truncate(time.Second)
	r.bin = bin{
		home: func() (string, error) { return r.binDir, nil }, uid: os.Getuid(),
		vols: fakeVols{r.home, r.vol}, move: renameNoReplace,
		now: func() time.Time { clock = clock.Add(time.Second); return clock },
	}
	return r
}

func mkdirs(t *testing.T, dirs ...string) {
	t.Helper()
	for _, d := range dirs {
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
	}
}

// file writes text at path, making its folders.
func file(t *testing.T, path, text string) string {
	t.Helper()
	mkdirs(t, filepath.Dir(path))
	if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

func text(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func listed(t *testing.T, dir string) []string {
	t.Helper()
	list, err := os.ReadDir(dir)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		t.Fatal(err)
	}
	var out []string
	for _, e := range list {
		out = append(out, e.Name())
	}
	return out
}

func gone(t *testing.T, path string) {
	t.Helper()
	if _, err := os.Lstat(path); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("%s is still there: %v", path, err)
	}
}

var ctx = context.Background()

// A file on the home's device goes to the home trash, made when missing,
// its Path absolute and percent-encoded.
func TestHomeTrash(t *testing.T) {
	r := newRig(t)
	a := file(t, filepath.Join(r.home, "pics", "a b%é.txt"), "a")
	if err := r.trash(ctx, []string{a}); err != nil {
		t.Fatal(err)
	}
	gone(t, a)
	if got := text(t, filepath.Join(r.binDir, "files", "a b%é.txt")); got != "a" {
		t.Errorf("the file in the trash holds %q", got)
	}
	info := text(t, filepath.Join(r.binDir, "info", "a b%é.txt.trashinfo"))
	if !strings.Contains(info, "\nPath="+filepath.Join(r.home, "pics")+"/a%20b%25%C3%A9.txt\n") {
		t.Errorf("trashinfo:\n%s", info)
	}
	if st, err := os.Lstat(r.binDir); err != nil || st.Mode().Perm() != 0o700 {
		t.Errorf("the home trash: %v %v", st.Mode(), err)
	}
}

// A file on another mount goes to that mount's $topdir/.Trash-$uid, its
// Path relative to the topdir.
func TestTopdirTrashOfTheUser(t *testing.T) {
	r := newRig(t)
	x := file(t, filepath.Join(r.vol, "sub", "x.jpg"), "x")
	if err := r.trash(ctx, []string{x}); err != nil {
		t.Fatal(err)
	}
	root := filepath.Join(r.vol, ".Trash-"+strconv.Itoa(r.uid))
	if got := text(t, filepath.Join(root, "files", "x.jpg")); got != "x" {
		t.Errorf("the file in the trash holds %q", got)
	}
	if info := text(t, filepath.Join(root, "info", "x.jpg.trashinfo")); !strings.Contains(info, "\nPath=sub/x.jpg\n") {
		t.Errorf("trashinfo:\n%s", info)
	}
	if listed(t, r.binDir) != nil {
		t.Errorf("the home trash was made for a file on another device")
	}
}

// The administrator's $topdir/.Trash is used, as .Trash/$uid, only when it
// is a folder, no link, with the sticky bit; else .Trash-$uid.
func TestSharedTopdirTrash(t *testing.T) {
	uid := strconv.Itoa(os.Getuid())
	for name, c := range map[string]struct {
		make func(t *testing.T, shared string)
		want string
	}{
		"sticky":     {func(t *testing.T, s string) { sharedDir(t, s, 0o777|os.ModeSticky) }, ".Trash/" + uid},
		"not sticky": {func(t *testing.T, s string) { sharedDir(t, s, 0o777) }, ".Trash-" + uid},
		"a link": {func(t *testing.T, s string) {
			target := s + "-real"
			sharedDir(t, target, 0o777|os.ModeSticky)
			if err := os.Symlink(target, s); err != nil {
				t.Fatal(err)
			}
		}, ".Trash-" + uid},
	} {
		t.Run(name, func(t *testing.T) {
			r := newRig(t)
			c.make(t, filepath.Join(r.vol, ".Trash"))
			x := file(t, filepath.Join(r.vol, "x.jpg"), "x")
			if err := r.trash(ctx, []string{x}); err != nil {
				t.Fatal(err)
			}
			if got := text(t, filepath.Join(r.vol, c.want, "files", "x.jpg")); got != "x" {
				t.Errorf("not in %s", c.want)
			}
		})
	}
}

func sharedDir(t *testing.T, dir string, mode os.FileMode) {
	t.Helper()
	mkdirs(t, dir)
	if err := os.Chmod(dir, mode); err != nil {
		t.Fatal(err)
	}
}

// With no trash to be used on a file's device, nothing moves, not even the
// files that had one: never a copy to another device, never a deletion.
func TestNoUsableTrashMovesNothing(t *testing.T) {
	r := newRig(t)
	a := file(t, filepath.Join(r.home, "a.txt"), "a")
	x := file(t, filepath.Join(r.vol, "x.jpg"), "x")
	file(t, filepath.Join(r.vol, ".Trash-"+strconv.Itoa(r.uid)), "not a folder")
	if err := r.trash(ctx, []string{a, x}); !errors.Is(err, contracts.ErrNoRecycleBin) {
		t.Fatalf("trash = %v, want ErrNoRecycleBin", err)
	}
	if text(t, a) != "a" || text(t, x) != "x" {
		t.Errorf("a file moved")
	}
	elsewhere := file(t, filepath.Join(filepath.Dir(r.home), "elsewhere", "e.txt"), "e")
	if err := r.trash(ctx, []string{elsewhere}); !errors.Is(err, contracts.ErrNoRecycleBin) {
		t.Fatalf("trash on a device with no mount = %v", err)
	}
	if text(t, elsewhere) != "e" {
		t.Errorf("the file moved")
	}
}

// Two files of one name get two names in the trash, and each is restored
// to where it was.
func TestNameClashAndRestore(t *testing.T) {
	r := newRig(t)
	a := file(t, filepath.Join(r.home, "a", "x.txt"), "a")
	b := file(t, filepath.Join(r.home, "b", "x.txt"), "b")
	if err := r.trash(ctx, []string{a, b}); err != nil {
		t.Fatal(err)
	}
	if got := listed(t, filepath.Join(r.binDir, "files")); !slices.Equal(got, []string{"x.2.txt", "x.txt"}) {
		t.Errorf("the trash holds %v", got)
	}
	for path, want := range map[string]string{a: "a", b: "b"} {
		if err := r.restore(ctx, path, time.Time{}); err != nil || text(t, path) != want {
			t.Errorf("restore %s: %v", path, err)
		}
	}
	if got := listed(t, filepath.Join(r.binDir, "info")); got != nil {
		t.Errorf("the info folder still holds %v", got)
	}
}

// A name taken in files without its .trashinfo is passed over, and its
// .trashinfo is not left behind.
func TestTakenFileNameIsPassedOver(t *testing.T) {
	r := newRig(t)
	a := file(t, filepath.Join(r.home, "a.txt"), "a")
	file(t, filepath.Join(r.binDir, "files", "a.txt"), "left")
	if err := r.trash(ctx, []string{a}); err != nil {
		t.Fatal(err)
	}
	if got := listed(t, filepath.Join(r.binDir, "info")); !slices.Equal(got, []string{"a.2.txt.trashinfo"}) {
		t.Errorf("info holds %v", got)
	}
	if text(t, filepath.Join(r.binDir, "files", "a.txt")) != "left" {
		t.Errorf("the file left in the trash was replaced")
	}
}

// When the move fails, the file stays and its .trashinfo is dropped.
func TestFailedMoveLeavesNoTrashInfo(t *testing.T) {
	r := newRig(t)
	r.move = func(string, string) error { return errors.New("refused") }
	a := file(t, filepath.Join(r.home, "a.txt"), "a")
	if err := r.trash(ctx, []string{a}); !errors.Is(err, contracts.ErrNotRecycled) {
		t.Fatalf("trash = %v, want ErrNotRecycled", err)
	}
	if text(t, a) != "a" {
		t.Errorf("the file moved")
	}
	if got := listed(t, filepath.Join(r.binDir, "info")); got != nil {
		t.Errorf("info holds %v", got)
	}
}

// Restore takes the newest entry left at after or later, from a topdir
// trash by its relative Path, makes the folder that is gone, and refuses a
// taken name.
func TestRestoreNewest(t *testing.T) {
	r := newRig(t)
	x := filepath.Join(r.vol, "sub", "x.jpg")
	for _, v := range []string{"old", "new"} {
		file(t, x, v)
		if err := r.trash(ctx, []string{x}); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Remove(filepath.Dir(x)); err != nil {
		t.Fatal(err)
	}
	if err := r.restore(ctx, x, time.Now().Add(time.Hour)); !errors.Is(err, contracts.ErrNotInBin) {
		t.Errorf("restore of something newer = %v", err)
	}
	if err := r.restore(ctx, x, time.Time{}); err != nil || text(t, x) != "new" {
		t.Fatalf("restore: %v", err)
	}
	if err := r.restore(ctx, x, time.Time{}); !errors.Is(err, contracts.ErrNameTaken) {
		t.Errorf("restore onto a taken name = %v", err)
	}
	if err := os.Rename(x, x+".kept"); err != nil {
		t.Fatal(err)
	}
	if err := r.restore(ctx, x, time.Time{}); err != nil || text(t, x) != "old" {
		t.Errorf("restore of the older: %v", err)
	}
	if err := r.restore(ctx, x, time.Time{}); !errors.Is(err, contracts.ErrNotInBin) {
		t.Errorf("restore with the trash empty = %v", err)
	}
}

// A folder, a link and a path that is not there are refused before
// anything is made.
func TestOnlyFilesGo(t *testing.T) {
	r := newRig(t)
	dir := filepath.Join(r.home, "d")
	mkdirs(t, dir)
	link := filepath.Join(r.home, "l")
	if err := os.Symlink(dir, link); err != nil {
		t.Fatal(err)
	}
	for _, p := range []string{dir, link} {
		if err := r.trash(ctx, []string{p}); !errors.Is(err, contracts.ErrNotAFile) {
			t.Errorf("trash %s = %v", p, err)
		}
	}
	if err := r.trash(ctx, []string{filepath.Join(r.home, "none")}); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("trash of nothing = %v", err)
	}
	gone(t, r.binDir)
}

// A .Trash-$uid another user owns is not this user's trash: nothing moves.
// Only root can give a folder away, so the test runs only as root.
func TestTopdirTrashOfAnotherUser(t *testing.T) {
	if os.Getuid() != 0 {
		t.Skip("only root can give a folder to another user")
	}
	r := newRig(t)
	root := filepath.Join(r.vol, ".Trash-0")
	mkdirs(t, root)
	if err := os.Chown(root, 4321, 4321); err != nil {
		t.Fatal(err)
	}
	x := file(t, filepath.Join(r.vol, "x.jpg"), "x")
	if err := r.trash(ctx, []string{x}); !errors.Is(err, contracts.ErrNoRecycleBin) {
		t.Fatalf("trash = %v, want ErrNoRecycleBin", err)
	}
	if text(t, x) != "x" {
		t.Errorf("the file moved")
	}
}

// Many files are put back with each trash read once, each with its own
// answer.
func TestRestoreAllAnswersForEach(t *testing.T) {
	r := newRig(t)
	a := file(t, filepath.Join(r.home, "a.txt"), "a")
	x := file(t, filepath.Join(r.vol, "x.jpg"), "x")
	if err := r.trash(ctx, []string{a, x}); err != nil {
		t.Fatal(err)
	}
	errs := r.restoreAll(ctx, []contracts.Binned{{Path: a}, {Path: filepath.Join(r.home, "never.txt")}, {Path: x}, {Path: a}})
	if len(errs) != 4 || errs[0] != nil || !errors.Is(errs[1], contracts.ErrNotInBin) || errs[2] != nil || errs[3] == nil {
		t.Fatalf("the answers: %v", errs)
	}
	if text(t, a) != "a" || text(t, x) != "x" {
		t.Error("the files are not back")
	}
}
