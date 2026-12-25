// Package filestest is the set of tests every contracts.Files must pass
// (ADR 0050 §12). The real implementation runs it in t.TempDir() and both
// fakes of platformtest run it too, the one on the disk and the one in
// memory, so a test written against a fake holds for the system.
package filestest

import (
	"context"
	"errors"
	"fmt"
	"io"
	"path/filepath"
	"slices"
	"testing"
	"time"

	c "reflib/internal/contracts"
	"reflib/internal/suite"
)

// Subject is one Files to test, with an empty folder it may change.
type Subject struct {
	Files c.Files
	Dir   string
	// Link makes a link at link to the folder target, as a symbolic link or
	// a junction; nil when the subject cannot, and the tests of links skip.
	Link func(t *testing.T, link, target string)
	// Bin says Trash and Restore may really be called: a test of the real
	// implementation leaves the system's recycle bin alone.
	Bin bool
}

// Run runs every test, each against a new subject from open.
func Run(t *testing.T, open func(t *testing.T) Subject) {
	tests := map[string]func(*testing.T, Subject){
		"MakeDirListAndStat":                   testMakeDirListAndStat,
		"MakeDirRefusesATakenName":             testMakeDirRefusesATakenName,
		"ListStopsWhenCancelled":               testListStopsWhenCancelled,
		"CreateNewWritesAndOpenReads":          testCreateNewWritesAndOpenReads,
		"CreateNewRefusesATakenName":           testCreateNewRefusesATakenName,
		"CreateNewNeverEmptiesAPartsName":      testCreateNewNeverEmptiesAPartsName,
		"CommitRefusesANameTakenMeanwhile":     testCommitRefusesANameTakenMeanwhile,
		"AbandonDropsOnlyThePart":              testAbandonDropsOnlyThePart,
		"ReplaceOwnWritesOverTheFileAsWritten": testReplaceOwnWritesOverTheFileAsWritten,
		"ReplaceOwnRefusesAFileChangedSince":   testReplaceOwnRefusesAFileChangedSince,
		"ReplaceOwnMakesNoFile":                testReplaceOwnMakesNoFile,
		"RenameNeverReplaces":                  testRenameNeverReplaces,
		"RenameChangesCase":                    testRenameChangesCase,
		"RenameMovesAFolderWithItsFiles":       testRenameMovesAFolderWithItsFiles,
		"CopyNeverReplaces":                    testCopyNeverReplaces,
		"CopyStoppedLeavesNothing":             testCopyStoppedLeavesNothing,
		"MoveNeverReplaces":                    testMoveNeverReplaces,
		"MoveStoppedMovesNothing":              testMoveStoppedMovesNothing,
		"RemoveEmptyDirRefusesAFullFolder":     testRemoveEmptyDirRefusesAFullFolder,
		"WalkVisitsEverythingBelow":            testWalkVisitsEverythingBelow,
		"WalkSkipsAFolder":                     testWalkSkipsAFolder,
		"WalkSeesLinksWithoutFollowing":        testWalkSeesLinksWithoutFollowing,
		"TrashRefusesAFolderAndMovesNone":      testTrashRefusesAFolderAndMovesNone,
		"TrashAndRestore":                      testTrashAndRestore,
		"TrashRefusesALink":                    testTrashRefusesALink,
		"OpenWithSystemNeedsTheFile":           testOpenWithSystemNeedsTheFile,
	}
	suite.Run(t, open, tests)
}

// ctx names an actor: the fakes refuse a call without one (ADR 0050 §12).
var ctx = c.WithActor(context.Background(), c.Actor{By: "test", Action: "a1-1"})

// put writes a new file through CreateNew.
func put(t *testing.T, s Subject, path, text string) {
	t.Helper()
	n, err := s.Files.CreateNew(ctx, path)
	if err != nil {
		t.Fatalf("create %s: %v", path, err)
	}
	if _, err := io.WriteString(n, text); err != nil {
		n.Abandon()
		t.Fatalf("write %s: %v", path, err)
	}
	if err := n.Commit(); err != nil {
		t.Fatalf("commit %s: %v", path, err)
	}
}

// read is a file's text.
func read(t *testing.T, s Subject, path string) string {
	t.Helper()
	f, err := s.Files.Open(ctx, path)
	if err != nil {
		t.Fatalf("open %s: %v", path, err)
	}
	defer f.Close()
	b, err := io.ReadAll(f)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	return string(b)
}

// names lists a folder's entries by name, sorted.
func names(t *testing.T, s Subject, dir string) []string {
	t.Helper()
	entries, err := s.Files.List(ctx, dir)
	if err != nil {
		t.Fatalf("list %s: %v", dir, err)
	}
	var out []string
	for _, e := range entries {
		out = append(out, e.Name)
	}
	slices.Sort(out)
	return out
}

func mkdir(t *testing.T, s Subject, path string) {
	t.Helper()
	if err := s.Files.MakeDir(ctx, path); err != nil {
		t.Fatalf("mkdir %s: %v", path, err)
	}
}

func want(t *testing.T, what string, got, wanted []string) {
	t.Helper()
	if !slices.Equal(got, wanted) {
		t.Errorf("%s: got %q, want %q", what, got, wanted)
	}
}

func wantErr(t *testing.T, what string, err, target error) {
	t.Helper()
	if !errors.Is(err, target) {
		t.Errorf("%s: got %v, want %v", what, err, target)
	}
}

func testMakeDirListAndStat(t *testing.T, s Subject) {
	sub := filepath.Join(s.Dir, "sub")
	mkdir(t, s, sub)
	put(t, s, filepath.Join(s.Dir, "a.txt"), "hello")
	entries, err := s.Files.List(ctx, s.Dir)
	if err != nil || len(entries) != 2 {
		t.Fatalf("list: %v %v", entries, err)
	}
	for _, e := range entries {
		checkListed(t, e, sub)
	}
	e, err := s.Files.Stat(ctx, filepath.Join(s.Dir, "a.txt"))
	if err != nil || e.Size != 5 || e.Name != "a.txt" {
		t.Errorf("stat: %+v %v", e, err)
	}
	if _, err := s.Files.Stat(ctx, filepath.Join(s.Dir, "gone")); err == nil {
		t.Errorf("stat of nothing: no error")
	}
}

func testListStopsWhenCancelled(t *testing.T, s Subject) {
	// A stop between two chunks of a long listing is anyos's test
	// (TestListStopsBetweenChunksWhenCancelled), on the disk without the
	// hundreds of committed files it would take here.
	for i := range 3 {
		put(t, s, filepath.Join(s.Dir, fmt.Sprintf("f%03d.txt", i)), "x")
	}
	if got := names(t, s, s.Dir); len(got) != 3 {
		t.Fatalf("list: %d entries, want 3", len(got))
	}
	stopped, cancel := context.WithCancel(ctx)
	cancel()
	entries, err := s.Files.List(stopped, s.Dir)
	wantErr(t, "list after a quit", err, context.Canceled)
	if entries != nil {
		t.Errorf("list after a quit: %d entries, want none", len(entries))
	}
}

// checkListed checks an entry of testMakeDirListAndStat's listing.
func checkListed(t *testing.T, e c.Entry, sub string) {
	t.Helper()
	switch e.Name {
	case "sub":
		if !e.Dir || e.Link || e.Path != sub {
			t.Errorf("the folder: %+v", e)
		}
	case "a.txt":
		if e.Dir || e.Size != 5 || e.Changed.IsZero() || e.Created.IsZero() {
			t.Errorf("the file: %+v", e)
		}
	default:
		t.Errorf("listed %+v", e)
	}
}

func testMakeDirRefusesATakenName(t *testing.T, s Subject) {
	mkdir(t, s, filepath.Join(s.Dir, "sub"))
	put(t, s, filepath.Join(s.Dir, "a.txt"), "a")
	wantErr(t, "a folder's name", s.Files.MakeDir(ctx, filepath.Join(s.Dir, "sub")), c.ErrNameTaken)
	wantErr(t, "a file's name", s.Files.MakeDir(ctx, filepath.Join(s.Dir, "a.txt")), c.ErrNameTaken)
	if err := s.Files.MakeDir(ctx, filepath.Join(s.Dir, "no", "such")); err == nil {
		t.Errorf("a folder without its parent was made")
	}
}

func testCreateNewWritesAndOpenReads(t *testing.T, s Subject) {
	path := filepath.Join(s.Dir, "out.jsonl")
	put(t, s, path, "line one\n")
	if got := read(t, s, path); got != "line one\n" {
		t.Errorf("read back %q", got)
	}
	f, err := s.Files.Open(ctx, path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if info, err := f.Stat(); err != nil || info.Size() != 9 {
		t.Errorf("stat of the open file: %v %v", info, err)
	}
	want(t, "the folder after a commit", names(t, s, s.Dir), []string{"out.jsonl"})
}

func testCreateNewRefusesATakenName(t *testing.T, s Subject) {
	path := filepath.Join(s.Dir, "a.txt")
	put(t, s, path, "keep")
	if _, err := s.Files.CreateNew(ctx, path); !errors.Is(err, c.ErrNameTaken) {
		t.Errorf("create over a file: %v", err)
	}
	if got := read(t, s, path); got != "keep" {
		t.Errorf("the file was changed: %q", got)
	}
}

func testCreateNewNeverEmptiesAPartsName(t *testing.T, s Subject) {
	owners := filepath.Join(s.Dir, "out.jsonl.part")
	put(t, s, owners, "the owner's")
	put(t, s, filepath.Join(s.Dir, "out.jsonl"), "export")
	if got := read(t, s, owners); got != "the owner's" {
		t.Errorf("the file with the part's name was changed: %q", got)
	}
}

func testCommitRefusesANameTakenMeanwhile(t *testing.T, s Subject) {
	path := filepath.Join(s.Dir, "a.txt")
	n, err := s.Files.CreateNew(ctx, path)
	if err != nil {
		t.Fatal(err)
	}
	_, _ = io.WriteString(n, "late")
	put(t, s, path, "first")
	wantErr(t, "commit onto a taken name", n.Commit(), c.ErrNameTaken)
	if got := read(t, s, path); got != "first" {
		t.Errorf("the file that took the name was replaced: %q", got)
	}
	want(t, "the folder after a refused commit", names(t, s, s.Dir), []string{"a.txt"})
}

func testAbandonDropsOnlyThePart(t *testing.T, s Subject) {
	put(t, s, filepath.Join(s.Dir, "keep.txt"), "keep")
	n, err := s.Files.CreateNew(ctx, filepath.Join(s.Dir, "a.txt"))
	if err != nil {
		t.Fatal(err)
	}
	_, _ = io.WriteString(n, "dropped")
	n.Abandon()
	n.Abandon() // a second time does nothing
	want(t, "the folder after abandon", names(t, s, s.Dir), []string{"keep.txt"})
	if err := n.Commit(); err == nil {
		t.Errorf("commit after abandon: no error")
	}
}

func testRenameNeverReplaces(t *testing.T, s Subject) {
	a, b := filepath.Join(s.Dir, "a.txt"), filepath.Join(s.Dir, "b.txt")
	put(t, s, a, "a")
	put(t, s, b, "b")
	wantErr(t, "rename onto a file", s.Files.Rename(ctx, a, b), c.ErrNameTaken)
	if read(t, s, a) != "a" || read(t, s, b) != "b" {
		t.Errorf("a refused rename changed the files")
	}
	cc := filepath.Join(s.Dir, "c.txt")
	if err := s.Files.Rename(ctx, a, cc); err != nil || read(t, s, cc) != "a" {
		t.Errorf("rename to a free name: %v", err)
	}
}

func testRenameChangesCase(t *testing.T, s Subject) {
	put(t, s, filepath.Join(s.Dir, "pose.png"), "x")
	if err := s.Files.Rename(ctx, filepath.Join(s.Dir, "pose.png"), filepath.Join(s.Dir, "Pose.png")); err != nil {
		t.Fatalf("a change of case: %v", err)
	}
	want(t, "after a change of case", names(t, s, s.Dir), []string{"Pose.png"})
}

func testRenameMovesAFolderWithItsFiles(t *testing.T, s Subject) {
	from, to := filepath.Join(s.Dir, "from"), filepath.Join(s.Dir, "to")
	mkdir(t, s, from)
	put(t, s, filepath.Join(from, "a.txt"), "a")
	if err := s.Files.Rename(ctx, from, to); err != nil {
		t.Fatal(err)
	}
	if got := read(t, s, filepath.Join(to, "a.txt")); got != "a" {
		t.Errorf("the file in the moved folder: %q", got)
	}
	want(t, "the folder after", names(t, s, s.Dir), []string{"to"})
}

func testCopyNeverReplaces(t *testing.T, s Subject) {
	a, b := filepath.Join(s.Dir, "a.txt"), filepath.Join(s.Dir, "b.txt")
	put(t, s, a, "a")
	put(t, s, b, "b")
	wantErr(t, "copy onto a file", s.Files.CopyFile(ctx, a, b, nil), c.ErrNameTaken)
	if read(t, s, b) != "b" {
		t.Errorf("a refused copy changed the file")
	}
	cc := filepath.Join(s.Dir, "c.txt")
	var seen int64
	if err := s.Files.CopyFile(ctx, a, cc, func(done int64) bool { seen = done; return true }); err != nil {
		t.Fatal(err)
	}
	if read(t, s, cc) != "a" || read(t, s, a) != "a" || seen != 1 {
		t.Errorf("the copy: %q, source %q, progress %d", read(t, s, cc), read(t, s, a), seen)
	}
	src, _ := s.Files.Stat(ctx, a)
	dst, _ := s.Files.Stat(ctx, cc)
	if !src.Changed.Truncate(time.Second).Equal(dst.Changed.Truncate(time.Second)) {
		t.Errorf("the copy's changed time %v, the source's %v", dst.Changed, src.Changed)
	}
}

func testCopyStoppedLeavesNothing(t *testing.T, s Subject) {
	a := filepath.Join(s.Dir, "a.txt")
	put(t, s, a, "a")
	err := s.Files.CopyFile(ctx, a, filepath.Join(s.Dir, "b.txt"), func(int64) bool { return false })
	wantErr(t, "a stopped copy", err, c.ErrCancelled)
	want(t, "the folder after a stopped copy", names(t, s, s.Dir), []string{"a.txt"})
}

func testMoveNeverReplaces(t *testing.T, s Subject) {
	a, b := filepath.Join(s.Dir, "a.txt"), filepath.Join(s.Dir, "b.txt")
	put(t, s, a, "a")
	put(t, s, b, "b")
	wantErr(t, "move onto a file", s.Files.MoveFile(ctx, a, b, nil), c.ErrNameTaken)
	if read(t, s, a) != "a" || read(t, s, b) != "b" {
		t.Errorf("a refused move changed the files")
	}
	sub := filepath.Join(s.Dir, "sub")
	mkdir(t, s, sub)
	if err := s.Files.MoveFile(ctx, a, filepath.Join(sub, "a.txt"), nil); err != nil {
		t.Fatal(err)
	}
	want(t, "the folder after a move", names(t, s, s.Dir), []string{"b.txt", "sub"})
	want(t, "where it went", names(t, s, sub), []string{"a.txt"})
}

// A move on one drive may be a rename that asks nothing; one that asks
// whether to go on and is told no moves nothing.
func testMoveStoppedMovesNothing(t *testing.T, s Subject) {
	a, b := filepath.Join(s.Dir, "a.txt"), filepath.Join(s.Dir, "b.txt")
	put(t, s, a, "a")
	asked := false
	err := s.Files.MoveFile(ctx, a, b, func(int64) bool { asked = true; return false })
	if !asked {
		if err != nil || read(t, s, b) != "a" {
			t.Errorf("a move that asked nothing: %v", err)
		}
		return
	}
	wantErr(t, "a stopped move", err, c.ErrCancelled)
	want(t, "the folder after a stopped move", names(t, s, s.Dir), []string{"a.txt"})
}

func testRemoveEmptyDirRefusesAFullFolder(t *testing.T, s Subject) {
	full, empty := filepath.Join(s.Dir, "full"), filepath.Join(s.Dir, "empty")
	mkdir(t, s, full)
	mkdir(t, s, empty)
	put(t, s, filepath.Join(full, "a.txt"), "a")
	wantErr(t, "a full folder", s.Files.RemoveEmptyDir(ctx, full), c.ErrNotEmpty)
	if got := read(t, s, filepath.Join(full, "a.txt")); got != "a" {
		t.Errorf("the file in the full folder: %q", got)
	}
	if err := s.Files.RemoveEmptyDir(ctx, empty); err != nil {
		t.Errorf("an empty folder: %v", err)
	}
	want(t, "the folder after", names(t, s, s.Dir), []string{"full"})
}

// tree makes a/x.txt, a/b/y.txt and z.txt.
func tree(t *testing.T, s Subject) {
	mkdir(t, s, filepath.Join(s.Dir, "a"))
	mkdir(t, s, filepath.Join(s.Dir, "a", "b"))
	put(t, s, filepath.Join(s.Dir, "a", "x.txt"), "x")
	put(t, s, filepath.Join(s.Dir, "a", "b", "y.txt"), "y")
	put(t, s, filepath.Join(s.Dir, "z.txt"), "z")
}

// walked is every path a walk of the subject's folder visits, relative and
// sorted.
func walked(t *testing.T, s Subject, skip string) []string {
	t.Helper()
	var out []string
	err := s.Files.Walk(ctx, s.Dir, func(e c.Entry) error {
		rel, err := filepath.Rel(s.Dir, e.Path)
		if err != nil {
			return err
		}
		out = append(out, filepath.ToSlash(rel))
		if e.Dir && e.Name == skip {
			return filepath.SkipDir
		}
		return nil
	})
	if err != nil {
		t.Fatalf("walk: %v", err)
	}
	slices.Sort(out)
	return out
}

func testWalkVisitsEverythingBelow(t *testing.T, s Subject) {
	tree(t, s)
	want(t, "the walk", walked(t, s, ""), []string{"a", "a/b", "a/b/y.txt", "a/x.txt", "z.txt"})
}

func testWalkSkipsAFolder(t *testing.T, s Subject) {
	tree(t, s)
	want(t, "the walk", walked(t, s, "b"), []string{"a", "a/b", "a/x.txt", "z.txt"})
}

func testWalkSeesLinksWithoutFollowing(t *testing.T, s Subject) {
	if s.Link == nil {
		t.Skip("this subject makes no links")
	}
	tree(t, s)
	s.Link(t, filepath.Join(s.Dir, "link"), filepath.Join(s.Dir, "a"))
	want(t, "the walk", walked(t, s, ""), []string{"a", "a/b", "a/b/y.txt", "a/x.txt", "link", "z.txt"})
	e, err := s.Files.Stat(ctx, filepath.Join(s.Dir, "link"))
	if err != nil || !e.Link || e.Dir {
		t.Errorf("stat of the link: %+v %v", e, err)
	}
}

func testTrashRefusesAFolderAndMovesNone(t *testing.T, s Subject) {
	a, sub := filepath.Join(s.Dir, "a.txt"), filepath.Join(s.Dir, "sub")
	put(t, s, a, "a")
	mkdir(t, s, sub)
	wantErr(t, "a folder among the paths", s.Files.Trash(ctx, []string{a, sub}), c.ErrNotAFile)
	if err := s.Files.Trash(ctx, []string{a, filepath.Join(s.Dir, "gone.txt")}); err == nil {
		t.Errorf("a path that is not there was accepted")
	}
	want(t, "the folder after refused calls", names(t, s, s.Dir), []string{"a.txt", "sub"})
}

func testTrashRefusesALink(t *testing.T, s Subject) {
	if s.Link == nil {
		t.Skip("this subject makes no links")
	}
	link := filepath.Join(s.Dir, "link")
	mkdir(t, s, filepath.Join(s.Dir, "sub"))
	s.Link(t, link, filepath.Join(s.Dir, "sub"))
	wantErr(t, "a link", s.Files.Trash(ctx, []string{link}), c.ErrNotAFile)
	want(t, "the folder after a refused call", names(t, s, s.Dir), []string{"link", "sub"})
}

func testTrashAndRestore(t *testing.T, s Subject) {
	if !s.Bin {
		t.Skip("this subject leaves the recycle bin alone")
	}
	a := filepath.Join(s.Dir, "a.txt")
	put(t, s, a, "a")
	start := time.Now().Add(-time.Second)
	if err := s.Files.Trash(ctx, []string{a}); err != nil {
		t.Fatal(err)
	}
	want(t, "after the trash", names(t, s, s.Dir), nil)
	put(t, s, a, "new")
	wantErr(t, "restore onto a taken name", s.Files.Restore(ctx, a, start), c.ErrNameTaken)
	if err := s.Files.Rename(ctx, a, filepath.Join(s.Dir, "new.txt")); err != nil {
		t.Fatal(err)
	}
	wantErr(t, "restore of something newer", s.Files.Restore(ctx, a, time.Now().Add(time.Hour)), c.ErrNotInBin)
	if err := s.Files.Restore(ctx, a, start); err != nil || read(t, s, a) != "a" {
		t.Errorf("restore: %v", err)
	}
	b := filepath.Join(s.Dir, "b.txt")
	put(t, s, b, "b")
	if err := s.Files.Trash(ctx, []string{a, b}); err != nil {
		t.Fatal(err)
	}
	errs := s.Files.RestoreAll(ctx, []c.Binned{{Path: a, After: start}, {Path: filepath.Join(s.Dir, "never.txt"), After: start}, {Path: b, After: start}})
	if len(errs) != 3 || errs[0] != nil || errs[2] != nil || read(t, s, a) != "a" || read(t, s, b) != "b" {
		t.Fatalf("restore of many: %v", errs)
	}
	wantErr(t, "restore of many, one never there", errs[1], c.ErrNotInBin)
}

func testOpenWithSystemNeedsTheFile(t *testing.T, s Subject) {
	if err := s.Files.OpenWithSystem(ctx, filepath.Join(s.Dir, "gone.txt")); err == nil {
		t.Errorf("a file that is not there was opened")
	}
}
