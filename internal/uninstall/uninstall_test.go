package uninstall

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
)

// put writes files below dir, made with their folders.
func put(t *testing.T, dir string, rels ...string) {
	t.Helper()
	for _, rel := range rels {
		p := filepath.Join(dir, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

// rels are found's files relative to its root, with forward slashes.
func rels(t *testing.T, f Found) []string {
	t.Helper()
	out := []string{}
	for _, p := range f.Files {
		r, err := filepath.Rel(f.Root, p)
		if err != nil {
			t.Fatal(err)
		}
		out = append(out, filepath.ToSlash(r))
	}
	slices.Sort(out)
	return out
}

// ownData are files the app writes in its data folder.
var ownData = []string{
	"library.db", "library.db-wal", "library.db-shm", "thumbs.db", "vectors.db", "textvectors.db-wal",
	"library.db.before-migration-20261201T100000Z.bak", "thumbs.db.damaged-20261201T100000Z",
	"library.db.failed-update-20261201T100000Z", "window.json", "window.json.new", "session.json",
	"data-folder.json", "export-123.scratch", "pasted-9.png", "installer-result.json",
	"logs/reflib.log", "logs/reflib.old.log", "logs/files.jsonl", "logs/files.3.jsonl", "logs/mcp.12.jsonl",
	"standins/ab/cd.jpg", "webview/EBWebView/Local State",
}

// The owner's, or nobody's: never taken.
var notOurs = []string{
	"notes.txt", "library.db.mine", "my-library.db", "logs/diary.txt", "logs/files.old.jsonl",
	"pictures/cat.png", "Pictures/library.db",
}

func TestDataFilesTakesOnlyTheAppsByName(t *testing.T) {
	dir := t.TempDir()
	put(t, dir, ownData...)
	put(t, dir, notOurs...)
	f := DataFiles(dir)
	want := slices.Clone(ownData)
	slices.Sort(want)
	if got := rels(t, f); !slices.Equal(got, want) {
		t.Fatalf("found\n%v\nwant\n%v", got, want)
	}
	if f.Bytes != int64(len(ownData)) {
		t.Fatalf("bytes = %d, want %d", f.Bytes, len(ownData))
	}
}

func TestRemoveKeepsWhatIsNotOurs(t *testing.T) {
	dir := t.TempDir()
	put(t, dir, ownData...)
	put(t, dir, notOurs...)
	got := Remove(DataFiles(dir))
	if got.Files != len(ownData) {
		t.Fatalf("removed %d files, want %d", got.Files, len(ownData))
	}
	for _, rel := range notOurs {
		if _, err := os.Stat(filepath.Join(dir, filepath.FromSlash(rel))); err != nil {
			t.Fatalf("%s was taken: %v", rel, err)
		}
	}
	for _, gone := range []string{"standins", "webview"} {
		if _, err := os.Stat(filepath.Join(dir, gone)); !os.IsNotExist(err) {
			t.Fatalf("%s stayed: %v", gone, err)
		}
	}
	if !slices.Equal(got.Left, []string{dir}) {
		t.Fatalf("left = %v, want the folder, which holds the owner's", got.Left)
	}
}

func TestRemoveTakesTheFolderLeftEmpty(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "reflib")
	put(t, dir, ownData...)
	if got := Remove(DataFiles(dir)); len(got.Left) != 0 {
		t.Fatalf("left = %v, want nothing", got.Left)
	}
	if _, err := os.Stat(dir); !os.IsNotExist(err) {
		t.Fatalf("the data folder stayed: %v", err)
	}
}

func TestModelFilesTakesTheAppsFolders(t *testing.T) {
	root := t.TempDir()
	put(t, root, "models/siglip2/model.onnx", "models/wd/part.onnx.part", "runtime/1.2/cudnn.dll",
		"llama-server/b1/llama-server.exe", ".reflib-write-test.part")
	put(t, root, "my-models/own.onnx", "readme.txt")
	got := Remove(ModelFiles(root))
	if got.Files != 5 {
		t.Fatalf("removed %d, want 5", got.Files)
	}
	for _, rel := range []string{"my-models/own.onnx", "readme.txt"} {
		if _, err := os.Stat(filepath.Join(root, filepath.FromSlash(rel))); err != nil {
			t.Fatalf("%s was taken: %v", rel, err)
		}
	}
	for _, sub := range []string{"models", "runtime", "llama-server"} {
		if _, err := os.Stat(filepath.Join(root, sub)); !os.IsNotExist(err) {
			t.Fatalf("%s stayed", sub)
		}
	}
}

func TestDefaultFilesIsTheBootstrapOnly(t *testing.T) {
	dir := t.TempDir()
	put(t, dir, "data-folder.json", "library.db")
	if got := rels(t, DefaultFiles(dir)); !slices.Equal(got, []string{"data-folder.json"}) {
		t.Fatalf("found %v", got)
	}
}

func TestMissingFolderFindsNothing(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "gone")
	if f := DataFiles(dir); len(f.Files) != 0 || f.Bytes != 0 {
		t.Fatalf("found %+v", f)
	}
	if got := Remove(ModelFiles(dir)); got.Files != 0 || len(got.Left) != 0 {
		t.Fatalf("removed %+v", got)
	}
}
