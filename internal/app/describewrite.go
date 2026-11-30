package app

import (
	"context"
	"encoding/json"
	"log"
	"math"
	"time"

	"reflib/internal/models"

	c "reflib/internal/contracts"
)

// Writing the models' answers (ADR 0047 §3, §15): a tagger's answer for a
// view is one evidence row of the model, kind label_scores, the names
// mapped to the indexes of the model's labels (raw_tags when it has no
// labels, or names one it does not list); an embedding goes to vectors.db
// under the model and view, then its marker row. A file with no tag above
// the floors still gets its row, so it is not due again.

// record writes each file's answers and ends its job; a file whose answer
// for any view is an error has that error on its job.
func (d *Describe) record(ctx context.Context, role models.Role, files []batchFile, answers []answer) error {
	byFile := map[c.FileID][]answer{}
	for _, a := range answers {
		byFile[a.file] = append(byFile[a.file], a)
	}
	info := role.Info()
	labels := labelIndex(info.Vocabulary.Labels)
	written := []c.FileID{}
	for _, f := range files {
		got := byFile[f.job.File]
		if err := firstError(got, len(f.views)); err != nil {
			d.failed(ctx, f.job, err)
			continue
		}
		if err := d.write(ctx, info, labels, got); err != nil {
			d.retryAll([]c.Job{f.job}, retryReason(err))
			return err
		}
		d.finish(ctx, f.job)
		written = append(written, f.job.File)
	}
	d.counted(info.ID, len(written))
	d.tell(role, written)
	return nil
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

// write stores one file's answers.
func (d *Describe) write(ctx context.Context, info c.ModelInfo, labels map[labelKey]int32, got []answer) error {
	at := time.Now()
	rows := make([]c.Evidence, 0, len(got))
	for _, a := range got {
		if info.Producer == c.ProducerEmbedder {
			if err := d.vectors.PutVector(ctx, info.ID, a.file, a.ref, a.vector); err != nil {
				return err
			}
			rows = append(rows, embeddingMarker(a.file, a.ref, info.ID, at))
			continue
		}
		kind, payload := tagPayload(a.tags, labels)
		rows = append(rows, c.Evidence{
			File: a.file, View: a.ref, Producer: info.Producer, Model: info.ID,
			Kind: kind, Payload: payload, CreatedAt: at,
		})
	}
	return d.lib.PutEvidence(ctx, rows)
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
				log.Printf("describe: %q (%s) is not among the model's labels; written as raw tags", t.Text, t.Namespace)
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
	case role.Embedder != nil && !role.Pending && d.Embedded != nil:
		d.Embedded(files)
	}
}
