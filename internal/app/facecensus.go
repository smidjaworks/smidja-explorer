package app

import (
	"context"
	"maps"
	"slices"

	"reflib/internal/classify"
	"reflib/internal/conv"
	"reflib/internal/faces"
	"reflib/internal/vectors"

	c "reflib/internal/contracts"
)

// Every face found, and what it is for the Faces view (ADR 0070 §2, §3):
// a person's, waiting for the owner's answer under a person, free to be
// grouped, or not read. A face is in one set only. The census is read
// from the stores each time the groups are made and when the view asks
// with no groups made yet; it is a few megabytes for a library's photos.

// faceCensusPage is how many pictures one read of the faces takes.
const faceCensusPage = 1000

// facesLookedFor is the gate of looking for faces (ADR 0065 §1, the owner
// on 2026-12-06): faces are looked for only while a person tag has
// Recognise by face on. There is no switch for the whole library; the
// Faces view, empty before, says how to start.
func facesLookedFor(ctx context.Context, lib interface {
	TagsByFace(ctx context.Context) ([]c.TagID, error)
},
) (bool, error) {
	tags, err := lib.TagsByFace(ctx)
	return len(tags) > 0, err
}

// personFace is a face with a person: the tag, and whether the owner said
// so (a Yes) or the match took it as one of the tag's examples.
type personFace struct {
	Tag  c.TagID
	Said bool
}

// waitingFace is a face the match suggests for a person, with its score,
// and whether the score after the producer's trust reaches the merge's
// Suggest (board 163: it starts ticked).
type waitingFace struct {
	Tag   c.TagID
	Score float64
	Sure  bool
}

// faceCensus is every face the detector in its role found, by picture,
// and what each is.
type faceCensus struct {
	m    FaceModels
	cut  float32
	tags []c.TagID // the tags with the switch on, by ID
	// off are the person tags with the switch off the owner said Yes for
	// on a face, by ID: their faces are theirs, and nothing is suggested
	// for them (board 214).
	off   []c.TagID
	found map[c.FileID]c.FileFaces
	files []c.FileID // the pictures with a face, by ID
	// vecs are the faces read, at half precision as the store keeps them:
	// widened, each is the float32 vector the store hands back.
	vecs map[c.FaceRef][]uint16
	// counts are the faces that count, by picture: the others are too
	// small or unclear, and never read.
	counts  map[c.FaceRef]bool
	person  map[c.FaceRef]personFace
	waiting map[c.FaceRef]waitingFace
	// said are the faces the owner answered for, each with the tags.
	said   map[c.FaceRef]map[c.TagID]c.FaceAnswer
	failed map[c.FileID]string // the pictures the recogniser failed on, with why
}

// free are the faces to group: read, and no one's or waiting. The halves
// are the census's own: a reader widens them (widen) and never writes.
func (fc *faceCensus) free() map[c.FaceRef][]uint16 {
	out := map[c.FaceRef][]uint16{}
	for ref, vec := range fc.vecs {
		_, named := fc.person[ref]
		_, waits := fc.waiting[ref]
		if !named && !waits {
			out[ref] = vec
		}
	}
	return out
}

// refAt is the face of a picture whose box is the same face as the box,
// the one overlapping it most; false for none.
func (fc *faceCensus) refAt(file c.FileID, box c.FaceBox) (c.FaceRef, bool) {
	best, at := 0.0, 0
	for i, f := range fc.found[file].Faces {
		if o := f.Box().Overlap(box); !f.Declined && o >= c.SameFaceOverlap && o > best {
			best, at = o, i+1
		}
	}
	return c.FaceRef{File: file, Face: at}, at > 0
}

// box is a face's box, and whether the census has the face: a face the
// owner said is none it has not (ADR 0065 §8).
func (fc *faceCensus) box(ref c.FaceRef) (c.FaceBox, bool) {
	ff := fc.found[ref.File]
	if ref.Face < 1 || ref.Face > len(ff.Faces) || ff.Faces[ref.Face-1].Declined {
		return c.FaceBox{}, false
	}
	return ff.Faces[ref.Face-1].Box(), true
}

// faceCensus reads the census for the face models in their roles; nil
// while either is missing.
func (k *Core) faceCensus(ctx context.Context) (*faceCensus, error) {
	m, ok := k.faceModels()
	if !ok || k.FaceMatch == nil {
		return nil, nil
	}
	fc := &faceCensus{m: m, cut: k.Models.Registry().GroupCut(m.Recogniser)}
	steps := []func(context.Context, *faceCensus) error{
		k.censusFound, k.censusRead, k.censusPeople, k.censusWaiting, k.censusFailed,
	}
	for _, step := range steps {
		if err := step(ctx, fc); err != nil {
			return nil, err
		}
	}
	return fc, nil
}

// censusFound reads what the detector found, a page of pictures at a time.
func (k *Core) censusFound(ctx context.Context, fc *faceCensus) error {
	fc.found, fc.counts = map[c.FileID]c.FileFaces{}, map[c.FaceRef]bool{}
	for after := c.FileID(0); ; {
		page, err := k.Vectors.FilesOf(ctx, fc.m.Detector, after, faceCensusPage)
		if err != nil || len(page) == 0 {
			return err
		}
		after = page[len(page)-1]
		found, err := markedFaces(ctx, k.Vectors, k.Lib, fc.m.Detector, page)
		if err != nil {
			return err
		}
		for _, file := range page {
			ff := found[file]
			if !slices.ContainsFunc(ff.Faces, func(f c.Face) bool { return !f.Declined }) {
				continue
			}
			fc.found[file] = ff
			fc.files = append(fc.files, file)
			for _, i := range faces.CountingAt(ff.Faces, ff.Width, ff.Height, faces.Stored()) {
				fc.counts[c.FaceRef{File: file, Face: i + 1}] = true
			}
		}
	}
}

// censusRead reads the recogniser's face vectors of the faces found.
func (k *Core) censusRead(ctx context.Context, fc *faceCensus) error {
	all, err := k.FaceMatch.load(ctx, fc.m)
	if err != nil {
		return err
	}
	fc.vecs = map[c.FaceRef][]uint16{}
	for file, list := range all.byFile {
		for _, v := range list {
			if ref := (c.FaceRef{File: file, Face: v.View.Index}); fc.has(ref) {
				fc.vecs[ref] = halvesOf(v.Vec)
			}
		}
	}
	return nil
}

// halvesOf is a vector the store handed back at half precision again:
// each number is a half widened, so widen gives the same numbers back.
func halvesOf(vec []float32) []uint16 {
	out := make([]uint16, len(vec))
	for i, f := range vec {
		out[i] = vectors.ToHalf(f)
	}
	return out
}

// widen is the halves as float32 numbers in buf, grown when it is too
// short; the caller passes back what it returns, so one buffer serves.
func widen(buf []float32, h []uint16) []float32 {
	buf = slices.Grow(buf[:0], len(h))[:len(h)]
	vectors.WidenInto(buf, h)
	return buf
}

// has says whether the census found the face.
func (fc *faceCensus) has(ref c.FaceRef) bool {
	_, ok := fc.box(ref)
	return ok
}

// censusPeople reads the faces of the people: the owner's Yes for a face,
// and the examples each tag's pick takes without one.
func (k *Core) censusPeople(ctx context.Context, fc *faceCensus) error {
	fc.person, fc.said = map[c.FaceRef]personFace{}, map[c.FaceRef]map[c.TagID]c.FaceAnswer{}
	vocab, err := k.Vocabulary(ctx)
	if err != nil {
		return err
	}
	on, err := k.Lib.TagsByFace(ctx)
	if err != nil {
		return err
	}
	for _, tag := range on {
		if !byFace(vocab[tag]) {
			continue
		}
		fc.tags = append(fc.tags, tag)
		if err := k.censusSaid(ctx, fc, tag); err != nil {
			return err
		}
	}
	if err := k.censusOff(ctx, fc, vocab); err != nil {
		return err
	}
	for _, tag := range fc.tags {
		if err := k.censusTaken(ctx, fc, tag); err != nil {
			return err
		}
	}
	return nil
}

// censusOff reads the Yes answers of the person tags with the switch off:
// the faces stay theirs while no suggestion comes (board 214).
func (k *Core) censusOff(ctx context.Context, fc *faceCensus, vocab map[c.TagID]c.Tag) error {
	said, err := k.Lib.TagsSaidByFace(ctx)
	if err != nil {
		return err
	}
	for _, tag := range said {
		if t, ok := vocab[tag]; !ok || t.Type != c.TagPerson || byFace(t) {
			continue
		}
		fc.off = append(fc.off, tag)
		if err := k.censusSaid(ctx, fc, tag); err != nil {
			return err
		}
	}
	return nil
}

// censusSaid reads one person's answers: a Yes makes the face the
// person's. The answers of every person come before any example, so a
// face the owner named is never another's example.
func (k *Core) censusSaid(ctx context.Context, fc *faceCensus, tag c.TagID) error {
	answers, err := k.Lib.TagFaces(ctx, tag)
	if err != nil {
		return err
	}
	for _, a := range answers {
		ref, ok := fc.refAt(a.File, a.Box)
		if !ok {
			continue
		}
		if fc.said[ref] == nil {
			fc.said[ref] = map[c.TagID]c.FaceAnswer{}
		}
		fc.said[ref][tag] = a.Answer
		if _, held := fc.person[ref]; a.Answer == c.FaceYes && !held {
			fc.person[ref] = personFace{Tag: tag, Said: true}
		}
	}
	return nil
}

// censusTaken reads the examples a person's pick takes without an answer.
func (k *Core) censusTaken(ctx context.Context, fc *faceCensus, tag c.TagID) error {
	picked, err := k.FaceMatch.picked(ctx, fc.m, tag)
	if err != nil {
		return err
	}
	for file, number := range picked {
		ref := c.FaceRef{File: file, Face: number}
		if _, held := fc.person[ref]; fc.has(ref) && !held {
			fc.person[ref] = personFace{Tag: tag}
		}
	}
	return nil
}

// censusWaiting reads the faces the match suggests: of a tag with the
// switch on, at the merge's Not sure floor or more, on a picture the tag
// is not rejected on, on a face that is no one's and that the owner did
// not answer for that tag. A face two tags suggest waits under the surer.
func (k *Core) censusWaiting(ctx context.Context, fc *faceCensus) error {
	fc.waiting = map[c.FaceRef]waitingFace{}
	rejected, err := k.censusRejected(ctx, fc.tags)
	if err != nil {
		return err
	}
	rules, trust := k.mergeRules(), k.faceTrust()
	for chunk := range slices.Chunk(fc.files, classifyWriteBatch) {
		have, err := k.Lib.EvidenceOf(ctx, c.ProducerFaceMatch, chunk)
		if err != nil {
			return err
		}
		for _, file := range chunk {
			for tag, hit := range classify.MatchedFaces(have[file], fc.m.Recogniser) {
				if !slices.Contains(fc.tags, tag) || rejected[tag][file] || hit.P*trust < rules.Unsure {
					continue
				}
				fc.suggest(file, tag, hit, hit.P*trust >= rules.Suggest)
			}
		}
	}
	return nil
}

// suggest has a face wait under the tag unless it is someone's, the owner
// answered for it and the tag, or a surer tag has it.
func (fc *faceCensus) suggest(file c.FileID, tag c.TagID, hit classify.MatchedFace, sure bool) {
	ref, ok := fc.refAt(file, hit.Box)
	if !ok {
		return
	}
	if _, named := fc.person[ref]; named {
		return
	}
	if _, answered := fc.said[ref][tag]; answered {
		return
	}
	if w, has := fc.waiting[ref]; has && (w.Score > hit.P || (w.Score == hit.P && w.Tag < tag)) {
		return
	}
	fc.waiting[ref] = waitingFace{Tag: tag, Score: hit.P, Sure: sure}
}

// censusRejected are the pictures each tag is rejected on.
func (k *Core) censusRejected(ctx context.Context, tags []c.TagID) (map[c.TagID]map[c.FileID]bool, error) {
	out := map[c.TagID]map[c.FileID]bool{}
	for _, tag := range tags {
		files, err := k.FaceMatch.filesOf(ctx, tag, c.TagRejected)
		if err != nil {
			return nil, err
		}
		out[tag] = conv.Set(files)
	}
	return out, nil
}

// censusFailed reads why the recogniser failed for good on the pictures
// with a face that counts and was not read.
func (k *Core) censusFailed(ctx context.Context, fc *faceCensus) error {
	fc.failed = map[c.FileID]string{}
	unread := map[c.FileID]bool{}
	for ref := range fc.counts {
		if _, read := fc.vecs[ref]; !read {
			unread[ref.File] = true
		}
	}
	files := slices.Sorted(maps.Keys(unread))
	for chunk := range slices.Chunk(files, classifyWriteBatch) {
		jobs, err := k.Lib.JobsFor(ctx, c.JobDescribe, chunk)
		if err != nil {
			return err
		}
		for _, j := range jobs {
			if j.State == c.JobFailed && j.Producer == c.ProducerFaceRecogniser && j.Model == fc.m.Recogniser {
				fc.failed[j.File] = j.LastError
			}
		}
	}
	return nil
}
