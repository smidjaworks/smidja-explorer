package app

import (
	"encoding/json"
	"reflect"
	"testing"
	"time"

	"reflib/internal/api"
	"reflib/internal/library/memlib"
	"reflib/internal/platform"
	"reflib/internal/vectors"

	c "reflib/internal/contracts"
)

// seqLib is a core over one library folder with the sequences' job and
// service, and no background running.
type seqLib struct {
	core *Core
	job  *Sequences
	api  *SequenceService
	dir  string
	ids  map[string]c.FileID
}

func newSeqLib(t *testing.T) *seqLib {
	t.Helper()
	s := &seqLib{dir: t.TempDir(), ids: map[string]c.FileID{}}
	s.core = NewCore(memlib.New(), platform.NewFake(), platform.NewFake())
	s.job = NewSequences(s.core)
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
	s := newSeqLib(t)
	s.images(t, map[string]int{"knight_02.png": 1, "knight_01.png": 0, "knight_final.png": 3, "123_p1.png": 400, "123_p0.png": 900, "photo.png": 0})
	s.pass(t)
	knight := s.of(t, "knight_01.png")
	if knight == nil || knight.State != api.SequenceSuggested || knight.Name != "knight" {
		t.Fatalf("knight: %+v", knight)
	}
	if got := stepNames(knight); !reflect.DeepEqual(got, []string{"knight_01.png", "knight_02.png", "knight_final.png"}) {
		t.Errorf("knight's steps: %v", got)
	}
	if !reflect.DeepEqual(knight.FoundBy, []string{"name", "time"}) || knight.Steps[2].Role != api.RoleFinal {
		t.Errorf("knight: %+v", knight)
	}
	post := s.of(t, "123_p0.png")
	if post == nil || !reflect.DeepEqual(stepNames(post), []string{"123_p0.png", "123_p1.png"}) {
		t.Fatalf("the post's pages: %+v", post)
	}
	s.pass(t)
	if again := s.of(t, "knight_01.png"); again.ID != knight.ID {
		t.Errorf("a pass that finds the same made it again: %d, was %d", again.ID, knight.ID)
	}
	must(t, s.api.NotSequence(post.ID))
	must(t, s.api.Confirm(knight.ID))
	s.images(t, map[string]int{"knight_03.png": 2})
	s.pass(t)
	if s.of(t, "123_p0.png") != nil {
		t.Error("Not a sequence was suggested again")
	}
	knight = s.of(t, "knight_01.png")
	if knight.State != api.SequenceConfirmed || len(knight.Steps) != 4 || !knight.Steps[3].Offered || knight.Steps[3].Row.Name != "knight_03.png" {
		t.Errorf("a picture that fits a confirmed sequence is offered after its steps: %+v", knight)
	}
}

func TestAWalkOfAWholeFolderHasEveryFolderLookedAt(t *testing.T) {
	s := newSeqLib(t)
	s.job.all = false
	s.images(t, map[string]int{"knight_01.png": 0, "knight_02.png": 1})
	s.job.Due(nil)
	must(t, s.job.pass(tctx))
	if s.of(t, "knight_01.png") == nil {
		t.Error("a walk that names no folders looked at none")
	}
}

func TestTheJobReadsTheImageVectors(t *testing.T) {
	s := newSeqLib(t)
	s.core.Vectors = vectors.NewMemory()
	must(t, s.core.Lib.PutModel(tctx, c.InstalledModel{ID: "siglip", Role: c.RoleEmbedderImage, Manifest: json.RawMessage(`{}`), State: c.ModelReady}))
	must(t, s.core.Lib.SetActive(tctx, c.RoleEmbedderImage, "siglip"))
	s.images(t, map[string]int{"a.png": 0, "b.png": 2, "c.png": 3})
	for name, v := range map[string][]float32{"a.png": {1, 0.1}, "b.png": {1, 0.2}, "c.png": {0.1, 1}} {
		must(t, s.core.Vectors.PutVector(tctx, "siglip", s.ids[name], c.ViewRef{}, v))
	}
	s.pass(t)
	got := s.of(t, "a.png")
	if got == nil || !reflect.DeepEqual(stepNames(got), []string{"a.png", "b.png"}) || !reflect.DeepEqual(got.FoundBy, []string{"time", "likeness"}) {
		t.Fatalf("by likeness and time: %+v", got)
	}
}

func TestMakingASequenceByHand(t *testing.T) {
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
	rows, err := s.core.rows(tctx, []c.FileID{s.ids["knight_final.png"], s.ids["other.png"]})
	must(t, err)
	want := &api.SequenceMark{ID: seq.ID, Name: "knight", Step: 3, Steps: 3, Role: api.RoleShading, State: api.SequenceConfirmed}
	if !reflect.DeepEqual(rows[0].Sequence, want) || rows[1].Sequence != nil {
		t.Errorf("the rows' marks: %+v, %+v", rows[0].Sequence, rows[1].Sequence)
	}
	undo := NewUndoService(s.core)
	_, err = undo.Undo()
	must(t, err)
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
