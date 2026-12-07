package app

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"reflib/internal/api"
	"reflib/internal/exchange"
	"reflib/internal/platform/platformtest"

	c "reflib/internal/contracts"
)

// metaRig is the export's rig with the owner's work, a confirmed sequence
// of two pictures in sub0, and a recycle bin of its own.
type metaRig struct {
	*exportRig
	rels []string
	ids  map[string]c.FileID
	seq  c.SequenceID
	sub0 c.DirID
}

func newMetaRig(t *testing.T) *metaRig {
	t.Helper()
	root := filepath.Join(t.TempDir(), "Refs")
	rels := writeFiles(t, root, 32)
	r := &metaRig{exportRig: newExportRig(t, root), rels: rels}
	r.work(t, rels)
	r.ids = r.exportRig.ids(t)
	r.core.Files.(*platformtest.Fake).BinDir = t.TempDir()
	seq, err := r.core.Lib.MakeSequence(tctx, 0, c.Sequence{
		Name: "knight", State: c.SequenceConfirmed, FoundBy: c.FoundByOwner,
		Steps: []c.SequenceStep{{File: r.ids[rels[0]], Role: c.RoleSketch}, {File: r.ids[rels[4]], Role: c.RoleFinal}},
	})
	must(t, err)
	r.seq = seq
	d, err := r.core.Lib.DirByPath(tctx, filepath.Join(root, "sub0"))
	must(t, err)
	r.sub0 = d.ID
	return r
}

// every is every choice ticked.
var every = api.MetadataChoices{
	Sidecars: true, SequenceFiles: true, Tags: true, Sources: true, Description: true, Note: true, Sequence: true,
}

// write writes the files for the scope, as the job does, and says what it did.
func (r *metaRig) write(t *testing.T, scope api.MetadataScope, ch api.MetadataChoices) api.MetadataResult {
	t.Helper()
	tg, err := r.core.Metafiles.metaTargets(tctx, scope)
	must(t, err)
	must(t, r.core.Metafiles.runMetadata(c.WithActor(tctx, c.Actor{By: c.ByMetadata, Action: "a1-1"}), tg, ch))
	res := r.core.Exchanges.Now().Metadata
	if res == nil {
		t.Fatal("no result")
	}
	return *res
}

// plan is the dialog's counts for the scope.
func (r *metaRig) plan(t *testing.T, scope api.MetadataScope) api.MetadataPlan {
	t.Helper()
	p, err := NewMetadataService(r.core.Metafiles).Plan(scope)
	must(t, err)
	return p
}

// read reads a file below the root.
func (r *metaRig) read(t *testing.T, rel string) []byte {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(r.root, filepath.FromSlash(rel)))
	must(t, err)
	return data
}

// The "done when" of board 118: a folder's sidecars and its sequence's
// file are written new and say what the owner gave each picture; written
// again, only the app's own unchanged files are replaced, never one
// changed by hand; undo puts back what they held, and undoing the first
// writing sends its files to the recycle bin, only while deleting is
// allowed.
func TestMetadataFilesDoneWhen(t *testing.T) {
	r := newMetaRig(t)
	scope := api.MetadataScope{Dir: int64(r.sub0)}
	plan := r.plan(t, scope)
	if plan.Pictures != 8 || plan.Sidecars.New != 8 || plan.Sequences != 1 || plan.SequenceFiles.New != 1 || plan.Folder == "" {
		t.Fatalf("the plan: %+v", plan)
	}
	first := r.write(t, scope, every)
	if first.Written != 9 || first.Again+first.Skipped+first.Failed != 0 || first.Step == 0 {
		t.Fatalf("the first writing: %+v", first)
	}
	r.checkSidecar(t)
	r.checkSequenceFile(t)

	theirs := r.rels[8] + c.AppMetaSuffix
	must(t, os.WriteFile(filepath.Join(r.root, filepath.FromSlash(theirs)), []byte("changed by hand"), 0o644))
	if p := r.plan(t, scope); p.Sidecars.Ours != 7 || p.Sidecars.Theirs != 1 || p.SequenceFiles.Ours != 1 {
		t.Fatalf("the plan once written: %+v", p)
	}
	if again := r.write(t, scope, every); again.Written+again.Again != 0 || again.Skipped != 9 {
		t.Fatalf("written again without Again: %+v", again)
	}
	before := r.read(t, r.rels[0]+c.AppMetaSuffix)
	noted := every
	noted.Note = false
	again := r.write(t, scope, func() api.MetadataChoices { ch := noted; ch.Again = true; return ch }())
	if again.Again != 8 || again.Skipped != 1 || again.Written != 0 {
		t.Fatalf("written again: %+v", again)
	}
	if got := string(r.read(t, theirs)); got != "changed by hand" {
		t.Errorf("the file changed by hand was written over: %q", got)
	}
	r.undoBack(t, before, theirs)
}

// checkSidecar reads the first picture's sidecar back.
func (r *metaRig) checkSidecar(t *testing.T) {
	t.Helper()
	s, err := exchange.ReadSidecar(r.read(t, r.rels[0]+c.AppMetaSuffix))
	must(t, err)
	names := []string{}
	for _, tag := range s.Tags {
		names = append(names, tag.Kind+"/"+tag.Name)
	}
	if !slices.Equal(names, []string{"general/coat"}) || s.Note != "note 0" || s.File.Name != "file_000.jpg" || s.File.MD5 == "" {
		t.Errorf("the sidecar: %+v", s)
	}
	if q := s.Sequence; q == nil || q.Name != "knight" || q.Step != 1 || q.Steps != 2 || q.Role != "sketch" || q.Next != "file_004.jpg" {
		t.Errorf("the sidecar's sequence: %+v", s.Sequence)
	}
}

// checkSequenceFile reads the sequence's file back.
func (r *metaRig) checkSequenceFile(t *testing.T) {
	t.Helper()
	s, err := exchange.ReadSequence(r.read(t, "sub0/knight"+c.SequenceFileSuffix))
	must(t, err)
	if s.Name != "knight" || s.State != "confirmed" || len(s.Steps) != 2 || s.Steps[1].Name != "file_004.jpg" || s.Steps[1].Role != "final" {
		t.Errorf("the sequence's file: %+v", s)
	}
}

// undoBack undoes the writing again, then the first writing.
func (r *metaRig) undoBack(t *testing.T, before []byte, theirs string) {
	t.Helper()
	undo := newUndo(r.core)
	res, err := undo.Undo()
	must(t, err)
	if res.Done != 8 || len(res.Left) != 0 {
		t.Fatalf("undo of the writing again: %+v", res)
	}
	if got := r.read(t, r.rels[0]+c.AppMetaSuffix); string(got) != string(before) {
		t.Errorf("after undo:\n%s\nwant:\n%s", got, before)
	}
	must(t, writeSetting(tctx, r.core.Lib, keyAllowDelete, false))
	if res, err := undo.Undo(); err != nil || res.Reason != api.UndoDeleteOff {
		t.Fatalf("undo of new files while deleting is off: %+v %v", res, err)
	}
	must(t, writeSetting(tctx, r.core.Lib, keyAllowDelete, true))
	res, err = undo.Undo()
	must(t, err)
	if res.Done != 8 || len(res.Left) != 1 || res.Left[0].Path != filepath.Join(r.root, filepath.FromSlash(theirs)) {
		t.Fatalf("undo of the first writing: %+v", res)
	}
	if _, err := os.Stat(filepath.Join(r.root, filepath.FromSlash(r.rels[0]+c.AppMetaSuffix))); !os.IsNotExist(err) {
		t.Errorf("a sidecar is still there: %v", err)
	}
	if got, _ := r.core.Lib.WrittenFiles(tctx, []string{filepath.Join(r.root, filepath.FromSlash(r.rels[0]+c.AppMetaSuffix))}); len(got) != 0 {
		t.Errorf("a sidecar in the bin is still recorded: %+v", got)
	}
	res, err = undo.Redo()
	must(t, err)
	if res.Done != 8 || len(res.Left) != 0 {
		t.Fatalf("redo of the first writing: %+v", res)
	}
	if _, err := exchange.ReadSidecar(r.read(t, r.rels[0]+c.AppMetaSuffix)); err != nil {
		t.Errorf("the sidecar written again: %v", err)
	}
}

// A folder Windows marks read-only, as Explorer marks Pictures, Downloads
// and a folder with a custom icon, still takes the files: the attribute
// does not stop a write (review 2026-12-04, B8). Only a refused write is
// read-only.
func TestMetadataFilesWriteInAFolderMarkedReadOnly(t *testing.T) {
	r := newMetaRig(t)
	sub1 := filepath.Join(r.root, "sub1")
	must(t, os.Chmod(sub1, 0o555))
	t.Cleanup(func() { _ = os.Chmod(sub1, 0o755) })
	if e, err := r.core.Files.Stat(tctx, sub1); err != nil || !e.ReadOnly {
		t.Skipf("this system does not mark the folder read-only: %+v %v", e, err)
	}
	if probe := filepath.Join(sub1, "probe.txt"); os.WriteFile(probe, []byte("x"), 0o644) != nil {
		t.Skip("on this system the attribute stops a write")
	} else {
		must(t, os.Remove(probe))
	}
	picked := []int64{int64(r.ids[r.rels[1]]), int64(r.ids[r.rels[2]])}
	if p := r.plan(t, api.MetadataScope{Files: picked}); p.Sidecars.Cannot != 0 || p.Sidecars.New != 2 {
		t.Fatalf("the plan: %+v", p)
	}
	if res := r.write(t, api.MetadataScope{Files: picked}, every); res.Written != 2 || res.Failed != 0 {
		t.Fatalf("written: %+v", res)
	}
}

// A write the system refuses is a read-only place.
func TestARefusedWriteIsReadOnly(t *testing.T) {
	if got := metaReason(fmt.Errorf("create: %w", c.ErrDenied)); got != api.MetaReadOnly {
		t.Errorf("reason %q", got)
	}
}

// Nothing ticked, or no picture, is refused before anything runs.
func TestMetadataFilesNeedSomethingToWrite(t *testing.T) {
	r := newMetaRig(t)
	svc := NewMetadataService(r.core.Metafiles)
	wantReason(t, "nothing ticked", svc.Write(api.MetadataScope{Dir: int64(r.sub0)}, api.MetadataChoices{Tags: true}), api.ReasonMetadataNothing)
	wantReason(t, "no picture", svc.Write(api.MetadataScope{Files: []int64{999999}}, every), api.ReasonMetadataNothing)
}

// A character's tag names its series; a picture picked alone in no
// sequence has none.
func TestMetadataSidecarNamesACharactersSeries(t *testing.T) {
	r := newMetaRig(t)
	if res := r.write(t, api.MetadataScope{Files: []int64{int64(r.ids[r.rels[5]])}}, every); res.Written != 1 {
		t.Fatalf("written: %+v", res)
	}
	five, err := exchange.ReadSidecar(r.read(t, r.rels[5]+c.AppMetaSuffix))
	must(t, err)
	if len(five.Tags) != 2 || five.Tags[1].Name != "Knight" || !slices.Equal(five.Tags[1].Series, []string{"Armor Saga", "Armor Tales"}) {
		t.Errorf("a character's series: %+v", five.Tags)
	}
	if five.Sequence != nil {
		t.Errorf("a sequence on a picture in none: %+v", five.Sequence)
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
	r := newMetaRig(t)
	other, err := r.core.Lib.MakeSequence(tctx, 0, c.Sequence{
		Name: "knight", State: c.SequenceConfirmed, FoundBy: c.FoundByOwner,
		Steps: []c.SequenceStep{{File: r.ids[r.rels[8]]}, {File: r.ids[r.rels[12]]}},
	})
	must(t, err)
	var seqs []c.Sequence
	for _, id := range []c.SequenceID{r.seq, other} {
		s, err := r.core.Lib.Sequence(tctx, id)
		must(t, err)
		seqs = append(seqs, s)
	}
	paths, err := r.core.Metafiles.sequencePaths(tctx, seqs)
	must(t, err)
	if len(paths) != 2 || paths[0] == paths[1] || filepath.Base(paths[1]) != sequenceFileApart(seqs[1]) {
		t.Fatalf("paths %v", paths)
	}
	for i, p := range paths {
		s, ok, err := r.core.Metafiles.sequenceAt(tctx, p)
		must(t, err)
		if !ok || s.ID != seqs[i].ID {
			t.Errorf("%s leads to %+v", p, s)
		}
	}
}

// A file another program changed after the writing, to the same size and
// within the same second, is not the app's to undo: undo reads its MD5,
// not its size and time (review 2026-12-04, B16).
func TestUndoLeavesAFileChangedToTheSameSizeAndTime(t *testing.T) {
	r := newMetaRig(t)
	first := r.write(t, api.MetadataScope{Dir: int64(r.sub0)}, every)
	if first.Written != 9 {
		t.Fatalf("the writing: %+v", first)
	}
	path := filepath.Join(r.root, filepath.FromSlash(r.rels[0]+c.AppMetaSuffix))
	info, err := os.Stat(path)
	must(t, err)
	data := r.read(t, r.rels[0]+c.AppMetaSuffix)
	changed := append([]byte{}, data...)
	changed[len(changed)-2] ^= 1
	must(t, os.WriteFile(path, changed, 0o644))
	must(t, os.Chtimes(path, info.ModTime(), info.ModTime()))
	must(t, writeSetting(tctx, r.core.Lib, keyAllowDelete, true))
	res, err := newUndo(r.core).Undo()
	must(t, err)
	if len(res.Left) != 1 || res.Left[0].Path != path || res.Done != 8 {
		t.Fatalf("undo: %+v", res)
	}
	if got, err := os.ReadFile(path); err != nil || string(got) != string(changed) {
		t.Fatalf("the changed file went: %v", err)
	}
}
