package app

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"reflib/internal/api"
	"reflib/internal/app/feature/sequencing"
	"reflib/internal/app/feature/thumbwork"
	"reflib/internal/library/sqlitelib"
	"reflib/internal/platform/platformtest"
	"reflib/internal/sequences"
	"reflib/internal/thumbs"

	c "reflib/internal/contracts"
)

// The pictures of a sequence renamed outside the app take back their rows
// once read, after the listing found them as new files and a pass found
// the sequence with the new rows: their folder is looked at again then,
// and the sequence is listed with its steps, not with none until the
// folder changes.
func TestASequenceRenamedOutsideKeepsItsSteps(t *testing.T) {
	t.Parallel()
	ctx := tctx
	root := t.TempDir()
	names := []string{"knight_rough.png", "knight_lines.png", "knight_final.png"}
	for i, n := range names {
		must(t, os.WriteFile(filepath.Join(root, n), []byte("picture "+n+string(rune('a'+i))), 0o644))
	}
	lib, err := sqlitelib.Open(ctx, filepath.Join(t.TempDir(), sqlitelib.FileName))
	must(t, err)
	t.Cleanup(func() { _ = lib.Close() })
	k := NewCore(lib, platformtest.NewFake(), platformtest.NewFake(), aRun())
	k.Thumbs = thumbwork.NewThumbs(thumbs.NewMemory(), contentMaker{}, k.Lib, k.Files)
	ev := &events{}
	k.Scans.Emit = ev.Add
	k.UseEvents(ev.Add)
	job := sequencing.NewSequences(k.Sequencing, sequences.Rules{})
	k.UseSequences(job)
	tab := sequencing.NewSequenceService(k.Sequencing)
	must(t, NewSettingsService(k).AddLibraryDir(root))
	_, err = k.Scan.ScanTree(ctx, root, nil)
	must(t, err)
	thumbAll(t, k)
	job.Start()
	t.Cleanup(job.Stop)
	list := func() []api.SuggestedSequence {
		page, err := tab.Suggested(ctx, api.SequenceQuery{}, 0, 0)
		must(t, err)
		return page.Groups
	}
	eventually(t, "the sequence found", func() bool { got := list(); return len(got) == 1 && len(got[0].Sequence.Steps) == 3 })
	before, err := k.Lib.QueryIDs(ctx, c.Query{})
	must(t, err)
	for _, n := range names {
		must(t, os.Rename(filepath.Join(root, n), filepath.Join(root, "k"+n[len("knight"):])))
	}
	_, err = k.Scan.ScanTree(ctx, root, nil)
	must(t, err)
	job.Due(nil) // the listing found the folder changed
	eventually(t, "the renamed files found", func() bool { return len(list()) == 1 && list()[0].Sequence.Name == "k" })
	thumbAll(t, k) // the probes give the files their rows back
	after, err := k.Lib.QueryIDs(ctx, c.Query{})
	must(t, err)
	slices.Sort(before)
	slices.Sort(after)
	if !slices.Equal(after, before) {
		t.Fatalf("the files are %v after their probes; want their rows %v back", after, before)
	}
	eventually(t, "the sequence found again with the rows taken back", func() bool {
		got := list()
		if len(got) != 1 || len(got[0].Sequence.Steps) != 3 {
			return false
		}
		return slices.Contains(before, c.FileID(got[0].Sequence.Steps[0].Row.ID))
	})
}
