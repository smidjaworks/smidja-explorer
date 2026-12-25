package metafiles

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"reflib/internal/api"
	"reflib/internal/app/apptest"
	"reflib/internal/app/base"
	"reflib/internal/app/setting"
	"reflib/internal/exchange/facts"
	"reflib/internal/platform/platformtest"

	c "reflib/internal/contracts"
)

// writingRig is the metadata files over the sequence's rig, with a recycle
// bin of its own and every picture tagged as tags says.
type writingRig struct {
	*seqRig
	files *platformtest.Fake
	tags  []string
	now   api.Exchange
}

func newWritingRig(t *testing.T) *writingRig {
	t.Helper()
	r := &writingRig{seqRig: newSeqRig(t), tags: []string{"coat"}}
	r.files = r.m.Files.(*platformtest.Fake)
	r.files.BinDir = t.TempDir()
	r.m.SetExchange = func(_ bool, change func(x *api.Exchange)) { change(&r.now) }
	r.m.ExchangeTurn = func(ctx context.Context) bool { return ctx.Err() == nil }
	r.m.PlacesOf = func(context.Context, []c.Sequence) (map[c.FileID]facts.Place, error) { return nil, nil }
	r.m.AddFacts = func(_ context.Context, fs []facts.File, _ api.MetadataChoices, _ map[c.FileID]facts.Place) error {
		for i := range fs {
			for _, name := range r.tags {
				fs[i].Tags = append(fs[i].Tags, facts.Tag{Name: name, Kind: string(c.TagGeneral), State: c.TagConfirmed})
			}
		}
		return nil
	}
	return r
}

// allowDelete turns the switch that lets the app delete on or off.
func (r *writingRig) allowDelete(t *testing.T, on bool) {
	t.Helper()
	must(t, setting.Write(tctx, r.m.Lib, base.KeyAllowDelete, on))
}

// write writes the files of the pictures, by their place in rels.
func (r *writingRig) write(t *testing.T, ch api.MetadataChoices, pictures ...int) api.MetadataResult {
	t.Helper()
	var scope api.MetadataScope
	for _, i := range pictures {
		scope.Files = append(scope.Files, int64(r.ids[r.rels[i]]))
	}
	tg, err := r.m.TargetsOf(tctx, scope)
	must(t, err)
	must(t, r.m.RunWriting(tctx, tg, ch))
	return *r.now.Metadata
}

// turn undoes the newest step (back) or does it again, as the undo turns a
// step of metadata files.
func (r *writingRig) turn(t *testing.T, back bool) api.UndoResult {
	t.Helper()
	steps, err := r.m.Lib.Steps(tctx, 1)
	must(t, err)
	paths, err := r.m.Lib.StepPaths(tctx, steps[0].ID)
	must(t, err)
	res, err := r.m.TurnMetadata(tctx, steps[0], paths, back)
	must(t, err)
	return res
}

// beside is a file beside a picture, by the picture's place in rels.
func (r *writingRig) beside(t *testing.T, picture int, suffix string) string {
	t.Helper()
	path, err := r.m.Lib.Path(tctx, r.ids[r.rels[picture]])
	must(t, err)
	return path + suffix
}

// readAt is what the file at path holds.
func readAt(t *testing.T, path string) []byte {
	t.Helper()
	data, err := os.ReadFile(path)
	must(t, err)
	return data
}

// ratedXMP is a sidecar another program wrote: a rating and a tag.
const ratedXMP = `<x:xmpmeta xmlns:x="adobe:ns:meta/">
 <rdf:RDF xmlns:rdf="http://www.w3.org/1999/02/22-rdf-syntax-ns#">
  <rdf:Description rdf:about="" xmlns:xmp="http://ns.adobe.com/xap/1.0/" xmlns:dc="http://purl.org/dc/elements/1.1/" xmp:Rating="4">
   <dc:subject><rdf:Bag><rdf:li>portrait</rdf:li></rdf:Bag></dc:subject>
  </rdf:Description>
 </rdf:RDF>
</x:xmpmeta>
`

// xmpAgain writes the app's own XMP files again, merging no other's.
var xmpAgain = api.MetadataChoices{XMP: true, Tags: true, Again: true}

// The app's own XMP file is written again in place, merged with what it
// holds (ADR 0061 §5.4): what another program wrote stays, the tags the app
// added are the picture's now. Nothing goes to the recycle bin, so deleting
// need not be allowed, and undo writes back the bytes it held.
func TestTheAppsOwnXMPIsWrittenAgainMergedWithWhatItHolds(t *testing.T) {
	t.Parallel()
	r := newWritingRig(t)
	path := r.beside(t, 0, c.XMPSuffix)
	must(t, os.WriteFile(path, []byte(ratedXMP), 0o644))
	r.allowDelete(t, true)
	if res := r.write(t, api.MetadataChoices{XMP: true, MergeXMP: true, Tags: true}, 0); res.Written != 1 {
		t.Fatalf("merged into theirs: %+v", res)
	}
	held, binned := readAt(t, path), len(r.files.Trashed)

	r.allowDelete(t, false)
	r.tags = []string{"hat"}
	if res := r.write(t, xmpAgain, 0); res.Again != 1 || res.Written+res.Skipped+res.Failed != 0 {
		t.Fatalf("written again: %+v", res)
	}
	got := readAt(t, path)
	for text, want := range map[string]bool{`xmp:Rating="4"`: true, "<rdf:li>portrait</rdf:li>": true, "<rdf:li>hat</rdf:li>": true, "<rdf:li>coat</rdf:li>": false} {
		if bytes.Contains(got, []byte(text)) != want {
			t.Errorf("%s there: %v, want %v, in\n%s", text, !want, want, got)
		}
	}
	if len(r.files.Trashed) != binned {
		t.Errorf("the recycle bin took %v", r.files.Trashed[binned:])
	}
	if res := r.turn(t, true); res.Done != 1 || res.Reason != "" || len(res.Left) != 0 {
		t.Fatalf("undone: %+v", res)
	}
	if back := readAt(t, path); !bytes.Equal(back, held) {
		t.Errorf("after the undo:\n%s\nwant\n%s", back, held)
	}
}

// An XMP file of the app's own that someone changed since, though its size
// and time are the ones recorded, is anyone's: it is skipped, not written
// over.
func TestAnOwnXMPChangedSinceIsNotWrittenOver(t *testing.T) {
	t.Parallel()
	r := newWritingRig(t)
	if res := r.write(t, xmpAgain, 0); res.Written != 1 {
		t.Fatalf("the first writing: %+v", res)
	}
	path := r.beside(t, 0, c.XMPSuffix)
	info, err := os.Stat(path)
	must(t, err)
	changed := bytes.Replace(readAt(t, path), []byte("coat"), []byte("boat"), 1)
	must(t, os.WriteFile(path, changed, 0o644))
	must(t, os.Chtimes(path, info.ModTime(), info.ModTime()))
	r.tags = []string{"hat"}
	if res := r.write(t, xmpAgain, 0); res.Skipped != 1 || res.Again+res.Written+res.Failed != 0 || res.Step != 0 {
		t.Errorf("written again: %+v", res)
	}
	if got := readAt(t, path); !bytes.Equal(got, changed) {
		t.Errorf("their change is gone:\n%s", got)
	}
}

// refusingFiles refuse to write over a file of the app's own.
type refusingFiles struct {
	c.Files
	err error
}

func (f refusingFiles) ReplaceOwn(_ context.Context, path, _ string) (c.NewFile, error) {
	return nil, fmt.Errorf("replace %s: %w", path, f.err)
}

// An own XMP file the system does not let the app write again stays as it
// was, and is counted: with its reason, or as skipped when it changed
// between the look and the write.
func TestAnOwnXMPThatCannotBeWrittenAgainStays(t *testing.T) {
	t.Parallel()
	r := newWritingRig(t)
	if res := r.write(t, xmpAgain, 0); res.Written != 1 {
		t.Fatalf("the first writing: %+v", res)
	}
	path := r.beside(t, 0, c.XMPSuffix)
	held := readAt(t, path)
	r.tags = []string{"hat"}
	for _, tc := range []struct {
		err    error
		reason string // "" is skipped
	}{
		{c.ErrDenied, api.MetaReadOnly},
		{c.ErrDiskFull, api.MetaDiskFull},
		{c.ErrChangedSince, ""},
	} {
		r.m.Files = refusingFiles{r.files, tc.err}
		res := r.write(t, xmpAgain, 0)
		skipped := tc.reason == "" && res.Skipped == 1 && res.Failed == 0
		failed := tc.reason != "" && res.Failed == 1 && res.Failures[0] == api.MetadataFailure{Path: path, Reason: tc.reason}
		if (!skipped && !failed) || res.Again != 0 || res.Step != 0 {
			t.Errorf("%v: %+v", tc.err, res)
		}
		if got := readAt(t, path); !bytes.Equal(got, held) {
			t.Errorf("%v: the file changed:\n%s", tc.err, got)
		}
	}
}

// Doing a writing again writes the files of the pictures still there; the
// files of one deleted since are left, each named with its own path.
func TestRedoLeavesTheFilesOfAPictureThatIsGone(t *testing.T) {
	t.Parallel()
	r := newWritingRig(t)
	r.allowDelete(t, true)
	both := api.MetadataChoices{Sidecars: true, XMP: true, Tags: true}
	if res := r.write(t, both, 1, 2); res.Written != 4 {
		t.Fatalf("written: %+v", res)
	}
	if res := r.turn(t, true); res.Done != 4 {
		t.Fatalf("undone: %+v", res)
	}
	must(t, r.m.Lib.MarkDeleted(tctx, []c.FileID{r.ids[r.rels[2]]}, time.Now()))

	res := r.turn(t, false)
	want := []api.UndoLeft{
		{Path: r.beside(t, 2, c.AppMetaSuffix), Reason: api.UndoFileChanged},
		{Path: r.beside(t, 2, c.XMPSuffix), Reason: api.UndoFileChanged},
	}
	if res.Done != 2 || len(res.Left) != 2 || !slices.Contains(res.Left, want[0]) || !slices.Contains(res.Left, want[1]) {
		t.Errorf("done again: %+v, want 2 and left %v", res, want)
	}
	for picture, there := range map[int]bool{1: true, 2: false} {
		for _, suffix := range []string{c.AppMetaSuffix, c.XMPSuffix} {
			if path := r.beside(t, picture, suffix); apptest.Exists(path) != there {
				t.Errorf("%s is there: %v, want %v", filepath.Base(path), !there, there)
			}
		}
	}
}

// A sequence's scope is its confirmed steps in their order, without the
// ones only offered, and the sequence itself with those steps.
func TestASequencesScopeIsItsConfirmedSteps(t *testing.T) {
	t.Parallel()
	r := newSeqRig(t)
	file := func(i int) c.FileID { return r.ids[r.rels[i]] }
	id, err := r.m.Lib.MakeSequence(tctx, 0, c.Sequence{
		Name: "mage", State: c.SequenceConfirmed, FoundBy: c.FoundByOwner,
		Steps: []c.SequenceStep{{File: file(9)}, {File: file(5)}, {File: file(13), Offered: true}, {File: file(1)}},
	})
	must(t, err)
	tg, err := r.m.TargetsOf(tctx, api.MetadataScope{Sequence: int64(id)})
	must(t, err)
	if want := []c.FileID{file(9), file(5), file(1)}; !slices.Equal(tg.pictures, want) || len(tg.seqs) != 1 || len(tg.seqs[0].Steps) != 3 {
		t.Errorf("the pictures %v, want %v; the sequences %+v", tg.pictures, want, tg.seqs)
	}
	plan, err := NewMetadataService(r.m).Plan(api.MetadataScope{Sequence: int64(id)})
	must(t, err)
	if plan.SequenceName != "mage" || plan.Pictures != 3 || plan.Sequences != 1 || plan.SequenceFiles.New != 1 {
		t.Errorf("the plan: %+v", plan)
	}
}

// Nothing is written for a sequence that is gone, not confirmed, or left
// with one confirmed step.
func TestASequenceWithNothingToWriteIsRefused(t *testing.T) {
	t.Parallel()
	r := newSeqRig(t)
	made := func(state c.SequenceState, offered bool, first int) int64 {
		id, err := r.m.Lib.MakeSequence(tctx, 0, c.Sequence{
			Name: "mage", State: state, FoundBy: c.FoundByOwner,
			Steps: []c.SequenceStep{{File: r.ids[r.rels[first]]}, {File: r.ids[r.rels[first+4]], Offered: offered}},
		})
		must(t, err)
		return int64(id)
	}
	for _, tc := range []struct {
		what   string
		id     int64
		reason string
	}{
		{"one that is gone", 9999, api.ReasonSequenceUnknown},
		{"one only suggested", made(c.SequenceSuggested, false, 1), api.ReasonMetadataNothing},
		{"one with a single confirmed step", made(c.SequenceConfirmed, true, 9), api.ReasonMetadataNothing},
	} {
		_, err := r.m.TargetsOf(tctx, api.MetadataScope{Sequence: tc.id})
		apptest.WantReason(t, tc.what, err, tc.reason)
	}
}

// Several writings of one file are undone one after the other, each to
// what the file held before it, and done again the same way: down to
// another program's file the first was merged into.
func TestEachWritingAgainIsUndoneToWhatItReplaced(t *testing.T) {
	t.Parallel()
	r := newWritingRig(t)
	path := r.beside(t, 0, c.XMPSuffix)
	must(t, os.WriteFile(path, []byte(ratedXMP), 0o644))
	r.allowDelete(t, true)
	held := [][]byte{readAt(t, path)}
	for _, tag := range []string{"coat", "hat", "scarf"} {
		r.tags = []string{tag}
		if res := r.write(t, api.MetadataChoices{XMP: true, MergeXMP: true, Tags: true, Again: true}, 0); res.Written+res.Again != 1 {
			t.Fatalf("written with %s: %+v", tag, res)
		}
		held = append(held, readAt(t, path))
	}
	steps, err := r.m.Lib.Steps(tctx, c.UndoKeep)
	must(t, err)
	for i, st := range steps { // newest first
		paths, err := r.m.Lib.StepPaths(tctx, st.ID)
		must(t, err)
		res, err := r.m.TurnMetadata(tctx, st, paths, true)
		must(t, err)
		if want := held[len(steps)-1-i]; res.Done != 1 || len(res.Left) != 0 || !bytes.Equal(readAt(t, path), want) {
			t.Fatalf("undo %d: %+v, the file holds\n%s\nwant\n%s", i+1, res, readAt(t, path), want)
		}
	}
}

// mergeAgain merges into another program's XMP files and writes the app's own
// again.
var mergeAgain = api.MetadataChoices{XMP: true, MergeXMP: true, Tags: true, Again: true}

// Another program's file an undo put back is theirs, not the app's own: a
// redo sends it to the recycle bin again, which needs deleting to be allowed,
// and never writes over it in place.
func TestTheirsPutBackByAnUndoIsTheirsAgain(t *testing.T) {
	t.Parallel()
	r := newWritingRig(t)
	path := r.beside(t, 0, c.XMPSuffix)
	must(t, os.WriteFile(path, []byte(ratedXMP), 0o644))
	r.allowDelete(t, true)
	if res := r.write(t, mergeAgain, 0); res.Written != 1 {
		t.Fatalf("merged into theirs: %+v", res)
	}
	merged := readAt(t, path)
	if res := r.turn(t, true); res.Done != 1 || string(readAt(t, path)) != ratedXMP {
		t.Fatalf("undone: %+v, the file holds\n%s", res, readAt(t, path))
	}
	if recs, err := r.m.Lib.WrittenFiles(tctx, []string{path}); err != nil || len(recs) != 0 {
		t.Errorf("their file is recorded as the app's: %+v, %v", recs, err)
	}
	r.allowDelete(t, false)
	if res := r.turn(t, false); res.Reason != api.UndoDeleteOff || string(readAt(t, path)) != ratedXMP {
		t.Errorf("done again with deleting off: %+v, the file holds\n%s", res, readAt(t, path))
	}
	r.allowDelete(t, true)
	binned := len(r.files.Trashed)
	if res := r.turn(t, false); res.Done != 1 || !bytes.Equal(readAt(t, path), merged) {
		t.Errorf("done again: %+v, the file holds\n%s", res, readAt(t, path))
	}
	if len(r.files.Trashed) != binned+1 {
		t.Errorf("their file did not go to the recycle bin: %v", r.files.Trashed[binned:])
	}
}

// A file the app wrote and another program changed is theirs. Undoing the
// writing that merged into it puts their change back; undoing the first
// writing then leaves the file and says so.
func TestAnUndoLeavesTheAppsFileAnotherProgramChanged(t *testing.T) {
	t.Parallel()
	r := newWritingRig(t)
	r.allowDelete(t, true)
	if res := r.write(t, mergeAgain, 0); res.Written != 1 {
		t.Fatalf("the first writing: %+v", res)
	}
	path := r.beside(t, 0, c.XMPSuffix)
	changed := bytes.Replace(readAt(t, path), []byte("coat"), []byte("a long coat"), 1)
	must(t, os.WriteFile(path, changed, 0o644))
	r.tags = []string{"hat"}
	if res := r.write(t, mergeAgain, 0); res.Written != 1 {
		t.Fatalf("merged into the changed file: %+v", res)
	}
	steps, err := r.m.Lib.Steps(tctx, c.UndoKeep)
	must(t, err)
	if len(steps) != 2 {
		t.Fatalf("steps: %+v", steps)
	}
	binned := len(r.files.Trashed)
	for i, want := range []api.UndoResult{{Done: 1}, {Left: []api.UndoLeft{{Path: path, Reason: api.UndoFileChanged}}}} {
		paths, err := r.m.Lib.StepPaths(tctx, steps[i].ID)
		must(t, err)
		res, err := r.m.TurnMetadata(tctx, steps[i], paths, true)
		must(t, err)
		if res.Done != want.Done || !slices.Equal(res.Left, want.Left) || !bytes.Equal(readAt(t, path), changed) {
			t.Fatalf("undo %d: %+v, want %+v; the file holds\n%s", i+1, res, want, readAt(t, path))
		}
	}
	if len(r.files.Trashed) != binned {
		t.Errorf("the recycle bin took %v", r.files.Trashed[binned:])
	}
}

// Doing a writing again writes the files its step wrote and no other: not the
// app's own files the first run skipped, though their pictures are the
// step's.
func TestRedoWritesOnlyTheFilesOfItsStep(t *testing.T) {
	t.Parallel()
	r := newWritingRig(t)
	r.allowDelete(t, true)
	if res := r.write(t, api.MetadataChoices{Sidecars: true, Tags: true}, 1); res.Written != 1 {
		t.Fatalf("a sidecar of the first: %+v", res)
	}
	if res := r.write(t, api.MetadataChoices{XMP: true, Tags: true}, 2); res.Written != 1 {
		t.Fatalf("an XMP file of the second: %+v", res)
	}
	if res := r.write(t, api.MetadataChoices{Sidecars: true, XMP: true, Tags: true}, 1, 2); res.Written != 2 || res.Skipped != 2 {
		t.Fatalf("both of both: %+v", res)
	}
	skipped := []string{r.beside(t, 1, c.AppMetaSuffix), r.beside(t, 2, c.XMPSuffix)}
	written := []string{r.beside(t, 1, c.XMPSuffix), r.beside(t, 2, c.AppMetaSuffix)}
	held := [][]byte{readAt(t, skipped[0]), readAt(t, skipped[1])}
	r.tags = []string{"hat"}
	for range 2 {
		if res := r.turn(t, true); res.Done != 2 || len(res.Left) != 0 {
			t.Fatalf("undone: %+v", res)
		}
		for _, path := range written {
			if apptest.Exists(path) {
				t.Errorf("%s stays after the undo", filepath.Base(path))
			}
		}
		if res := r.turn(t, false); res.Done != 2 || len(res.Left) != 0 {
			t.Fatalf("done again: %+v", res)
		}
		for i, path := range skipped {
			if !bytes.Equal(readAt(t, path), held[i]) || !apptest.Exists(written[i]) {
				t.Errorf("done again, %s was written over, or %s is not there", filepath.Base(path), filepath.Base(written[i]))
			}
		}
	}
}

// A file of the skipped kind that is gone since is not made by the redo.
func TestRedoMakesNoFileTheStepDidNotWrite(t *testing.T) {
	t.Parallel()
	r := newWritingRig(t)
	r.allowDelete(t, true)
	theirs := []string{r.beside(t, 1, c.AppMetaSuffix), r.beside(t, 2, c.XMPSuffix)}
	for _, path := range theirs {
		must(t, os.WriteFile(path, []byte("theirs"), 0o644))
	}
	if res := r.write(t, api.MetadataChoices{Sidecars: true, XMP: true, Tags: true}, 1, 2); res.Written != 2 || res.Skipped != 2 {
		t.Fatalf("written: %+v", res)
	}
	if res := r.turn(t, true); res.Done != 2 {
		t.Fatalf("undone: %+v", res)
	}
	for _, path := range theirs {
		must(t, os.Remove(path))
	}
	if res := r.turn(t, false); res.Done != 2 || len(res.Left) != 0 {
		t.Errorf("done again: %+v", res)
	}
	for _, path := range theirs {
		if apptest.Exists(path) {
			t.Errorf("the redo made %s", filepath.Base(path))
		}
	}
}

// The file of the second of two sequences of one name, written alone as the
// first's place was taken, is written again at its own path.
func TestRedoWritesASequencesFileWhereItWas(t *testing.T) {
	t.Parallel()
	r := newWritingRig(t)
	r.allowDelete(t, true)
	_, err := r.m.Lib.MakeSequence(tctx, 0, c.Sequence{
		Name: "knight", State: c.SequenceConfirmed, FoundBy: c.FoundByOwner,
		Steps: []c.SequenceStep{{File: r.ids[r.rels[8]]}, {File: r.ids[r.rels[12]]}},
	})
	must(t, err)
	dir := filepath.Dir(r.beside(t, 0, ""))
	plain := filepath.Join(dir, "knight"+c.SequenceFileSuffix)
	must(t, os.WriteFile(plain, []byte("theirs"), 0o644))
	if res := r.write(t, api.MetadataChoices{SequenceFiles: true}, 0, 8); res.Written != 1 || res.Skipped != 1 {
		t.Fatalf("written: %+v", res)
	}
	apart, err := filepath.Glob(filepath.Join(dir, "knight *"+c.SequenceFileSuffix))
	must(t, err)
	if len(apart) != 1 {
		t.Fatalf("the second's file: %v", apart)
	}
	if res := r.turn(t, true); res.Done != 1 {
		t.Fatalf("undone: %+v", res)
	}
	must(t, os.Remove(plain))
	if res := r.turn(t, false); res.Done != 1 || len(res.Left) != 0 {
		t.Errorf("done again: %+v", res)
	}
	if !apptest.Exists(apart[0]) || apptest.Exists(plain) {
		t.Errorf("written again: %s there %v, %s there %v", filepath.Base(apart[0]), apptest.Exists(apart[0]), filepath.Base(plain), apptest.Exists(plain))
	}
}
