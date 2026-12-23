package app

import (
	"maps"
	"testing"

	"reflib/internal/api"

	c "reflib/internal/contracts"
)

// pickRig is two files that each have a conflict between two artists, and
// a third artist no source named.
type pickRig struct {
	core  *Core
	svc   *ReviewService
	files []c.FileID
	tags  []c.TagID // the two candidates, then the other
	key   string
}

func newPickRig(t *testing.T) *pickRig {
	t.Helper()
	core, _, root := newCore(t)
	o := openRoot(t, core, root)
	must(t, core.Lib.SetLibrary(tctx, c.DirID(o.loc.Dir.ID), true)) // the review is of the library's files
	r := &pickRig{core: core, svc: NewReviewService(core), files: []c.FileID{c.FileID(o.rows[0].ID), c.FileID(o.rows[1].ID)}}
	for _, name := range []string{"Wlop", "Guweiz", "Ilya"} {
		id, err := core.Lib.PutTag(tctx, 0, c.Tag{Type: c.TagArtist, Name: name})
		must(t, err)
		r.tags = append(r.tags, id)
	}
	r.key = c.ReviewKey(r.tags[:2])
	out := make([]c.MergeOutput, len(r.files))
	for i, f := range r.files {
		out[i] = c.MergeOutput{File: f, Result: c.MergeResult{Review: []c.ReviewItem{{
			Kind: c.ReviewConflict, Type: c.TagArtist, Key: r.key, Score: 0.8,
			Candidates: []c.TagAssignment{
				{Tag: r.tags[0], Confidence: 0.8, Producers: []string{"wd"}},
				{Tag: r.tags[1], Confidence: 0.7, Producers: []string{"pixai"}},
			},
		}}}}
	}
	_, err := core.Lib.SaveMerges(tctx, out)
	must(t, err)
	r.wantOpen(t, 2)
	return r
}

// wantOpen fails unless the conflict is open on n files.
func (r *pickRig) wantOpen(t *testing.T, n int) {
	t.Helper()
	files, err := r.svc.GroupFiles(string(c.ReviewConflict), r.key)
	must(t, err)
	if len(files) != n {
		t.Errorf("the conflict is open on %d files, want %d", len(files), n)
	}
}

// states are the owner's answers on a file, by tag.
func (r *pickRig) states(t *testing.T, file c.FileID) map[c.TagID]c.TagState {
	t.Helper()
	got, err := r.core.Lib.Assignments(tctx, file)
	must(t, err)
	out := map[c.TagID]c.TagState{}
	for _, a := range got {
		out[a.Tag] = a.State
	}
	return out
}

// Pick answers a conflict on the files given (ADR 0045 §7): the tag chosen
// is confirmed and the others rejected, with Neither (0) all of them. The
// conflict closes there and stays on the other files, and the answer is one
// step, whose undo takes every state back.
func TestPickAnswersAConflictOnItsFiles(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		what     string
		chosen   int // in tags; -1 is Neither
		states   [2]c.TagState
		stepName string
	}{
		{"the first", 0, [2]c.TagState{c.TagConfirmed, c.TagRejected}, "Wlop"},
		{"the second", 1, [2]c.TagState{c.TagRejected, c.TagConfirmed}, "Guweiz"},
		{"neither", -1, [2]c.TagState{c.TagRejected, c.TagRejected}, ""},
	} {
		t.Run(tc.what, func(t *testing.T) {
			t.Parallel()
			r := newPickRig(t)
			chosen := int64(0)
			if tc.chosen >= 0 {
				chosen = int64(r.tags[tc.chosen])
			}
			before := r.svc.Seq()
			seq, err := r.svc.Pick([]int64{int64(r.files[0])}, r.key, chosen)
			must(t, err)
			if seq <= before {
				t.Errorf("answered at write %d, with the library at %d before", seq, before)
			}
			want := map[c.TagID]c.TagState{r.tags[0]: tc.states[0], r.tags[1]: tc.states[1]}
			if got := r.states(t, r.files[0]); !maps.Equal(got, want) {
				t.Errorf("the file's answers %v, want %v", got, want)
			}
			if got := r.states(t, r.files[1]); len(got) != 0 {
				t.Errorf("the file not asked about: %v", got)
			}
			r.wantOpen(t, 1)

			undo := newUndo(r.core)
			hist, err := undo.History(5)
			must(t, err)
			if len(hist.Steps) != 1 || hist.Undo.Action != "review.pick" || hist.Undo.Files != 1 || hist.Undo.Args[api.ValueTag] != tc.stepName {
				t.Errorf("the steps: %+v", hist.Steps)
			}
			mustTurn(t, undo.Undo, api.StepUndone)
			if got := r.states(t, r.files[0]); len(got) != 0 {
				t.Errorf("undone, the file's answers are %v", got)
			}
		})
	}
}

// A choice that is none of the conflict's candidates, and a key that is no
// conflict, are refused with nothing answered.
func TestPickRefusesWhatIsNotInTheConflict(t *testing.T) {
	t.Parallel()
	r := newPickRig(t)
	for _, tc := range []struct {
		what   string
		key    string
		chosen c.TagID
	}{
		{"a tag that is no candidate", r.key, r.tags[2]},
		{"an unsure tag's key", c.ReviewKey(r.tags[:1]), r.tags[0]},
		{"neither of a new name", "wlop", 0},
	} {
		_, err := r.svc.Pick([]int64{int64(r.files[0])}, tc.key, int64(tc.chosen))
		wantReason(t, tc.what, err, api.ReasonReviewPick)
	}
	if got := r.states(t, r.files[0]); len(got) != 0 {
		t.Errorf("a refused pick answered %v", got)
	}
	r.wantOpen(t, 2)
	if steps, err := r.core.Lib.Steps(tctx, 5); err != nil || len(steps) != 0 {
		t.Errorf("the steps: %+v, %v", steps, err)
	}
}
