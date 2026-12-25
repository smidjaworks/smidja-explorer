package app

import (
	"context"
	"slices"
	"testing"
	"time"

	"reflib/internal/api"
	"reflib/internal/classify"

	c "reflib/internal/contracts"
)

// What an answer for a face makes again (ADR 0070 §5): nothing on the
// caller's path, and no one's suggestions are lost while the fit and the
// groups follow in the background.

// threePeople is three persons, each confirmed on five pictures of one
// face with three more the match suggests.
type threePeople struct {
	r    *modelRig
	cl   *Classifier
	svc  *FacesService
	tags [3]c.TagID
	of   [3][]c.FileID
}

func newThreePeople(t *testing.T) threePeople {
	t.Helper()
	r, cl := matchRig(t, 120)
	r.core.UseFaceGroups()
	v := threePeople{r: r, cl: cl, svc: NewFacesService(r.core)}
	one := r.oneFace(t, 24)
	for i, name := range []string{"anna", "bea", "cyd"} {
		v.of[i] = one[i*8 : i*8+8]
		v.tags[i] = r.person(t, name, v.of[i][:5]...)
	}
	r.drain(t)
	var others []c.FileID
	for _, f := range r.files {
		if !slices.Contains(one, f) {
			others = append(others, f)
		}
	}
	must(t, r.vecs.DeleteFileVectors(tctx, others))
	for i := range v.tags {
		r.facesOf(t, i, v.of[i]...)
	}
	must(t, cl.pass(tctx))
	must(t, cl.pass(tctx))
	must(t, r.core.FaceGroups.Refresh(tctx))
	return v
}

// A face one person holds said to be another's is the other's at once, with
// nothing made again on the caller's path, and still after the groups are
// made again from what is stored.
func TestAFaceSaidAnothersIsTheirsAtOnce(t *testing.T) {
	t.Parallel()
	cases := map[string]func(v threePeople, f c.FileID, tag int64) error{
		"in the photo": func(v threePeople, f c.FileID, tag int64) error {
			return NewTagService(v.r.core).SetFace(int64(f), tag, v.box(t, f), "yes")
		},
		"on the people page": func(v threePeople, f c.FileID, tag int64) error {
			_, err := v.svc.Answer(refsOf([]c.FileID{f}), tag, "yes")
			return err
		},
	}
	for name, answer := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			v := newThreePeople(t)
			f := v.of[0][0]
			must(t, answer(v, f, int64(v.tags[0]))) // said, not only picked
			reads := v.counting()
			must(t, answer(v, f, int64(v.tags[1])))
			if *reads != 0 {
				t.Errorf("the answer read the census %d times", *reads)
			}
			theirs := func(when string) {
				ref := refsOf([]c.FileID{f})[0]
				for i, want := range []bool{false, true} {
					page := pageOf(t, v.svc, api.FaceSet{Kind: api.FaceSetPerson, Tag: int64(v.tags[i])})
					if slices.Contains(page, ref) != want {
						t.Errorf("%s: the face among person %d's: %v, want %v", when, i, !want, want)
					}
				}
			}
			theirs("at once")
			if !v.matching(t, 0) || !v.matching(t, 1) {
				t.Error("both persons' examples changed, and one is not being matched")
			}
			must(t, v.r.core.FaceGroups.Refresh(tctx))
			theirs("made again")
		})
	}
}

func (v threePeople) waiting(t *testing.T) [3]int {
	t.Helper()
	got, err := v.svc.Overview()
	must(t, err)
	var out [3]int
	for _, p := range got.People {
		if i := slices.Index(v.tags[:], c.TagID(p.Tag)); i >= 0 {
			out[i] = p.Waiting
		}
	}
	return out
}

// suggestedFor are the faces waiting under a person, each with its score.
func (v threePeople) suggestedFor(t *testing.T, i int) map[c.FileID]float64 {
	t.Helper()
	page, err := v.svc.Faces(api.FaceSet{Kind: api.FaceSetWaiting, Tag: int64(v.tags[i])}, 0, 0)
	must(t, err)
	out := map[c.FileID]float64{}
	for _, f := range page.Faces {
		out[c.FileID(f.File.ID)] = f.Score
	}
	return out
}

// matching says whether the person's suggestions are being made again.
func (v threePeople) matching(t *testing.T, i int) bool {
	t.Helper()
	tags, err := v.svc.Matching()
	must(t, err)
	return slices.Contains(tags, int64(v.tags[i]))
}

// counting counts the reads of the census from here on.
func (v threePeople) counting() *int {
	n := new(int)
	read := v.r.core.FaceGroups.census
	v.r.core.FaceGroups.census = func(ctx context.Context) (*faceCensus, error) {
		*n++
		return read(ctx)
	}
	return n
}

// box is the box of the one face of a picture.
func (v threePeople) box(t *testing.T, f c.FileID) api.FaceBox {
	t.Helper()
	return api.FaceBox(v.r.facesIn(t, f)[0].Box())
}

// A Yes or a No for one suggested face, from the viewer or the People
// page: the face leaves the person's suggested at once and nothing is
// made again on the caller's path; the person's other suggestions and
// everyone else's stay, right after the answer, while the fit is due,
// after the fit and after the groups are made again from it. The person
// is among those being matched until then, and the scores shown at the
// end are the new fit's.
func TestAnAnswerForOneFaceKeepsEveryOtherSuggestion(t *testing.T) {
	t.Parallel()
	cases := map[string]func(v threePeople, f c.FileID) error{
		"not the person, in the photo": func(v threePeople, f c.FileID) error {
			return NewTagService(v.r.core).SetFace(int64(f), int64(v.tags[0]), v.box(t, f), "no")
		},
		"yes, in the photo": func(v threePeople, f c.FileID) error {
			return NewTagService(v.r.core).SetFace(int64(f), int64(v.tags[0]), v.box(t, f), "yes")
		},
		"reject on the people page": func(v threePeople, f c.FileID) error {
			_, err := v.svc.Answer(refsOf([]c.FileID{f}), int64(v.tags[0]), "no")
			return err
		},
		"confirm on the people page": func(v threePeople, f c.FileID) error {
			_, err := v.svc.Answer(refsOf([]c.FileID{f}), int64(v.tags[0]), "yes")
			return err
		},
	}
	for name, answer := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			v := newThreePeople(t)
			ev := &events{}
			v.r.core.FaceGroups.emit = ev.Add
			reads := v.counting()
			f := v.of[0][5]
			must(t, answer(v, f))
			if *reads != 0 || ev.Last(api.EvFacesChanged) != nil {
				t.Errorf("the answer read the census %d times and sent %v; want nothing made again", *reads, ev.Last(api.EvFacesChanged))
			}
			v.others(t, "at once", f)
			if !v.matching(t, 0) || v.matching(t, 1) {
				t.Error("after the answer anna is being matched and bea is not")
			}
			must(t, v.r.core.FaceGroups.Refresh(tctx)) // the job's own run, before the fit
			v.others(t, "made again before the fit", f)
			if !v.matching(t, 0) {
				t.Error("anna's fit is due and she is no longer being matched")
			}
			must(t, v.cl.pass(tctx))
			if !v.r.core.FaceGroups.soon.Load() || !v.r.core.FaceGroups.Kicked() {
				t.Error("the fit ended and did not ask for the groups soon")
			}
			v.others(t, "after the fit", f)
			if !v.matching(t, 0) {
				t.Error("anna's new suggestions are not read yet and she is no longer being matched")
			}
			must(t, v.r.core.FaceGroups.Refresh(tctx))
			v.others(t, "made again after the fit", f)
			if v.matching(t, 0) {
				t.Error("anna's suggestions are the new fit's and she is still being matched")
			}
			v.scoredByTheRules(t)
		})
	}
}

// others checks that the face answered left anna's suggested and that
// her other two and the three of each other person wait.
func (v threePeople) others(t *testing.T, when string, answered c.FileID) {
	t.Helper()
	for i := range v.tags {
		got := v.suggestedFor(t, i)
		want := v.of[i][5:]
		if i == 0 {
			want = slices.DeleteFunc(slices.Clone(want), func(f c.FileID) bool { return f == answered })
		}
		if _, still := got[answered]; still && i == 0 {
			t.Errorf("%s: the face answered is still suggested", when)
		}
		for _, f := range want {
			if _, ok := got[f]; !ok {
				t.Errorf("%s: person %d lost the suggestion of picture %d: %v", when, i, f, got)
			}
		}
	}
}

// scoredByTheRules checks each suggestion's score against the rule
// stored for its person now.
func (v threePeople) scoredByTheRules(t *testing.T) {
	t.Helper()
	rules, err := v.r.lib.ClassifierRules(tctx, sfaceID)
	must(t, err)
	for i, tag := range v.tags {
		at := slices.IndexFunc(rules, func(r c.ClassifierRule) bool { return r.Tag == tag })
		if at < 0 {
			t.Fatalf("person %d has no rule", i)
		}
		for f, score := range v.suggestedFor(t, i) {
			vecs, err := v.r.vecs.GetVectors(tctx, sfaceID, []c.FileID{f})
			must(t, err)
			if want := classify.FaceScore(rules[at], vecs[f][0].Vec); score < want-classify.Moved || score > want+classify.Moved {
				t.Errorf("person %d, picture %d: the score shown is %v, the rule's %v", i, f, score, want)
			}
		}
	}
}

// An answer taken back and a tag's switch regroup at once, and touch no
// one else's suggestions: the face a No was taken back for waits again,
// and a person switched off and on has its suggestions back once fitted.
func TestAnAnswerTakenBackAndTheSwitchLeaveTheOthersSuggestions(t *testing.T) {
	t.Parallel()
	v := newThreePeople(t)
	tags := NewTagService(v.r.core)
	f := v.of[0][5]
	must(t, tags.SetFace(int64(f), int64(v.tags[0]), v.box(t, f), "no"))
	must(t, tags.ClearFace(int64(f), int64(v.tags[0]), v.box(t, f)))
	if got := v.waiting(t); got != [3]int{3, 3, 3} {
		t.Errorf("after the No was taken back: %v suggested", got)
	}
	must(t, tags.SetByFace(int64(v.tags[1]), false))
	if got := v.waiting(t); got != [3]int{3, 0, 3} {
		t.Errorf("bea switched off: %v suggested", got)
	}
	must(t, v.cl.pass(tctx))
	must(t, tags.SetByFace(int64(v.tags[1]), true))
	if !v.matching(t, 1) {
		t.Error("bea is switched on and not being matched")
	}
	must(t, v.cl.pass(tctx))
	must(t, v.r.core.FaceGroups.Refresh(tctx))
	if got := v.waiting(t); got != [3]int{3, 3, 3} || v.matching(t, 1) {
		t.Errorf("bea fitted again: %v suggested, being matched %v", got, v.matching(t, 1))
	}
}

// An answer given while the groups are being made again, after their
// census was read, is not lost when the new census replaces the old.
func TestAnAnswerGivenWhileTheGroupsAreMadeIsKept(t *testing.T) {
	t.Parallel()
	v := newThreePeople(t)
	g := v.r.core.FaceGroups
	f := v.of[0][5]
	read := g.census
	g.census = func(ctx context.Context) (*faceCensus, error) {
		cen, err := read(ctx)
		g.census = read
		_, answered := v.svc.Answer(refsOf([]c.FileID{f}), int64(v.tags[0]), "no")
		must(t, answered)
		return cen, err
	}
	must(t, g.Refresh(tctx))
	v.others(t, "after the update that missed the answer", f)
	if !v.matching(t, 0) {
		t.Error("the answer came after the update began and anna is no longer being matched")
	}
}

// After a fit by face the job waits its short settle and not the minute.
func TestTheGroupsAreMadeSoonAfterAFit(t *testing.T) {
	t.Parallel()
	v := newThreePeople(t)
	g := v.r.core.FaceGroups
	g.Settle, g.SettleSoon = time.Hour, time.Millisecond
	g.Soon()
	if !g.settled(tctx, false) || g.soon.Load() {
		t.Error("the job did not settle soon after a fit")
	}
}
