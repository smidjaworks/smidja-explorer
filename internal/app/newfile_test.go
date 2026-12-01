package app

import (
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"reflib/internal/api"
	"reflib/internal/platform"

	c "reflib/internal/contracts"
)

// The export and "Save the list" write into a folder the owner chose
// through Files.CreateNew (ADR 0050 §6): a file there is never emptied or
// replaced, and a write that fails leaves nothing behind.

// failingFiles is FakeFiles whose new files fail on their first write.
type failingFiles struct{ *platform.FakeFiles }

func (f failingFiles) CreateNew(ctx context.Context, path string) (c.NewFile, error) {
	n, err := f.FakeFiles.CreateNew(ctx, path)
	if err != nil {
		return nil, err
	}
	return failingNewFile{n}, nil
}

type failingNewFile struct{ c.NewFile }

func (failingNewFile) Write([]byte) (int, error) { return 0, errors.New("disk gone") }

// putFile writes a file of the owner's into the fake.
func putFile(t *testing.T, files c.Files, path, body string) {
	t.Helper()
	n, err := files.CreateNew(context.Background(), path)
	must(t, err)
	_, err = io.WriteString(n, body)
	must(t, err)
	must(t, n.Commit())
}

// readFake is what the fake holds at path.
func readFake(t *testing.T, files c.Files, path string) string {
	t.Helper()
	f, err := files.Open(context.Background(), path)
	must(t, err)
	defer f.Close()
	body, err := io.ReadAll(f)
	must(t, err)
	return string(body)
}

// fakeNames lists the names in a folder of the fake.
func fakeNames(t *testing.T, files c.Files, dir string) []string {
	t.Helper()
	entries, err := files.List(context.Background(), dir)
	must(t, err)
	out := make([]string, 0, len(entries))
	for _, e := range entries {
		out = append(out, e.Name)
	}
	return out
}

// wantNameTaken fails unless err is the refusal of a taken name.
func wantNameTaken(t *testing.T, err error) {
	t.Helper()
	var e *api.APIError
	if !errors.As(err, &e) || e.Reason != api.ReasonNameTaken {
		t.Errorf("a taken name: %v", err)
	}
}

// exportedRig is a library with a few files and its export's folder in a
// FakeFiles.
func exportedRig(t *testing.T) (*exportRig, *platform.FakeFiles, string) {
	t.Helper()
	root := filepath.Join(t.TempDir(), "Refs")
	rels := writeFiles(t, root, 30)
	r := newExportRig(t, root)
	r.work(t, rels)
	files := platform.NewFakeFiles()
	out := filepath.Join(t.TempDir(), "out")
	files.AddRoot(out)
	r.core.Files = files
	return r, files, out
}

func TestTheExportIsWrittenThroughCreateNew(t *testing.T) {
	r, files, out := exportedRig(t)
	path := filepath.Join(out, "export.jsonl")
	must(t, r.core.runExport(context.Background(), exportJob{path: path}))
	body := readFake(t, files, path)
	if !strings.HasPrefix(body, `{"type":"header"`) && !strings.Contains(strings.SplitN(body, "\n", 2)[0], `"format"`) {
		t.Errorf("the export's first line: %.80q", body)
	}
	if got := fakeNames(t, files, out); len(got) != 1 || got[0] != "export.jsonl" {
		t.Errorf("the folder holds %v", got)
	}
	if x := r.core.exchangeNow(); x.Export == nil || x.Export.Bytes != int64(len(body)) {
		t.Errorf("the result: %+v, want %d bytes", x.Export, len(body))
	}
}

func TestTheExportRefusesAFileThere(t *testing.T) {
	r, files, out := exportedRig(t)
	path := filepath.Join(out, "export.jsonl")
	putFile(t, files, path, "mine")
	wantNameTaken(t, r.core.runExport(context.Background(), exportJob{path: path}))
	if body := readFake(t, files, path); body != "mine" {
		t.Errorf("the owner's file holds %q", body)
	}
	if got := fakeNames(t, files, out); len(got) != 1 {
		t.Errorf("the folder holds %v", got)
	}
}

func TestAFailedExportLeavesNothing(t *testing.T) {
	r, files, out := exportedRig(t)
	r.core.Files = failingFiles{files}
	if err := r.core.runExport(context.Background(), exportJob{path: filepath.Join(out, "export.jsonl")}); err == nil {
		t.Fatal("an export that could not be written ended well")
	}
	if got := fakeNames(t, files, out); len(got) != 0 {
		t.Errorf("left behind: %v", got)
	}
	if !madeAndAbandoned(files) {
		t.Errorf("calls: %+v", files.Calls())
	}
}

// madeAndAbandoned says the fake made a new file and dropped it.
func madeAndAbandoned(files *platform.FakeFiles) bool {
	var created, abandoned bool
	for _, call := range files.Calls() {
		created = created || call.Op == "create"
		abandoned = abandoned || call.Op == "abandon"
	}
	return created && abandoned
}

// unmatchedRig is a library that imported an export with one file it did
// not find, and a FakeFiles for the list.
func unmatchedRig(t *testing.T) (*exportRig, *platform.FakeFiles, string) {
	t.Helper()
	base := t.TempDir()
	rootA, rootB := filepath.Join(base, "a", "Refs"), filepath.Join(base, "b", "Refs")
	rels := writeFiles(t, rootA, 30)
	a := newExportRig(t, rootA)
	a.work(t, rels)
	export := filepath.Join(base, "export.jsonl")
	must(t, a.core.runExport(context.Background(), exportJob{path: export}))
	copyTree(t, rootA, rootB, rels, map[string]bool{rels[0]: true})
	b := newExportRig(t, rootB)
	b.importInto(t, export)
	files := platform.NewFakeFiles()
	out := filepath.Join(base, "lists")
	files.AddRoot(out)
	b.core.Files = files
	return b, files, out
}

func TestTheListIsSavedThroughCreateNew(t *testing.T) {
	r, files, out := unmatchedRig(t)
	path := filepath.Join(out, "unmatched.txt")
	must(t, r.core.saveUnmatched(context.Background(), path))
	if body := readFake(t, files, path); !strings.Contains(body, "file_000.jpg") || !strings.HasSuffix(body, "\r\n") {
		t.Errorf("the list: %q", body)
	}
	if got := fakeNames(t, files, out); len(got) != 1 {
		t.Errorf("the folder holds %v", got)
	}
}

func TestSavingTheListRefusesAFileThere(t *testing.T) {
	r, files, out := unmatchedRig(t)
	path := filepath.Join(out, "unmatched.txt")
	putFile(t, files, path, "mine")
	wantNameTaken(t, r.core.saveUnmatched(context.Background(), path))
	if body := readFake(t, files, path); body != "mine" {
		t.Errorf("the owner's file holds %q", body)
	}
	if got := fakeNames(t, files, out); len(got) != 1 {
		t.Errorf("the folder holds %v", got)
	}
}

func TestAListThatFailsLeavesNothing(t *testing.T) {
	r, files, out := unmatchedRig(t)
	r.core.Files = failingFiles{files}
	if err := r.core.saveUnmatched(context.Background(), filepath.Join(out, "unmatched.txt")); err == nil {
		t.Fatal("a list that could not be written was saved")
	}
	if got := fakeNames(t, files, out); len(got) != 0 {
		t.Errorf("left behind: %v", got)
	}
	if !madeAndAbandoned(files) {
		t.Errorf("calls: %+v", files.Calls())
	}
}

// The scratch of an export is the app's own, in the data folder, and goes
// when the export ends.
func TestTheExportsScratchGoes(t *testing.T) {
	r, _, out := exportedRig(t)
	must(t, r.core.runExport(context.Background(), exportJob{path: filepath.Join(out, "export.jsonl")}))
	left, err := filepath.Glob(filepath.Join(r.core.DataDir, "export-*"))
	must(t, err)
	if len(left) != 0 {
		t.Errorf("left in the data folder: %v", left)
	}
	if _, err := os.Stat(filepath.Join(out, "export.jsonl")); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("the export reached the real disk: %v", err)
	}
}

// Undo makes the folders a move back needs one at a time through the
// gateway, keeping those there and refusing a file in the way.
func TestMakeDirsMakesTheMissingChain(t *testing.T) {
	ctx := context.Background()
	base := t.TempDir()
	files := platform.NewFake()
	deep := filepath.Join(base, "a", "b", "c")
	must(t, makeDirs(ctx, files, deep))
	if info, err := os.Stat(deep); err != nil || !info.IsDir() {
		t.Fatalf("the chain: %v", err)
	}
	must(t, makeDirs(ctx, files, deep)) // there already
	in := filepath.Join(base, "a", "file")
	must(t, os.WriteFile(in, []byte("x"), 0o644))
	if err := makeDirs(ctx, files, filepath.Join(in, "d")); err == nil {
		t.Error("a folder was made below a file")
	}
}
