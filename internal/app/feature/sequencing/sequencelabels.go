package sequencing

import (
	"context"
	"encoding/json"
	"log"
	"maps"
	"slices"
	"time"

	"reflib/internal/conv"
	"reflib/internal/sequences"

	c "reflib/internal/contracts"
)

// The labelled pairs (ADR 0061 §3): each answer of the owner's about a
// sequence becomes pairs of pictures, steps of one piece of work or not,
// each with what the rules read of it then, kept in library.db to fit the
// rules' weights on later. They are written in the answer's step, so
// undoing the answer takes them away; writing them never stops the
// answer.

// labelPlan is what an answer says of pairs of pictures.
type labelPlan struct {
	source c.SequenceLabelSource
	same   bool
	pairs  []c.DuplicatePair
	// together are the pairs that were steps of one sequence before the
	// answer; the others the finder missed.
	together map[c.DuplicatePair]bool
}

// allPairs is every pair of the files.
func allPairs(files []c.FileID) []c.DuplicatePair {
	var out []c.DuplicatePair
	for i, a := range files {
		for _, b := range files[i+1:] {
			if a != b {
				out = append(out, c.PairOf(a, b))
			}
		}
	}
	return out
}

// pairsWith is each of the files with each of others.
func pairsWith(files, others []c.FileID) []c.DuplicatePair {
	var out []c.DuplicatePair
	for _, a := range files {
		for _, b := range others {
			if a != b {
				out = append(out, c.PairOf(a, b))
			}
		}
	}
	return out
}

// togetherIn are the pairs of the files that are steps of one sequence,
// by their marks.
func togetherIn(files []c.FileID, marks map[c.FileID]c.SequenceMark) map[c.DuplicatePair]bool {
	out := map[c.DuplicatePair]bool{}
	for _, p := range allPairs(files) {
		ma, okA := marks[p.A]
		mb, okB := marks[p.B]
		if okA && okB && ma.Sequence == mb.Sequence {
			out[p] = true
		}
	}
	return out
}

// recordLabels writes the answer's pairs in its step; a failure is logged
// and the answer stands.
func (k *Sequencing) recordLabels(ctx context.Context, step c.StepID, plan labelPlan) {
	if len(plan.pairs) == 0 {
		return
	}
	labels, err := k.labelsOf(ctx, plan)
	if err == nil {
		err = k.Lib.RecordSequenceLabels(ctx, step, labels)
	}
	if err != nil {
		log.Printf("sequences: the %d labelled pairs of %s were not kept: %v", len(plan.pairs), plan.source, err)
		return
	}
	if k.Sequences != nil {
		k.Sequences.labelled()
	}
}

// labelsOf are the plan's pairs as labels, each with what the rules read
// of it.
func (k *Sequencing) labelsOf(ctx context.Context, plan labelPlan) ([]c.SequenceLabel, error) {
	files := map[c.FileID]bool{}
	for _, p := range plan.pairs {
		files[p.A], files[p.B] = true, true
	}
	pics, err := k.sequencePicturesOf(ctx, slices.Sorted(maps.Keys(files)))
	if err != nil {
		return nil, err
	}
	rules := k.sequenceRules()
	at, finder := time.Now(), c.RefOf(rules).String()
	out := make([]c.SequenceLabel, 0, len(plan.pairs))
	for _, p := range plan.pairs {
		a, okA := pics[p.A]
		b, okB := pics[p.B]
		features := "{}"
		if okA && okB {
			raw, err := json.Marshal(rules.Explain(a, b))
			if err != nil {
				return nil, err
			}
			features = string(raw)
		}
		out = append(out, c.SequenceLabel{
			A: p.A, B: p.B, Same: plan.same, Source: plan.source, Missed: plan.same && !plan.together[p],
			At: at, Finder: finder, Features: features,
		})
	}
	return out, nil
}

// sequenceRules is the rules finder the job runs, else the rules by default.
func (k *Sequencing) sequenceRules() sequences.Rules {
	if k.Sequences != nil {
		return k.Sequences.rules()
	}
	return sequences.Rules{}
}

// sequencePicturesOf are the files as the finders read them, from their folders;
// a file that is not an image on disk is left out.
func (k *Sequencing) sequencePicturesOf(ctx context.Context, files []c.FileID) (map[c.FileID]sequences.Picture, error) {
	rows, err := k.Lib.Files(ctx, files)
	if err != nil {
		return nil, err
	}
	want := map[c.FileID]bool{}
	dirs := map[c.DirID]bool{}
	for _, f := range rows {
		want[f.ID], dirs[f.Dir] = true, true
	}
	var in []c.SequenceInput
	for _, d := range slices.Sorted(maps.Keys(dirs)) {
		all, err := k.Lib.SequenceInputs(ctx, d)
		if err != nil {
			return nil, err
		}
		in = append(in, slices.DeleteFunc(all, func(p c.SequenceInput) bool { return !want[p.ID] })...)
	}
	pics, err := k.sequencePictures(ctx, in)
	if err != nil {
		return nil, err
	}
	out := make(map[c.FileID]sequences.Picture, len(pics))
	for _, p := range pics {
		out[p.ID] = p
	}
	return out, nil
}

// sequencePictures are the pictures with their image vectors, when the
// embedder in its role wrote any, and their palettes.
func (k *Sequencing) sequencePictures(ctx context.Context, in []c.SequenceInput) ([]sequences.Picture, error) {
	pics := conv.Map(in, func(p c.SequenceInput) sequences.Picture { return sequences.Picture{SequenceInput: p} })
	if len(in) < 2 {
		return pics, nil
	}
	ids := conv.Map(in, func(p c.SequenceInput) c.FileID { return p.ID })
	palettes, err := k.Lib.Palettes(ctx, ids)
	if err != nil {
		return nil, err
	}
	vecs, err := k.imageVectors(ctx, ids)
	if err != nil {
		return nil, err
	}
	for i := range pics {
		pics[i].Palette = palettes[pics[i].ID]
		pics[i].Vec = wholeVector(vecs[pics[i].ID])
	}
	return pics, nil
}

// imageVectors are the files' vectors of the embedder in its role; none
// without one.
func (k *Sequencing) imageVectors(ctx context.Context, ids []c.FileID) (map[c.FileID][]c.ViewVector, error) {
	if k.Vectors == nil {
		return nil, nil
	}
	model, err := k.Embedder(ctx)
	if err != nil || model == "" {
		return nil, err
	}
	return k.Vectors.GetVectors(ctx, model, ids)
}
