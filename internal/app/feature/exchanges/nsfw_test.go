package exchanges

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"reflib/internal/api"
	"reflib/internal/conv"
	"reflib/internal/testkit"

	c "reflib/internal/contracts"
)

// mark marks the folder at path NSFW.
func (r *exportRig) mark(t *testing.T, path string) c.DirID {
	t.Helper()
	d, err := r.core.Lib.EnsureDir(tctx, path)
	must(t, err)
	must(t, r.core.Lib.SetDirsNsfw(tctx, 0, []c.DirID{d.ID}, true))
	return d.ID
}

// marked are the paths of the folders marked.
func (r *exportRig) marked(t *testing.T) string {
	t.Helper()
	dirs, err := r.core.Lib.NsfwDirs(tctx)
	must(t, err)
	return strings.Join(conv.Map(dirs, func(d c.Dir) string { return d.Path }), "|")
}

// The marked folders go out by their path whatever the window shows, and
// are marked again where they are here: below the folder chosen for a
// library folder, elsewhere at their path, also one not on this computer.
// The import's undo takes the marks back.
func TestMarkedFoldersSurviveTheExport(t *testing.T) {
	testkit.Windows(t)
	t.Parallel()
	base := t.TempDir()
	rootA, rootB := filepath.Join(base, "a", "Refs"), filepath.Join(base, "b", "Refs 2")
	rels := writeFiles(t, rootA, 4)
	a := newExportRig(t, rootA)
	a.mark(t, filepath.Join(rootA, "sub1"))
	away := filepath.Join(base, "Elsewhere")
	a.mark(t, away)
	a.core.ShowNsfw(false)
	out := filepath.Join(base, "export.jsonl")
	must(t, a.core.runExport(tctx, exportJob{path: out}))

	copyTree(t, rootA, rootB, rels, nil)
	b := newExportRig(t, rootB)
	b.importInto(t, out)
	if got, want := b.marked(t), filepath.Join(rootB, "sub1")+"|"+away; got != want {
		t.Errorf("marked here: %s\nwant %s", got, want)
	}
	undoLast(t, b.core.Lib)
	if got := b.marked(t); got != "" {
		t.Errorf("undone, still marked: %s", got)
	}
}

// An export of one collection names only the marked folders its files lie in.
func TestACollectionsExportNamesNoOtherMarkedFolder(t *testing.T) {
	t.Parallel()
	base := t.TempDir()
	root := filepath.Join(base, "Refs")
	rels := writeFiles(t, root, 4)
	r := newExportRig(t, root)
	var in string
	for _, rel := range rels {
		if strings.HasPrefix(rel, "sub1/") {
			in = rel
		}
	}
	col, err := r.core.Lib.CreateCollection(tctx, 0, "Poses")
	must(t, err)
	_, err = r.core.Lib.AddToCollection(tctx, 0, col.ID, []c.FileID{r.ids(t)[in]})
	must(t, err)
	r.mark(t, filepath.Join(root, "sub1"))
	r.mark(t, filepath.Join(root, "private"))
	out := filepath.Join(base, "poses.jsonl")
	must(t, r.core.runExport(tctx, exportJob{path: out, in: col.ID}))
	body, err := os.ReadFile(out)
	must(t, err)
	if text := string(body); !strings.Contains(text, `{"type":"nsfwFolder","root":1,"path":"sub1"}`) || strings.Contains(text, "private") {
		t.Errorf("the export of a collection:\n%s", text)
	}
}

// The files an import did not match are listed without those the export
// marks, by their tag or by their folder, while such files are hidden; the
// rest of the import keeps them all.
func TestFilesNotFoundOfAnImportLeaveTheMarkedOut(t *testing.T) {
	t.Parallel()
	base := t.TempDir()
	rootA, rootB := filepath.Join(base, "a", "Refs"), filepath.Join(base, "b", "Refs 2")
	rels := writeFiles(t, rootA, 6)
	a := newExportRig(t, rootA)
	ids := a.ids(t)
	var files []c.FileID
	for _, rel := range rels {
		files = append(files, ids[rel])
	}
	for _, f := range files {
		must(t, a.core.Lib.SetNote(tctx, 0, f, "kept"))
	}
	tag, err := a.core.Lib.NsfwTag(tctx)
	must(t, err)
	own := ""
	for _, rel := range rels {
		if !strings.HasPrefix(rel, "sub1/") {
			own = rel
		}
	}
	must(t, a.core.Lib.SetState(tctx, 0, []c.FileID{ids[own]}, tag, c.TagConfirmed))
	a.mark(t, filepath.Join(rootA, "sub1"))
	out := filepath.Join(base, "export.jsonl")
	must(t, a.core.runExport(tctx, exportJob{path: out}))

	must(t, os.MkdirAll(rootB, 0o755))
	b := newExportRig(t, rootB)
	b.importInto(t, out)
	svc := NewExportService(b.core)
	all, err := svc.Unmatched(0)
	must(t, err)
	if len(all) != len(rels) {
		t.Fatalf("shown: %d of %d files not found listed", len(all), len(rels))
	}
	b.core.ShowNsfw(false)
	left, err := svc.Unmatched(0)
	must(t, err)
	if len(left) == 0 || len(left) >= len(all) {
		t.Fatalf("hidden: %d of %d listed", len(left), len(all))
	}
	for _, f := range left {
		if f.Path == own || strings.HasPrefix(f.Path, "sub1/") || f.Reason != api.UnmatchedNotFound {
			t.Errorf("hidden: %+v is listed", f)
		}
	}
}
