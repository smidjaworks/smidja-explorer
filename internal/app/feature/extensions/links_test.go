package extensions

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"reflib/internal/extensions"
	"reflib/internal/extensions/runtime"
	"reflib/internal/platform/platformtest"
	"reflib/internal/testkit"
)

// linked is an extension's folder in memory beside a folder of its own to
// link to, with one file in each.
type linked struct {
	*platformtest.FakeFiles
	t         *testing.T
	dir, away string
}

func newLinked(t *testing.T) *linked {
	t.Helper()
	top := filepath.Join(t.TempDir(), "links") // only its name: nothing is written there
	l := &linked{FakeFiles: platformtest.NewFakeFiles(), t: t, dir: filepath.Join(top, "ext"), away: filepath.Join(top, "away")}
	l.AddRoot(l.dir)
	l.AddRoot(filepath.Join(l.away, "lib"))
	l.put(filepath.Join(l.dir, "main.js"), "main")
	l.put(filepath.Join(l.away, "lib", "a.js"), "one")
	return l
}

// put writes text at path, over what was there.
func (l *linked) put(path, text string) {
	l.t.Helper()
	if _, err := l.Stat(tctx, path); err == nil {
		must(l.t, l.Trash(tctx, []string{path}))
	}
	f, err := l.CreateNew(tctx, path)
	must(l.t, err)
	_, err = f.Write([]byte(text))
	must(l.t, err)
	must(l.t, f.Commit())
}

func (l *linked) sum() string {
	l.t.Helper()
	got, err := folderSum(tctx, l, l.dir)
	must(l.t, err)
	return got
}

// changes fails unless what do does gives the folder another sum.
func (l *linked) changes(what string, do func()) {
	l.t.Helper()
	before := l.sum()
	do()
	if l.sum() == before {
		l.t.Errorf("%s: the folder's sum is the same", what)
	}
}

// What a link leads to is in the sum as the folder's own files are: a file,
// a folder with those below it, and what a link there leads to in turn.
func TestAFoldersSumHoldsWhatItsLinksLeadTo(t *testing.T) {
	t.Parallel()
	l := newLinked(t)
	inAway := func(name string) string { return filepath.Join(l.away, name) }
	l.put(inAway("tool.js"), "one")
	l.changes("a link to a file added", func() { l.AddLink(filepath.Join(l.dir, "tool.js"), inAway("tool.js")) })
	l.changes("the linked file changed", func() { l.put(inAway("tool.js"), "two") })
	l.changes("a link to a folder added", func() { l.AddLink(filepath.Join(l.dir, "pkg"), filepath.Join("..", "away")) })
	l.changes("a file deep in the linked folder changed", func() { l.put(filepath.Join(l.away, "lib", "a.js"), "two") })
	l.changes("a file added there", func() { l.put(filepath.Join(l.away, "lib", "b.js"), "") })

	far := filepath.Join(filepath.Dir(l.away), "far")
	l.AddRoot(far)
	l.put(filepath.Join(far, "c.js"), "one")
	l.changes("a link in the linked folder", func() { l.AddLink(inAway("far"), far) })
	l.changes("a file behind the second link", func() { l.put(filepath.Join(far, "c.js"), "two") })
	if first, second := l.sum(), l.sum(); first != second {
		t.Error("two readings of the same folder differ")
	}
}

// Links in a circle end, and each is in the sum.
func TestAFoldersSumEndsWithLinksInACircle(t *testing.T) {
	t.Parallel()
	l := newLinked(t)
	l.changes("a link to the folder itself", func() { l.AddLink(filepath.Join(l.dir, "self"), l.dir) })
	l.changes("a link to the folder above", func() { l.AddLink(filepath.Join(l.dir, "up"), "..") })
	l.changes("a linked folder that links back", func() { l.AddLink(filepath.Join(l.away, "back"), l.dir) })
	l.changes("two links to each other", func() {
		l.AddLink(filepath.Join(l.dir, "x"), "y")
		l.AddLink(filepath.Join(l.dir, "y"), "x")
	})
	l.changes("a path that grows as it is followed", func() {
		l.AddLink(filepath.Join(l.dir, "grow"), filepath.Join("grow", "more"))
	})
}

// A link that leads nowhere is in the sum, with where it points; what
// appears there later changes it.
func TestAFoldersSumHoldsABrokenLink(t *testing.T) {
	t.Parallel()
	l := newLinked(t)
	link, gone := filepath.Join(l.dir, "gone.js"), filepath.Join(l.away, "gone.js")
	l.changes("a broken link added", func() { l.AddLink(link, gone) })
	l.changes("the broken link points elsewhere", func() { l.AddLink(link, gone+"x") })
	l.changes("its target cannot be read", func() { l.AddLink(link, "") })
	l.changes("it points where it did", func() { l.AddLink(link, gone) })
	l.changes("the file is there now", func() { l.put(gone, "here") })
}

// A file a command names is hashed by what it leads to when it is a link; a
// link to a folder is no file of it, as a folder is none.
func TestACommandsLinkedFileIsHashed(t *testing.T) {
	t.Parallel()
	top := t.TempDir()
	dir, file := filepath.Join(top, "ext"), filepath.Join(top, "a.js")
	must(t, os.MkdirAll(dir, 0o755))
	must(t, os.WriteFile(file, []byte("one"), 0o644))
	for name, target := range map[string]string{"tool.js": file, "pkg": top} {
		if err := os.Symlink(target, filepath.Join(dir, name)); err != nil {
			t.Skipf("symlink: %v", err)
		}
	}
	sumOf := func(arg string) string {
		got, err := programSum(tctx, platformtest.NewFake(), dir, &extensions.Run{Runtime: runtime.Command, Command: "node", Args: []string{arg}})
		must(t, err)
		return got
	}
	before := sumOf("tool.js")
	must(t, os.WriteFile(file, []byte("two"), 0o644))
	if after := sumOf("tool.js"); before == "" || after == before {
		t.Errorf("the linked file changed, the sum went from %q to %q", before, after)
	}
	if got := sumOf("pkg"); got != "" {
		t.Errorf("a linked folder was hashed as a file: %q", got)
	}
}

// A junction, as npm link makes one in node_modules, is a link too.
func TestAFoldersSumFollowsAJunction(t *testing.T) {
	t.Parallel()
	testkit.Windows(t)
	top := t.TempDir()
	dir, away := filepath.Join(top, "ext"), filepath.Join(top, "away")
	must(t, os.MkdirAll(dir, 0o755))
	must(t, os.MkdirAll(away, 0o755))
	file := filepath.Join(away, "a.js")
	must(t, os.WriteFile(file, []byte("one"), 0o644))
	if out, err := exec.Command("cmd", "/c", "mklink", "/J", filepath.Join(dir, "pkg"), away).CombinedOutput(); err != nil {
		t.Skipf("mklink /J: %v %s", err, out)
	}
	followsLink(t, dir, file)
}

// A symbolic link of the real disk, where the system lets a test make one.
func TestAFoldersSumFollowsASymbolicLink(t *testing.T) {
	t.Parallel()
	top := t.TempDir()
	dir, file := filepath.Join(top, "ext"), filepath.Join(top, "a.js")
	must(t, os.MkdirAll(dir, 0o755))
	must(t, os.WriteFile(file, []byte("one"), 0o644))
	if err := os.Symlink(filepath.Join("..", "a.js"), filepath.Join(dir, "a.js")); err != nil {
		t.Skipf("symlink: %v", err)
	}
	followsLink(t, dir, file)
}

// followsLink fails unless a change to file, which dir reaches by a link,
// changes dir's sum.
func followsLink(t *testing.T, dir, file string) {
	t.Helper()
	files := platformtest.NewFake()
	before, err := folderSum(tctx, files, dir)
	must(t, err)
	must(t, os.WriteFile(file, []byte("two"), 0o644))
	after, err := folderSum(tctx, files, dir)
	must(t, err)
	if before == after {
		t.Error("what the link leads to changed, the sum did not")
	}
}
