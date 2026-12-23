package origins

import (
	"path/filepath"
	"testing"

	"reflib/internal/library/memlib"
	"reflib/internal/platform"
	"reflib/internal/testkit"

	c "reflib/internal/contracts"
)

// labelRig is the sources over a library of the synthetic files, not read
// yet, and its files by name.
func labelRig(t *testing.T) (*rig, *Sources, map[string]c.FileID) {
	t.Helper()
	root := filepath.Join(t.TempDir(), "lib")
	files := synthFiles()
	writeSynth(t, root, files)
	k := newRig(memlib.New(), platform.New(), platform.NewFiles(), aRun())
	ids := synthLibrary(t, k, root, files)
	src := NewSources(k.Lib, k.Files, aRun())
	k.UseSources(src)
	return k, src, ids
}

// labelOf is the label of the file's batch, and whether it is in one.
func labelOf(t *testing.T, k *rig, f c.FileID) (string, bool) {
	t.Helper()
	b, ok, err := k.Lib.BatchOf(tctx, f, c.NsfwAll)
	must(t, err)
	return b.Label, ok
}

// An import's label waits for its files' batches and is put on each once
// they are made; a batch the owner labelled keeps the owner's words, and
// no other batch is touched.
func TestAnImportsBatchesAreLabelledOnceTheyAreMade(t *testing.T) {
	testkit.Windows(t)
	t.Parallel()
	k, src, ids := labelRig(t)
	const label = "Imported from Refs"
	src.LabelLater([]c.FileID{ids["t1.jpg"], ids["t2.jpg"], ids["c.png"]}, label)
	must(t, src.pass(tctx)) // nothing is found yet, so nothing is grouped
	if _, ok := labelOf(t, k, ids["t1.jpg"]); ok {
		t.Fatal("a batch before anything was found")
	}
	src.Found(nil)
	must(t, src.pass(tctx))
	for name, want := range map[string]string{"t1.jpg": label, "t2.jpg": label, "c.png": label, "a.png": ""} {
		if got, ok := labelOf(t, k, ids[name]); !ok || got != want {
			t.Errorf("%s: in a batch %v labelled %q, want %q", name, ok, got, want)
		}
	}
	src.LabelLater([]c.FileID{ids["t1.jpg"], ids["a.png"]}, "Imported again")
	must(t, src.pass(tctx))
	for name, want := range map[string]string{"t2.jpg": label, "a.png": "Imported again"} {
		if got, _ := labelOf(t, k, ids[name]); got != want {
			t.Errorf("%s after a second import: %q, want %q", name, got, want)
		}
	}
}

// No words and no files ask for nothing.
func TestAnEmptyLabelIsNotKept(t *testing.T) {
	t.Parallel()
	_, src, ids := labelRig(t)
	src.LabelLater([]c.FileID{ids["t1.jpg"]}, "")
	src.LabelLater(nil, "Imported from Refs")
	if len(src.labels) != 0 {
		t.Errorf("kept %+v", src.labels)
	}
}
