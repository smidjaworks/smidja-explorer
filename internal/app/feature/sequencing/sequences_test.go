package sequencing

import (
	"context"
	"encoding/json"
	"errors"
	"path/filepath"
	"reflect"
	"testing"
	"time"

	"reflib/internal/api"
	"reflib/internal/library/memlib"
	"reflib/internal/sequences"
	"reflib/internal/sequences/seqtest"
	"reflib/internal/vectors"

	c "reflib/internal/contracts"
)

// seqLib is the sequencing over a base on one library folder, with the
// sequences' job and service, and no background running.
type seqLib struct {
	core *Sequencing
	job  *Sequences
	api  *SequenceService
	dir  string
	ids  map[string]c.FileID
}

func newSeqLib(t *testing.T) *seqLib {
	t.Helper()
	return newSeqLibWith(t, sequences.Rules{})
}

// newSeqLibWith is newSeqLib with the finders given.
func newSeqLibWith(t *testing.T, finders ...c.SequenceFinder) *seqLib {
	t.Helper()
	s := &seqLib{dir: t.TempDir(), ids: map[string]c.FileID{}}
	s.core = newSequencing(memlib.New())
	s.job = NewSequences(s.core, finders...)
	s.core.UseSequences(s.job)
	s.api = NewSequenceService(s.core)
	d, err := s.core.Lib.EnsureDir(tctx, s.dir)
	must(t, err)
	must(t, s.core.Lib.SetLibrary(tctx, d.ID, true))
	return s
}

// images lists images saved at the minutes given after a fixed time.
func (s *seqLib) images(t *testing.T, at map[string]int) {
	t.Helper()
	t0 := time.Unix(1_700_000_000, 0)
	var entries []c.ScanEntry
	for name, m := range at {
		when := t0.Add(time.Duration(m) * time.Minute)
		entries = append(entries, c.ScanEntry{Name: name, Kind: c.KindImage, Size: 9, CreatedAt: when, ModifiedAt: when})
	}
	must(t, s.core.Lib.UpsertScan(tctx, s.dir, entries))
	names, err := s.core.Lib.FileNames(tctx, s.dirID(t))
	must(t, err)
	for _, f := range names {
		s.ids[f.Name] = f.ID
	}
}

func (s *seqLib) dirID(t *testing.T) c.DirID {
	t.Helper()
	d, err := s.core.Lib.DirByPath(tctx, s.dir)
	must(t, err)
	return d.ID
}

// pass runs one pass of the job over every folder.
func (s *seqLib) pass(t *testing.T) {
	t.Helper()
	s.job.Due([]c.DirID{s.dirID(t)})
	must(t, s.job.pass(tctx))
}

// of is the sequence of a file by its name, as the UI gets it; nil for none.
func (s *seqLib) of(t *testing.T, name string) *api.Sequence {
	t.Helper()
	got, err := s.api.Of(int64(s.ids[name]))
	must(t, err)
	return got
}

// names are the names of a sequence's steps, in order.
func stepNames(seq *api.Sequence) []string {
	out := []string{}
	for _, st := range seq.Steps {
		out = append(out, st.Row.Name)
	}
	return out
}

func TestTheJobSuggestsAndLeavesWhatTheOwnerSaid(t *testing.T) {
	t.Parallel()
	s := newSeqLib(t)
	s.images(t, map[string]int{
		"knight_lines.png": 1, "knight_rough.png": 0, "knight_final.png": 3, "elf_sketch.png": 50, "elf_final.png": 52,
		"123_p1.png": 400, "123_p0.png": 900, "photo.png": 0,
	})
	s.pass(t)
	knight := s.of(t, "knight_rough.png")
	if knight == nil || knight.State != api.SequenceSuggested || knight.Name != "knight" {
		t.Fatalf("knight: %+v", knight)
	}
	if got := stepNames(knight); !reflect.DeepEqual(got, []string{"knight_rough.png", "knight_lines.png", "knight_final.png"}) {
		t.Errorf("knight's steps: %v", got)
	}
	if !reflect.DeepEqual(knight.FoundBy, []string{"name", "time"}) || knight.Steps[2].Role != api.RoleFinal {
		t.Errorf("knight: %+v", knight)
	}
	if s.of(t, "123_p0.png") != nil {
		t.Error("a post's pages alone are suggested")
	}
	s.pass(t)
	if again := s.of(t, "knight_rough.png"); again.ID != knight.ID {
		t.Errorf("a pass that finds the same made it again: %d, was %d", again.ID, knight.ID)
	}
	elf := s.of(t, "elf_sketch.png")
	must(t, s.api.NotSequence(elf.ID))
	must(t, s.api.Confirm(knight.ID))
	s.images(t, map[string]int{"knight_flats.png": 2})
	s.pass(t)
	if s.of(t, "elf_sketch.png") != nil {
		t.Error("Not a sequence was suggested again")
	}
	knight = s.of(t, "knight_rough.png")
	if knight.State != api.SequenceConfirmed || len(knight.Steps) != 4 || !knight.Steps[3].Offered || knight.Steps[3].Row.Name != "knight_flats.png" {
		t.Errorf("a picture that fits a confirmed sequence is offered after its steps: %+v", knight)
	}
}

func TestAPassReplacesWhatItIsNoLongerSureOf(t *testing.T) {
	t.Parallel()
	s := newSeqLib(t)
	s.images(t, map[string]int{"photo_01.png": 0, "photo_02.png": 1, "mine_a.png": 5, "mine_b.png": 6, "stray.png": 7})
	old := []c.FinderRef{{Name: "rules", Version: 1}}
	id := func(n string) c.FileID { return s.ids[n] }
	must(t, s.core.Lib.SaveFoundSequences(tctx, nil, []c.Sequence{{Name: "photo", FoundBy: "name,time", FoundWith: old, Steps: []c.SequenceStep{{File: id("photo_01.png")}, {File: id("photo_02.png")}}}}))
	mine, err := s.core.Lib.MakeSequence(tctx, 0, c.Sequence{Name: "mine", State: c.SequenceConfirmed, FoundBy: c.FoundByOwner, Steps: []c.SequenceStep{{File: id("mine_a.png")}, {File: id("mine_b.png")}}})
	must(t, err)
	must(t, s.core.Lib.SaveFoundSequences(tctx, nil, []c.Sequence{{ID: mine, Steps: []c.SequenceStep{{File: id("stray.png")}}}}))
	must(t, s.job.pass(tctx)) // at start: the folder was looked at by rules@1
	if s.of(t, "photo_01.png") != nil {
		t.Error("a weak suggestion of an older version is kept")
	}
	got := s.of(t, "mine_a.png")
	if got == nil || got.State != api.SequenceConfirmed || !reflect.DeepEqual(stepNames(got), []string{"mine_a.png", "mine_b.png"}) {
		t.Errorf("a confirmed sequence keeps its steps, and loses one offered no longer found: %+v", got)
	}
}

func TestAFolderDroppedMeanwhileDoesNotStopTheJob(t *testing.T) {
	t.Parallel()
	s := newSeqLib(t)
	s.job.stale = false
	s.images(t, map[string]int{"knight_rough.png": 0, "knight_final.png": 1})
	s.job.Due([]c.DirID{9999, s.dirID(t)})
	must(t, s.job.pass(tctx))
	if s.of(t, "knight_rough.png") == nil {
		t.Error("the folder after a dropped one was not looked at")
	}
}

func TestAWalkOfAWholeFolderHasEveryFolderLookedAt(t *testing.T) {
	t.Parallel()
	s := newSeqLib(t)
	s.job.stale = false
	s.images(t, map[string]int{"knight_rough.png": 0, "knight_final.png": 1})
	s.job.Due(nil)
	must(t, s.job.pass(tctx))
	if s.of(t, "knight_rough.png") == nil {
		t.Error("a walk that names no folders looked at none")
	}
}

func TestAFolderIsLookedAtAgainWhenAFinderChanges(t *testing.T) {
	t.Parallel()
	s := newSeqLib(t)
	s.images(t, map[string]int{"knight_rough.png": 0, "knight_final.png": 1})
	must(t, s.job.pass(tctx)) // at start: every folder, none looked at yet
	got, err := s.core.Lib.Sequence(tctx, c.SequenceID(s.of(t, "knight_rough.png").ID))
	must(t, err)
	rules := []c.FinderRef{{Name: "rules", Version: sequences.Rules{}.Version()}}
	if !reflect.DeepEqual(got.FoundWith, rules) {
		t.Errorf("found with %+v; want %+v", got.FoundWith, rules)
	}
	if due, err := s.core.Lib.SequenceDirsDue(tctx, rules); err != nil || len(due) != 0 {
		t.Errorf("due after a pass with the same finders: %v %v", due, err)
	}
	next := []c.FinderRef{{Name: "rules", Version: sequences.Rules{}.Version() + 1}}
	if due, err := s.core.Lib.SequenceDirsDue(tctx, next); err != nil || !reflect.DeepEqual(due, []c.DirID{s.dirID(t)}) {
		t.Errorf("due with a new version: %v %v", due, err)
	}
}

func TestTheFindersAreJoined(t *testing.T) {
	t.Parallel()
	s := newSeqLibWith(t)
	s.images(t, map[string]int{"knight_rough.png": 0, "knight_final.png": 1, "other.png": 300, "more.png": 600})
	fake := seqtest.Fake{Called: "fake", At: 3, Signals: "likeness", Sets: [][]c.FileID{
		{s.ids["knight_final.png"], s.ids["knight_rough.png"]}, {s.ids["other.png"], s.ids["more.png"]},
	}}
	s.job.finders, s.job.with = []c.SequenceFinder{sequences.Rules{}, fake}, sequences.Refs([]c.SequenceFinder{sequences.Rules{}, fake})
	s.pass(t)
	knight, other := s.of(t, "knight_rough.png"), s.of(t, "other.png")
	if knight == nil || other == nil {
		t.Fatalf("knight %+v, other %+v", knight, other)
	}
	if !reflect.DeepEqual(knight.FoundBy, []string{"name", "time", "likeness"}) || !reflect.DeepEqual(stepNames(knight), []string{"knight_rough.png", "knight_final.png"}) {
		t.Errorf("the same set by both: the first's order, the signals of both: %+v", knight)
	}
	seq, err := s.core.Lib.Sequence(tctx, c.SequenceID(knight.ID))
	must(t, err)
	if len(seq.FoundWith) != 2 || seq.FoundWith[1] != c.RefOf(fake) {
		t.Errorf("found with %+v", seq.FoundWith)
	}
	s.job.finders, s.job.with = s.job.finders[:1], s.job.with[:1]
	s.pass(t)
	if again := s.of(t, "knight_rough.png"); again.ID != knight.ID || !reflect.DeepEqual(again.FoundBy, []string{"name", "time"}) {
		t.Errorf("found again by one: the same sequence, its signals now: %+v", again)
	}
	if s.of(t, "other.png") != nil {
		t.Error("what only the finder taken away found is still suggested")
	}
}

func TestTheJobReadsTheImageVectors(t *testing.T) {
	t.Parallel()
	s := newSeqLib(t)
	s.core.Vectors = vectors.NewMemory()
	must(t, s.core.Lib.PutModel(tctx, c.InstalledModel{ID: "siglip", Role: c.RoleEmbedderImage, Manifest: json.RawMessage(`{}`), State: c.ModelReady}))
	must(t, s.core.Lib.SetActive(tctx, c.RoleEmbedderImage, "siglip"))
	s.images(t, map[string]int{"k_01.png": 0, "k_02.png": 2, "k_03.png": 3})
	for name, v := range map[string][]float32{"k_01.png": {1, 0}, "k_02.png": {0.95, 0.312}, "k_03.png": {0.1, 1}} {
		must(t, s.core.Vectors.PutVector(tctx, "siglip", s.ids[name], c.ViewRef{}, v))
	}
	s.pass(t)
	got := s.of(t, "k_01.png")
	if got == nil || !reflect.DeepEqual(stepNames(got), []string{"k_01.png", "k_02.png"}) || !reflect.DeepEqual(got.FoundBy, []string{"name", "time", "likeness"}) {
		t.Fatalf("by the name and likeness: %+v", got)
	}
}

func TestMakingASequenceByHand(t *testing.T) {
	t.Parallel()
	s := newSeqLib(t)
	s.images(t, map[string]int{"knight_rough.png": 0, "knight_lines.png": 60, "knight_final.png": 120, "other.png": 300})
	made, err := s.api.Make([]int64{int64(s.ids["knight_lines.png"]), int64(s.ids["knight_rough.png"]), int64(s.ids["knight_final.png"])})
	must(t, err)
	if made.Name != "knight" || made.Steps != 3 || made.Moved != 0 {
		t.Errorf("made: %+v", made)
	}
	seq := s.of(t, "knight_rough.png")
	if seq.State != api.SequenceConfirmed || seq.Steps[0].Role != api.RoleLines || seq.Steps[1].Role != api.RoleSketch {
		t.Errorf("the grid's order, the names' roles: %+v", seq)
	}
	must(t, s.api.Move(seq.ID, int64(s.ids["knight_rough.png"]), 0))
	must(t, s.api.SetRole(seq.ID, int64(s.ids["knight_final.png"]), api.RoleShading))
	seq = s.of(t, "knight_rough.png")
	if stepNames(seq)[0] != "knight_rough.png" || seq.Steps[2].Role != api.RoleShading {
		t.Errorf("after a move and a role: %+v", seq)
	}
	rows, err := s.core.Rows(tctx, []c.FileID{s.ids["knight_final.png"], s.ids["other.png"]})
	must(t, err)
	want := &api.SequenceMark{ID: seq.ID, Name: "knight", Step: 3, Steps: 3, Role: api.RoleShading, State: api.SequenceConfirmed}
	if !reflect.DeepEqual(rows[0].Sequence, want) || rows[1].Sequence != nil {
		t.Errorf("the rows' marks: %+v, %+v", rows[0].Sequence, rows[1].Sequence)
	}
	undoLast(t, s.core.Lib)
	if s.of(t, "knight_final.png").Steps[2].Role != api.RoleFinal {
		t.Error("the role was not undone")
	}
	if _, err := s.api.Make([]int64{int64(s.ids["other.png"])}); reason(err) != api.ReasonSequenceBad {
		t.Errorf("one picture: %v", err)
	}
	if err := s.api.Confirm(999); reason(err) != api.ReasonSequenceUnknown {
		t.Errorf("an unknown sequence: %v", err)
	}
}

func TestMadeNames(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		names []string
		want  string
	}{
		{[]string{"knight_01.png", "knight_02.png"}, "knight"},
		{[]string{"cape front.png", "cape back.png"}, "cape"},
		{[]string{"a.png", "b.png"}, "a"},
	} {
		if got := madeName(tc.names); got != tc.want {
			t.Errorf("%v: %q; want %q", tc.names, got, tc.want)
		}
	}
}

func TestTheFilmPicksAndAnswers(t *testing.T) {
	t.Parallel()
	s := newSeqLib(t)
	s.images(t, map[string]int{"knight_rough.png": 0, "knight_final.png": 1, "Other.png": 2, "another.png": 3})
	s.pass(t)
	knight := s.of(t, "knight_rough.png")
	rows, err := s.api.Pickable(knight.ID)
	must(t, err)
	if len(rows) != 2 || rows[0].Name != "another.png" || rows[1].Name != "Other.png" {
		t.Errorf("pickable: %+v", rows)
	}
	must(t, s.api.Add(knight.ID, []int64{rows[0].ID}))
	if again, err := s.api.Get(knight.ID); err != nil || len(again.Steps) != 3 {
		t.Errorf("after Add: %+v %v", again, err)
	}
	must(t, s.api.NotSequence(knight.ID))
	if gone, err := s.api.Get(knight.ID); err != nil || gone != nil {
		t.Errorf("a sequence gone: %+v %v", gone, err)
	}
}

func TestTheSequencesTabListsEverySuggestionTheSurestFirst(t *testing.T) {
	t.Parallel()
	s := newSeqLib(t)
	s.images(t, map[string]int{
		"knight_rough.png": 0, "knight_lines.png": 1, "knight_final.png": 3, "elf_sketch.png": 50, "elf_final.png": 52, "photo.png": 0,
	})
	s.pass(t)
	page, err := s.api.Suggested(tctx, api.SequenceQuery{}, 0, 0)
	must(t, err)
	if page.Total != 2 || page.All != 2 || len(page.Groups) != 2 || !reflect.DeepEqual(page.Folders, []api.SequenceFolder{{Path: s.dir, Count: 2}}) {
		t.Fatalf("the page: %+v", page)
	}
	for _, g := range page.Groups {
		if g.Folder != s.dir || (g.Sure != api.SureAlmost && g.Sure != api.SureLikely) || len(g.Sequence.Steps) < 2 {
			t.Errorf("a suggestion: %+v", g)
		}
	}
	if n, err := s.api.SuggestedCount(); err != nil || n != 2 {
		t.Errorf("the count: %d %v", n, err)
	}
	byName, err := s.api.Suggested(tctx, api.SequenceQuery{Sort: api.SequenceSortName, Desc: true}, 0, 1)
	must(t, err)
	if byName.Total != 2 || len(byName.Groups) != 1 || byName.Groups[0].Sequence.Name != "knight" {
		t.Errorf("by name, the last first, one: %+v", byName)
	}
	found, err := s.api.Suggested(tctx, api.SequenceQuery{Find: "ELF"}, 0, 0)
	must(t, err)
	if found.Total != 1 || found.All != 2 || found.Groups[0].Sequence.Name != "elf" {
		t.Errorf("found elf: %+v", found)
	}
	none, err := s.api.Suggested(tctx, api.SequenceQuery{Folder: filepath.Join(s.dir, "nowhere")}, 0, 0)
	must(t, err)
	if none.Total != 0 || len(none.Groups) != 0 || none.All != 2 {
		t.Errorf("another folder: %+v", none)
	}
	must(t, s.api.Confirm(page.Groups[0].Sequence.ID))
	if n, _ := s.api.SuggestedCount(); n != 1 {
		t.Errorf("after Confirm, %d left; want 1", n)
	}
}

// failing is a finder whose every look fails.
type failing struct{ err error }

func (failing) Name() string { return "failing" }
func (failing) Version() int { return 1 }
func (f failing) Find(context.Context, []c.SequencePicture, func(a, b c.FileID) bool) ([]c.FoundSequence, error) {
	return nil, f.err
}

// A finder's error stops the pass at its folder, and that folder and the
// ones after it are due again: the next pass, with a finder that works,
// looks at them without being told (docs/failure-paths.md).
func TestAFinderErrorPutsTheFoldersDueAgain(t *testing.T) {
	t.Parallel()
	s := newSeqLib(t)
	s.job.stale = false
	s.images(t, map[string]int{"knight_rough.png": 0, "knight_final.png": 1})
	boom := errors.New("boom")
	broken := []c.SequenceFinder{sequences.Rules{}, failing{boom}}
	s.job.finders, s.job.with = broken, sequences.Refs(broken)
	s.job.Due([]c.DirID{s.dirID(t)})
	if err := s.job.pass(tctx); !errors.Is(err, boom) {
		t.Fatalf("the pass: %v, want the finder's error", err)
	}
	if s.of(t, "knight_rough.png") != nil {
		t.Fatal("a folder was written from part of the finders")
	}
	working := []c.SequenceFinder{sequences.Rules{}}
	s.job.finders, s.job.with = working, sequences.Refs(working)
	must(t, s.job.pass(tctx))
	if s.of(t, "knight_rough.png") == nil {
		t.Error("the folder the error stopped at was not due again")
	}
}

// failsFor fails the look at the folder that holds a file of this name, and
// notes how often each folder was looked at, by its first file.
type failsFor struct {
	name  string
	looks map[string]int
}

func (*failsFor) Name() string { return "fails" }
func (*failsFor) Version() int { return 1 }
func (f *failsFor) Find(_ context.Context, pics []c.SequencePicture, _ func(a, b c.FileID) bool) ([]c.FoundSequence, error) {
	if len(pics) == 0 {
		return nil, nil
	}
	f.looks[pics[0].Name]++
	if pics[0].Name == f.name {
		return nil, errors.New("boom")
	}
	return nil, nil
}

// A folder looked at before whose pictures are the same is due again when a
// look at it fails, as after new vectors; so are the folders after it.
// Next time the one that failed is last, so it keeps no other waiting.
func TestAFailedFolderIsLookedAtAgainThoughNothingChanged(t *testing.T) {
	t.Parallel()
	finder := &failsFor{looks: map[string]int{}}
	s := newSeqLibWith(t, finder)
	s.job.stale = false
	var files []c.FileID
	for _, name := range []string{"a.png", "b.png"} {
		dir := filepath.Join(s.dir, name[:1])
		must(t, s.core.Lib.UpsertScan(tctx, dir, []c.ScanEntry{{Name: name, Kind: c.KindImage, Size: 9}}))
		d, err := s.core.Lib.DirByPath(tctx, dir)
		must(t, err)
		names, err := s.core.Lib.FileNames(tctx, d.ID)
		must(t, err)
		files = append(files, names[0].ID)
	}
	s.job.embedded(files)
	must(t, s.job.pass(tctx)) // both looked at once, their prints kept
	finder.name = "a.png"
	s.job.embedded(files)
	for range 2 {
		if err := s.job.pass(tctx); err == nil {
			t.Fatal("the pass over the failing folder ended well")
		}
	}
	if want := map[string]int{"a.png": 3, "b.png": 2}; !reflect.DeepEqual(finder.looks, want) {
		t.Errorf("looked %v, want %v: the failed folder again, after the one it kept waiting", finder.looks, want)
	}
	finder.name = ""
	must(t, s.job.pass(tctx))
	must(t, s.job.pass(tctx))
	if finder.looks["a.png"] != 4 || finder.looks["b.png"] != 2 {
		t.Errorf("looked %v; want the failed folder once more, then nothing", finder.looks)
	}
}
