package uninstall

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"reflib/internal/models"
	"reflib/internal/testkit"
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
	"data-folder.json", "reflib-export-123.scratch", "reflib-pasted-9.png", "installer-result.json",
	"library.db.scheduled-20261201T100000.000Z.bak", "library.db.before-restore-20261201T100000.000Z.bak",
	"library.db.before-restore-20261201T100000.000Z.bak-wal", "library.db.restoring", "restore.json", "copies-folder.json",
	"language.json", "import-20261204-101500-unmatched.jsonl", "library.db-wal.failed-copy",
	"updates/smidja-explorer-1.2.0-amd64-installer.exe.part",
	"logs/reflib.log", "logs/reflib.old.log", "logs/files.jsonl", "logs/files.3.jsonl", "logs/mcp.12.jsonl",
	"standins/812-1a2b-kx3e9f0-psd2.jpg", "webview/EBWebView/Default/Cookies",
	"logs/extensions.jsonl", "logs/extensions.2.jsonl", "logs/extensions/dead-links.log",
	"extensions/source-lookup/extension.json", "extensions/source-lookup/ui/compare/index.html",
}

// The owner's, or nobody's: never taken.
var notOurs = []string{
	"notes.txt", "library.db.mine", "my-library.db", "logs/diary.txt", "logs/files.old.jsonl",
	"pictures/cat.png", "Pictures/library.db", "pasted-1.png", "export-2.scratch",
	"updates/notes.txt", "webview/mine.txt", "extensions/notes.txt", "extensions/My Tools/run.exe",
	"logs/extensions/notes.txt",
}

func TestDataFilesTakesOnlyTheAppsByName(t *testing.T) {
	testkit.Windows(t)
	t.Parallel()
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
	testkit.Windows(t)
	t.Parallel()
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
	for _, gone := range []string{"standins", "webview/EBWebView", "extensions/source-lookup"} {
		if _, err := os.Stat(filepath.Join(dir, gone)); !os.IsNotExist(err) {
			t.Fatalf("%s stayed: %v", gone, err)
		}
	}
	if !slices.Equal(got.Left, []string{dir}) {
		t.Fatalf("left = %v, want the folder, which holds the owner's", got.Left)
	}
}

func TestRemoveTakesTheFolderLeftEmpty(t *testing.T) {
	testkit.Windows(t)
	t.Parallel()
	dir := filepath.Join(t.TempDir(), "reflib")
	put(t, dir, ownData...)
	if got := Remove(DataFiles(dir)); len(got.Left) != 0 {
		t.Fatalf("left = %v, want nothing", got.Left)
	}
	if _, err := os.Stat(dir); !os.IsNotExist(err) {
		t.Fatalf("the data folder stayed: %v", err)
	}
}

// The models folder's files go by name: an entry's files, a part of one,
// the write probe; a file of the owner's in a folder of the app's stays,
// and so does that folder.
func TestModelFilesTakesOnlyTheKnownFiles(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	known, err := models.KnownFiles(root)
	if err != nil {
		t.Fatal(err)
	}
	var ours []string
	for _, p := range known {
		rel, _ := filepath.Rel(root, p)
		if strings.HasPrefix(rel, "llama-server") && len(ours) < 2 || strings.HasPrefix(rel, "models") && len(ours) < 4 {
			ours = append(ours, filepath.ToSlash(rel))
		}
	}
	if len(ours) < 3 {
		t.Fatalf("too few known files: %v", ours)
	}
	put(t, root, ours...)
	put(t, root, ".reflib-write-test.part", "my-models/own.onnx", "readme.txt", "llama-server/mine/llama-server.exe")
	got := Remove(ModelFiles(root))
	if got.Files != len(ours)+1 {
		t.Fatalf("removed %d, want %d", got.Files, len(ours)+1)
	}
	for _, rel := range []string{"my-models/own.onnx", "readme.txt", "llama-server/mine/llama-server.exe"} {
		if _, err := os.Stat(filepath.Join(root, filepath.FromSlash(rel))); err != nil {
			t.Fatalf("%s was taken: %v", rel, err)
		}
	}
	if _, err := os.Stat(filepath.Join(root, "models")); !os.IsNotExist(err) {
		t.Fatalf("the emptied models folder stayed: %v", err)
	}
}

func TestDefaultFilesIsTheBootstrapAndLanguage(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	put(t, dir, "data-folder.json", "language.json", "library.db")
	if got := rels(t, DefaultFiles(dir)); !slices.Equal(got, []string{"data-folder.json", "language.json"}) {
		t.Fatalf("found %v", got)
	}
}

func TestMissingFolderFindsNothing(t *testing.T) {
	t.Parallel()
	dir := filepath.Join(t.TempDir(), "gone")
	if f := DataFiles(dir); len(f.Files) != 0 || f.Bytes != 0 {
		t.Fatalf("found %+v", f)
	}
	if got := Remove(ModelFiles(dir)); got.Files != 0 || len(got.Left) != 0 {
		t.Fatalf("removed %+v", got)
	}
}
