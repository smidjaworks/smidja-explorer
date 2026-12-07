package metafiles

import (
	"fmt"
	"path/filepath"
	"testing"

	"reflib/internal/api"
	"reflib/internal/app/apptest"
	"reflib/internal/app/base"
	"reflib/internal/index"
	"reflib/internal/library/sqlitelib"
	"reflib/internal/platform/platformtest"

	c "reflib/internal/contracts"
)

var (
	tctx = apptest.Ctx
	must = apptest.Must
)

// seqRig is a library on SQLite over one library folder of generated
// files, listed, with a confirmed sequence of two pictures in sub0, and
// the metadata files over its base.
type seqRig struct {
	m    *Metafiles
	rels []string
	ids  map[string]c.FileID
	seq  c.SequenceID
}

func newSeqRig(t *testing.T) *seqRig {
	t.Helper()
	root := filepath.Join(t.TempDir(), "Refs")
	rels := apptest.WriteFiles(t, root, 32)
	lib, err := sqlitelib.Open(tctx, filepath.Join(t.TempDir(), sqlitelib.FileName))
	must(t, err)
	t.Cleanup(func() { _ = lib.Close() })
	files := platformtest.NewFake()
	b := &base.Base{Lib: lib, Plat: platformtest.NewFake(), Files: files, Run: apptest.ARun(), Scan: &index.Scanner{Store: lib, Files: files}}
	d, err := lib.EnsureDir(tctx, root)
	must(t, err)
	must(t, lib.SetLibrary(tctx, d.ID, true))
	_, err = b.Scan.ScanTree(tctx, root, nil)
	must(t, err)
	r := &seqRig{m: NewMetafiles(b), rels: rels, ids: map[string]c.FileID{}}
	for _, rel := range rels {
		at, err := lib.FilesAt(tctx, []string{filepath.Join(root, filepath.FromSlash(rel))})
		must(t, err)
		if len(at) != 1 {
			t.Fatalf("%s is not listed", rel)
		}
		r.ids[rel] = at[0].ID
	}
	r.seq, err = lib.MakeSequence(tctx, 0, c.Sequence{
		Name: "knight", State: c.SequenceConfirmed, FoundBy: c.FoundByOwner,
		Steps: []c.SequenceStep{{File: r.ids[rels[0]], Role: c.RoleSketch}, {File: r.ids[rels[4]], Role: c.RoleFinal}},
	})
	must(t, err)
	return r
}

// A write the system refuses is a read-only place.
func TestARefusedWriteIsReadOnly(t *testing.T) {
	if got := metaReason(fmt.Errorf("create: %w", c.ErrDenied)); got != api.MetaReadOnly {
		t.Errorf("reason %q", got)
	}
}

// The step keeps what went in the files.
func TestMetadataChoicesReadBack(t *testing.T) {
	for _, ch := range []api.MetadataChoices{{}, {Tags: true, Note: true}, {Sources: true, Description: true, ModelDescription: true, Sequence: true, MergeXMP: true}} {
		if got := choicesOf(choicesArg(ch)); got != ch {
			t.Errorf("%+v read back as %+v", ch, got)
		}
	}
}

// A sequence's file takes its name, with what a file name cannot hold
// made "_".
func TestSequenceFileName(t *testing.T) {
	for name, want := range map[string]string{
		"knight": "knight.sequence.reflib.json", `a/b:c?`: "a_b_c_.sequence.reflib.json", " . ": "u-1.sequence.reflib.json",
	} {
		if got := sequenceFileName(c.Sequence{Name: name, UID: "u-1"}); got != want {
			t.Errorf("%q: %q, want %q", name, got, want)
		}
	}
}

// Two confirmed sequences of one name in one folder each get a file: the
// second its UID's start after the name, and each file leads back to its
// own sequence.
func TestTwoSequencesOfOneNameGetAFileEach(t *testing.T) {
	r := newSeqRig(t)
	other, err := r.m.Lib.MakeSequence(tctx, 0, c.Sequence{
		Name: "knight", State: c.SequenceConfirmed, FoundBy: c.FoundByOwner,
		Steps: []c.SequenceStep{{File: r.ids[r.rels[8]]}, {File: r.ids[r.rels[12]]}},
	})
	must(t, err)
	var seqs []c.Sequence
	for _, id := range []c.SequenceID{r.seq, other} {
		s, err := r.m.Lib.Sequence(tctx, id)
		must(t, err)
		seqs = append(seqs, s)
	}
	paths, err := r.m.sequencePaths(tctx, seqs)
	must(t, err)
	if len(paths) != 2 || paths[0] == paths[1] || filepath.Base(paths[1]) != sequenceFileApart(seqs[1]) {
		t.Fatalf("paths %v", paths)
	}
	for i, p := range paths {
		s, ok, err := r.m.sequenceAt(tctx, p)
		must(t, err)
		if !ok || s.ID != seqs[i].ID {
			t.Errorf("%s leads to %+v", p, s)
		}
	}
}
