package app

import (
	"fmt"
	"path/filepath"
	"slices"
	"testing"

	"reflib/internal/api"
	"reflib/internal/conv"

	c "reflib/internal/contracts"
)

// personRig is the assistants' rig with a person, mira, recognised by
// face: confirmed on a.png, suggested by the match by face on more/d.png,
// with a Not sure item by face on more/e.png.
func personRig(t *testing.T) (*assistantRig, c.TagID) {
	t.Helper()
	r := newAssistantRig(t)
	r.scan(t, filepath.Join(r.root, "more"), "d.png", "e.png")
	mira, err := r.k.Lib.PutTag(tctx, 0, c.Tag{Type: c.TagPerson, Name: "Mira Hoshi"})
	must(t, err)
	must(t, r.k.Lib.SetTagByFace(tctx, 0, mira, true))
	must(t, r.k.Lib.SetState(tctx, 0, []c.FileID{r.ids["a.png"]}, mira, c.TagConfirmed))
	face := c.TagAssignment{Tag: mira, Confidence: 0.8, Producers: []string{c.ProducerFaceMatch}}
	unsure := c.ReviewItem{
		Kind: c.ReviewUnsure, Type: c.TagPerson, Key: c.ReviewKey([]c.TagID{mira}), Score: 0.5,
		Candidates: []c.TagAssignment{{Tag: mira, Confidence: 0.5, Producers: []string{c.ProducerFaceMatch}}},
	}
	_, err = r.k.Lib.SaveMerges(tctx, []c.MergeOutput{
		{File: r.ids["d.png"], Result: c.MergeResult{Assignments: []c.TagAssignment{face}, Review: []c.ReviewItem{}}},
		{File: r.ids["e.png"], Result: c.MergeResult{Assignments: []c.TagAssignment{}, Review: []c.ReviewItem{unsure}}},
	})
	must(t, err)
	return r, mira
}

// The window's search finds a person tagged or by face, and counts both
// for the strip (board 159).
func TestAPersonIsFoundByFaceInTheWindow(t *testing.T) {
	t.Parallel()
	r, mira := personRig(t)
	r.k.FacesReady = func() bool { return true }
	svc := NewLibraryService(r.k)
	res, err := svc.Query(tctx, api.Filter{Text: `person:"mira hoshi"`, Scope: api.ScopeLibrary})
	must(t, err)
	got := conv.Typed[c.FileID](res.IDs)
	slices.Sort(got)
	want := []c.FileID{r.ids["a.png"], r.ids["d.png"]}
	slices.Sort(want)
	if !slices.Equal(got, want) {
		t.Errorf("found %v, want %v", got, want)
	}
	if p := res.Search.People; len(p) != 1 || p[0].Tag != int64(mira) || p[0].Faces != api.PersonFacesOn ||
		p[0].Tagged != 1 || p[0].ByFace != 1 || p[0].Unsure != 1 {
		t.Errorf("the person searched: %+v", p)
	}
	only, err := svc.Query(tctx, api.Filter{Text: `person:"mira hoshi" -tag:"mira hoshi"`, Scope: api.ScopeLibrary})
	must(t, err)
	if !slices.Equal(only.IDs, []int64{int64(r.ids["d.png"])}) {
		t.Errorf("only by face: %v", only.IDs)
	}
	out, err := svc.Query(tctx, api.Filter{Text: `-person:"mira hoshi"`, Scope: api.ScopeLibrary})
	must(t, err)
	if slices.Contains(out.IDs, int64(r.ids["a.png"])) || slices.Contains(out.IDs, int64(r.ids["d.png"])) {
		t.Errorf("a minus keeps the person's files: %v", out.IDs)
	}
}

// Without the face models, or with the switch off, the tag alone, and the
// state says why; a name no person has is told apart (board 159, Q6).
func TestAPersonIsFoundByTheTagAloneWithoutFaces(t *testing.T) {
	t.Parallel()
	r, mira := personRig(t)
	svc := NewLibraryService(r.k)
	res, err := svc.Query(tctx, api.Filter{Text: `person:"mira hoshi"`, Scope: api.ScopeLibrary})
	must(t, err)
	if !slices.Equal(res.IDs, []int64{int64(r.ids["a.png"])}) {
		t.Errorf("without the models: %v", res.IDs)
	}
	if p := res.Search.People; len(p) != 1 || p[0].Faces != api.PersonNoModels {
		t.Errorf("without the models: %+v", p)
	}
	r.k.FacesReady = func() bool { return true }
	must(t, r.k.Lib.SetTagByFace(tctx, 0, mira, false))
	res, err = svc.Query(tctx, api.Filter{Text: `person:"mira hoshi"`, Scope: api.ScopeLibrary})
	must(t, err)
	if p := res.Search.People; len(res.IDs) != 1 || len(p) != 1 || p[0].Faces != api.PersonFacesOff {
		t.Errorf("the switch off: %v, %+v", res.IDs, p)
	}
	res, err = svc.Query(tctx, api.Filter{Text: `person:sunset`, Scope: api.ScopeLibrary})
	must(t, err)
	if len(res.IDs) != 0 || !slices.Equal(res.Search.UnknownPeople, []string{"sunset"}) || len(res.Search.UnknownTags) != 0 {
		t.Errorf("a name no person has: %v, %+v", res.IDs, res.Search)
	}
}

// The assistants and smidja read person: as the tag alone: no face match
// leaves the window (ADR 0065 §1, board 159 Q8).
func TestAnAssistantFindsAPersonByTheTagAlone(t *testing.T) {
	t.Parallel()
	r, _ := personRig(t)
	r.k.FacesReady = func() bool { return true }
	out, code := r.call(t, "search", map[string]any{"query": `person:"mira hoshi"`})
	if code != "" {
		t.Fatalf("search failed: %s", code)
	}
	if total := fmt.Sprint(out["total"]); total != "1" {
		t.Errorf("the assistant found %s files, want the one tagged: %v", total, out)
	}
	q, _, found, err := r.k.TagFilterQuery(tctx, api.Filter{Text: `person:"mira hoshi"`, Scope: api.ScopeLibrary})
	must(t, err)
	if !found || len(q.People)+len(q.NoPeople)+len(q.FaceUnsure) != 0 || len(q.TagSets) != 1 {
		t.Errorf("the assistants' query: %+v", q)
	}
}

// A row's match: tagged, by face with the face's score and box, or both
// when the face scores as high as a face alone suggests.
func TestARowSaysHowThePersonWasFound(t *testing.T) {
	t.Parallel()
	const mira = c.TagID(7)
	ev := func(file c.FileID, score int) c.Evidence {
		return c.Evidence{
			File: file, Producer: c.ProducerFaceMatch, Model: "centroid:sface", Kind: c.EvidenceTagScores,
			Payload: fmt.Appendf(nil, `{"t":[%d],"s":[%d],"b":[[0.1,0.2,0.3,0.4]]}`, mira, score),
		}
	}
	rows := personRows{
		confirmed: map[c.FileID][]c.TagID{1: {mira}, 2: {mira}},
		suggested: map[c.FileID][]c.TagID{3: {mira}},
		evidence:  map[c.FileID][]c.Evidence{2: {ev(2, 930)}, 3: {ev(3, 840)}, 4: {ev(4, 900)}},
	}
	for _, tc := range []struct {
		file         c.FileID
		tagged, face bool
		score        float64
	}{{1, true, false, 0}, {2, true, true, 0.93}, {3, false, true, 0.84}} {
		got, ok := rows.match(tc.file, []c.TagID{mira}, "sface", 0.71)
		if !ok || got.Tagged != tc.tagged || got.Face != tc.face || got.Score != tc.score {
			t.Errorf("file %d: %+v", tc.file, got)
		}
		if tc.face && got.Box != (api.FaceBox{X: 0.1, Y: 0.2, W: 0.3, H: 0.4}) {
			t.Errorf("file %d: the box %+v", tc.file, got.Box)
		}
	}
	if _, ok := rows.match(4, []c.TagID{mira}, "sface", 0.71); ok {
		t.Error("a face match without the suggestion or the tag counts")
	}
}
