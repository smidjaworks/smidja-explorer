package app

import (
	"context"
	"encoding/json"
	"math"
	"time"

	"reflib/internal/app/feature/thumbwork"
	"reflib/internal/models"

	c "reflib/internal/contracts"
)

// Writing the models' answers (ADR 0047 §3, §15): a tagger's answer for a
// view is one evidence row of the model, kind label_scores, the names
// mapped to the indexes of the model's labels (raw_tags when it has no
// labels, or names one it does not list); an embedding goes to vectors.db
// under the model and view, then its marker row; a captioner's answer is
// one caption row, the description and its fields with the prompt's
// version (ADR 0059 §2), the only copy of the text, which the search index
// reads into its caption column. A file with no tag above the floors
// still gets its row, so it is not due again.

// record writes each file's answers, the batch's evidence in one
// transaction, and ends their jobs; a file whose answer for any view is an
// error has that error on its job, and one whose content changed since it
// was read is read again.
func (d *Describe) record(ctx context.Context, role models.Role, files []batchFile, answers []answer) error {
	byFile := map[c.FileID][]answer{}
	for _, a := range answers {
		byFile[a.file] = append(byFile[a.file], a)
	}
	info := role.Info()
	rows, done, err := d.evidenceOf(ctx, info, files, byFile)
	if err != nil {
		return err
	}
	// The answers are in hand: kept also when the app ends meanwhile.
	changed, err := d.lib.PutEvidenceIfSame(outcome(ctx), rows, versionsOf(files))
	if err != nil {
		d.retryAll(ctx, done, retryReason(err))
		return err
	}
	done = d.unchanged(ctx, done, changed)
	written := make([]c.FileID, 0, len(done))
	for _, j := range done {
		d.finish(ctx, j)
		written = append(written, j.File)
	}
	d.counted(info.ID, len(written))
	d.tell(role, written)
	if role.ReadsDescriptions() {
		d.textsSince(ctx, files, written)
	}
	return nil
}

// evidenceOf is the rows of the files answered and their jobs. A file whose
// answer failed has its job failed; a row that cannot be made puts every
// job not settled yet back.
func (d *Describe) evidenceOf(ctx context.Context, info c.ModelInfo, files []batchFile, byFile map[c.FileID][]answer) ([]c.Evidence, []c.Job, error) {
	labels := labelIndex(info.Vocabulary.Labels)
	var done []c.Job
	var rows []c.Evidence
	for i, f := range files {
		got := byFile[f.job.File]
		if err := firstError(got, len(f.views)); err != nil {
			d.Work.Gave(info.ID, f.job.File, failedFor(retryReason(err)))
			d.failed(ctx, f.job, err)
			continue
		}
		d.Work.Gave(info.ID, f.job.File, tagsOut(got))
		r, err := d.rows(ctx, info, labels, f, got)
		if err != nil {
			d.retryAll(ctx, append(done, jobsOf(files[i:])...), retryReason(err))
			return nil, nil, err
		}
		rows, done = append(rows, r...), append(done, f.job)
	}
	return rows, done, nil
}

// descriptionsWritten tells of the files a captioner described, and
// takes them off "Describe now"'s picked files.
func (d *Describe) descriptionsWritten(files []c.FileID) {
	d.unpick(files...)
	d.asksDescribed(files, false)
	d.describeAgain(context.Background(), files)
	if d.Described != nil {
		d.Described(files)
	}
}

// errMissingAnswer is a view the model gave no answer for.
var errMissingAnswer = &c.WorkerError{Code: c.ErrInternal, Message: "the model gave no answer for a view"}

// firstError is the first error of a file's answers, or a view left
// without one.
func firstError(got []answer, views int) error {
	if len(got) < views {
		return errMissingAnswer
	}
	for _, a := range got {
		if a.err != nil {
			return a.err
		}
	}
	return nil
}

// rows are one file's evidence rows; an embedding's vectors are stored
// on the way, before their markers.
func (d *Describe) rows(ctx context.Context, info c.ModelInfo, labels map[labelKey]int32, f batchFile, got []answer) ([]c.Evidence, error) {
	at := time.Now()
	if info.Producer == c.ProducerFaceDetector || info.Producer == c.ProducerFaceRecogniser {
		return d.faceRows(ctx, info, f, got, at)
	}
	rows := make([]c.Evidence, 0, len(got))
	for _, a := range got {
		if info.Producer == c.ProducerCaptioner {
			rows = append(rows, c.Evidence{
				File: a.file, View: a.ref, Producer: info.Producer, Model: info.ID,
				Kind: c.EvidenceCaption, Payload: mustJSON(a.caption), CreatedAt: at,
			})
			continue
		}
		if info.Producer == c.ProducerEmbedder {
			if err := d.vectorsOf(info).PutVector(ctx, info.ID, a.file, a.ref, a.vector); err != nil {
				return nil, err
			}
			rows = append(rows, thumbwork.EmbeddingMarker(a.file, a.ref, info.ID, at))
			continue
		}
		kind, payload := tagPayload(a.tags, labels)
		rows = append(rows, c.Evidence{
			File: a.file, View: a.ref, Producer: info.Producer, Model: info.ID,
			Kind: kind, Payload: payload, CreatedAt: at,
		})
	}
	return rows, nil
}

// labelKey finds a label by its name and namespace.
type labelKey struct{ name, ns string }

// labelIndex maps a model's labels to their indexes in its output order.
func labelIndex(labels []c.Label) map[labelKey]int32 {
	out := make(map[labelKey]int32, len(labels))
	for i, l := range labels {
		if _, ok := out[labelKey{l.Name, l.NS}]; !ok {
			out[labelKey{l.Name, l.NS}] = int32(i)
		}
	}
	return out
}

// tagPayload is a tagger's answer for a view: label_scores when every
// name is one of the labels, raw_tags otherwise.
func tagPayload(tags []c.RawTag, labels map[labelKey]int32) (c.EvidenceKind, json.RawMessage) {
	ls := c.LabelScores{Labels: make([]int32, 0, len(tags)), Scores: make([]uint16, 0, len(tags))}
	for _, t := range tags {
		i, ok := labels[labelKey{t.Text, t.Namespace}]
		if !ok || len(labels) == 0 {
			if len(labels) > 0 {
				describeLog.Warn("a tag is not among the model's labels; written as raw tags", "tag", t.Text, "namespace", t.Namespace)
			}
			return c.EvidenceRawTags, mustJSON(tags)
		}
		ls.Labels = append(ls.Labels, i)
		ls.Scores = append(ls.Scores, thousandths(t.Score))
	}
	return c.EvidenceLabelScores, mustJSON(ls)
}

// thousandths is a score from 0 to 1 in thousandths.
func thousandths(score float32) uint16 {
	return uint16(math.Round(float64(min(max(score, 0), 1)) * 1000))
}

// mustJSON is the JSON of a value that always encodes: tags and scores.
func mustJSON(v any) json.RawMessage {
	b, _ := json.Marshal(v)
	return b
}

// tell tells the census of files tagged and the classifier of files
// embedded.
func (d *Describe) tell(role models.Role, files []c.FileID) {
	switch {
	case len(files) == 0:
	case role.Tagger != nil && d.Tagged != nil:
		d.Tagged(len(files))
	case role.Captioner != nil:
		d.descriptionsWritten(files)
	case role.Embedder != nil && !role.Pending && role.ReadsImages():
		d.embedded.Call(files)
	case role.Embedder != nil && !role.Pending && role.ReadsDescriptions():
		d.textsRead.Call(files)
	case ofFaces(role):
		d.facesWritten(role, files)
	}
}
