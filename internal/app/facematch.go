package app

import (
	"context"
	"fmt"
	"maps"
	"slices"
	"sync"
	"time"

	"reflib/internal/app/feature/outside"
	"reflib/internal/classify"
	"reflib/internal/conv"
	"reflib/internal/faces"
	"reflib/internal/vectors"

	c "reflib/internal/contracts"
)

// The match by face (ADR 0065 §7): a second fit beside the classifier's,
// for each person tag with Recognise by face on, on the recogniser's
// vectors of the faces in the tag's pictures. It runs in the classifier's
// pass, off the same tickets: a tag due is fitted again by both, and its
// evidence written before the ticket is cleared. A picture's score is its
// best face's, a face the owner said is not the person left out, and its
// evidence (face_match) names that face by its box. The rule is a
// centroid, whatever was rejected: a rejected face is out by its answer.
// A tag with the switch off, or no longer a person, loses its rule and its
// evidence at its next ticket.

// The settings the match keeps: the models and fitting version its rules
// were fitted for, and how far its scoring of new faces has come.
const (
	settingFacesFitted = "faces.fitted"
	settingFacesCursor = "faces.cursor"
	// settingFacesStand is how each tag's pictures stood as examples at
	// its last fit (faceStand): what the tag's panel reads.
	settingFacesStand = "faces.stand"
	// settingFacesRetired are the recognisers that left the role and
	// whose rules and evidence are still to be deleted.
	settingFacesRetired = "faces.retired"
)

// FaceModels are the face models in their roles: the detector, whose
// faces the vectors are numbered by, and the recogniser, with its own
// calibration of a face's cosine to a person's example faces (its
// entry's match, ADR 0065 §7).
type FaceModels struct {
	Detector   string
	Recogniser string
	Scale      classify.Scale
	// MeasuredWith is how many example faces the Scale was measured
	// with: a rule of more is brought to their scale (classify.FitFace).
	MeasuredWith int
	// Centres is the recogniser's split of a person's example faces
	// (ADR 0074 §2); Steps the two models' steps.
	Centres classify.Centres
	Steps   string
}

// fitted names what the rules are fitted for: the models and their
// steps, the fitting's version, the recogniser's calibration, with the
// examples it was measured with, and centres. Another of any fits again.
func (m FaceModels) fitted() string {
	key := fmt.Sprintf("%s|%s|%d|%g|%g|%s", m.Recogniser, m.Detector, classify.FaceVersion, m.Scale.Logit, m.Scale.Bias, m.Steps)
	if m.MeasuredWith != 0 {
		key += fmt.Sprintf("|examples(%d)", m.MeasuredWith)
	}
	if cen := m.Centres; cen != (classify.Centres{}) {
		key += fmt.Sprintf("|centres(%d,%d,%d,%g)", cen.From, cen.Most, cen.Least, cen.Apart)
	}
	return key
}

// faceMatchStores are the stores the match by face reads and writes: the
// tags matched by face and their faces, the files, the rules and the
// evidence, and which recogniser holds its role.
type faceMatchStores interface {
	c.ClassifierStore
	c.EvidenceStore
	c.FileLookup
	c.SettingsStore
	c.TagStore
	Roles(ctx context.Context) ([]c.RoleSlot, error)
}

// FaceMatch fits and scores the tags recognised by face. The zero value
// is not usable; call NewFaceMatch.
type FaceMatch struct {
	lib  faceMatchStores
	vecs c.VectorStore
	// Models are the face models in their roles now; false while either
	// is missing, and nothing runs. Set it before the classifier starts.
	Models func() (FaceModels, bool)
	// Wrote is told after the match wrote or dropped face_match evidence:
	// the faces waiting for an answer may have changed (the groups of
	// faces follow it). nil tells no one. Set it before the classifier
	// starts.
	Wrote func()
	// Fitted is told once a pass fitted tags by face and their tickets
	// are cleared: the suggestions of those persons are the new fit's
	// (the groups of faces read them soon). nil tells no one. Set it
	// before the classifier starts.
	Fitted func()
	clock  func() time.Time

	mu     sync.Mutex
	queued conv.Queue[c.FileID]
	// refitted says the pass under way fitted a tag by face.
	refitted bool
	// picks are the faces each tag's last fit took without an answer,
	// which a picture's faces are named by (facetaken.go).
	picks heldPicks
}

// NewFaceMatch is the match over the library and the vectors.
func NewFaceMatch(lib faceMatchStores, vecs c.VectorStore) *FaceMatch {
	return &FaceMatch{
		lib: lib, vecs: vecs, clock: time.Now,
		Models: func() (FaceModels, bool) { return FaceModels{}, false },
	}
}

// Enqueue has pictures scored against every rule soon: those whose faces
// were found or read again.
func (f *FaceMatch) Enqueue(files []c.FileID) {
	f.mu.Lock()
	f.queued.Push(files...)
	f.mu.Unlock()
}

// faceModels are the face models in their roles, each "" when missing;
// ok when both are there.
func (k *Core) faceModels() (FaceModels, bool) {
	var m FaceModels
	if k.Models == nil || k.Vectors == nil {
		return m, false
	}
	reg := k.Models.Registry()
	var detSteps, recSteps string
	if role, ok := reg.FaceDetector(); ok {
		m.Detector, detSteps = role.Info().ID, role.Info().Steps
	}
	if role, ok := reg.FaceRecogniser(); ok {
		m.Recogniser, recSteps = role.Info().ID, role.Info().Steps
		m.Scale, m.MeasuredWith = outside.ScaleOf(reg, m.Recogniser), reg.Scale(m.Recogniser).Examples
		s := reg.Centres(m.Recogniser)
		m.Centres = classify.Centres{From: s.From, Most: s.Most, Least: s.Least, Apart: s.Apart}
	}
	m.Steps = detSteps + "|" + recSteps
	return m, m.Detector != "" && m.Recogniser != ""
}

// useFaceMatch has the classifier run the match by face, the pictures
// scored as the recogniser reads their faces.
func (k *Core) useFaceMatch(cl *Classifier) {
	if k.Vectors == nil {
		return
	}
	k.FaceMatch = NewFaceMatch(k.Lib, k.Vectors)
	k.FaceMatch.Models = k.faceModels
	cl.Faces = k.FaceMatch
	k.useFaceSteps()
	k.facesRead.Add(func(files []c.FileID) {
		if err := k.FaceMatch.Read(context.Background(), files); err != nil {
			facesLog.Error("the match by face, after faces were read", "err", err)
		}
		cl.Kick()
	})
}

// faceChanged has a tag fitted again by face soon, and its examples
// looked at: its switch or an answer for a face changed.
func (k *Core) faceChanged(ctx context.Context, tag c.TagID) {
	if err := k.Lib.MarkClassifierDue(ctx, []c.TagID{tag}); err != nil {
		facesLog.Error("marking a tag due for the match by face", "err", err)
	}
	k.faceLeft.forget()
	if k.Classifier != nil {
		k.Classifier.Kick()
	}
	if k.Describe != nil {
		k.Describe.Kick()
	}
	if k.FaceGroups != nil {
		k.FaceGroups.Changing(tag)
		k.FaceGroups.Kick() // the faces the answer frees are grouped; the fit's suggestions follow it (Fitted)
	}
}

// Read is told the pictures whose faces a recogniser read: they are
// scored against every rule soon, and the tags recognised by face that
// are confirmed or rejected on them are fitted again: an example's face,
// or a rejected picture's, which is a negative, is there now.
func (f *FaceMatch) Read(ctx context.Context, files []c.FileID) error {
	f.Enqueue(files)
	on, err := f.lib.TagsByFace(ctx)
	if err != nil || len(on) == 0 || len(files) == 0 {
		return err
	}
	var due []c.TagID
	for _, tag := range on {
		answered, err := f.lib.QueryIDs(ctx, c.Query{
			AllTags: []c.TagID{tag}, TagStates: []c.TagState{c.TagConfirmed, c.TagRejected}, OwnersOnly: true, Only: files, ShowHidden: true,
		})
		if err != nil {
			return err
		}
		if len(answered) > 0 {
			due = append(due, tag)
		}
	}
	if len(due) == 0 {
		return nil
	}
	return f.lib.MarkClassifierDue(ctx, due)
}

// models are the face models in their roles; false for no match.
func (f *FaceMatch) models() (FaceModels, bool) {
	if f == nil {
		return FaceModels{}, false
	}
	return f.Models()
}

// checkFitted marks every tag recognised by face due, and starts the
// scoring of new faces from the first, when the rules were fitted for
// other models or by another version of the fitting. A rule whose tag is
// no longer recognised by face (its switch off by a changed kind, a merge
// or an undo) has its tag marked due, which takes the rule away.
func (f *FaceMatch) checkFitted(ctx context.Context) error {
	if f == nil {
		return nil
	}
	if err := f.noteLeft(ctx); err != nil {
		return err
	}
	m, ok := f.models()
	if !ok {
		return nil
	}
	if err := f.markLeft(ctx, m.Recogniser); err != nil {
		return err
	}
	want := m.fitted()
	if same, err := storedVersionIs(ctx, f.lib, settingFacesFitted, want); err != nil || same {
		return err
	}
	tags, err := f.lib.TagsByFace(ctx)
	if err != nil {
		return err
	}
	if err := f.lib.MarkClassifierDue(ctx, tags); err != nil {
		return err
	}
	if err := writeSetting(ctx, f.lib, settingFacesCursor, classifyCursor{Model: m.Recogniser}); err != nil {
		return err
	}
	return writeSetting(ctx, f.lib, settingFacesFitted, want)
}

// markLeft marks due the tags with a rule on the recogniser and the
// switch off.
func (f *FaceMatch) markLeft(ctx context.Context, recogniser string) error {
	rules, err := f.lib.ClassifierRules(ctx, recogniser)
	if err != nil || len(rules) == 0 {
		return err
	}
	on, err := f.lib.TagsByFace(ctx)
	if err != nil {
		return err
	}
	var left []c.TagID
	for _, r := range rules {
		if !slices.Contains(on, r.Tag) {
			left = append(left, r.Tag)
		}
	}
	if len(left) == 0 {
		return nil
	}
	return f.lib.MarkClassifierDue(ctx, left)
}

// byFace says whether a tag is matched by face: a person with the switch
// on.
func byFace(t c.Tag) bool { return t.ByFace && t.Type == c.TagPerson }

// faceRules are the recogniser's rules, by tag.
func (f *FaceMatch) faceRules(ctx context.Context, recogniser string) (map[c.TagID]c.ClassifierRule, error) {
	rules, err := f.lib.ClassifierRules(ctx, recogniser)
	return keyed(rules, func(r c.ClassifierRule) c.TagID { return r.Tag }), err
}

// refit fits the tickets' tags by face and scores every face against the
// rules that changed, storing the evidence before the rules: a quit part
// way leaves the old rules and the tickets, which the classifier clears.
// How each tag's pictures stood is kept last, for the tag's panel.
func (f *FaceMatch) refit(ctx context.Context, tags map[c.TagID]c.Tag, tickets []c.ClassifierTicket) error {
	m, ok := f.models()
	if !ok {
		f.forgetPicks()
		return nil
	}
	old, err := f.faceRules(ctx, m.Recogniser)
	if err != nil {
		return err
	}
	var redone []c.TagID
	for _, tk := range tickets {
		_, had := old[tk.Tag]
		if had || byFace(tags[tk.Tag]) {
			redone = append(redone, tk.Tag)
		}
	}
	if len(redone) == 0 {
		return nil
	}
	f.mu.Lock()
	f.refitted = true
	f.mu.Unlock()
	all, err := f.load(ctx, m)
	if err != nil {
		return err
	}
	stand, err := f.stand(ctx, m)
	if err != nil {
		return err
	}
	next := maps.Clone(old)
	for _, id := range redone {
		delete(next, id)
		delete(stand.Tags, id)
		if err := f.fitInto(ctx, m, tags[id], next, stand); err != nil {
			return err
		}
	}
	if err := f.rescore(ctx, m, all, old, next, redone); err != nil {
		return err
	}
	if err := f.storeRules(ctx, m.Recogniser, tags, old, next, redone); err != nil {
		return err
	}
	maps.DeleteFunc(stand.Tags, func(id c.TagID, _ faceCounts) bool { return !byFace(tags[id]) }) // a tag deleted
	return writeSetting(ctx, f.lib, settingFacesStand, stand)
}

// cleared is told the tickets of a pass are cleared: when the pass fitted
// a tag by face, Fitted is told.
func (f *FaceMatch) cleared() {
	if f == nil {
		return
	}
	f.mu.Lock()
	was := f.refitted
	f.refitted = false
	f.mu.Unlock()
	if was && f.Fitted != nil {
		f.Fitted()
	}
}

// faceStand is how the tags' pictures stood as examples when each was
// last fitted, for the face models named: the tag's panel reads it in
// place of gathering each tag's pictures (board 146).
type faceStand struct {
	Models string                 `json:"models"`
	Tags   map[c.TagID]faceCounts `json:"tags"`
}

// stand reads what the last fits recorded for the face models; none for
// other models, whose tags are all due.
func (f *FaceMatch) stand(ctx context.Context, m FaceModels) (faceStand, error) {
	st, err := readSetting[faceStand](ctx, f.lib, settingFacesStand)
	if want := m.Recogniser + "|" + m.Detector; st.Models != want || st.Tags == nil {
		st = faceStand{Models: want, Tags: map[c.TagID]faceCounts{}}
	}
	return st, err
}

// fitInto fits a tag and puts its rule, when it has one, among next, and
// how its pictures stood among the stand's.
func (f *FaceMatch) fitInto(ctx context.Context, m FaceModels, tag c.Tag, next map[c.TagID]c.ClassifierRule, stand faceStand) error {
	if !byFace(tag) {
		f.picks.keep(m, tag.ID, nil)
		return nil
	}
	g, err := f.gather(ctx, m, tag.ID)
	if err != nil {
		return err
	}
	stand.Tags[tag.ID] = g.counts()
	f.picks.keep(m, tag.ID, g.unsaid())
	rule, ok, err := f.fit(ctx, m, tag, g)
	if err == nil && ok {
		next[tag.ID] = rule
	}
	return err
}

// fit fits a tag's rule on its gathered example faces; ok is false with
// too few. The library's other faces are not read: a face is scored by
// the recogniser's own calibration (classify.FitFace). The faces that
// are not the person are counted with the rule and change nothing in it.
func (f *FaceMatch) fit(ctx context.Context, m FaceModels, tag c.Tag, g gathered) (c.ClassifierRule, bool, error) {
	ex := classify.Examples{Positives: g.positives(), Negatives: g.negatives()}
	return classify.FitFace(ctx, classify.Fitting{
		Tag: tag.ID, Model: m.Recogniser, Scale: m.Scale, At: f.clock(), Centres: m.Centres, MeasuredWith: m.MeasuredWith,
	}, ex)
}

// rescore scores every face with the redone tags' rules, the faces the
// owner said are not the tag's person left out, and writes the evidence
// of every picture a rule hit before or hits now. The stored evidence
// says what changed (classify.UpdateFaces), so a face refused since, or
// no longer refused, is written whether or not the rule moved; when a
// rule of another version of the fitting is replaced, every score is
// written as it is now.
func (f *FaceMatch) rescore(ctx context.Context, m FaceModels, all *faceVectors, old, next map[c.TagID]c.ClassifierRule, redone []c.TagID) error {
	exact := false
	pick := func(rules map[c.TagID]c.ClassifierRule) []c.ClassifierRule {
		var out []c.ClassifierRule
		for _, id := range slices.Sorted(slices.Values(redone)) {
			if r, ok := rules[id]; ok {
				out = append(out, r)
				exact = exact || r.Version != classify.FaceVersion
			}
		}
		return out
	}
	before, err := classify.ScanFaces(ctx, all.views(), pick(old), nil)
	if err != nil {
		return err
	}
	refused, err := f.refused(ctx, m, redone, nil)
	if err != nil {
		return err
	}
	after, err := classify.ScanFaces(ctx, all.views(), pick(next), refused)
	if err != nil {
		return err
	}
	files := slices.Sorted(maps.Keys(before))
	for file := range after {
		if _, hit := before[file]; !hit {
			files = append(files, file)
		}
	}
	slices.Sort(files)
	isRedone := func(id c.TagID) bool { return slices.Contains(redone, id) }
	return f.writeHits(ctx, m, files, after, faceWrite{redone: isRedone, exact: exact})
}

// rank ranks the pictures for a tag by its rule on faces ("Find images
// for this tag", ADR 0065 §7), each by its best face, the faces the owner
// said are not the person left out; the n best, with the box of the face
// that matched. ok is false for a tag not recognised by face, or without
// a rule yet: it is ranked by the whole picture. It writes nothing.
func (f *FaceMatch) rank(ctx context.Context, tag c.TagID, n int) (_ tagRanking, ok bool, err error) {
	m, ok := f.models()
	if !ok {
		return tagRanking{}, false, nil
	}
	on, err := f.lib.TagsByFace(ctx)
	if err != nil || !slices.Contains(on, tag) {
		return tagRanking{}, false, err
	}
	rules, err := f.faceRules(ctx, m.Recogniser)
	if err != nil {
		return tagRanking{}, false, err
	}
	rule, ok := rules[tag]
	if !ok {
		return tagRanking{}, false, nil
	}
	all, err := f.load(ctx, m)
	if err != nil {
		return tagRanking{}, false, err
	}
	refused, err := f.refused(ctx, m, []c.TagID{tag}, nil)
	if err != nil {
		return tagRanking{}, false, err
	}
	found, err := classify.RankFaces(ctx, all.views(), rule, refused[tag], n)
	if err != nil {
		return tagRanking{}, false, err
	}
	out, err := f.boxed(ctx, m, found)
	return out, err == nil, err
}

// boxed is the ranking of the pictures found, with the box of each one's
// face that matched.
func (f *FaceMatch) boxed(ctx context.Context, m FaceModels, found []classify.FaceMatch) (tagRanking, error) {
	out := tagRanking{from: matchFromFaces, boxes: map[c.FileID]c.FaceBox{}}
	out.matches = conv.Map(found, func(x classify.FaceMatch) classify.Match { return x.Match })
	seen, err := markedFaces(ctx, f.vecs, f.lib, m.Detector, conv.Map(found, func(x classify.FaceMatch) c.FileID { return x.File }))
	for _, x := range found {
		if box, ok := boxIn(seen[x.File])(x.Face); ok {
			out.boxes[x.File] = box
		}
	}
	return out, err
}

// refused are the faces the owner said are not the tags' persons (ADR
// 0065 §7), in the files given, or in every file for nil: each answer's
// box named by the found faces it is.
func (f *FaceMatch) refused(ctx context.Context, m FaceModels, tags []c.TagID, only []c.FileID) (classify.Refused, error) {
	out := classify.Refused{}
	said := map[c.TagID][]c.TagFace{}
	var files []c.FileID
	for _, tag := range tags {
		answers, err := f.lib.TagFaces(ctx, tag)
		if err != nil {
			return nil, err
		}
		for _, a := range answers {
			if a.Answer == c.FaceNo && (only == nil || slices.Contains(only, a.File)) {
				said[tag], files = append(said[tag], a), append(files, a.File)
			}
		}
	}
	if len(files) == 0 {
		return out, nil
	}
	slices.Sort(files)
	found, err := markedFaces(ctx, f.vecs, f.lib, m.Detector, slices.Compact(files))
	if err != nil {
		return nil, err
	}
	for tag, answers := range said {
		out[tag] = map[c.FaceRef]bool{}
		for _, a := range answers {
			for i, face := range found[a.File].Faces {
				if a.Box.SameFace(face.Box()) {
					out[tag][c.FaceRef{File: a.File, Face: i + 1}] = true
				}
			}
		}
	}
	return out, nil
}

// storeRules writes the redone tags' new rules, or deletes those they had
// and lost; a tag deleted took its rule with it.
func (f *FaceMatch) storeRules(ctx context.Context, recogniser string, tags map[c.TagID]c.Tag, old, next map[c.TagID]c.ClassifierRule, redone []c.TagID) error {
	for _, id := range redone {
		rule, ok := next[id]
		_, had := old[id]
		_, known := tags[id]
		var err error
		switch {
		case ok:
			err = f.lib.PutClassifierRule(ctx, rule)
		case had && known:
			err = f.lib.DeleteClassifierRule(ctx, id, recogniser)
		}
		if err != nil {
			return err
		}
	}
	return nil
}

// faceWrite is how hits are written: which tags were scored again (nil
// is every tag), and whether a score that hardly moved is written too.
type faceWrite struct {
	redone func(c.TagID) bool
	exact  bool
}

// writeHits rewrites the files' face_match evidence for the tags scored
// again, classifyWriteBatch files a transaction; the store marks the
// files for the merge. Wrote is told once something was written.
func (f *FaceMatch) writeHits(ctx context.Context, m FaceModels, files []c.FileID, hits map[c.FileID][]classify.FaceHit, w faceWrite) error {
	wrote := false
	defer func() {
		if wrote && f.Wrote != nil {
			f.Wrote()
		}
	}()
	for chunk := range slices.Chunk(files, classifyWriteBatch) {
		have, err := f.lib.EvidenceOf(ctx, c.ProducerFaceMatch, chunk)
		if err != nil {
			return err
		}
		found, err := f.vecs.Faces(ctx, m.Detector, chunk)
		if err != nil {
			return err
		}
		var put []c.Evidence
		var drop []c.EvidenceDrop
		for _, file := range chunk {
			rw := classify.UpdateFaces(have[file], file, hits[file], classify.FaceUpdate{
				Recogniser: m.Recogniser, Box: boxIn(found[file]), Redone: w.redone, Exact: w.exact,
			})
			put = append(put, rw.Put...)
			for _, model := range rw.Drop {
				drop = append(drop, c.EvidenceDrop{File: file, Producer: c.ProducerFaceMatch, Model: model})
			}
		}
		if err := f.lib.RewriteEvidence(ctx, put, drop); err != nil {
			return err
		}
		wrote = wrote || len(put) > 0 || len(drop) > 0
	}
	return nil
}

// boxIn gives the box of a picture's face by its number.
func boxIn(ff c.FileFaces) func(face int) (c.FaceBox, bool) {
	return func(face int) (c.FaceBox, bool) {
		if face < 1 || face > len(ff.Faces) {
			return c.FaceBox{}, false
		}
		return ff.Faces[face-1].Box(), true
	}
}

// scoreNew scores up to classifyNewBatch pictures against every rule:
// those queued first, then those with a face vector past the cursor. It
// returns how many pictures it took.
func (f *FaceMatch) scoreNew(ctx context.Context) (int, error) {
	m, ok := f.models()
	if !ok {
		return 0, nil
	}
	files, cursor, err := f.nextFiles(ctx, m.Recogniser)
	if err != nil || len(files) == 0 {
		return 0, err
	}
	vecs, err := f.vecs.GetVectors(ctx, m.Recogniser, files)
	if err != nil {
		return 0, err
	}
	if err := f.dropDeclined(ctx, m, vecs); err != nil {
		return 0, err
	}
	rules, err := f.lib.ClassifierRules(ctx, m.Recogniser)
	if err != nil {
		return 0, err
	}
	refused, err := f.refused(ctx, m, conv.Map(rules, func(r c.ClassifierRule) c.TagID { return r.Tag }), files)
	if err != nil {
		return 0, err
	}
	hits, err := classify.ScanFaces(ctx, classify.GivenFaces(vecs), rules, refused)
	if err != nil {
		return 0, err
	}
	if err := f.writeHits(ctx, m, files, hits, faceWrite{exact: true}); err != nil {
		return 0, err
	}
	if cursor != nil {
		err = writeSetting(ctx, f.lib, settingFacesCursor, *cursor)
	}
	return len(files), err
}

// nextFiles are the queued pictures, or else the next with a vector of
// the recogniser past the cursor, with the cursor after them.
func (f *FaceMatch) nextFiles(ctx context.Context, recogniser string) ([]c.FileID, *classifyCursor, error) {
	f.mu.Lock()
	files := f.queued.Take(classifyNewBatch)
	f.mu.Unlock()
	if len(files) > 0 {
		slices.Sort(files)
		return slices.Compact(files), nil, nil
	}
	return filesPast(ctx, f.lib, f.vecs, settingFacesCursor, recogniser)
}

// faceVectors are every face vector of a recogniser, by picture: read
// for one refit, a few megabytes for a library's photos.
type faceVectors struct {
	byFile map[c.FileID][]c.ViewVector
}

// load reads the recogniser's face vectors, those of the faces the owner
// said are none left out (ADR 0065 §8).
func (f *FaceMatch) load(ctx context.Context, m FaceModels) (*faceVectors, error) {
	all := &faceVectors{byFile: map[c.FileID][]c.ViewVector{}}
	err := f.vecs.EachVector(ctx, m.Recogniser, func(file c.FileID, view c.ViewRef, vec []float32) error {
		if view.Kind == c.ViewFace {
			all.byFile[file] = append(all.byFile[file], c.ViewVector{View: view, Vec: vec}) // a new slice each call
		}
		return ctx.Err()
	})
	if err != nil {
		return all, err
	}
	for _, list := range all.byFile {
		slices.SortFunc(list, func(a, b c.ViewVector) int { return a.View.Index - b.View.Index })
	}
	return all, f.dropDeclined(ctx, m, all.byFile)
}

// dropDeclined takes the vectors of the faces the owner said are none,
// or drew and took away, out of the pictures' vectors.
func (f *FaceMatch) dropDeclined(ctx context.Context, m FaceModels, vecs map[c.FileID][]c.ViewVector) error {
	found, err := markedFaces(ctx, f.vecs, f.lib, m.Detector, slices.Sorted(maps.Keys(vecs)))
	if err != nil {
		return err
	}
	dropDeclined(vecs, declinedOf(found))
	return nil
}

// views are the faces a picture at a time, by file ID.
func (a *faceVectors) views() classify.FaceViews { return classify.GivenFaces(a.byFile) }

// gathered is what a tag's rule is fitted on: its confirmed pictures with
// their faces that count, what Pick chose among them, and the negatives
// from elsewhere.
type gathered struct {
	confirmed []c.FileID      // the tag's confirmed pictures, by ID
	pictures  []faces.Picture // one for each
	numbers   [][]int         // each picture's faces' numbers in the store
	found     []bool          // whether the detector has looked at each
	read      readFaces       // the faces and vectors they were read from
	picked    faces.Picked
	others    [][]float32 // a rejected picture's best face, faces said not to be the person in other pictures
}

// positives are the vectors of the example faces.
func (g gathered) positives() [][]float32 { return g.taken(g.picked.Examples) }

// negatives are the vectors of the faces that are not the person.
func (g gathered) negatives() [][]float32 { return append(g.taken(g.picked.Negatives), g.others...) }

func (g gathered) taken(list []faces.Taken) [][]float32 {
	return conv.Map(list, func(t faces.Taken) []float32 { return g.pictures[t.Picture].Vectors[t.Face] })
}

// gather reads a tag's confirmed and rejected pictures, their faces and
// vectors and the owner's answers, and picks its examples.
func (f *FaceMatch) gather(ctx context.Context, m FaceModels, tag c.TagID) (gathered, error) {
	var g gathered
	var err error
	if g.confirmed, err = f.filesOf(ctx, tag, c.TagConfirmed); err != nil {
		return g, err
	}
	rejected, err := f.filesOf(ctx, tag, c.TagRejected)
	if err != nil {
		return g, err
	}
	answers, err := f.lib.TagFaces(ctx, tag)
	if err != nil {
		return g, err
	}
	said := map[c.FileID][]c.TagFace{}
	for _, a := range answers {
		said[a.File] = append(said[a.File], a)
	}
	files := slices.Concat(g.confirmed, rejected, slices.Collect(maps.Keys(said)))
	read, err := f.readFaces(ctx, m, files)
	if err != nil {
		return g, err
	}
	g.read = read
	for _, file := range g.confirmed {
		p, numbers, ok := read.picture(file, said[file])
		g.pictures, g.numbers, g.found = append(g.pictures, p), append(g.numbers, numbers), append(g.found, ok)
	}
	g.picked = faces.Pick(g.pictures)
	g.others = read.others(g.positives(), conv.Set(g.confirmed), rejected, said)
	return g, nil
}

// filesOf are the files where the tag is in the state, by ID.
func (f *FaceMatch) filesOf(ctx context.Context, tag c.TagID, state c.TagState) ([]c.FileID, error) {
	files, err := f.lib.QueryIDs(ctx, c.Query{AllTags: []c.TagID{tag}, TagStates: []c.TagState{state}, OwnersOnly: true, ShowHidden: true})
	slices.Sort(files)
	return files, err
}

// readFaces are pictures' faces as the detector found them and their
// vectors by the recogniser.
type readFaces struct {
	found map[c.FileID]c.FileFaces
	vecs  map[c.FileID][]c.ViewVector
}

func (f *FaceMatch) readFaces(ctx context.Context, m FaceModels, files []c.FileID) (readFaces, error) {
	slices.Sort(files)
	files = slices.Compact(files)
	found, err := markedFaces(ctx, f.vecs, f.lib, m.Detector, files)
	if err != nil {
		return readFaces{}, err
	}
	vecs, err := f.vecs.GetVectors(ctx, m.Recogniser, files)
	if err != nil {
		return readFaces{}, err
	}
	dropDeclined(vecs, declinedOf(found))
	return readFaces{found: found, vecs: vecs}, nil
}

// vector is the vector of a picture's face by its number, nil when the
// recogniser has not read it.
func (r readFaces) vector(file c.FileID, number int) []float32 {
	for _, v := range r.vecs[file] {
		if v.View.Kind == c.ViewFace && v.View.Index == number {
			return v.Vec
		}
	}
	return nil
}

// picture is a confirmed picture for Pick: its faces that count with
// their vectors and numbers, and the owner's answers for it; ok is false
// for one the detector has not looked at.
func (r readFaces) picture(file c.FileID, said []c.TagFace) (faces.Picture, []int, bool) {
	ff, ok := r.found[file]
	var p faces.Picture
	var numbers []int
	for _, at := range faces.CountingAt(ff.Faces, ff.Width, ff.Height, faces.Stored()) {
		p.Faces = append(p.Faces, ff.Faces[at])
		p.Vectors = append(p.Vectors, r.vector(file, at+1))
		numbers = append(numbers, at+1)
	}
	for _, a := range said {
		box := c.Face{X: a.Box.X, Y: a.Box.Y, W: a.Box.W, H: a.Box.H}
		if a.Answer == c.FaceYes {
			p.Yes = append(p.Yes, box)
		} else {
			p.No = append(p.No, box)
		}
	}
	return p, numbers, ok
}

// others are the faces that are not the person outside the confirmed
// pictures, counted with the rule (ADR 0065 §7):
// a rejected picture's face most like the examples, and the faces the
// owner said are not the person in pictures not confirmed.
func (r readFaces) others(positives [][]float32, confirmed map[c.FileID]bool, rejected []c.FileID, said map[c.FileID][]c.TagFace) [][]float32 {
	var out [][]float32
	taken := map[faceKey]bool{}
	take := func(file c.FileID, v c.ViewVector) {
		key := faceKey{file, v.View.Index}
		if !taken[key] {
			taken[key] = true
			out = append(out, v.Vec)
		}
	}
	for _, file := range slices.Sorted(maps.Keys(said)) {
		if confirmed[file] {
			continue // Pick took its answers
		}
		for _, v := range r.vecs[file] {
			if v.View.Kind == c.ViewFace && r.saidNo(file, v.View.Index, said[file]) {
				take(file, v)
			}
		}
	}
	centre, ok := vectors.Mean(positives)
	for _, file := range rejected {
		if v, found := nearest(r.vecs[file], centre); ok && found && !confirmed[file] {
			take(file, v)
		}
	}
	return out
}

// faceKey names a face: its picture and its number.
type faceKey struct {
	file   c.FileID
	number int
}

// saidNo says whether the owner said the picture's face of the number is
// not the person.
func (r readFaces) saidNo(file c.FileID, number int, said []c.TagFace) bool {
	box, ok := boxIn(r.found[file])(number)
	return ok && slices.ContainsFunc(said, func(a c.TagFace) bool { return a.Answer == c.FaceNo && a.Box.SameFace(box) })
}

// nearest is the face nearest a unit vector, false for a picture with no
// face read.
func nearest(list []c.ViewVector, centre []float32) (c.ViewVector, bool) {
	at, best := -1, float32(0)
	for i, v := range list {
		if v.View.Kind != c.ViewFace || len(v.Vec) != len(centre) {
			continue
		}
		if d := vectors.Dot32(v.Vec, centre); at < 0 || d > best {
			at, best = i, d
		}
	}
	if at < 0 {
		return c.ViewVector{}, false
	}
	return list[at], true
}

// faceCounts is how a tag's confirmed pictures stand as examples (board
// 146): how many gave a face, how many faces, and why the others gave
// none.
type faceCounts struct {
	Pictures  int `json:"pictures"`
	Faces     int `json:"faces"`
	Gave      int `json:"gave"`
	NoFace    int `json:"noFace"`
	Waiting   int `json:"waiting"`
	Unclear   int `json:"unclear"`
	Pending   int `json:"pending"` // not looked at yet, or with a face not read yet
	Negatives int `json:"negatives"`
}

// pending says whether a confirmed picture is still to be looked at, or
// has a face that counts not read yet.
func (g gathered) pending(i int) bool {
	return !g.found[i] || slices.ContainsFunc(g.pictures[i].Vectors, func(v []float32) bool { return v == nil })
}

// gave is what a gathered picture gave the examples.
type gave int

const (
	gaveFace    gave = iota // a face among the examples
	gaveSeveral             // several faces, none clearly the person's yet
	gaveUnclear             // a face too unclear to use
	gavePending             // not looked at, or a face not read yet
	gaveNone                // no face
)

// eachGave tells what each confirmed picture gave, by its index.
func (g gathered) eachGave(fn func(i int, what gave)) {
	used := map[int]bool{}
	for _, t := range g.picked.Examples {
		used[t.Picture] = true
	}
	for i, why := range g.picked.Why {
		switch {
		case used[i]:
			fn(i, gaveFace)
		case why == faces.Waiting:
			fn(i, gaveSeveral)
		case why == faces.Unclear:
			fn(i, gaveUnclear)
		case g.pending(i):
			fn(i, gavePending)
		default:
			fn(i, gaveNone)
		}
	}
}

// counts sorts the gathered pictures by what they gave.
func (g gathered) counts() faceCounts {
	n := faceCounts{Pictures: len(g.confirmed), Faces: len(g.picked.Examples), Negatives: len(g.negatives())}
	g.eachGave(func(_ int, what gave) {
		switch what {
		case gaveFace:
			n.Gave++
		case gaveSeveral:
			n.Waiting++
		case gaveUnclear:
			n.Unclear++
		case gavePending:
			n.Pending++
		case gaveNone:
			n.NoFace++
		}
	})
	return n
}
