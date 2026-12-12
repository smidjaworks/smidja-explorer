package app

import (
	"cmp"
	"context"
	"slices"

	"reflib/internal/api"
	"reflib/internal/classify"
	"reflib/internal/conv"
	"reflib/internal/faces"
	"reflib/internal/vectors"

	c "reflib/internal/contracts"
)

// The faces as the viewer and the tag's panel read them (board 147): a
// picture's faces with what is said or suggested for each, the faces a
// tag is recognised by, and the pictures with a face like one.

func errFaceNotRead() error {
	return fail(api.APIUnavailable, api.ReasonFaceNotRead, "This face has not been read by the face model", nil)
}

// FileFaces is what the detector found in a file, each face with the
// owner's answers for it, the tag of the picture that takes it as its
// example, and the tag the match by face suggests.
func (s *TagService) FileFaces(file int64) (api.FileFaces, error) {
	ctx := context.Background()
	id := c.FileID(file)
	out := api.FileFaces{State: api.FacesOff, Faces: []api.FileFace{}, NotFaces: []api.FaceBox{}, NotFacesMs: []int64{}}
	if _, err := s.core.File(ctx, id); err != nil {
		return out, err
	}
	asked, err := s.core.Lib.TagsByFace(ctx)
	if err != nil || len(asked) == 0 {
		return out, storeError(err, errFileUnknown())
	}
	m, _ := s.core.faceModels()
	if m.Detector == "" {
		out.State = api.FacesNoModel
		return out, nil
	}
	out.Detector, out.Recogniser = m.Detector, m.Recogniser
	found, err := markedFaces(ctx, s.core.Vectors, s.core.Lib, m.Detector, []c.FileID{id})
	if err != nil {
		return out, storeError(err, errFileUnknown())
	}
	failed, err := s.core.faceFailures(ctx, m, id)
	if err != nil {
		return out, err
	}
	ff, ok := found[id]
	if !ok {
		if code, gone := failed[m.Detector]; gone {
			out.State, out.Reason = api.FacesFailed, code
			return out, nil
		}
		out.State, err = s.core.notLooked(ctx, id)
		return out, err
	}
	out.State, out.Width, out.Height = api.FacesReady, ff.Width, ff.Height
	marks, err := s.core.Lib.FaceMarks(ctx, []c.FileID{id})
	if err != nil {
		return out, storeError(err, errFileUnknown())
	}
	out.NotFaces, out.NotFacesMs = notFaces(ff, marks[id])
	out.Faces, err = s.core.fileFaces(ctx, m, id, ff)
	if code, gone := failed[m.Recogniser]; gone && m.Recogniser != "" {
		out.Reason = code
		for i, face := range out.Faces {
			out.Faces[i].Failed = face.Counts && !face.Read
		}
	}
	return out, err
}

// faceFailures are the face models in their roles that failed on a file
// for good, each with its job's code.
func (k *Core) faceFailures(ctx context.Context, m FaceModels, file c.FileID) (map[string]string, error) {
	jobs, err := k.Lib.JobsFor(ctx, c.JobDescribe, []c.FileID{file})
	if err != nil {
		return nil, storeError(err, errFileUnknown())
	}
	out := map[string]string{}
	for _, j := range jobs {
		detector := j.Producer == c.ProducerFaceDetector && j.Model == m.Detector
		recogniser := j.Producer == c.ProducerFaceRecogniser && j.Model == m.Recogniser
		if j.State == c.JobFailed && (detector || recogniser) {
			out[j.Model] = j.LastError
		}
	}
	return out, nil
}

// notLooked says why the detector has not looked at a file: it is no
// photo by the detector's condition, or its turn has not come.
func (k *Core) notLooked(ctx context.Context, file c.FileID) (string, error) {
	role, ok := k.Models.Registry().FaceDetector()
	if !ok || role.When == nil || k.Describe == nil {
		return api.FacesWaiting, nil
	}
	answers, err := k.Describe.matches(ctx, role, conditionModel(k.Describe.running()), []c.FileID{file})
	if err != nil {
		return "", storeError(err, errFileUnknown())
	}
	if answers[file] == c.MatchNo {
		return api.FacesNotPhoto, nil
	}
	return api.FacesWaiting, nil
}

// notFaces are the boxes of a file's faces the owner marked not a face,
// by box, with when each was marked (Unix ms, 0 not known); a face drawn
// and taken away is none of them.
func notFaces(ff c.FileFaces, marks []c.FaceMark) ([]api.FaceBox, []int64) {
	boxes := []c.FaceBox{}
	for _, f := range ff.Faces {
		if f.Declined && !f.Drawn {
			boxes = append(boxes, f.Box())
		}
	}
	slices.SortFunc(boxes, func(a, b c.FaceBox) int { return c.FaceSpot{Box: a}.Compare(c.FaceSpot{Box: b}) })
	out, when := make([]api.FaceBox, len(boxes)), make([]int64, len(boxes))
	for i, b := range boxes {
		out[i] = api.FaceBox(b)
		if at := slices.IndexFunc(marks, func(m c.FaceMark) bool { return m.Marks(c.FaceNotFace, b) }); at >= 0 {
			when[i] = unixMs(marks[at].At)
		}
	}
	return out, when
}

// fileFaces are a looked-at file's faces for the UI, those declined left
// out.
func (k *Core) fileFaces(ctx context.Context, m FaceModels, file c.FileID, ff c.FileFaces) ([]api.FileFace, error) {
	answers, err := k.Lib.FileTagFaces(ctx, file)
	if err != nil {
		return nil, storeError(err, errFileUnknown())
	}
	marks, err := k.Lib.FaceMarks(ctx, []c.FileID{file})
	if err != nil {
		return nil, storeError(err, errFileUnknown())
	}
	r, err := k.faceReads(ctx, m, file)
	if err != nil {
		return nil, storeError(err, errFileUnknown())
	}
	taken, err := k.takenFaces(ctx, m, file, ff, answers, r)
	if err != nil {
		return nil, storeError(err, errFileUnknown())
	}
	counting := faces.CountingAt(ff.Faces, ff.Width, ff.Height, faces.Stored())
	out := make([]api.FileFace, 0, len(ff.Faces))
	for i, f := range ff.Faces {
		if f.Declined {
			continue
		}
		face := api.FileFace{
			Number: i + 1, Box: api.FaceBox(f.Box()), Score: f.Score,
			Counts: slices.Contains(counting, i), Read: r.read[i+1], Answers: []api.FaceAnswer{},
			Drawn: f.Drawn, ByBox: f.Drawn && byBox(marks[file], f.Box()),
		}
		for _, a := range answers {
			if a.Box.SameFace(f.Box()) {
				face.Answers = append(face.Answers, api.FaceAnswer{Tag: int64(a.Tag), Answer: string(a.Answer), Box: api.FaceBox(a.Box)})
			}
		}
		face.Taken = takenFor(taken, i+1, face.Answers)
		face.Suggested, face.SuggestedScore = suggestedFor(f.Box(), face.Answers, face.Taken, r.matched)
		out = append(out, face)
	}
	return out, nil
}

// byBox says whether the face drawn in the box is read by its box alone:
// its mark has no points.
func byBox(marks []c.FaceMark, box c.FaceBox) bool {
	at := slices.IndexFunc(marks, func(m c.FaceMark) bool { return m.Marks(c.FaceDrawn, box) })
	return at >= 0 && marks[at].Points == nil
}

// fileRead is what the recogniser and the match have of a file: the
// numbers of its faces read, with their vectors; the tags the match by
// face names on it at the merge's Not sure floor or more, without those
// rejected on the file; and the tags confirmed on it, by ID.
type fileRead struct {
	read      map[int]bool
	vecs      []c.ViewVector
	matched   map[c.TagID]classify.MatchedFace
	confirmed []c.TagID
}

// faceReads reads them; nothing without a recogniser.
func (k *Core) faceReads(ctx context.Context, m FaceModels, file c.FileID) (fileRead, error) {
	r := fileRead{read: map[int]bool{}}
	if m.Recogniser == "" {
		return r, nil
	}
	vecs, err := k.Vectors.GetVectors(ctx, m.Recogniser, []c.FileID{file})
	if err != nil {
		return r, err
	}
	r.vecs = vecs[file]
	for _, v := range r.vecs {
		r.read[v.View.Index] = v.View.Kind == c.ViewFace
	}
	have, err := k.Lib.EvidenceOf(ctx, c.ProducerFaceMatch, []c.FileID{file})
	if err != nil {
		return r, err
	}
	r.matched = classify.MatchedFaces(have[file], m.Recogniser)
	states, err := k.Lib.Assignments(ctx, file)
	if err != nil {
		return r, err
	}
	floor := k.mergeRules().Unsure
	for _, a := range states {
		switch a.State {
		case c.TagRejected:
			delete(r.matched, a.Tag)
		case c.TagConfirmed:
			r.confirmed = append(r.confirmed, a.Tag)
		}
	}
	slices.Sort(r.confirmed)
	for tag, hit := range r.matched {
		if hit.P*k.faceTrust() < floor {
			delete(r.matched, tag)
		}
	}
	return r, nil
}

// suggestedFor is the tag the match by face suggests for a face, the best
// of those whose matched face it is, without the tags the owner answered
// for it and the tag it is taken for; 0 for none.
func suggestedFor(box c.FaceBox, answers []api.FaceAnswer, taken int64, matched map[c.TagID]classify.MatchedFace) (int64, float64) {
	tag, score := c.TagID(0), 0.0
	for id, m := range matched {
		answered := slices.ContainsFunc(answers, func(a api.FaceAnswer) bool { return a.Tag == int64(id) })
		if answered || int64(id) == taken || !m.Box.SameFace(box) {
			continue
		}
		if m.P > score || (m.P == score && id < tag) {
			tag, score = id, m.P
		}
	}
	return int64(tag), score
}

// The page of FacesUsed.
const (
	facesUsedLimit = 60
	facesUsedMax   = 500
)

// FacesUsed are the faces a tag is recognised by: its examples, a page of
// them, and the confirmed pictures that gave none, by why.
func (s *TagService) FacesUsed(tag int64, offset, limit int) (api.FacesUsed, error) {
	ctx := context.Background()
	out := api.FacesUsed{Faces: []api.UsedFace{}, NoFace: []int64{}, Several: []int64{}, Unclear: []int64{}, Pending: []int64{}}
	t, err := s.core.knownTag(ctx, tag)
	if err != nil {
		return out, err
	}
	m, ok := s.core.faceModels()
	if !ok || !byFace(t) || s.core.FaceMatch == nil {
		return out, nil
	}
	g, err := s.core.FaceMatch.gather(ctx, m, t.ID)
	if err != nil {
		return out, storeError(err, errTagUnknown())
	}
	hidden, err := s.core.HiddenFiles(ctx, g.confirmed)
	if err != nil {
		return out, storeError(err, errTagUnknown())
	}
	g.leftOut(&out, hidden)
	examples := slices.DeleteFunc(slices.Clone(g.picked.Examples), func(t faces.Taken) bool { return hidden[g.confirmed[t.Picture]] })
	out.Pictures, out.Total = len(g.confirmed)-len(hidden), len(examples)
	page := conv.Window(examples, max(offset, 0), pageLimit(limit, facesUsedLimit, facesUsedMax))
	rows, err := s.core.Rows(ctx, conv.Map(page, func(t faces.Taken) c.FileID { return g.confirmed[t.Picture] }))
	if err != nil {
		return out, err
	}
	byID := keyed(rows, func(r api.FileRow) int64 { return r.ID })
	for _, taken := range page {
		file := g.confirmed[taken.Picture]
		row, ok := byID[int64(file)]
		if !ok {
			continue
		}
		p, ff := g.pictures[taken.Picture], g.read.found[file]
		out.Faces = append(out.Faces, api.UsedFace{
			File: row, Number: g.numbers[taken.Picture][taken.Face], Box: api.FaceBox(p.Faces[taken.Face].Box()),
			Width: ff.Width, Height: ff.Height, Said: saidYes(p, taken.Face),
		})
	}
	return out, nil
}

// saidYes says whether the owner said the picture's face is the person.
func saidYes(p faces.Picture, face int) bool {
	return slices.ContainsFunc(p.Yes, func(b c.Face) bool { return b.Box().SameFace(p.Faces[face].Box()) })
}

// leftOut lists the confirmed pictures that gave no face, by why, without
// those hidden now.
func (g gathered) leftOut(out *api.FacesUsed, hidden map[c.FileID]bool) {
	lists := map[gave]*[]int64{gaveSeveral: &out.Several, gaveUnclear: &out.Unclear, gavePending: &out.Pending, gaveNone: &out.NoFace}
	g.eachGave(func(i int, what gave) {
		if list, ok := lists[what]; ok && !hidden[g.confirmed[i]] {
			*list = append(*list, int64(g.confirmed[i]))
		}
	})
}

// findSimilarFace scans every face vector of the recogniser in use for
// the pictures with a face most like one face of a file, in the query's
// scope: each with its face that matched. Nothing is stored. It is the
// look-alikes' FindSimilarFace (UseLookalikes).
func (k *Core) findSimilarFace(ctx context.Context, q api.FaceQuery) (api.FaceMatches, error) {
	m, ok := k.faceModels()
	if !ok {
		return api.FaceMatches{}, errNoFaceModels()
	}
	file := c.FileID(q.File)
	if _, err := k.File(ctx, file); err != nil {
		return api.FaceMatches{}, err
	}
	own, err := k.Vectors.GetVectors(ctx, m.Recogniser, []c.FileID{file})
	if err != nil {
		return api.FaceMatches{}, storeError(err, errFileUnknown())
	}
	at := slices.IndexFunc(own[file], func(v c.ViewVector) bool { return v.View.Kind == c.ViewFace && v.View.Index == q.Face })
	if at < 0 {
		return api.FaceMatches{}, errFaceNotRead()
	}
	query := own[file][at].Vec
	keep, inScope, err := k.SimilarScope(ctx, api.SimilarQuery{Files: []int64{q.File}, ScopeQuery: q.ScopeQuery}, []c.FileID{file})
	if err != nil {
		return api.FaceMatches{}, storeError(err, errFolderUnknown())
	}
	held, err := vectors.NewLoader(k.Vectors).Get(ctx, m.Recogniser) // read for this ranking, then let go
	if err != nil {
		return api.FaceMatches{}, storeError(err, errNotBuilt())
	}
	hits, err := held.Similar(ctx, query, scopedLimit(q.ScopeQuery), keep)
	if err != nil {
		return api.FaceMatches{}, err
	}
	if hits, err = k.faceHits(ctx, m, hits, query); err != nil {
		return api.FaceMatches{}, storeError(err, errNotBuilt())
	}
	res, err := k.SimilarRows(ctx, hits)
	if err != nil {
		return api.FaceMatches{}, err
	}
	res.InScope, res.Read = inScope, readIn(held, keep)
	out := api.FaceMatches{SimilarResult: res}
	out.Faces, err = k.matchedBoxes(ctx, m, rowFiles(res.Files), query)
	return out, storeError(err, errNotBuilt())
}

// faceHits are the pictures found each by its face most like the query
// that is a face: a picture found by a face the owner said is none (ADR
// 0065 §8) is found by its others, with their similarity, or left out.
// The order is the hits', the similarities so changed moved down.
func (k *Core) faceHits(ctx context.Context, m FaceModels, hits []c.Hit, query []float32) ([]c.Hit, error) {
	vecs, _, err := k.readFaceVectors(ctx, m, conv.Map(hits, func(h c.Hit) c.FileID { return h.File }))
	if err != nil {
		return nil, err
	}
	out := make([]c.Hit, 0, len(hits))
	for _, h := range hits {
		if v, ok := nearest(vecs[h.File], query); ok {
			out = append(out, c.Hit{File: h.File, Similarity: min(h.Similarity, vectors.Dot32(v.Vec, query))})
		}
	}
	slices.SortStableFunc(out, func(a, b c.Hit) int { return cmp.Compare(b.Similarity, a.Similarity) })
	return out, nil
}

// readFaceVectors are the files' face vectors of the recogniser and their
// faces as read, the vectors of the faces declined left out.
func (k *Core) readFaceVectors(ctx context.Context, m FaceModels, files []c.FileID) (map[c.FileID][]c.ViewVector, map[c.FileID]c.FileFaces, error) {
	vecs, err := k.Vectors.GetVectors(ctx, m.Recogniser, files)
	if err != nil {
		return nil, nil, err
	}
	found, err := markedFaces(ctx, k.Vectors, k.Lib, m.Detector, files)
	if err != nil {
		return nil, nil, err
	}
	dropDeclined(vecs, declinedOf(found))
	return vecs, found, nil
}

// matchedBoxes are, for each file in order, the box of its face most like
// the query.
func (k *Core) matchedBoxes(ctx context.Context, m FaceModels, files []c.FileID, query []float32) ([]api.FaceBox, error) {
	vecs, found, err := k.readFaceVectors(ctx, m, files)
	if err != nil {
		return nil, err
	}
	out := make([]api.FaceBox, len(files))
	for i, f := range files {
		if v, ok := nearest(vecs[f], query); ok {
			box, _ := boxIn(found[f])(v.View.Index)
			out[i] = api.FaceBox(box)
		}
	}
	return out, nil
}
