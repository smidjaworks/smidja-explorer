package app

import (
	"context"
	"errors"
	"maps"
	"slices"
	"time"

	"reflib/internal/api"
	"reflib/internal/app/feature/thumbwork"
	"reflib/internal/conv"
	"reflib/internal/faces"
	"reflib/internal/models"

	c "reflib/internal/contracts"
)

// The face models in the scheduler (ADR 0065 §3, §5). They run only while
// a tag has Recognise by face on and a detector holds its role. The
// detector looks at the photos, by its role's condition, and at every
// picture confirmed for such a tag whatever its medium; what it found goes
// to vectors.db with the count, none included, and its marker, with the
// count, to the evidence. A recogniser reads the faces that count of the
// pictures the detector looked at: a vector and a marker for each, and one
// row (EvidenceFaces) that says the picture is read, also when no face of
// it counts.

// The face models' places among a file's jobs: after every model that
// describes it, the detector before the recognisers.
const (
	rankFaceDetector   = 1000
	rankFaceRecogniser = 1001
)

// facesMark is the payload of the row that says a picture's faces are
// found or read: how many were found, or how many of them got a vector.
type facesMark struct {
	Faces int `json:"faces"`
}

// ofFaces says the role's model is a face model.
func ofFaces(role models.Role) bool { return role.Detector != nil || role.Recogniser != nil }

// facesAsked is the gate of looking for faces (facesLookedFor), an error
// read as no.
func (d *Describe) facesAsked(ctx context.Context) bool {
	asked, err := facesLookedFor(ctx, d.lib)
	if err != nil {
		if ctx.Err() == nil {
			describeLog.Error("the tags recognised by face", "err", err)
		}
		return false
	}
	return asked
}

// faceRoles are the face models' roles the job runs now: none without a
// store, a detector in its role and a tag that asks; else the detector,
// the recogniser and the recogniser of a switch.
func (d *Describe) faceRoles() []models.Role {
	reg := d.roles()
	if _, ok := reg.FaceDetector(); !ok || d.vectors == nil || !d.facesAsked(context.Background()) {
		return nil
	}
	var out []models.Role
	for _, role := range reg.FaceRoles() {
		switch {
		case role.Detector != nil && !role.Pending:
			role.Rank = rankFaceDetector
		case role.Recogniser != nil:
			role.Rank = rankFaceRecogniser
		default:
			continue
		}
		out = append(out, role)
	}
	return out
}

// faceExamples are the pictures confirmed for a tag recognised by face:
// the detector looks at them whatever their medium (ADR 0065 §3).
func (d *Describe) faceExamples(ctx context.Context) (map[c.FileID]bool, error) {
	tags, err := d.lib.TagsByFace(ctx)
	if err != nil || len(tags) == 0 {
		return nil, err
	}
	files, err := d.lib.QueryIDs(ctx, c.Query{AnyTags: tags, TagStates: []c.TagState{c.TagConfirmed}, OwnersOnly: true, ShowHidden: true})
	return conv.Set(files), err
}

// matches answers a conditional role's condition for the files; the
// detector's is also met by an example of a tag recognised by face.
func (d *Describe) matches(ctx context.Context, role models.Role, cond string, files []c.FileID) (map[c.FileID]c.Matching, error) {
	answers, err := d.lib.FilesMatching(ctx, files, role.Name, roleCondition(role.When, cond))
	if err != nil || role.Detector == nil {
		return answers, err
	}
	examples, err := d.faceExamples(ctx)
	if err != nil {
		return nil, err
	}
	for _, f := range files {
		if _, known := answers[f]; known && examples[f] {
			answers[f] = c.MatchYes
		}
	}
	return answers, nil
}

// fillFaceExamples gives the examples the detector has not looked at
// their jobs at once, before the photos its cursor comes to: a tag
// switched on has its faces first.
func (d *Describe) fillFaceExamples(ctx context.Context, running []models.Role, cond string) error {
	for _, role := range running {
		if role.Detector == nil {
			continue
		}
		examples, err := d.faceExamples(ctx)
		if err != nil || len(examples) == 0 {
			return err
		}
		info, ids := role.Info(), slices.Sorted(maps.Keys(examples))
		have, err := d.lib.FilesWithEvidence(ctx, info.Producer, info.ID, ids)
		if err != nil {
			return err
		}
		due := notIn(ids, conv.Set(have))
		if len(due) == 0 {
			return nil
		}
		_, err = d.ensure(ctx, role, cond, due, c.PriorityNew)
		return err
	}
	return nil
}

// facesLeft counts the pictures the detector in its role has still to
// look at, by its condition and the examples, and those looked at the
// recogniser has still to read; none while no tag asks or no detector
// holds its role. Two counts in library.db, each one pass over the files'
// rows (BacklogStore.CountDescribeLeft).
func (d *Describe) facesLeft(ctx context.Context) (facesLeft, error) {
	var out facesLeft
	tags, err := d.lib.TagsByFace(ctx)
	detector, ok := d.roles().FaceDetector()
	if err != nil || len(tags) == 0 || !ok {
		return out, err
	}
	info := detector.Info()
	look := c.DescribeLeft{
		Scan: c.DescribeScan{Producer: info.Producer, Model: info.ID, Kinds: info.FileKinds, Exts: d.exts()},
		Role: detector.Name, Examples: tags,
	}
	if detector.When != nil {
		cond := roleCondition(detector.When, conditionModel(d.roles().Running(c.KindImage)))
		look.Cond = &cond
	}
	if out.due, err = d.lib.CountDescribeLeft(ctx, look); err != nil {
		return out, err
	}
	recogniser, ok := d.roles().FaceRecogniser()
	if !ok {
		return out, nil
	}
	rec := recogniser.Info()
	out.toRead, err = d.lib.CountDescribeLeft(ctx, c.DescribeLeft{
		Scan:       c.DescribeScan{Producer: rec.Producer, Model: rec.ID, Kinds: rec.FileKinds, Exts: d.exts(), Needs: c.ProducerFaceDetector},
		NeedsModel: info.ID,
	})
	return out, err
}

// endIdleSwitch ends the switch of a recogniser that has nothing to make
// again (ADR 0065 §5): while no tag asks, no face is read, so a pending
// recogniser would wait for ever. With no face vector of the one in the
// role it takes the role at once; with some it stays pending, and its line
// says it waits for a tag (JobWaitFaceTag), since its vectors are made
// only when a tag asks.
func (d *Describe) endIdleSwitch(ctx context.Context) {
	if d.SwitchDone == nil || d.vectors == nil || d.facesAsked(ctx) {
		return
	}
	active, ok := d.roles().FaceRecogniser()
	for _, role := range d.roles().FaceRoles() {
		if role.Recogniser == nil || !role.Pending {
			continue
		}
		n := 0
		if ok {
			var err error
			if n, err = d.vectors.CountVectors(ctx, active.Info().ID); err != nil {
				describeLog.Error("the vectors of the face recogniser in its role", "err", err)
				return
			}
		}
		if n == 0 {
			d.SwitchDone(ctx, role.Name)
		}
	}
}

// notIn are the ids not in the set, in their order.
func notIn(ids []c.FileID, set map[c.FileID]bool) []c.FileID {
	var out []c.FileID
	for _, id := range ids {
		if !set[id] {
			out = append(out, id)
		}
	}
	return out
}

// detectorID is the detector in its role, "" for none.
func (d *Describe) detectorID() string {
	role, ok := d.roles().FaceDetector()
	if !ok {
		return ""
	}
	return role.Info().ID
}

// facesFound are the files the detector in its role has looked at: a
// recogniser reads no other.
func (d *Describe) facesFound(ctx context.Context, files []c.FileID) ([]c.FileID, error) {
	det := d.detectorID()
	if det == "" || len(files) == 0 {
		return nil, nil
	}
	seen, err := d.vectors.FacesSeen(ctx, det, files)
	if err != nil {
		return nil, err
	}
	var out []c.FileID
	for _, f := range files {
		if _, ok := seen[f]; ok {
			out = append(out, f)
		}
	}
	return out, nil
}

// faceViews gives a recogniser's files their views: one per face that
// counts, by the face's number. A picture the detector in its role has
// not looked at (it changed meanwhile) needs nothing now: its job ends
// without a row, and it is due again once the detector has. Any other
// role's files are returned as they are.
func (d *Describe) faceViews(ctx context.Context, role models.Role, files []batchFile) ([]batchFile, error) {
	if role.Recogniser == nil || len(files) == 0 {
		return files, nil
	}
	ids := conv.Map(files, func(f batchFile) c.FileID { return f.job.File })
	found, err := markedFaces(ctx, d.vectors, d.lib, d.detectorID(), ids)
	if err != nil {
		return files, err // the caller lets their views go
	}
	out := files[:0:0]
	for _, f := range files {
		ff, ok := found[f.job.File]
		if !ok || len(f.views) == 0 {
			f.got.Done()
			d.finish(ctx, f.job)
			continue
		}
		path := f.views[0].ImagePath
		f.found, f.views = ff, nil
		for _, n := range faces.CountingAt(ff.Faces, ff.Width, ff.Height, faces.Stored()) {
			f.views = append(f.views, c.View{Ref: c.ViewRef{Kind: c.ViewFace, Index: n + 1}, ImagePath: path})
		}
		out = append(out, f)
	}
	return out, nil
}

// errBadFaces is a detector's answer the store does not keep: the job
// fails for good, as a picture that cannot be decoded does.
var errBadFaces = &c.WorkerError{Code: c.ErrUnsupported, Message: "the detector's faces of the picture cannot be kept"}

// askFaces hands the inputs to the role's face model. A face a recogniser
// cannot set straight has no vector and no error: the picture's other
// faces stand.
func askFaces(ctx context.Context, role models.Role, in []c.Input, files []batchFile) ([]answer, error) {
	if role.Detector != nil {
		res, err := role.Detector.Detect(ctx, in)
		return answersOf(res, err, func(r c.FacesResult) answer {
			found := c.FileFaces{Width: r.Width, Height: r.Height, Faces: r.Faces}
			if r.Err == nil && found.Check() != nil {
				r.Err = errBadFaces
			}
			return answer{file: r.File, ref: r.Ref, found: found, err: r.Err}
		})
	}
	found := keyed(files, func(f batchFile) c.FileID { return f.job.File })
	inputs := conv.Map(in, func(i c.Input) c.FaceInput {
		ff := found[i.File].found
		return c.FaceInput{
			File: i.File, ImagePath: i.View.ImagePath, Ref: i.View.Ref,
			Width: ff.Width, Height: ff.Height, Face: ff.Faces[i.View.Ref.Index-1],
		}
	})
	res, err := role.Recogniser.Embed(ctx, inputs)
	return answersOf(res, err, func(r c.EmbedResult) answer {
		var w *c.WorkerError
		if errors.As(r.Err, &w) && w.Code == c.ErrUnsupported {
			return answer{file: r.File, ref: r.Ref}
		}
		return answer{file: r.File, ref: r.Ref, vector: r.Vector, err: r.Err}
	})
}

// faceRows writes one file's faces or its faces' vectors to vectors.db
// and returns its rows.
func (d *Describe) faceRows(ctx context.Context, info c.ModelInfo, f batchFile, got []answer, at time.Time) ([]c.Evidence, error) {
	file := f.job.File
	if info.Producer == c.ProducerFaceDetector {
		return d.foundRows(ctx, info, file, got, at)
	}
	rows := []c.Evidence{}
	for _, a := range got {
		if a.vector == nil {
			continue
		}
		if err := d.vectors.PutVector(ctx, info.ID, file, a.ref, a.vector); err != nil {
			return nil, err
		}
		rows = append(rows, thumbwork.VectorMarker(file, a.ref, info.ID, at))
	}
	return append(rows, c.Evidence{
		File: file, View: c.ViewRef{Kind: c.ViewImage}, Producer: info.Producer, Model: info.ID,
		Kind: c.EvidenceFaces, Payload: mustJSON(facesMark{Faces: len(rows)}), CreatedAt: at,
	}), nil
}

// foundRows keeps what the detector found in a picture. Its faces put
// again take their vectors with them, so the recognisers' rows of the
// picture go too: they read it again.
func (d *Describe) foundRows(ctx context.Context, info c.ModelInfo, file c.FileID, got []answer, at time.Time) ([]c.Evidence, error) {
	if len(got) == 0 {
		return nil, errMissingAnswer
	}
	found := got[0].found
	marks, err := d.lib.FaceMarks(ctx, []c.FileID{file})
	if err != nil {
		return nil, err
	}
	found.Faces, _ = faces.WithDrawn(found.Faces, marks[file]) // the faces the owner drew stay
	if err := d.vectors.PutFaces(ctx, info.ID, file, found); err != nil {
		return nil, err
	}
	for _, role := range d.roles().FaceRoles() {
		if role.Recogniser == nil {
			continue
		}
		rec := role.Info()
		if err := d.lib.DeleteEvidence(outcome(ctx), file, rec.Producer, rec.ID); err != nil && !errors.Is(err, c.ErrNoRow) {
			return nil, err
		}
	}
	return []c.Evidence{thumbwork.LookMarker(file, info.ID, len(found.Faces), at)}, nil
}

// facesWritten tells of the files whose faces were found or read, and has
// the recognisers' fillers look again once the detector wrote.
func (d *Describe) facesWritten(role models.Role, files []c.FileID) {
	if role.Detector != nil {
		d.mu.Lock()
		for _, r := range d.roles().FaceRoles() {
			if r.Recogniser != nil {
				delete(d.caught, r.Info().ID)
			}
		}
		d.mu.Unlock()
	}
	if !role.Pending {
		d.facesRead.Call(files)
	}
}

// faceLines says what the face models' lines wait for: a tag with
// Recognise by face on, or, the recogniser's, the faces to be found.
func (d *Describe) faceLines(lines []api.JobStatus, roles []models.Role) {
	asked, finding := d.facesAsked(context.Background()), false
	for i, role := range roles {
		if role.Detector != nil {
			finding = lines[i].Pending+lines[i].Running > 0
		}
	}
	for i, role := range roles {
		switch {
		case !ofFaces(role):
		case !asked:
			lines[i].State, lines[i].Reason = api.JobIdle, api.JobWaitFaceTag
		case role.Recogniser != nil && finding && lines[i].Now.Code != api.NowBatch:
			lines[i].State, lines[i].Reason = api.JobWaiting, api.JobWaitFaces
		}
	}
}

// lookInside runs the detector in its role on the part of a picture round
// a box the owner drew (ADR 0065 §8): the faces it finds there, placed in
// the picture. The picture is read as the detector read it, a stand-in
// for a format the worker does not decode.
func (d *Describe) lookInside(ctx context.Context, file c.FileID, ff c.FileFaces, box c.FaceBox) ([]c.Face, error) {
	role, ok := d.roles().FaceDetector()
	if !ok || role.Detector == nil {
		return nil, nil
	}
	rows, err := d.lib.Files(ctx, []c.FileID{file})
	if err != nil || len(rows) == 0 {
		return nil, err
	}
	x, err := d.viewsOf(ctx, rows[0], nil)
	if err != nil {
		return nil, err
	}
	defer x.Done()
	if len(x.Views) == 0 {
		return nil, nil
	}
	return role.Detector.DetectIn(ctx, c.FaceArea{
		File: file, ImagePath: x.Views[0].ImagePath, Width: ff.Width, Height: ff.Height, Box: box,
	})
}

// readFacesAgain has the recogniser in its role read a picture's faces
// again, first: a face the owner drew joined them. Its rows of the picture
// go, and its job is made again; the vectors it had stay until replaced.
func (d *Describe) readFacesAgain(ctx context.Context, file c.FileID) error {
	role, ok := d.roles().FaceRecogniser()
	if !ok {
		return nil
	}
	info := role.Info()
	if err := d.lib.DeleteEvidence(ctx, file, info.Producer, info.ID); err != nil && !errors.Is(err, c.ErrNoRow) {
		return err
	}
	job := c.Job{File: file, Kind: c.JobDescribe, Producer: info.Producer, Model: info.ID, Priority: c.PriorityNew, Rank: rankFaceRecogniser}
	if err := d.lib.Ensure(ctx, []c.Job{job}, true); err != nil {
		return err
	}
	d.mu.Lock()
	delete(d.caught, info.ID)
	d.mu.Unlock()
	d.jobLoop.Kick()
	return nil
}
